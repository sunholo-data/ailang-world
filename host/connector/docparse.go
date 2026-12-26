package connector

import (
	"container/list"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"math"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/sunholo-data/ailang-world/host/toolprobe"
)

const (
	maxDocparseOutputBytes   = 1 << 20  // 1 MiB per returned response slice
	maxDocparseRawBytes      = 16 << 20 // 16 MiB cap on raw cached subprocess output
	maxDocparseStderrBytes   = 4 << 10  // 4 KiB
	maxDocparseCacheEntries  = 32
	maxDocparseTableRows     = 10000
	maxDocparseLimitLines    = 2000
	maxDocparseOutDirEntries = 256
)

// docparseKnownFormats is the deterministic offline format list advertised by
// the built-in docparse connector (v0.66+ office, engineering, CAD, BIM, telemetry,
// plus v0.71+ JSON spec inputs such as docparse-cad/v1 .cad.json and docparse-bim/v1 .bim.json).
var docparseKnownFormats = []string{
	"csv",
	"docx",
	"dxf",
	"eml",
	"epub",
	"fcstd",
	"htm",
	"html",
	"ics",
	"idf",
	"ies",
	"ifc",
	"json",
	"mbox",
	"md",
	"odp",
	"ods",
	"odt",
	"pdf",
	"ply",
	"pptx",
	"rtf",
	"sec",
	"step",
	"stp",
	"tsv",
	"txt",
	"xhtml",
	"xls",
	"xlsx",
	"xml",
}

// docparseProtectedPrefixes are worktree-relative path prefixes that docparse
// convert must never write into.
var docparseProtectedPrefixes = []string{
	".git",
	".harness",
	"selfcheck",
	".agents",
}

// DocparseRunner abstracts running the local `docparse` binary so unit tests
// can inject a stub or exercise the default toolprobe.OutputEnv runner.
type DocparseRunner func(ctx context.Context, workdir string, args []string) (string, error)

// DocparseBridge abstracts reading and writing episode workspace files over a
// split-container bridge (matching host/taskbridge.Client's ReadFile/WriteFile)
// when the episode worktree lives in a remote task container.
type DocparseBridge interface {
	ReadFile(ctx context.Context, relPath string) ([]byte, error)
	WriteFile(ctx context.Context, relPath string, data []byte) error
}

type docparseCacheKey struct {
	sourceSHA256   string
	canonicalFlags string
	binaryPath     string
}

type docparseCacheEntry struct {
	key   docparseCacheKey
	value string
}

// docparseCache is a bounded, mutex-guarded LRU cache keyed by
// (source_sha256, canonical_flags, docparse_binary_path) so line-ranged reads
// across a large document never re-parse the binary file.
type docparseCache struct {
	mu      sync.Mutex
	maxSize int
	order   *list.List
	items   map[docparseCacheKey]*list.Element
}

func newDocparseCache(maxSize int) *docparseCache {
	if maxSize <= 0 {
		maxSize = maxDocparseCacheEntries
	}
	return &docparseCache{
		maxSize: maxSize,
		order:   list.New(),
		items:   make(map[docparseCacheKey]*list.Element, maxSize),
	}
}

