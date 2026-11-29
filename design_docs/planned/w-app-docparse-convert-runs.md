# docparse-convert actually converts: a narrow entry and the package snapshot

**Status:** PLANNED r0, 2026-11-29 (attended). Row 274 M4's blocker F4
([`w-world-applications`](w-world-applications.md) §12).
**Asked:** Mark, 2026-11-29: *"yes do the design to get this actually working"*, then *"we need
to update world run interpreter - I thought this was in progress"*.

## §0 Answer first

A World episode can convert a document today on the **current** tool pin (v0.54.15), under
the **base IO/FS policy**, in **0.17 s**. Three changes get it there:

1. **docparse adds a narrow entry** that declares only `{IO, FS}` and takes its input and
   output directory as one record argument (`--args-json`). docparse's `main` declares
   `{IO, FS, AI, Env, Net, Clock}`, and World refuses any entry that declares more than its
   caps. That refusal is correct and stays.
2. **The service gets the package snapshot.** World already supports
   `serve --workspace-package-cache` (QUICKSTART §11). `service install` can't pass it yet,
   which is a one-name change.
3. **The app keeps v1's grants.** It needs no `Ailang.RunEnv`, because the output directory is
   an argument, not an environment variable.

**The interpreter.** The pin move Mark ruled on is D-WORLD-126 = A, row 275 S2: gate-primary
and the teaching prompt go to v0.64.1, and the remaining roles wait for v1.0.0. It is queued
behind the D-WORLD-130 loop track and hasn't started. `ailang-run` executes neither of those
binaries: it runs the **tool** pin (`--tool-ailang-bin`, v0.54.15), which no ruling moves.
This app **doesn't need** a pin move. When the tool pin does move, two docparse-side bugs block
v0.64.1 (§4).

