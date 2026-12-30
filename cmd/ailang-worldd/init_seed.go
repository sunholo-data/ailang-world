package main

// w-ple-competition-container-and-workers §4 M1:
// `ailang-worldd init-seed --out <dir>` pre-bakes a read-only template SQLite
// store (world.db + credentials.db, plus archived interpreter and verified
// se-tools transition registry when --ailang-bin / --manifest are given) for
// Docker image build time (/opt/harness/world-seed). At per-task container
// startup, a fast copy into /tmp/world/ boots serve --ephemeral-container in
// < 500 ms with zero runtime transition-publishing latency.

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/sunholo-data/ailang-world/host/archive"
	"github.com/sunholo-data/ailang-world/host/canon"
	"github.com/sunholo-data/ailang-world/host/daemon"
	"github.com/sunholo-data/ailang-world/host/hashref"
	"github.com/sunholo-data/ailang-world/host/store"
	"github.com/sunholo-data/ailang-world/host/transitionreg"
	setools "github.com/sunholo-data/ailang-world/packages/se-tools"
)

const initSeedHelp = `usage: ailang-worldd init-seed --out <dir> [--manifest <file>] [--ailang-bin <path>] [--replace]

Pre-bakes a read-only template World store (<out>/world.db and <out>/credentials.db)
for container image build time (e.g. /opt/harness/world-seed).

When --ailang-bin is given, the interpreter is archived next to world.db, epoch 1
is bootstrapped, and the verified transitions from --manifest (default
packages/se-tools/transitions.json when --manifest is omitted and that file exists)
are published into the template store. Both SQLite files are marked read-only (0444).

  --out <dir>         output directory for the seed store (required)
  --manifest <file>   transition manifest JSON to pre-publish (requires --ailang-bin)
  --ailang-bin <path> pinned AILANG interpreter binary to archive and verify transitions
  --replace           overwrite an existing seed store in --out

Exit: 0 ok; 1 usage or refusal; 2 fatal I/O or store error.
`

const (
	initSeedBudget               = 2 * time.Minute
	initSeedSourceSemanticID     = "world/transition-source/v1"
	defaultSeedTransitionsRelDir = "packages/se-tools/transitions.json"
)

type seedManifestEntry struct {
	ID               string                `json:"id"`
	Title            string                `json:"title"`
	Description      string                `json:"description"`
	TransitionFn     string                `json:"transitionFn"`
	TransitionFnFile string                `json:"transitionFnFile"`
	SemanticsEpoch   int64                 `json:"semanticsEpoch"`
	InputSchema      json.RawMessage       `json:"inputSchema"`
	OutputSchema     json.RawMessage       `json:"outputSchema"`
	Access           seedRequirementWire   `json:"access"`
	DeclaredEffects  []seedRequirementWire `json:"declaredEffects"`
}

type seedRequirementWire struct {
	Effect string `json:"effect"`
	Scope  string `json:"scope"`
	Cost   int64  `json:"cost"`
}

