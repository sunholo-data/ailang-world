package connector

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"strings"
	"time"
	"unicode"

	"github.com/sunholo-data/ailang-world/host/toolprobe"
)

const (
	maxDocparseOutputBytes = 1 << 20 // 1 MiB
	maxDocparseStderrBytes = 4 << 10 // 4 KiB
)

// docparseKnownFormats is the deterministic offline format list advertised by
// the built-in docparse connector.
var docparseKnownFormats = []string{
	"csv",
	"docx",
	"epub",
	"html",
	"md",
	"odp",
	"ods",
	"odt",
	"pdf",
	"pptx",
	"rtf",
	"txt",
	"xlsx",
}

// DocparseRunner abstracts running the local `docparse` binary so unit tests
// can inject a stub or exercise the default toolprobe.OutputEnv runner.
type DocparseRunner func(ctx context.Context, workdir string, args []string) (string, error)

func defaultDocparseRunner(ctx context.Context, workdir string, args []string) (string, error) {
	bin, err := exec.LookPath("docparse")
	if err != nil {
		return "", fmt.Errorf("docparse binary not found on PATH: %w", err)
	}
	out, err := toolprobe.OutputEnv(ctx, bin, workdir, buildConnectorEnv(nil), args...)
	if err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) && len(exitErr.Stderr) > 0 {
			stderr := strings.TrimSpace(string(exitErr.Stderr))
			if len(stderr) > maxDocparseStderrBytes {
				stderr = stderr[:maxDocparseStderrBytes] + "...[truncated]"
			}
			return "", fmt.Errorf("docparse %s: %w (stderr: %s)", args[0], err, stderr)
		}
		label := "docparse"
		if len(args) > 0 {
			label = fmt.Sprintf("docparse %s", args[0])
		}
		return "", fmt.Errorf("%s: %w", label, err)
	}
	return boundDocparseOutput(string(out)), nil
}

func boundDocparseOutput(s string) string {
	trimmed := strings.TrimSpace(s)
	if len(trimmed) > maxDocparseOutputBytes {
		return trimmed[:maxDocparseOutputBytes] + "\n...[truncated]"
	}
	return trimmed
}

// callDocparse implements the built-in offline worktree-confined `docparse`
// connector. All subprocess execution goes through toolprobe.OutputEnv.
func callDocparse(
	ctx context.Context,
	cfg *Config,
	epCtx EpisodeContext,
	runner DocparseRunner,
	toolName string,
	args map[string]any,
	secrets []ResolvedSecret,
) (string, error) {
	if runner == nil {
		runner = defaultDocparseRunner
	}

	timeout := defaultCallTimeout
	if cfg.TimeoutMS > 0 {
		timeout = time.Duration(cfg.TimeoutMS) * time.Millisecond
	}
	callCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	switch toolName {
	case "formats":
		payload, err := json.Marshal(map[string]any{
			"formats": docparseKnownFormats,
			"mode":    "offline-deterministic",
		})
		if err != nil {
			return "", fmt.Errorf("connector %s/%s: marshal formats: %w", cfg.Name, toolName, err)
		}
		return Redact(string(payload), secrets), nil

	case "parse":
		root, err := resolveEpisodeWorktree(epCtx)
		if err != nil {
			return "", fmt.Errorf("connector %s/%s: %w", cfg.Name, toolName, err)
		}
		rawPath := stringArg(args, "path")
		relPath, err := resolveWorktreeInput(root, "path", rawPath)
		if err != nil {
			return "", fmt.Errorf("connector %s/%s: %w", cfg.Name, toolName, err)
		}
		cliArgs := []string{relPath}
		if format := stringArg(args, "format"); format != "" {
			if err := validateDocparseFormat(format); err != nil {
				return "", fmt.Errorf("connector %s/%s: %w", cfg.Name, toolName, err)
			}
			cliArgs = append(cliArgs, "--format", format)
		}
		out, err := runner(callCtx, root, cliArgs)
		if err != nil {
			return "", fmt.Errorf("connector %s/%s: %s", cfg.Name, toolName, Redact(err.Error(), secrets))
		}
		return Redact(boundDocparseOutput(out), secrets), nil

	case "convert":
		root, err := resolveEpisodeWorktree(epCtx)
		if err != nil {
			return "", fmt.Errorf("connector %s/%s: %w", cfg.Name, toolName, err)
		}
		rawInput := stringArg(args, "input")
		if rawInput == "" {
			rawInput = stringArg(args, "input_path")
		}
		inputRel, err := resolveWorktreeInput(root, "input", rawInput)
		if err != nil {
			return "", fmt.Errorf("connector %s/%s: %w", cfg.Name, toolName, err)
		}
		rawOutput := stringArg(args, "output")
		if rawOutput == "" {
			rawOutput = stringArg(args, "output_path")
		}
		outputRel, err := resolveWorktreeOutput(root, "output", rawOutput)
		if err != nil {
			return "", fmt.Errorf("connector %s/%s: %w", cfg.Name, toolName, err)
		}
		cliArgs := []string{"convert", inputRel, outputRel}
		if format := stringArg(args, "format"); format != "" {
			if err := validateDocparseFormat(format); err != nil {
				return "", fmt.Errorf("connector %s/%s: %w", cfg.Name, toolName, err)
			}
			cliArgs = append(cliArgs, "--format", format)
		}
		out, err := runner(callCtx, root, cliArgs)
		if err != nil {
			return "", fmt.Errorf("connector %s/%s: %s", cfg.Name, toolName, Redact(err.Error(), secrets))
		}
		return Redact(boundDocparseOutput(out), secrets), nil

	default:
		return "", fmt.Errorf("connector %s: unsupported docparse tool %q", cfg.Name, toolName)
	}
}