func (c *docparseCache) Get(key docparseCacheKey) (string, bool) {
	if c == nil {
		return "", false
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	elem, ok := c.items[key]
	if !ok {
		return "", false
	}
	c.order.MoveToFront(elem)
	return elem.Value.(*docparseCacheEntry).value, true
}

func (c *docparseCache) Put(key docparseCacheKey, value string) {
	if c == nil {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if elem, ok := c.items[key]; ok {
		elem.Value.(*docparseCacheEntry).value = value
		c.order.MoveToFront(elem)
		return
	}
	elem := c.order.PushFront(&docparseCacheEntry{key: key, value: value})
	c.items[key] = elem
	for c.order.Len() > c.maxSize {
		oldest := c.order.Back()
		if oldest == nil {
			break
		}
		c.order.Remove(oldest)
		delete(c.items, oldest.Value.(*docparseCacheEntry).key)
	}
}

type docparseParseResult struct {
	Path         string   `json:"path"`
	SourceSHA256 string   `json:"source_sha256"`
	Flags        []string `json:"flags"`
	TotalLines   int      `json:"total_lines"`
	StartLine    int      `json:"start_line"`
	EndLine      int      `json:"end_line"`
	Truncated    bool     `json:"truncated"`
	Cached       bool     `json:"cached"`
	Content      string   `json:"content"`
}

type docparseConvertResult struct {
	Input           string   `json:"input"`
	Output          string   `json:"output"`
	SourceSHA256    string   `json:"source_sha256"`
	OutputSHA256    string   `json:"output_sha256"`
	Size            int64    `json:"size"`
	ReferenceDoc    string   `json:"reference_doc,omitempty"`
	ReferenceSHA256 string   `json:"reference_sha256,omitempty"`
	Flags           []string `json:"flags"`
}

func lookPathDocparse() (string, error) {
	if bin, err := exec.LookPath("docparse"); err == nil {
		return bin, nil
	}
	var dirs []string
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		dirs = append(dirs, filepath.Join(home, ".local", "bin"), filepath.Join(home, ".ailang-world", "bin"))
	}
	dirs = append(dirs, "/opt/homebrew/bin", "/usr/local/bin")
	for _, dir := range dirs {
		cand := filepath.Join(dir, "docparse")
		if info, err := os.Stat(cand); err == nil && !info.IsDir() && info.Mode()&0o111 != 0 {
			return cand, nil
		}
	}
	return "", errors.New("docparse binary not found on PATH or standard install directories")
}

func defaultDocparseRunner(ctx context.Context, workdir string, args []string) (string, error) {
	bin, err := lookPathDocparse()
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
	return boundDocparseRawOutput(string(out)), nil
}

func resolveDocparseBinaryKey(customRunner bool) string {
	if customRunner {
		return "custom-runner"
	}
	bin, err := lookPathDocparse()
	if err != nil {
		return "docparse"
	}
	if resolved, err := filepath.EvalSymlinks(bin); err == nil {
		return resolved
	}
	return bin
}

func boundDocparseRawOutput(s string) string {
	if len(s) > maxDocparseRawBytes {
		return s[:maxDocparseRawBytes] + "\n...[truncated]"
	}
	return s
}

func boundDocparseOutput(s string) (string, bool) {
	if len(s) > maxDocparseOutputBytes {
		return s[:maxDocparseOutputBytes] + "\n...[truncated]", true
	}
	return s, false
}

// callDocparse implements the built-in offline worktree-confined `docparse`
// connector. All subprocess execution goes through toolprobe.OutputEnv.
func callDocparse(
	ctx context.Context,
	cfg *Config,
	epCtx EpisodeContext,
	runner DocparseRunner,
	bridge DocparseBridge,
	cache *docparseCache,
	toolName string,
	args map[string]any,
	secrets []ResolvedSecret,
) (string, error) {
	customRunner := runner != nil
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
		return callDocparseParse(callCtx, cfg, epCtx, runner, customRunner, bridge, cache, toolName, args, secrets)

	case "convert":
		return callDocparseConvert(callCtx, cfg, epCtx, runner, bridge, toolName, args, secrets)

	default:
		return "", fmt.Errorf("connector %s: unsupported docparse tool %q", cfg.Name, toolName)
	}
}

