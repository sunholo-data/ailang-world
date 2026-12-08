package broker

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"time"
)

const (
	defaultVerifyTimeoutS = 10
	minVerifyTimeoutS     = 1
	maxVerifyTimeoutS     = 60
	verifyGracePeriod     = 5 * time.Second
)

var verifyAllowedKeys = map[string]bool{
	"op":            true,
	"path":          true,
	"timeout_s":     true,
	"strict":        true,
	"relax_modules": true,
}

// executeVerify runs the pinned `ailang verify --json` against a confined
// worktree file or package directory via the shared runBounded subprocess seam.
func (h *AilangToolHandler) executeVerify(ctx context.Context, fields map[string]json.RawMessage) ([]byte, error) {
	if ref := checkAllowedKeys(fields, verifyAllowedKeys, "ailang-verify"); ref != nil {
		return h.stamp(ref)
	}
	rawPath, present, ref := parseOptionalString(fields, "path", "ailang-verify")
	if ref != nil {
		return h.stamp(ref)
	}
	if !present || rawPath == "" {
		return h.stamp(threePartRefusal(
			`missing required argument "path"`,
			"ailang-verify requires a relative .ail file or package directory path",
			`retry ailang-verify with {path: "<relative .ail file or package dir>"}`,
		))
	}
	timeoutS, ref := parseOptionalIntRange(fields, "timeout_s", defaultVerifyTimeoutS, minVerifyTimeoutS, maxVerifyTimeoutS, "ailang-verify")
	if ref != nil {
		return h.stamp(ref)
	}
	strict, ref := parseOptionalBool(fields, "strict", "ailang-verify")
	if ref != nil {
		return h.stamp(ref)
	}
	relaxModules, ref := parseOptionalBool(fields, "relax_modules", "ailang-verify")
	if ref != nil {
		return h.stamp(ref)
	}
	_, cleanRel, info, ref := h.resolveWorktreeTarget(rawPath, "ailang-verify")
	if ref != nil {
		return h.stamp(ref)
	}

	args := []string{"verify", "--json", "--timeout", fmt.Sprintf("%ds", timeoutS)}
	if strict {
		args = append(args, "--strict")
	}
	if relaxModules {
		args = append(args, "--relax-modules")
	}
	if info.IsDir() {
		args = append(args, "--package", cleanRel)
	} else {
		args = append(args, cleanRel)
	}

	if err := ensureToolTmpDir(h.tmpDir()); err != nil {
		return nil, err
	}
	bounds := h.bounds
	verifyWall := time.Duration(timeoutS)*time.Second + verifyGracePeriod
	if verifyWall > bounds.execTimeout {
		bounds.execTimeout = verifyWall
	}

	stderr := newBoundedSink(bounds.maxOutputBytes)
	probe := beginWorktreeDelta(ctx, h.root)
	stdout, err := runBounded(ctx, bounds, handlerCommand{
		path:   h.bin,
		args:   args,
		dir:    h.root,
		env:    h.childEnv(),
		stderr: stderr,
	})
	exitCode := 0
	if err != nil {
		var exitErr *HandlerExitError
		var procErr *exec.ExitError
		if !errors.As(err, &exitErr) || !errors.As(exitErr.Err, &procErr) || procErr.ExitCode() < 0 {
			return nil, fmt.Errorf("%w (stderr %q)", err, stderr.Bytes())
		}
		exitCode, stdout = procErr.ExitCode(), exitErr.Output
	}

	resp := map[string]json.RawMessage{}
	resp["ok"], _ = json.Marshal(exitCode == 0)
	resp["exit_code"], _ = json.Marshal(exitCode)
	resp["stdout"], _ = json.Marshal(string(stdout))
	resp["stderr"], _ = json.Marshal(string(stderr.Bytes()))
	resp["path"], _ = json.Marshal(cleanRel)
	if probe != nil {
		if d := probe.finish(ctx); d != nil {
			resp["worktree_delta"], _ = json.Marshal(d)
		}
	}
	return h.stamp(resp)
}
