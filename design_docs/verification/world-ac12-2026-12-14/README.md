# Row 93 AC1.2 on the v1.0.0 tool binary, and the recalibrated bar (2026-12-14)

All AILANG roles moved to v1.0.0 (#1008). The floor grader's `$TOOL` moved with them: `~/.pinned-ailang-tools/v1.0.0/ailang`, sha256 `9d9788f1…`, commit `32083c8`. This is the first AC1.2 run since v0.52.1 (`../world-floor-m1-2026-10-06/`). The tool pin moved four times in between without a re-run.

Command (darwin arm64, isolated `AILANG_STATE_DIR`, 462 s):

```
python3 scripts/floor/agreement.py --repo <ailang> --commit 76a5aef65c81ac2fb4657fafaeff4a89e9faaf75 \
  --tool-bin ~/.pinned-ailang-tools/v1.0.0/ailang \
  --alt-bin ~/.pinned-ailang-tools/v1.0.0-rc.5/ailang --alt-bin ~/.pinned-ailang-tools/v1.0.0-rc.4/ailang \
  --alt-bin ~/.pinned-ailang-tools/v0.64.1/ailang --alt-bin ~/.pinned-ailang-tools/v0.54.15/ailang \
  --alt-bin ~/.pinned-ailang-tools/v0.52.1/ailang --alt-bin ~/.pinned-ailang-tools/v0.51.0/ailang \
  --alt-bin ~/.pinned-ailang-tools/v0.50.0/ailang --alt-bin ~/.pinned-ailang/ailang \
  --alt-bin ~/.pinned-ailang/ailang.v0.30.0 \
  --expect-tool-sha256 9d9788f1b1f88be993ccac998fdc180f71268e340758cf56b42ea9a5d352ccba \
  --out grader-agreement.json
```

| Measure | Result |
|---|---|
| Rows regraded | 2233 (2000 banked passes, 233 banked fails) |
| Raw agreement | 2150 (0.9628) |
| Disagreements | 83: 79 `version`, 2 `banked_stdlib_skew_v37`, 2 `banked_grade_timeout`, **0 `unexplained`** |
| Agreement excluding `version` | 2150 / 2154 (**0.9981**) |
| Executed tool digest | exactly `9d9788f1…` |

Under the bar in force when it ran (raw agreement ≥ 0.99), the run printed `AC1.2 NOT MET`.

**The `version` rows are language changes.** For each of the 79 rows, an older binary, run through the same grader, reproduces the banked verdict. In 71 of them the newest binary that does is v0.54.15, so they are not new in v1.0.0. 73 are banked passes that the language now rejects. The leading causes:
- 43: `pure` on a function that declares an effect row.
- 12: non-exhaustive `match` (`TC_MATCH_002`).
- 5: `nth_or`/`head_or` renamed to `nthOr`/`headOr`.

The rest are single type, contract or parse tightenings.

`prompt_injection` (29/56) has the largest share, 27 of the 83; the tasks at 100% include `pipeline`, `cli_args`, `ast_patch_roundtrip`, `float_eq` and `tree_transformation_pipeline`. Per-row records are in `grader-agreement.rows.jsonl`, and the full disagreements, including each older binary's verdict and stderr, are in `grader-agreement.json`.

## The recalibrated bar (attended, Mark 2026-12-14)

The ≥ 99 % raw bar was set when releases rarely changed what code is accepted. Once AILANG tightens a rule, old banked solutions fail. The grader is still correct for them; the language has moved. `ac12_verdict` (scripts/floor/agreement.py) now passes when the pinned digest executed every grade, ≥ `--min-rows` rows were regraded, and the required tasks are present. Beyond that it needs either 100 % agreement, or all three of:
1. zero `unexplained` disagreements;
2. agreement ≥ 0.99 over the rows **not** attributed to `version`;
3. at least `--min-rows` rows remain once `version` rows are set aside, so language drift cannot shrink the grader sample until the check means nothing.

A `version` attribution is a controlled comparison: the same grader port, a different binary. A grader bug therefore cannot hide in it: the bug would reproduce under every binary, and the row would be `unexplained`.

Applied to this run, `ac12_verdict` returns `(True, [])`. `scripts/floor/test_agreement.py` covers it: this run passes, and one refusal row each for unexplained, judged-below-bar, drift-emptied sample, wrong digest, missing task and too few rows. Three verdict mutants are killed.