func callDocparseParse(
	ctx context.Context,
	cfg *Config,
	epCtx EpisodeContext,
	runner DocparseRunner,
	customRunner bool,
	bridge DocparseBridge,
	cache *docparseCache,
	toolName string,
	args map[string]any,
	secrets []ResolvedSecret,
) (string, error) {
	localRoot, err := resolveOptionalEpisodeWorktree(epCtx, bridge != nil)
	if err != nil {
		return "", fmt.Errorf("connector %s/%s: %w", cfg.Name, toolName, err)
	}

	rawPath := stringArg(args, "path")
	cleanRel, err := validateWorktreeRelPath("path", rawPath)
	if err != nil {
		return "", fmt.Errorf("connector %s/%s: %w", cfg.Name, toolName, err)
	}

	flagArgs, err := parseDocparseFlags(args)
	if err != nil {
		return "", fmt.Errorf("connector %s/%s: %w", cfg.Name, toolName, err)
	}

	offsetLines, hasOffset, err := optionalBoundedIntArg(args, "offset_lines", 1, math.MaxInt32)
	if err != nil {
		return "", fmt.Errorf("connector %s/%s: %w", cfg.Name, toolName, err)
	}
	limitLines, hasLimit, err := optionalBoundedIntArg(args, "limit_lines", 1, maxDocparseLimitLines)
	if err != nil {
		return "", fmt.Errorf("connector %s/%s: %w", cfg.Name, toolName, err)
	}

	var stageDir string
	defer func() {
		if stageDir != "" {
			_ = os.RemoveAll(stageDir)
		}
	}()

	runWorkdir := localRoot
	runRelPath := cleanRel
	var sourcePath string

	if localRoot != "" {
		relPath, resolveErr := resolveWorktreeInput(localRoot, "path", cleanRel)
		if resolveErr == nil {
			runRelPath = relPath
			sourcePath = filepath.Join(localRoot, filepath.FromSlash(relPath))
		} else if bridge != nil && errors.Is(resolveErr, os.ErrNotExist) {
			stageDir, err = os.MkdirTemp("", "docparse-stage-*")
			if err != nil {
				return "", fmt.Errorf("connector %s/%s: create staging dir: %w", cfg.Name, toolName, err)
			}
			stagedPath, stageErr := stageFileFromBridge(ctx, bridge, stageDir, cleanRel)
			if stageErr != nil {
				return "", fmt.Errorf("connector %s/%s: stage %q via bridge: %w", cfg.Name, toolName, cleanRel, stageErr)
			}
			runWorkdir = stageDir
			runRelPath = cleanRel
			sourcePath = stagedPath
		} else {
			return "", fmt.Errorf("connector %s/%s: %w", cfg.Name, toolName, resolveErr)
		}
	} else {
		stageDir, err = os.MkdirTemp("", "docparse-stage-*")
		if err != nil {
			return "", fmt.Errorf("connector %s/%s: create staging dir: %w", cfg.Name, toolName, err)
		}
		stagedPath, stageErr := stageFileFromBridge(ctx, bridge, stageDir, cleanRel)
		if stageErr != nil {
			return "", fmt.Errorf("connector %s/%s: stage %q via bridge: %w", cfg.Name, toolName, cleanRel, stageErr)
		}
		runWorkdir = stageDir
		runRelPath = cleanRel
		sourcePath = stagedPath
	}

	sourceSHA, err := sha256File(sourcePath)
	if err != nil {
		return "", fmt.Errorf("connector %s/%s: hash %q: %w", cfg.Name, toolName, cleanRel, err)
	}

	cacheKey := docparseCacheKey{
		sourceSHA256:   sourceSHA,
		canonicalFlags: strings.Join(flagArgs, "\x00"),
		binaryPath:     resolveDocparseBinaryKey(customRunner),
	}

	rawOut, cached := cache.Get(cacheKey)
	if !cached {
		outDir, mkErr := os.MkdirTemp("", "world-docparse-out-*")
		if mkErr != nil {
			return "", fmt.Errorf("connector %s/%s: create output dir: %w", cfg.Name, toolName, mkErr)
		}
		defer func() {
			_ = os.RemoveAll(outDir)
		}()

		cliArgs := make([]string, 0, 3+len(flagArgs))
		cliArgs = append(cliArgs, runRelPath, "--output-dir", outDir)
		cliArgs = append(cliArgs, flagArgs...)

		out, runErr := runner(ctx, runWorkdir, cliArgs)
		if runErr != nil {
			return "", fmt.Errorf("connector %s/%s: %s", cfg.Name, toolName, Redact(runErr.Error(), secrets))
		}
		fileOut, foundFile, readErr := readDocparseOutputDir(outDir, stringArg(args, "format"))
		if readErr != nil {
			return "", fmt.Errorf("connector %s/%s: read output dir: %w", cfg.Name, toolName, readErr)
		}
		if foundFile {
			rawOut = fileOut
		} else {
			rawOut = boundDocparseRawOutput(out)
		}
		cache.Put(cacheKey, rawOut)
	}

	content, totalLines, startLine, endLine, truncated := sliceDocparseLines(rawOut, offsetLines, hasOffset, limitLines, hasLimit)
	content, byteTruncated := boundDocparseOutput(content)
	if byteTruncated {
		truncated = true
	}

	flagsOut := flagArgs
	if flagsOut == nil {
		flagsOut = []string{}
	}

	res := docparseParseResult{
		Path:         cleanRel,
		SourceSHA256: sourceSHA,
		Flags:        flagsOut,
		TotalLines:   totalLines,
		StartLine:    startLine,
		EndLine:      endLine,
		Truncated:    truncated,
		Cached:       cached,
		Content:      content,
	}
	payload, err := json.Marshal(res)
	if err != nil {
		return "", fmt.Errorf("connector %s/%s: marshal result: %w", cfg.Name, toolName, err)
	}
	return Redact(string(payload), secrets), nil
}