**Correction, r1 (attended 2026-11-29, later the same day): the tool pin does need to move.**
The entry lives in **`sunholo-data/ailang-parse`** (ailang-parse PR #185), because docparse's
CLAUDE.md sends parser-facing changes to the public package. ailang-parse 0.61.0 (released
2026-11-27) uses AILANG 1.0's stdlib names (`readFileBase64`), so at HEAD it **does not compile
on the tool pin v0.54.15** (`IMP010 'readFileBase64' not exported by 'std/fs'`). V9 below passed
only because docparse still locks the old 0.60.0 package. On **v0.64.1** the entry converts under
World's exact base policy: docx, csv, html, md, eml and epub in 0.4–0.6 s each warm; pdf,
`../escape`, `-x` and a missing file refused, creating nothing (V14). So a real docparse app
needs the **tool role moved to v0.64.1**, which is the move Mark asked for (*"we need to update
world run interpreter"*). D-WORLD-126 = A moved only gate-primary and the prompt.
ailang-parse 0.61.0 also already removes the MOD007 duplicate (§4, row 2).

## §1 Measurements (attended 2026-11-29, docparse `050132d`, demo file `data/examples/demo_report.docx`)

Every run below used World's real policy, rendered by `broker.RenderRunVariant`, and World's
`childEnv`: `env -i`, a fresh `HOME`, `PATH=/usr/bin:/bin`. The binaries are released tarballs
checked against their published sha256.

| # | Run | Result |
|---|---|---|
| V1 | `main.ail`, plain `--caps IO,FS,Env`, v0.62.3, with `DOCPARSE_OUTPUT_DIR=out` | converts. `out/demo_report.docx.{json,md}`; 5.25 s cold (compile), 0.42 s warm |
| V2 | the same without `--max-recursion-depth 50000` | converts, 0.42 s. **The flag isn't needed** for this file |
| V3 | `main.ail`, `--caps IO,FS` | refused: `effect 'Env' requires capability`. `getArgs` alone needs Env (probe module, v0.62.3) |
| V4 | `main.ail` on v0.64.1 | `IMP010 readFileBytes … renamed: use readFileBase64` (`docparse_api/services/convert.ail`) |
| V5 | `main.ail` on v0.54.15 | `IMP010 callMediaResult not exported by std/ai` |
| V6 | `main.ail` under World's **Env policy** (`trusted_host`), fresh `HOME` | `typecheck_failed: failed to hash registry dependency sunholo/a2ui@0.2.0` (no packages) |
| V7 | V6 plus a snapshot of the 19 locked registry packages linked as `HOME/.ailang/cache/registry` | `policy_violation: declared effects exceed policy`, `missing_from_policy: [AI, Clock, Net]` |
| V8 | **narrow entry** (§2) under World's **base policy** (`restricted`, `[IO, FS]`) with `--args-json`, v0.62.3 | **converts**: `Markdown output written to out/demo_report.docx.md`, 3,020 bytes, **0.17 s** cold and warm |
| V9 | V8 on the **current tool pin v0.54.15** | **converts**, same output |
| V10 | V8 on v0.64.1 | `MOD007: func 'readDocxStyles' is declared twice`, in package `sunholo/ailang_parse@0.60.0` |
| V11 | entry arity | `main(input, outDir)` refused: *"v0.2.0 supports 0 or 1"* parameters. One record parameter works |
| V12 | `ailang-run`'s schema (`packages/se-tools/transitions.json`) | has `args_json` ("passed as --args-json"), so the agent can make V8's call as it stands |
| V13 | preset repos with a root `ailang.lock` | `docparse`, `ailang-parse` (`daneel`'s locks are under `tools/`) |
| V14 | `ailang-parse` HEAD (`1096fe8`, 0.61.0) + `convert_local.ail`, base policy, v0.64.1, snapshot of its 5 locked packages | 7 formats converted (0.42–2.24 s); pdf / `../escape` / `-x` / missing file refused, exit 1, nothing created. The same on **v0.54.15**: `IMP010 readFileBase64` (does not compile) |

## §2 Change 1, in `sunholo-data/docparse`: the narrow offline entry

A new module `docparse_api/convert_local.ail`. The prototype below is the one V8 and V9 ran:

```ailang
export func main(p: {input: string, outDir: string}) -> () ! {IO, FS} {
  let input = p.input;
  let outDir = p.outDir;
  if not fileExists(input) then println("Error: file not found: ${input}")
  else {
    let blocks = concat(parseDocxHeaders(input),
      concat(parseDocx(input),
        concat(parseDocxFooters(input),
          concat(parseDocxFootnotes(input), parseDocxEndnotes(input)))));
    let doc = { format: "docx", filename: input, metadata: parseDocxMetadata(input), blocks: blocks };
    let mdPath = "${outDir}/${baseOf(input)}.md";
    writeFile(mdPath, renderMarkdown(doc));
    println("Markdown output written to ${mdPath}")
  }
}
```

What docparse's PR adds beyond the prototype:
- **Formats.** The offline parsers `main` already routes to without AI: docx, pptx, xlsx,
  odt/odp/ods, epub, html, md, csv, eml. PDF and images need AI and stay out of this entry, by
  design.
- **The law.** The pure parts, the output path (`baseOf`, the `.md` suffix, refusing `..` and
  absolute paths) and the format choice, get `requires`/`ensures` and inline tests.
- **A docparse test** that runs the entry on `data/examples/demo_report.docx`.
- **No change to `main`.** The CLI and the hosted API keep their entry. This one is additive.

It belongs in docparse, not in the app, because the narrow effect row is a fact about
docparse's code. Every World consumer, and any other policy-run host, gets it the same way.

## §3 Change 2, in World: `service install --workspace-package-cache`

- `cmd/ailang-worldd/service.go`: add `workspace-package-cache` to the absolute-path
  pass-through list (`:458`) and its flag, with a usage line. A test shows the plist's serve
  argv carries it, and that a relative path is refused, as the other names are.
- **The operator builds the snapshot** with QUICKSTART §11's recipe, as the **union** of
  docparse's and ailang-parse's root locks (V13). `serve` refuses an episode whose lock needs a
  package the snapshot lacks, and it refuses only that episode's AILANG tools. A repo without a
  root lock is unaffected.
- **Reinstall** with `service install --replace … --workspace-package-cache $SNAP`. This is
  attended (`y`), and every existing flag must be re-supplied (`service status --verbose`
  prints them).

## §4 For the tool-pin move (not needed here; recorded for whoever moves it)

| Blocker on v0.64.1 | Where | Route |
|---|---|---|
| `readFileBytes` renamed to `readFileBase64` (V4) | `docparse_api/services/convert.ail` (docparse) | docparse fix, same repo as §2 |
| `readDocxStyles` declared twice, MOD007 (V10) | package `sunholo/ailang_parse@0.60.0` | **already fixed**: ailang-parse 0.61.0 (2026-11-27) removes it. docparse's lock still pins 0.60.0 |
| `getArgs` needs `Env` (V3) | AILANG `std/env` | an upstream question for `sunholo-data/ailang`: should reading argv need the same capability as reading the host environment? Not filed. It is Mark's call whether to ask |

## §5 Sequence

| Step | What | Who |
|---|---|---|
| S1 | docparse PR: `convert_local.ail` (§2), its laws, tests and README line | attended, docparse repo |
| S2 | World PR: `service install --workspace-package-cache` (§3) | attended or loop |
| S3 | Build the snapshot (union of the two locks); `service install --replace …` | operator, attended `y` (lined up in herdr) |
| S4 | Re-run `docparse-demo`. The app's task names `docparse_api/convert_local.ail` and `args_json` `{"input": "<file>", "outDir": "out"}` | attended `y` |
| S5 | M2 (row 274): `convert` becomes the app's first **action** ([`w-world-app-model`](w-world-app-model.md) §15, D-WORLD-138). The manifest names the entry and its argument record, and World dispatches it with no agent. The face and the launch pass the record, not task text. This is a manifest law edit, designed with M2 | loop |

**S4 acceptance.** `out/demo_report.docx.md` is in the worktree, and the report shows one
`ailang-run` allowed under `Ailang.Run`, with no Env and no refusals. `why` on the run entry
names the policy digest and the package-cache digest. The check (F5) stays row 145's.
