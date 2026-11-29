package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/sunholo-data/ailang-world/host/pins"
	"github.com/sunholo-data/ailang-world/host/store"
	"github.com/sunholo-data/ailang-world/host/toolprobe"
	"github.com/sunholo-data/ailang-world/host/transitionreg"
)

// serviceNominateBudget bounds the world-publish subprocess: its version probe, its
// store reads and its one CAS write each have their own 10 s budget there.
const serviceNominateBudget = 60 * time.Second

// serviceNomination is install's candidate epoch nomination (row 275 S2): when the
// interpreter pin moves to a release the store's epoch registry does not yet admit,
// serve refuses it, and the nomination writes the store, so it runs in the window
// where the service is stopped. world-publish stays the single trust path: install
// only fails fast on the verdict, then runs `world-publish epoch nominate --candidate`
// (headless-permitted, D-WORLD-78 = a). A --new-epoch nomination stays attended.
type serviceNomination struct {
	worldPublish, verdict, store, release, version, binary string
}

func (n serviceNomination) args() []string {
	return []string{"epoch", "nominate", "--store", n.store, "--release", n.release, "--candidate", "--gate-verdict", n.verdict, "--binary", n.binary}
}

func (n serviceNomination) command() string {
	return n.worldPublish + " " + strings.Join(n.args(), " ")
}

// serviceNominationFor checks the two flags and the verdict before any prompt. It
// returns nil when neither flag is given.
func serviceNominationFor(verdictPath, worldPublish, db string, interp pinRole) (*serviceNomination, error) {
	if verdictPath == "" && worldPublish == "" {
		return nil, nil
	}
	if verdictPath == "" || worldPublish == "" {
		return nil, errors.New("--nominate-candidate and --world-publish are given together or not at all")
	}
	if !filepath.IsAbs(verdictPath) || !filepath.IsAbs(worldPublish) {
		return nil, errors.New("--nominate-candidate and --world-publish must be absolute paths")
	}
	if st, err := os.Lstat(worldPublish); err != nil || !st.Mode().IsRegular() {
		return nil, fmt.Errorf("--world-publish %s is not a regular file", worldPublish)
	}
	b, err := os.ReadFile(verdictPath)
	if err != nil {
		return nil, fmt.Errorf("cannot read the verdict %s: %v", verdictPath, err)
	}
	v, err := pins.ParseVerdict(b)
	if err != nil {
		return nil, fmt.Errorf("the verdict %s is not a %s verdict: %v", verdictPath, pins.VerdictSchema, err)
	}
	if v.Release != interp.release {
		return nil, fmt.Errorf("the verdict %s is for %s; the interpreter pin is %s", verdictPath, v.Release, interp.release)
	}
	if !v.AllPass {
		return nil, fmt.Errorf("the verdict %s for %s did not pass every check", verdictPath, v.Release)
	}
	if !v.GoldenIdentical {
		return nil, fmt.Errorf("the verdict %s for %s has replay goldens that differ: that is a --new-epoch nomination, which is attended (world-publish epoch nominate --new-epoch, with the service stopped)", verdictPath, v.Release)
	}
	rel, ok := pins.Current().Lookup(interp.release)
	if !ok {
		return nil, fmt.Errorf("%s is not in the compiled-in release manifest", interp.release)
	}
	return &serviceNomination{worldPublish: worldPublish, verdict: verdictPath, store: db, release: interp.release, version: rel.Version, binary: interp.dest}, nil
}

func (n serviceNomination) review() string {
	return fmt.Sprintf("in the stopped window, before the new files are written, nominate the interpreter as a candidate of the current epoch:\n  %s\n  skipped if the store's epoch registry already admits %s\n", n.command(), n.release)
}

// serviceEpochRegistry reads the store's epoch registry read-only. A store that does
// not exist yet has none.
func serviceEpochRegistry(db string) (transitionreg.EpochRegistry, bool, error) {
	if _, err := os.Stat(db); errors.Is(err, os.ErrNotExist) {
		return transitionreg.EpochRegistry{}, false, nil
	}
	s, err := store.OpenReadOnly(db)
	if err != nil {
		return transitionreg.EpochRegistry{}, false, err
	}
	defer s.Close()
	ctx, cancel := budgetContext(10 * time.Second)
	defer cancel()
	reg, _, found, err := transitionreg.LoadEpochRegistry(ctx, s)
	return reg, found, err
}

// serviceWorldPublish runs world-publish with an exact environment and returns its
// stdout and stderr together.
func serviceWorldPublish(bin string, args []string, home string) ([]byte, error) {
	ctx, cancel := budgetContext(serviceNominateBudget)
	defer cancel()
	out, err := toolprobe.OutputEnv(ctx, bin, "", []string{"PATH=/usr/bin:/bin:/usr/sbin:/sbin", "HOME=" + home}, args...)
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		out = append(out, exit.Stderr...)
	}
	return out, err
}

// nominate runs the nomination unless the registry already admits the release, by
// the predicate serve's bootstrap applies (some epoch's candidates name the release's
// version line). A store without a registry is skipped too: serve bootstraps epoch 1
// from the interpreter it serves. ran reports a nomination that was written.
func (e serviceEnv) nominate(n serviceNomination, out io.Writer) (ran bool, err error) {
	load := e.epochRegistry
	if load == nil {
		load = serviceEpochRegistry
	}
	reg, found, err := load(n.store)
	if err != nil {
		return false, fmt.Errorf("cannot read the store's epoch registry: %v", err)
	}
	if !found {
		fmt.Fprintf(out, "epoch nomination skipped: the store has no epoch registry yet; serve bootstraps epoch 1 from %s\n", n.release)
		return false, nil
	}
	if len(reg.EpochsNominating(n.version)) > 0 {
		fmt.Fprintf(out, "epoch nomination skipped: the store's epoch registry already admits %s\n", n.release)
		return false, nil
	}
	run := e.worldPublish
	if run == nil {
		run = serviceWorldPublish
	}
	output, err := run(n.worldPublish, n.args(), e.paths.Home)
	text := strings.TrimSpace(string(output))
	if err != nil {
		if text != "" {
			err = fmt.Errorf("%v: %s", err, strings.ReplaceAll(text, "\n", "; "))
		}
		return false, fmt.Errorf("%s refused the nomination: %v", n.command(), err)
	}
	fmt.Fprintf(out, "epoch nomination: %s\n%s\n", n.command(), text)
	return true, nil
}

// nominatedNote is what a rollback after a written nomination must say: the registry
// is append-only, so the nomination stays; the old interpreter stays admitted.
func (n serviceNomination) nominatedNote() string {
	return fmt.Sprintf("the store's epoch registry keeps the %s nomination (it is append-only, so there is no undo); the previous interpreter stays admitted", n.release)
}