func callDocparseConvert(
	ctx context.Context,
	cfg *Config,
	epCtx EpisodeContext,
	runner DocparseRunner,
	bridge DocparseBridge,
	toolName string,
	args map[string]any,
	secrets []ResolvedSecret,
) (string, error) {
	localRoot, err := resolveOptionalEpisodeWorktree(epCtx, bridge != nil)
	if err != nil {
		return "", fmt.Errorf("connector %s/%s: %w", cfg.Name, toolName, err)
	}

	rawInput := stringArg(args, "input")
	if rawInput == "" {
		rawInput = stringArg(args, "input_path")
	}
	inputCleanRel, err := validateWorktreeRelPath("input", rawInput)
	if err != nil {
		return "", fmt.Errorf("connector %s/%s: %w", cfg.Name, toolName, err)
	}

	rawOutput := stringArg(args, "output")
	if rawOutput == "" {
		rawOutput = stringArg(args, "output_path")
	}
	outputCleanRel, err := validateWorktreeRelPath("output", rawOutput)
	if err != nil {
		return "", fmt.Errorf("connector %s/%s: %w", cfg.Name, toolName, err)
	}

	// Refuse protected output prefixes BEFORE any filesystem operations.
	if protected, ok := isProtectedDocparseOutput(outputCleanRel); ok {
		return "", fmt.Errorf("connector %s/%s: argument %q targets protected path %q", cfg.Name, toolName, "output", protected)
	}

	// Enforce optional package:<dir> worker scope guard BEFORE creating directories.
	if err := validateOutputWithinPackageDir(localRoot, outputCleanRel, epCtx.PackageDir); err != nil {
		return "", fmt.Errorf("connector %s/%s: %w", cfg.Name, toolName, err)
	}

	var format string
	if f := stringArg(args, "format"); f != "" {
		if err := validateDocparseFormat(f); err != nil {
			return "", fmt.Errorf("connector %s/%s: %w", cfg.Name, toolName, err)
		}
		format = f
	}

	rawRef := stringArg(args, "reference_doc")
	var refCleanRel string
	if rawRef != "" {
		refCleanRel, err = validateWorktreeRelPath("reference_doc", rawRef)
		if err != nil {
			return "", fmt.Errorf("connector %s/%s: %w", cfg.Name, toolName, err)
		}
		switch strings.ToLower(path.Ext(refCleanRel)) {
		case ".docx", ".pptx", ".odt":
		default:
			return "", fmt.Errorf("connector %s/%s: argument %q must be a .docx, .pptx, or .odt file", cfg.Name, toolName, "reference_doc")
		}
	}

	var stageDir string
	defer func() {
		if stageDir != "" {
			_ = os.RemoveAll(stageDir)
		}
	}()
	ensureStageDir := func() (string, error) {
		if stageDir != "" {
			return stageDir, nil
		}
		dir, mkErr := os.MkdirTemp("", "docparse-stage-*")
		if mkErr != nil {
			return "", mkErr
		}
		stageDir = dir
		return stageDir, nil
	}

	usedBridgeInput := false
	var inputAbsPath string
	inputRelForCLI := inputCleanRel

	if localRoot != "" {
		resolvedRel, resolveErr := resolveWorktreeInput(localRoot, "input", inputCleanRel)
		if resolveErr == nil {
			inputRelForCLI = resolvedRel
			inputAbsPath = filepath.Join(localRoot, filepath.FromSlash(resolvedRel))
		} else if bridge != nil && errors.Is(resolveErr, os.ErrNotExist) {
			dir, mkErr := ensureStageDir()
			if mkErr != nil {
				return "", fmt.Errorf("connector %s/%s: create staging dir: %w", cfg.Name, toolName, mkErr)
			}
			stagedPath, stageErr := stageFileFromBridge(ctx, bridge, dir, inputCleanRel)
			if stageErr != nil {
				return "", fmt.Errorf("connector %s/%s: stage %q via bridge: %w", cfg.Name, toolName, inputCleanRel, stageErr)
			}
			inputAbsPath = stagedPath
			usedBridgeInput = true
		} else {
			return "", fmt.Errorf("connector %s/%s: %w", cfg.Name, toolName, resolveErr)
		}
	} else {
		dir, mkErr := ensureStageDir()
		if mkErr != nil {
			return "", fmt.Errorf("connector %s/%s: create staging dir: %w", cfg.Name, toolName, mkErr)
		}
		stagedPath, stageErr := stageFileFromBridge(ctx, bridge, dir, inputCleanRel)
		if stageErr != nil {
			return "", fmt.Errorf("connector %s/%s: stage %q via bridge: %w", cfg.Name, toolName, inputCleanRel, stageErr)
		}
		inputAbsPath = stagedPath
		usedBridgeInput = true
	}

	sourceSHA, err := sha256File(inputAbsPath)
	if err != nil {
		return "", fmt.Errorf("connector %s/%s: hash input %q: %w", cfg.Name, toolName, inputCleanRel, err)
	}

	var refResolvedPath string
	var refSHA string
	if refCleanRel != "" {
		if localRoot != "" {
			resolvedRefRel, resolveErr := resolveWorktreeInput(localRoot, "reference_doc", refCleanRel)
			if resolveErr == nil {
				refResolvedPath = filepath.Join(localRoot, filepath.FromSlash(resolvedRefRel))
			} else if bridge != nil && errors.Is(resolveErr, os.ErrNotExist) {
				dir, mkErr := ensureStageDir()
				if mkErr != nil {
					return "", fmt.Errorf("connector %s/%s: create staging dir: %w", cfg.Name, toolName, mkErr)
				}
				stagedRef, stageErr := stageFileFromBridge(ctx, bridge, dir, refCleanRel)
				if stageErr != nil {
					return "", fmt.Errorf("connector %s/%s: stage reference_doc %q via bridge: %w", cfg.Name, toolName, refCleanRel, stageErr)
				}
				refResolvedPath = stagedRef
			} else {
				return "", fmt.Errorf("connector %s/%s: %w", cfg.Name, toolName, resolveErr)
			}
		} else {
			dir, mkErr := ensureStageDir()
			if mkErr != nil {
				return "", fmt.Errorf("connector %s/%s: create staging dir: %w", cfg.Name, toolName, mkErr)
			}
			stagedRef, stageErr := stageFileFromBridge(ctx, bridge, dir, refCleanRel)
			if stageErr != nil {
				return "", fmt.Errorf("connector %s/%s: stage reference_doc %q via bridge: %w", cfg.Name, toolName, refCleanRel, stageErr)
			}
			refResolvedPath = stagedRef
		}
		refSHA, err = sha256File(refResolvedPath)
		if err != nil {
			return "", fmt.Errorf("connector %s/%s: hash reference_doc %q: %w", cfg.Name, toolName, refCleanRel, err)
		}
	}

	var runWorkdir string
	var outputAbsPath string
	outputRelForCLI := outputCleanRel

	if localRoot != "" && !usedBridgeInput {
		outputRel, outErr := resolveWorktreeOutput(localRoot, "output", outputCleanRel)
		if outErr != nil {
			return "", fmt.Errorf("connector %s/%s: %w", cfg.Name, toolName, outErr)
		}
		runWorkdir = localRoot
		outputRelForCLI = outputRel
		outputAbsPath = filepath.Join(localRoot, filepath.FromSlash(outputRel))
	} else {
		dir, mkErr := ensureStageDir()
		if mkErr != nil {
			return "", fmt.Errorf("connector %s/%s: create staging dir: %w", cfg.Name, toolName, mkErr)
		}
		outputAbsPath = filepath.Join(dir, filepath.FromSlash(outputCleanRel))
		if err := os.MkdirAll(filepath.Dir(outputAbsPath), 0o700); err != nil {
			return "", fmt.Errorf("connector %s/%s: create staged output directory: %w", cfg.Name, toolName, err)
		}
		runWorkdir = dir
		inputRelForCLI = inputCleanRel
		outputRelForCLI = outputCleanRel
	}

	cliArgs := []string{inputRelForCLI, "--convert", outputRelForCLI}
	flagsOut := []string{}
	if format != "" {
		cliArgs = append(cliArgs, "--format", format)
		flagsOut = append(flagsOut, "--format", format)
	}
	if refResolvedPath != "" {
		cliArgs = append(cliArgs, "--reference-doc", refResolvedPath)
		flagsOut = append(flagsOut, "--reference-doc", refCleanRel)
	}

	if _, runErr := runner(ctx, runWorkdir, cliArgs); runErr != nil {
		return "", fmt.Errorf("connector %s/%s: %s", cfg.Name, toolName, Redact(runErr.Error(), secrets))
	}

	outBytes, err := os.ReadFile(outputAbsPath)
	if err != nil {
		return "", fmt.Errorf("connector %s/%s: read converted output %q: %w", cfg.Name, toolName, outputCleanRel, err)
	}
	outSum := sha256.Sum256(outBytes)
	outputSHA := "sha256:" + hex.EncodeToString(outSum[:])

	if bridge != nil {
		if err := bridge.WriteFile(ctx, outputCleanRel, outBytes); err != nil {
			return "", fmt.Errorf("connector %s/%s: write converted output %q via bridge: %w", cfg.Name, toolName, outputCleanRel, err)
		}
	}

	res := docparseConvertResult{
		Input:           inputCleanRel,
		Output:          outputCleanRel,
		SourceSHA256:    sourceSHA,
		OutputSHA256:    outputSHA,
		Size:            int64(len(outBytes)),
		ReferenceDoc:    refCleanRel,
		ReferenceSHA256: refSHA,
		Flags:           flagsOut,
	}
	payload, err := json.Marshal(res)
	if err != nil {
		return "", fmt.Errorf("connector %s/%s: marshal result: %w", cfg.Name, toolName, err)
	}
	return Redact(string(payload), secrets), nil
}