func runInitSeed(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("ailang-worldd init-seed", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() {}
	outDir := fs.String("out", "", "output directory for the read-only template seed store (required)")
	manifestPath := fs.String("manifest", "", "transition manifest JSON to pre-publish (requires --ailang-bin)")
	ailangBin := fs.String("ailang-bin", "", "pinned AILANG interpreter binary to archive and verify transitions")
	replace := fs.Bool("replace", false, "replace an existing seed store in --out")
	if code, done := parseVerbFlags(fs, args, initSeedHelp, stdout, stderr); done {
		return code
	}
	if fs.NArg() > 0 {
		fmt.Fprintf(stderr, "ailang-worldd init-seed: unexpected argument %q\n", fs.Arg(0))
		return exitUsage
	}
	if strings.TrimSpace(*outDir) == "" {
		fmt.Fprintln(stderr, "ailang-worldd init-seed: --out is required")
		return exitUsage
	}
	if *manifestPath != "" && *ailangBin == "" {
		fmt.Fprintln(stderr, "ailang-worldd init-seed: --manifest requires --ailang-bin to archive and verify transitions")
		return exitUsage
	}

	absOut, err := filepath.Abs(*outDir)
	if err != nil {
		fmt.Fprintf(stderr, "ailang-worldd init-seed: --out: %v\n", err)
		return exitUsage
	}
	dbPath := filepath.Join(absOut, "world.db")
	credPath := filepath.Join(absOut, "credentials.db")

	if !*replace {
		for _, p := range []string{dbPath, credPath} {
			if _, err := os.Stat(p); err == nil {
				fmt.Fprintf(stderr, "ailang-worldd init-seed: %s already exists (pass --replace to overwrite)\n", p)
				return exitUsage
			}
		}
	} else {
		for _, p := range []string{dbPath, dbPath + "-wal", dbPath + "-shm", dbPath + ".lock", credPath, credPath + "-wal", credPath + "-shm", credPath + ".lock"} {
			_ = os.Chmod(p, 0o600)
			_ = os.Remove(p)
		}
		_ = os.RemoveAll(filepath.Join(absOut, "archive"))
	}

	if err := os.MkdirAll(absOut, 0o755); err != nil {
		fmt.Fprintf(stderr, "ailang-worldd init-seed: create %s: %v\n", absOut, err)
		return exitFatal
	}

	ctx, cancel := budgetContext(initSeedBudget)
	defer cancel()

	db, err := store.Open(dbPath)
	if err != nil {
		fmt.Fprintf(stderr, "ailang-worldd init-seed: open world store %s: %v\n", dbPath, err)
		return exitFatal
	}
	cs, err := store.OpenCredentials(credPath)
	if err != nil {
		_ = db.Close()
		fmt.Fprintf(stderr, "ailang-worldd init-seed: open credentials store %s: %v\n", credPath, err)
		return exitFatal
	}
	if err := cs.Close(); err != nil {
		_ = db.Close()
		fmt.Fprintf(stderr, "ailang-worldd init-seed: close credentials store: %v\n", err)
		return exitFatal
	}

	var interpRef hashref.HashRef
	publishedCount := 0
	publishedRev := int64(0)
	if *ailangBin != "" {
		arch := archive.New(dbPath)
		interpRef, err = arch.Archive(*ailangBin)
		if err != nil {
			_ = db.Close()
			fmt.Fprintf(stderr, "ailang-worldd init-seed: archive interpreter: %v\n", err)
			return exitFatal
		}
		m, err := arch.ReadManifest(interpRef)
		if err != nil {
			_ = db.Close()
			fmt.Fprintf(stderr, "ailang-worldd init-seed: read interpreter manifest: %v\n", err)
			return exitFatal
		}
		if err := daemon.BootstrapEpoch(ctx, db, m.Version); err != nil {
			_ = db.Close()
			fmt.Fprintf(stderr, "ailang-worldd init-seed: bootstrap epoch registry: %v\n", err)
			return exitFatal
		}
		mf := *manifestPath
		if mf == "" {
			if _, serr := os.Stat(defaultSeedTransitionsRelDir); serr == nil {
				mf = defaultSeedTransitionsRelDir
			}
		}
		if mf != "" {
			n, rev, perr := publishSeedManifest(ctx, db, arch, interpRef, mf)
			if perr != nil {
				_ = db.Close()
				fmt.Fprintf(stderr, "ailang-worldd init-seed: publish manifest %s: %v\n", mf, perr)
				return exitFatal
			}
			publishedCount, publishedRev = n, rev
		} else {
			n, rev, perr := publishEmbeddedSeTools(ctx, db, arch, interpRef)
			if perr != nil {
				_ = db.Close()
				fmt.Fprintf(stderr, "ailang-worldd init-seed: publish embedded se-tools: %v\n", perr)
				return exitFatal
			}
			publishedCount, publishedRev = n, rev
		}
	}

	if err := db.Close(); err != nil {
		fmt.Fprintf(stderr, "ailang-worldd init-seed: close world store: %v\n", err)
		return exitFatal
	}

	for _, p := range []string{dbPath, credPath} {
		if err := os.Chmod(p, 0o444); err != nil {
			fmt.Fprintf(stderr, "ailang-worldd init-seed: chmod read-only %s: %v\n", p, err)
			return exitFatal
		}
	}

	fmt.Fprintf(stdout, "initialized read-only seed store in %s\n", absOut)
	fmt.Fprintf(stdout, "  world_db:       %s (0444)\n", dbPath)
	fmt.Fprintf(stdout, "  credentials_db: %s (0444)\n", credPath)
	if !interpRef.IsZero() {
		fmt.Fprintf(stdout, "  interpreter:    %s\n", interpRef)
	}
	if publishedCount > 0 {
		fmt.Fprintf(stdout, "  transitions:    %d (revision %d)\n", publishedCount, publishedRev)
	}
	return exitOK
}

func publishSeedManifest(ctx context.Context, db *store.Store, arch *archive.Archive, interpreter hashref.HashRef, manifestPath string) (int, int64, error) {
	raw, err := os.ReadFile(manifestPath)
	if err != nil {
		return 0, 0, fmt.Errorf("read manifest: %w", err)
	}
	var entries []seedManifestEntry
	if err := json.Unmarshal(raw, &entries); err != nil {
		return 0, 0, fmt.Errorf("parse manifest: %w", err)
	}
	if len(entries) == 0 {
		return 0, 0, errors.New("manifest holds no descriptors")
	}
	pub := transitionreg.NewPublisher(db, arch)
	epochs, release, err := pub.EpochsForInterpreter(ctx, interpreter)
	if err != nil {
		return 0, 0, err
	}
	if len(epochs) == 0 {
		return 0, 0, fmt.Errorf("interpreter release %q is nominated by no epoch", release)
	}

	changes := make([]transitionreg.Change, 0, len(entries))
	for _, e := range entries {
		epoch := e.SemanticsEpoch
		if epoch == 0 {
			if len(epochs) > 1 {
				return 0, 0, fmt.Errorf("entry %q: semanticsEpoch is required (ambiguous epochs %v)", e.ID, epochs)
			}
			epoch = epochs[0]
		}
		fn, err := resolveSeedTransitionFn(ctx, db, arch, interpreter, manifestPath, e)
		if err != nil {
			return 0, 0, fmt.Errorf("entry %q: %w", e.ID, err)
		}
		input, err := transitionreg.CanonicalSchema(e.InputSchema)
		if err != nil {
			return 0, 0, fmt.Errorf("entry %q: input schema: %w", e.ID, err)
		}
		output, err := transitionreg.CanonicalSchema(e.OutputSchema)
		if err != nil {
			return 0, 0, fmt.Errorf("entry %q: output schema: %w", e.ID, err)
		}
		reqs := make([]transitionreg.EffectRequirement, len(e.DeclaredEffects))
		for i, r := range e.DeclaredEffects {
			reqs[i] = transitionreg.EffectRequirement{Effect: r.Effect, Scope: r.Scope, Cost: r.Cost}
		}
		d := transitionreg.Descriptor{
			ID:              e.ID,
			TransitionFn:    fn,
			Interpreter:     interpreter,
			SemanticsEpoch:  epoch,
			InputSchema:     input,
			OutputSchema:    output,
			Access:          transitionreg.EffectRequirement{Effect: e.Access.Effect, Scope: e.Access.Scope, Cost: e.Access.Cost},
			DeclaredEffects: reqs,
			Title:           e.Title,
			Description:     e.Description,
		}
		changes = append(changes, transitionreg.Change{ID: e.ID, Descriptor: &d})
	}
	res, err := pub.PublishSet(ctx, changes)
	if err != nil {
		return 0, 0, err
	}
	return len(changes), res.Revision, nil
}

func resolveSeedTransitionFn(ctx context.Context, db *store.Store, arch *archive.Archive, interpreter hashref.HashRef, manifestPath string, e seedManifestEntry) (hashref.HashRef, error) {
	switch {
	case e.TransitionFn != "" && e.TransitionFnFile != "":
		return hashref.HashRef{}, errors.New("give exactly one of transitionFn or transitionFnFile")
	case e.TransitionFn != "":
		return hashref.Parse(strings.TrimSpace(e.TransitionFn))
	case e.TransitionFnFile != "":
		srcPath := e.TransitionFnFile
		if _, err := os.Stat(srcPath); err != nil && !filepath.IsAbs(srcPath) {
			alt := filepath.Join(filepath.Dir(manifestPath), srcPath)
			if _, aerr := os.Stat(alt); aerr == nil {
				srcPath = alt
			}
		}
		raw, err := os.ReadFile(srcPath)
		if err != nil {
			return hashref.HashRef{}, fmt.Errorf("read transition source: %w", err)
		}
		source, err := canon.Source(raw)
		if err != nil {
			return hashref.HashRef{}, fmt.Errorf("canonicalise transition source: %w", err)
		}
		if err := transitionreg.EnsureSourceLoadable(ctx, arch, interpreter, source); err != nil {
			return hashref.HashRef{}, err
		}
		obj := store.Object{
			Hash:          hashref.SumSHA256(source),
			InterfaceHash: hashref.SumSHA256([]byte(initSeedSourceSemanticID)),
			SemanticID:    initSeedSourceSemanticID,
			Provenance:    "cmd/ailang-worldd init-seed",
			Payload:       source,
		}
		if err := db.PutObject(ctx, obj); err != nil {
			return hashref.HashRef{}, fmt.Errorf("store transition source: %w", err)
		}
		return obj.Hash, nil
	default:
		return hashref.HashRef{}, errors.New("transitionFn or transitionFnFile is required")
	}
}

// publishEmbeddedSeTools publishes the canonical embedded packages/se-tools
// transitions into db using the archived interpreter. Used by init-seed when
// run outside the repo checkout and by Cloud Run's ephemeral sidecar when no
// pre-baked /opt/harness/world-seed is present.
func publishEmbeddedSeTools(ctx context.Context, db *store.Store, arch *archive.Archive, interpreter hashref.HashRef) (int, int64, error) {
	raw, err := setools.FS.ReadFile("transitions.json")
	if err != nil {
		return 0, 0, fmt.Errorf("read embedded transitions.json: %w", err)
	}
	var entries []seedManifestEntry
	if err := json.Unmarshal(raw, &entries); err != nil {
		return 0, 0, fmt.Errorf("parse embedded transitions.json: %w", err)
	}
	if len(entries) == 0 {
		return 0, 0, errors.New("embedded transitions.json holds no descriptors")
	}
	pub := transitionreg.NewPublisher(db, arch)
	epochs, release, err := pub.EpochsForInterpreter(ctx, interpreter)
	if err != nil {
		return 0, 0, err
	}
	if len(epochs) == 0 {
		return 0, 0, fmt.Errorf("interpreter release %q is nominated by no epoch", release)
	}

	changes := make([]transitionreg.Change, 0, len(entries))
	for _, e := range entries {
		epoch := e.SemanticsEpoch
		if epoch == 0 {
			if len(epochs) > 1 {
				return 0, 0, fmt.Errorf("entry %q: semanticsEpoch is required (ambiguous epochs %v)", e.ID, epochs)
			}
			epoch = epochs[0]
		}
		relPath := strings.TrimPrefix(e.TransitionFnFile, "packages/se-tools/")
		srcRaw, err := setools.FS.ReadFile(relPath)
		if err != nil {
			return 0, 0, fmt.Errorf("entry %q: read embedded %s: %w", e.ID, relPath, err)
		}
		source, err := canon.Source(srcRaw)
		if err != nil {
			return 0, 0, fmt.Errorf("entry %q: canonicalise transition source: %w", e.ID, err)
		}
		if err := transitionreg.EnsureSourceLoadable(ctx, arch, interpreter, source); err != nil {
			return 0, 0, fmt.Errorf("entry %q: %w", e.ID, err)
		}
		obj := store.Object{
			Hash:          hashref.SumSHA256(source),
			InterfaceHash: hashref.SumSHA256([]byte(initSeedSourceSemanticID)),
			SemanticID:    initSeedSourceSemanticID,
			Provenance:    "cmd/ailang-worldd embedded-se-tools",
			Payload:       source,
		}
		if err := db.PutObject(ctx, obj); err != nil {
			return 0, 0, fmt.Errorf("entry %q: store transition source: %w", e.ID, err)
		}
		input, err := transitionreg.CanonicalSchema(e.InputSchema)
		if err != nil {
			return 0, 0, fmt.Errorf("entry %q: input schema: %w", e.ID, err)
		}
		output, err := transitionreg.CanonicalSchema(e.OutputSchema)
		if err != nil {
			return 0, 0, fmt.Errorf("entry %q: output schema: %w", e.ID, err)
		}
		reqs := make([]transitionreg.EffectRequirement, len(e.DeclaredEffects))
		for i, r := range e.DeclaredEffects {
			reqs[i] = transitionreg.EffectRequirement{Effect: r.Effect, Scope: r.Scope, Cost: r.Cost}
		}
		d := transitionreg.Descriptor{
			ID:              e.ID,
			TransitionFn:    obj.Hash,
			Interpreter:     interpreter,
			SemanticsEpoch:  epoch,
			InputSchema:     input,
			OutputSchema:    output,
			Access:          transitionreg.EffectRequirement{Effect: e.Access.Effect, Scope: e.Access.Scope, Cost: e.Access.Cost},
			DeclaredEffects: reqs,
			Title:           e.Title,
			Description:     e.Description,
		}
		changes = append(changes, transitionreg.Change{ID: e.ID, Descriptor: &d})
	}
	res, err := pub.PublishSet(ctx, changes)
	if err != nil {
		return 0, 0, err
	}
	return len(changes), res.Revision, nil
}
