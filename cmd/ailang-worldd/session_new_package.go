package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/sunholo-data/ailang-world/host/authority"
	"github.com/sunholo-data/ailang-world/host/broker"
	"github.com/sunholo-data/ailang-world/host/store"
)

type packageSessionNewRequest struct {
	mintRequest
	scope, moduleRoot string
}

// preparePackageSessionNew validates the staged worker request before any
// terminal opens. The broker's filesystem checks must be repeated under the
// episode lock for attended review.
func preparePackageSessionNew(o mintOptions, preset string, specs []string, moduleRoot string) (*packageSessionNewRequest, error) {
	var scope string
	grants := make([]broker.Capability, 0, len(specs))
	seen := make(map[[2]string]bool, len(specs))
	for _, spec := range specs {
		grant, err := parseGrant(spec)
		if err != nil {
			return nil, err
		}
		key := [2]string{grant.Effect, grant.Scope}
		if seen[key] {
			return nil, fmt.Errorf("duplicate explicit --grant for %s@%q", grant.Effect, grant.Scope)
		}
		seen[key] = true
		grants = append(grants, grant)
		if broker.IsReservedGrantScope(grant.Scope) {
			scope = grant.Scope
		}
	}
	if scope == "" {
		return nil, errors.New("package worker needs an explicit package scope")
	}
	if err := broker.ValidatePackageWorkerGrantSet(grants); err != nil {
		return nil, err
	}
	if preset != "" {
		return nil, errors.New("package worker grants require explicit --grant specs without --preset")
	}
	if o.outPath == "" {
		return nil, errors.New("package worker mint requires a private --out file")
	}
	o.grants, o.outDirCreate = grants, false
	req, err := prepareEpisodeMint(o, true)
	if err != nil {
		return nil, err
	}
	dir, err := filepath.EvalSymlinks(filepath.Dir(req.outPath))
	if err != nil {
		return nil, err
	}
	req.outPath, err = filepath.Abs(filepath.Join(dir, filepath.Base(req.outPath)))
	if err != nil {
		return nil, err
	}
	info, err := os.Stat(filepath.Dir(req.outPath))
	if err != nil || !info.IsDir() || info.Mode().Perm()&0o077 != 0 {
		return nil, fmt.Errorf("the --out directory %s must be private and exist", dir)
	}
	if _, err := os.Lstat(req.outPath); !errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("package worker mint requires an unused --out file: %s", req.outPath)
	}
	leaf := filepath.Join(req.dir, strings.TrimPrefix(scope, "package:"))
	if req.outPath == req.credPath || req.outPath == leaf {
		return nil, errors.New("package worker mint requires a distinct --out file")
	}
	return &packageSessionNewRequest{mintRequest: *req, scope: scope, moduleRoot: moduleRoot}, nil
}

// runStagedPackageSessionNew has no production caller.
func runStagedPackageSessionNew(o mintOptions, preset string, specs []string, moduleRoot string, stdout io.Writer, env sessionEnv) error {
	r, err := preparePackageSessionNew(o, preset, specs, moduleRoot)
	if err != nil {
		return err
	}
	lock, err := terminalEpisodeLock(r.credPath, r.episode, nil)
	if err != nil {
		return err
	}
	defer lock.Close()
	worktree, err := os.Lstat(r.dir)
	if err != nil || !worktree.IsDir() || !isGitWorktree(r.dir) {
		return fmt.Errorf("cannot verify linked Git episode %q", r.dir)
	}
	review, err := broker.ReviewPackageReservation(r.dir, r.scope, r.moduleRoot)
	if err != nil {
		return err
	}
	census, err := r.reservationCensus()
	if err != nil {
		return err
	}
	module := "unresolved"
	if r.moduleRoot != "" {
		module = fmt.Sprintf("compatible (%q)", r.moduleRoot)
	}
	binding := authority.ProfileBinding{}
	bound := ""
	if r.prof != nil {
		binding = authority.ProfileBinding{Project: r.prof.Project, Digest: r.prof.Digest}
		bound = fmt.Sprintf(", exec profile %q %s", binding.Project, binding.Digest)
	}
	term, err := env.openTerminal()
	if err != nil {
		return err
	}
	defer term.Close()
	if _, err := fmt.Fprintf(term, "Package worker %q: %s, module root %s, reservations %+v\n",
		r.scope, review, module, census); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(term, "Use linked worktree %q for episode %s, grants [%s]%s, expiry +%ds? [y/N] ",
		r.dir, r.episode, grantList(r.grants), bound, r.ttl); err != nil {
		return err
	}
	answer, err := bufio.NewReader(term).ReadString('\n')
	if err != nil || !isYes(answer) {
		return errors.New("aborted (not confirmed)")
	}
	now := env.now()
	for i := range r.grants {
		r.grants[i].ExpiresAt = now + r.ttl
	}
	ctx, cancel := budgetContext(3 * time.Second)
	defer cancel()
	out, err := os.OpenRoot(filepath.Dir(r.outPath))
	if err != nil {
		return err
	}
	defer out.Close()
	deliver := func(token string) error {
		if info, err := out.Stat("."); err != nil || info.Mode().Perm()&0o077 != 0 {
			return errors.New("the --out directory must be private")
		}
		return writeTokenFileWith(out.OpenFile, filepath.Base(r.outPath), token)
	}
	openWriter := func() (*store.Credentials, error) {
		st, err := openCredentialsForSession(ctx, r.db, r.credPath)
		if err != nil {
			return nil, err
		}
		current, statErr := os.Lstat(r.dir)
		latest, readErr := st.ListPackageReservations(ctx, r.episode)
		if statErr != nil || !os.SameFile(worktree, current) || !isGitWorktree(r.dir) || readErr != nil || !slices.Equal(census, latest) {
			st.Close()
			return nil, errors.Join(errors.New("reviewed worktree or reservation census changed"), statErr, readErr)
		}
		return st, nil
	}
	row, err := authority.MintStagedPackageWorker(ctx, r.episode, r.dir, r.moduleRoot, review,
		binding, r.grants, r.ttl, now, deliver, openWriter)
	if err == nil {
		fmt.Fprintf(stdout, "session for episode %s expires epoch %d, token written to %s\n", r.episode, row.ExpiresAt, r.outPath)
	}
	return err
}

func (r *packageSessionNewRequest) reservationCensus() ([]store.PackageReservation, error) {
	ctx, cancel := budgetContext(3 * time.Second)
	defer cancel()
	ro, err := store.OpenCredentialsReadOnlyContext(ctx, r.credPath)
	if err != nil {
		return nil, err
	}
	defer ro.Close()
	return ro.ListPackageReservations(ctx, r.episode)
}