func parseDocparseFlags(args map[string]any) ([]string, error) {
	var flags []string
	if format := stringArg(args, "format"); format != "" {
		if err := validateDocparseFormat(format); err != nil {
			return nil, err
		}
		flags = append(flags, "--format", format)
	}
	if maxRows, ok, err := optionalBoundedIntArg(args, "max_table_rows", 1, maxDocparseTableRows); err != nil {
		return nil, err
	} else if ok {
		flags = append(flags, "--max-table-rows", strconv.Itoa(maxRows))
	}
	if deep, ok, err := optionalBoolArg(args, "deep"); err != nil {
		return nil, err
	} else if ok && deep {
		flags = append(flags, "--deep")
	}
	if noAttach, ok, err := optionalBoolArg(args, "no_attachment_data"); err != nil {
		return nil, err
	} else if ok && noAttach {
		flags = append(flags, "--no-attachment-data")
	}
	if pdfBackend := stringArg(args, "pdf_backend"); pdfBackend != "" {
		switch pdfBackend {
		case "auto-local", "pdftotext":
			flags = append(flags, "--pdf-backend", pdfBackend)
		default:
			return nil, fmt.Errorf(`argument "pdf_backend" must be "auto-local" or "pdftotext" (got %q)`, pdfBackend)
		}
	}
	return flags, nil
}

