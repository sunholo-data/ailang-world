package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/sunholo-data/ailang-world/host/daemon"
	"github.com/sunholo-data/ailang-world/host/store"
)

// serviceLive is a loaded World service proven to be this one: service.json is valid,
// the installed binary matches its recorded sha256, and /v1/health at the recorded
// address reports that same build. Only such a service's port and writer lock are
// expected by `service install --replace`.
type serviceLive struct {
	record serviceRecord
	health daemon.HealthResponse
}

func (e serviceEnv) proveLive() (*serviceLive, error) {
	r, err := readServiceRecord(e.paths)
	if err != nil {
		return nil, fmt.Errorf("no valid service.json at %s", e.paths.Record)
	}
	if r.Uninstalled {
		return nil, fmt.Errorf("%s marks the service uninstalled", e.paths.Record)
	}
	installed := serviceFileHash(e.paths.Binary)
	if st, err := os.Lstat(e.paths.Binary); err != nil || !st.Mode().IsRegular() || installed == "" || installed != r.BinarySHA256 {
		return nil, errors.New("the installed binary's sha256 differs from service.json")
	}
	h, err := e.health(r.Address)
	if err != nil {
		return nil, fmt.Errorf("nothing answers /v1/health at %s", r.Address)
	}
	if h.Build.ExecutableSHA256 != installed {
		return nil, fmt.Errorf("/v1/health at %s reports build %s, not the installed %s", r.Address, serviceShort(h.Build.ExecutableSHA256), serviceShort(installed))
	}
	return &serviceLive{record: r, health: h}, nil
}

// replacePrevious names the copies kept of the binary, plist and record. The plist's
// copy stays beside service.json, outside ~/Library/LaunchAgents, so launchd never
// sees a second plist carrying World's label.
func (e serviceEnv) replacePrevious() [3]string {
	return [3]string{e.paths.Binary + ".prev", filepath.Join(filepath.Dir(e.paths.Record), filepath.Base(e.paths.Plist)+".prev"), e.paths.Record + ".prev"}
}

func (e serviceEnv) replaceReview(live serviceLive, to, episodes string) string {
	prev := e.replacePrevious()
	from := live.record.BinarySHA256
	binary := fmt.Sprintf("binary: %s → %s", serviceShort(from), serviceShort(to))
	if from == to {
		binary = fmt.Sprintf("binary: unchanged (%s)", serviceShort(from))
	}
	text := fmt.Sprintf("%s\nthe running service at %s will be stopped (10 s drain) and restarted on the new files\n(it is the process holding %s and the store's writer lock; the stop releases both)\nprevious files kept: %s, %s, %s; if the new service does not serve, they are restored and the previous service restarted\n",
		binary, live.record.Address, live.record.Address, prev[0], prev[1], prev[2])
	if episodes != "" {
		text += "--pause will interrupt: " + episodes + "\n"
	}
	return text
}

// waitReleased waits, bounded by e.wait, until addr accepts a listener and no process
// holds db's writer lock: what a stopped service must give up before a new one starts.
func (e serviceEnv) waitReleased(addr, db string) error {
	end := time.Now().Add(e.wait)
	for {
		err := servicePortFree(e, addr)
		if err != nil {
			err = fmt.Errorf("%s is still in use: %w", addr, err)
		} else if held, lockErr := store.WriterLockHeld(db); lockErr != nil {
			err = lockErr
		} else if held {
			err = fmt.Errorf("the writer lock on %s is still held", db)
		}
		if err == nil {
			return nil
		}
		remaining := time.Until(end)
		if remaining <= 0 {
			return err
		}
		time.Sleep(min(remaining, 100*time.Millisecond))
	}
}