func resolveEpisodeWorktree(epCtx EpisodeContext) (string, error) {
	root := strings.TrimSpace(epCtx.Worktree)
	if root == "" {
		root = strings.TrimSpace(epCtx.RepoRoot)
	}
	if root == "" {
		return "", errors.New("episode worktree is required")
	}
	resolved, err := filepath.EvalSymlinks(root)
	if err != nil {
		return "", fmt.Errorf("resolve episode worktree: %w", err)
	}
	info, err := os.Stat(resolved)
	if err != nil {
		return "", fmt.Errorf("stat episode worktree: %w", err)
	}
	if !info.IsDir() {
		return "", errors.New("episode worktree is not a directory")
	}
	return resolved, nil
}

func validateWorktreeRelPath(argName, raw string) (string, error) {
	if raw == "" {
		return "", fmt.Errorf("missing required argument %q", argName)
	}
	if containsControlChar(raw) {
		return "", fmt.Errorf("argument %q contains control characters", argName)
	}
	if strings.HasPrefix(raw, "/") || strings.HasPrefix(raw, `\`) || filepath.IsAbs(raw) {
		return "", fmt.Errorf("argument %q must be a relative path inside the worktree", argName)
	}
	if strings.Contains(raw, `\`) {
		return "", fmt.Errorf("argument %q must not contain backslashes", argName)
	}
	for _, seg := range strings.Split(raw, "/") {
		if seg == ".." {
			return "", fmt.Errorf("argument %q must not contain \"..\" segments", argName)
		}
	}
	cleaned := path.Clean(raw)
	if cleaned == "." || cleaned == ".." || strings.HasPrefix(cleaned, "../") || strings.HasPrefix(cleaned, "/") {
		return "", fmt.Errorf("argument %q must stay within the worktree", argName)
	}
	if strings.HasPrefix(cleaned, "-") {
		return "", fmt.Errorf("argument %q must not start with '-'", argName)
	}
	return cleaned, nil
}

func resolveWorktreeInput(resolvedRoot, argName, raw string) (string, error) {
	cleanRel, err := validateWorktreeRelPath(argName, raw)
	if err != nil {
		return "", err
	}
	candidate := filepath.Join(resolvedRoot, filepath.FromSlash(cleanRel))
	resolvedTarget, err := filepath.EvalSymlinks(candidate)
	if err != nil {
		return "", fmt.Errorf("argument %q: %w", argName, err)
	}
	rel, ok := relativeWithinRoot(resolvedRoot, resolvedTarget, false)
	if !ok {
		return "", fmt.Errorf("argument %q escapes episode worktree", argName)
	}
	info, err := os.Stat(resolvedTarget)
	if err != nil {
		return "", fmt.Errorf("argument %q: %w", argName, err)
	}
	if !info.Mode().IsRegular() {
		return "", fmt.Errorf("argument %q must reference a regular file", argName)
	}
	slashRel := filepath.ToSlash(rel)
	if strings.HasPrefix(slashRel, "-") {
		return "", fmt.Errorf("argument %q resolves to a path starting with '-'", argName)
	}
	return slashRel, nil
}

func resolveWorktreeOutput(resolvedRoot, argName, raw string) (string, error) {
	cleanRel, err := validateWorktreeRelPath(argName, raw)
	if err != nil {
		return "", err
	}
	candidate := filepath.Join(resolvedRoot, filepath.FromSlash(cleanRel))

	// If the output path already exists, refuse symlinks and directories.
	if info, err := os.Lstat(candidate); err == nil {
		if info.Mode()&os.ModeSymlink != 0 {
			return "", fmt.Errorf("argument %q must not write through a symlink", argName)
		}
		if info.IsDir() {
			return "", fmt.Errorf("argument %q must not be a directory", argName)
		}
	} else if !os.IsNotExist(err) {
		return "", fmt.Errorf("argument %q: %w", argName, err)
	}

	// Walk up to the deepest existing ancestor directory and confirm it stays
	// inside the resolved worktree root after symlink resolution.
	ancestor := filepath.Dir(candidate)
	for {
		if _, err := os.Lstat(ancestor); err == nil {
			resolvedAncestor, err := filepath.EvalSymlinks(ancestor)
			if err != nil {
				return "", fmt.Errorf("argument %q: resolve parent: %w", argName, err)
			}
			if _, ok := relativeWithinRoot(resolvedRoot, resolvedAncestor, true); !ok {
				return "", fmt.Errorf("argument %q escapes episode worktree", argName)
			}
			break
		}
		parent := filepath.Dir(ancestor)
		if parent == ancestor {
			return "", fmt.Errorf("argument %q escapes episode worktree", argName)
		}
		ancestor = parent
	}

	if err := os.MkdirAll(filepath.Dir(candidate), 0o700); err != nil {
		return "", fmt.Errorf("argument %q: create output directory: %w", argName, err)
	}
	return cleanRel, nil
}

func relativeWithinRoot(resolvedRoot, resolvedTarget string, allowEqual bool) (string, bool) {
	rel, err := filepath.Rel(resolvedRoot, resolvedTarget)
	if err != nil || filepath.IsAbs(rel) {
		return "", false
	}
	if rel == "." {
		return rel, allowEqual
	}
	if rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", false
	}
	return rel, true
}

func validateDocparseFormat(value string) error {
	if err := validateSafeToken("format", value); err != nil {
		return err
	}
	for _, r := range value {
		if unicode.IsSpace(r) {
			return errors.New(`argument "format" must not contain whitespace`)
		}
	}
	return nil
}