func optionalBoundedIntArg(args map[string]any, key string, minVal, maxVal int) (int, bool, error) {
	raw, exists := args[key]
	if !exists || raw == nil {
		return 0, false, nil
	}
	var v int
	switch n := raw.(type) {
	case int:
		v = n
	case int64:
		v = int(n)
	case float64:
		if math.IsNaN(n) || math.IsInf(n, 0) || math.Trunc(n) != n {
			return 0, false, fmt.Errorf("argument %q must be an integer", key)
		}
		v = int(n)
	case json.Number:
		parsed, err := n.Int64()
		if err != nil {
			return 0, false, fmt.Errorf("argument %q must be an integer", key)
		}
		v = int(parsed)
	case string:
		trimmed := strings.TrimSpace(n)
		if trimmed == "" {
			return 0, false, nil
		}
		parsed, err := strconv.Atoi(trimmed)
		if err != nil {
			return 0, false, fmt.Errorf("argument %q must be an integer", key)
		}
		v = parsed
	default:
		return 0, false, fmt.Errorf("argument %q must be an integer", key)
	}
	if v < minVal || v > maxVal {
		return 0, false, fmt.Errorf("argument %q must be between %d and %d (got %d)", key, minVal, maxVal, v)
	}
	return v, true, nil
}

func optionalBoolArg(args map[string]any, key string) (bool, bool, error) {
	raw, exists := args[key]
	if !exists || raw == nil {
		return false, false, nil
	}
	switch b := raw.(type) {
	case bool:
		return b, true, nil
	case string:
		trimmed := strings.TrimSpace(b)
		if trimmed == "" {
			return false, false, nil
		}
		parsed, err := strconv.ParseBool(trimmed)
		if err != nil {
			return false, false, fmt.Errorf("argument %q must be a boolean", key)
		}
		return parsed, true, nil
	default:
		return false, false, fmt.Errorf("argument %q must be a boolean", key)
	}
}