// replaceLive stops the proven running service, keeps .prev copies of its binary,
// plist and record, installs the new files and starts them, all behind the one y
// install already took. A new service that does not serve is rolled back.
func (e serviceEnv) replaceLive(live serviceLive, nomination *serviceNomination, oldPlist, source, plist, record []byte, r serviceRecord, out, errOut io.Writer) int {
	lock, err := e.lock()
	if err != nil {
		return serviceMessage(errOut, "a service change is in progress", err.Error(), "wait and retry", 1)
	}
	defer lock.Close()
	// Revalidate the reviewed files after acquiring the lock: another attended change
	// may have completed while the prompt was open.
	oldBinary, binErr := os.ReadFile(e.paths.Binary)
	oldRecord, recErr := os.ReadFile(e.paths.Record)
	if binErr != nil || recErr != nil || serviceHash(oldBinary) != live.record.BinarySHA256 || serviceFileHash(e.paths.Plist) != serviceHash(oldPlist) {
		return serviceMessage(errOut, "service changed during confirmation", "nothing was stopped or replaced", "ailang-worldd service status; retry service install --replace", 1)
	}
	if current, err := readServiceRecord(e.paths); err != nil || current.BinarySHA256 != live.record.BinarySHA256 || current.Address != live.record.Address {
		return serviceMessage(errOut, "service changed during confirmation", "nothing was stopped or replaced", "ailang-worldd service status; retry service install --replace", 1)
	}
	prev := e.replacePrevious()
	kept := []struct {
		path  string
		bytes []byte
		mode  os.FileMode
	}{{prev[0], oldBinary, 0755}, {prev[1], oldPlist, 0644}, {prev[2], oldRecord, 0600}}
	for _, k := range kept {
		if err := e.atomic(k.path, k.bytes, k.mode); err != nil {
			return serviceMessage(errOut, "cannot keep the previous service files", err.Error(), "the running service was not stopped; inspect "+k.path+" and retry", 2)
		}
	}
	if err := e.controller.Bootout(e.domain, e.label); err != nil && !errors.Is(err, errServiceNotLoaded) {
		return serviceMessage(errOut, "could not stop World", err.Error(), "no file was replaced; inspect service status and retry", 3)
	}
	hashes := [3]string{serviceHash(oldBinary), serviceHash(oldPlist), serviceHash(oldRecord)}
	if err := e.waitReleased(r.Address, r.Store); err != nil {
		return e.restorePrevious(live, hashes, false, "the stopped service did not release its port or store: "+err.Error(), errOut)
	}
	// The nomination writes the store, so it runs only now, with the writer lock free,
	// and before any new file: a refusal leaves the previous service's files intact.
	nominated := false
	if nomination != nil {
		if nominated, err = e.nominate(*nomination, out); err != nil {
			return e.restorePrevious(live, hashes, false, "the epoch nomination was refused: "+err.Error(), errOut)
		}
	}
	if err = e.atomic(e.paths.Binary, source, 0755); err == nil {
		err = e.atomic(e.paths.Plist, plist, 0644)
	}
	if err == nil {
		err = e.atomic(e.paths.Record, record, 0600)
	}
	note := ""
	if nominated {
		note = "; " + nomination.nominatedNote()
	}
	if err != nil {
		return e.restorePrevious(live, hashes, true, "the new service files could not be written: "+err.Error()+note, errOut)
	}
	failed, bootErr, stopErr := e.bootHealthy(r)
	if failed == "" {
		fmt.Fprintf(out, "World service replaced at %s (%s → %s)\nprevious files kept: %s\nexport PATH=%s:$PATH\n", r.Address, serviceShort(live.record.BinarySHA256), serviceShort(r.BinarySHA256), strings.Join(prev[:], ", "), filepath.Dir(e.paths.Binary))
		return 0
	}
	cause := "the new service did not serve: " + bootErr.Error()
	if stopErr != nil {
		cause += "; stopping it failed: " + stopErr.Error()
	}
	if tail := serviceTail(e.paths.Log, 20); tail != "" {
		cause += "; new service log: " + strings.ReplaceAll(tail, "\n", "; ")
	}
	cause += note
	return e.restorePrevious(live, hashes, true, cause, errOut)
}

// restorePrevious brings back the service replaceLive stopped. When the new files were
// (or may have been) written, it first copies the .prev files back, verifying each
// against the hash reviewed before the prompt. It never reports success: exit 2 when
// the previous service serves again, 3 when it does not, with every file kept.
func (e serviceEnv) restorePrevious(live serviceLive, hashes [3]string, written bool, cause string, w io.Writer) int {
	prev := e.replacePrevious()
	var problems []string
	restored := !written
	// A failed bootstrap can leave the new job loaded; a timed-out one was booted out.
	if _, err := e.controller.Print(e.domain, e.label); err == nil {
		if err := e.controller.Bootout(e.domain, e.label); err != nil && !errors.Is(err, errServiceNotLoaded) {
			problems = append(problems, "stopping the new service failed: "+err.Error())
		}
	}
	if written && len(problems) == 0 {
		targets := []struct {
			path string
			mode os.FileMode
		}{{e.paths.Binary, 0755}, {e.paths.Plist, 0644}, {e.paths.Record, 0600}}
		for i, t := range targets {
			b, err := os.ReadFile(prev[i])
			if err == nil && serviceHash(b) != hashes[i] {
				err = errors.New("its sha256 differs from the reviewed file")
			}
			if err == nil {
				err = e.atomic(t.path, b, t.mode)
			}
			if err != nil {
				problems = append(problems, "restoring "+t.path+" from "+prev[i]+" failed: "+err.Error())
				break
			}
		}
		restored = len(problems) == 0
	}
	if len(problems) == 0 {
		if err := e.waitReleased(live.record.Address, live.record.Store); err != nil {
			problems = append(problems, err.Error())
		}
		failed, err, stopErr := e.bootHealthy(live.record)
		if failed == "" {
			return serviceMessage(w, fmt.Sprintf("replacement failed; the previous service (%s) was restored and is serving at %s", serviceShort(hashes[0]), live.record.Address),
				cause, "read "+e.paths.Log+"; fix and re-run service install --replace", 2)
		}
		problems = append(problems, "the previous service did not serve: "+err.Error())
		if stopErr != nil {
			problems = append(problems, "stopping it failed: "+stopErr.Error())
		}
	}
	kept, next := "no file was replaced", "read "+e.paths.Log+"; then ailang-worldd service start"
	if written && restored {
		kept = "the previous files are back in place; copies kept: " + strings.Join(prev[:], ", ")
	} else if written {
		kept = "all files kept: " + strings.Join(prev[:], ", ") + " (previous) and " + strings.Join([]string{e.paths.Binary, e.paths.Plist, e.paths.Record}, ", ") + " (installed)"
		next = "read " + e.paths.Log + "; copy the .prev files over the installed ones, then ailang-worldd service start"
	}
	return serviceMessage(w, "replacement failed and restoring the previous service failed too: World is not serving",
		cause+"; restore: "+strings.Join(problems, "; ")+"; "+kept, next, 3)
}
