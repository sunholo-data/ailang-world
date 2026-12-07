package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/sunholo-data/ailang-world/host/broker"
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
	if _, err := broker.ReviewPackageReservation(req.dir, scope, moduleRoot); err != nil {
		return nil, err
	}
	return &packageSessionNewRequest{mintRequest: *req, scope: scope, moduleRoot: moduleRoot}, nil
}