func sliceDocparseLines(raw string, offsetLines int, hasOffset bool, limitLines int, hasLimit bool) (content string, totalLines, startLine, endLine int, truncated bool) {
	normalized := strings.ReplaceAll(raw, "\r\n", "\n")
	normalized = strings.TrimSuffix(normalized, "\n")
	if normalized == "" {
		return "", 0, 0, 0, false
	}
	lines := strings.Split(normalized, "\n")
	totalLines = len(lines)

	startIdx := 0
	if hasOffset {
		startIdx = offsetLines - 1
	}
	if startIdx >= totalLines {
		return "", totalLines, 0, 0, false
	}

	endIdx := totalLines
	if hasLimit && startIdx+limitLines < endIdx {
		endIdx = startIdx + limitLines
	}

	truncated = endIdx < totalLines
	return strings.Join(lines[startIdx:endIdx], "\n"), totalLines, startIdx + 1, endIdx, truncated
}

func stageFileFromBridge(ctx context.Context, bridge DocparseBridge, stageDir, cleanRel string) (string, error) {
	data, err := bridge.ReadFile(ctx, cleanRel)
	if err != nil {
		return "", err
	}
	dst := filepath.Join(stageDir, filepath.FromSlash(cleanRel))
	if err := os.MkdirAll(filepath.Dir(dst), 0o700); err != nil {
		return "", fmt.Errorf("create staging parent: %w", err)
	}
	if err := os.WriteFile(dst, data, 0o600); err != nil {
		return "", fmt.Errorf("write staged file: %w", err)
	}
	return dst, nil
}

func sha256File(filePath string) (string, error) {
	f, err := os.Open(filePath)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return "sha256:" + hex.EncodeToString(h.Sum(nil)), nil
}

func isProtectedDocparseOutput(cleanRel string) (string, bool) {
	lower := strings.ToLower(cleanRel)
	for _, prefix := range docparseProtectedPrefixes {
		if lower == prefix || strings.HasPrefix(lower, prefix+"/") {
			return prefix, true
		}
	}
	return "", false
}

func validateOutputWithinPackageDir(resolvedRoot, outputCleanRel, rawPackageDir string) error {
	pkgDir := strings.TrimSpace(rawPackageDir)
	if pkgDir == "" {
		return nil
	}
	var pkgRel string
	if filepath.IsAbs(pkgDir) {
		if resolvedRoot == "" {
			return errors.New(`package_dir is absolute but episode worktree is not set`)
		}
		resolvedPkg := filepath.Clean(pkgDir)
		if eval, err := filepath.EvalSymlinks(pkgDir); err == nil {
			resolvedPkg = eval
		}
		rel, ok := relativeWithinRoot(resolvedRoot, resolvedPkg, false)
		if !ok {
			return fmt.Errorf("package_dir %q escapes episode worktree", pkgDir)
		}
		pkgRel = filepath.ToSlash(rel)
	} else {
		var err error
		pkgRel, err = validateWorktreeRelPath("package_dir", pkgDir)
		if err != nil {
			return err
		}
	}
	if !strings.HasPrefix(outputCleanRel, pkgRel+"/") {
		return fmt.Errorf(`argument "output" (%q) must lie strictly inside package_dir %q`, outputCleanRel, pkgRel)
	}
	if resolvedRoot != "" {
		pkgAbs := filepath.Join(resolvedRoot, filepath.FromSlash(pkgRel))
		if resolvedPkg, err := filepath.EvalSymlinks(pkgAbs); err == nil {
			parentDir := path.Dir(outputCleanRel)
			cur := resolvedRoot
			for _, seg := range strings.Split(parentDir, "/") {
				cur = filepath.Join(cur, seg)
				info, err := os.Lstat(cur)
				if err != nil {
					break
				}
				if info.Mode()&os.ModeSymlink != 0 {
					resolvedAncestor, err := filepath.EvalSymlinks(cur)
					if err != nil {
						return fmt.Errorf(`argument "output": resolve parent inside package_dir: %w`, err)
					}
					if _, ok := relativeWithinRoot(resolvedPkg, resolvedAncestor, true); !ok {
						return fmt.Errorf(`argument "output" (%q) escapes package_dir %q via symlink`, outputCleanRel, pkgRel)
					}
				}
			}
		}
	}
	return nil
}

func resolveOptionalEpisodeWorktree(epCtx EpisodeContext, allowEmpty bool) (string, error) {
	root := strings.TrimSpace(epCtx.Worktree)
	if root == "" {
		root = strings.TrimSpace(epCtx.RepoRoot)
	}
	if root == "" {
		if allowEmpty {
			return "", nil
		}
		return "", errors.New("episode worktree is required")
	}
	return resolveEpisodeWorktree(epCtx)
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

	// Walk every parent segment from root downwards so any existing symlinked
	// ancestor is validated against resolvedRoot before creating missing dirs.
	parentDir := path.Dir(cleanRel)
	if parentDir != "." {
		cur := resolvedRoot
		for _, seg := range strings.Split(parentDir, "/") {
			cur = filepath.Join(cur, seg)
			info, err := os.Lstat(cur)
			if err != nil {
				if os.IsNotExist(err) {
					break
				}
				return "", fmt.Errorf("argument %q: stat parent: %w", argName, err)
			}
			if info.Mode()&os.ModeSymlink != 0 {
				resolvedAncestor, err := filepath.EvalSymlinks(cur)
				if err != nil {
					return "", fmt.Errorf("argument %q: resolve parent: %w", argName, err)
				}
				if _, ok := relativeWithinRoot(resolvedRoot, resolvedAncestor, true); !ok {
					return "", fmt.Errorf("argument %q escapes episode worktree", argName)
				}
			} else if !info.IsDir() {
				return "", fmt.Errorf("argument %q parent %q is not a directory", argName, seg)
			}
		}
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

func readDocparseOutputDir(outDir, requestedFormat string) (string, bool, error) {
	var files []string
	walked := 0
	errStop := errors.New("docparse outdir walk limit reached")

	err := filepath.WalkDir(outDir, func(p string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if p == outDir {
			return nil
		}
		walked++
		if walked > maxDocparseOutDirEntries {
			return errStop
		}
		if d.Type()&fs.ModeSymlink != 0 {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if d.IsDir() {
			return nil
		}
		if d.Type().IsRegular() {
			files = append(files, p)
		}
		return nil
	})
	if err != nil && !errors.Is(err, errStop) {
		return "", false, err
	}
	if len(files) == 0 {
		return "", false, nil
	}

	var prefs []string
	switch strings.ToLower(strings.TrimSpace(requestedFormat)) {
	case "json":
		prefs = []string{".json", ".md", ".txt"}
	case "", "markdown", "md":
		prefs = []string{".md", ".json", ".txt"}
	default:
		ext := "." + strings.ToLower(strings.TrimSpace(requestedFormat))
		prefs = []string{ext, ".md", ".json", ".txt"}
	}

	var chosen string
	for _, wantExt := range prefs {
		for _, f := range files {
			if strings.EqualFold(filepath.Ext(f), wantExt) {
				chosen = f
				break
			}
		}
		if chosen != "" {
			break
		}
	}
	if chosen == "" {
		return "", false, nil
	}

	f, err := os.Open(chosen)
	if err != nil {
		return "", false, err
	}
	defer f.Close()

	data, err := io.ReadAll(io.LimitReader(f, maxDocparseRawBytes+1))
	if err != nil {
		return "", false, err
	}
	return boundDocparseRawOutput(string(data)), true, nil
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
