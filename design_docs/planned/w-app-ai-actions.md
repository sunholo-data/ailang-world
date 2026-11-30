# AI inside app actions: recorded, budgeted, replayable model calls

**Status:** PLANNED r1, 2026-11-30 (attended). Row 286. **D-WORLD-140 = B** (Mark: *"lets do 140 - B and we send a message to ailang to help do so"*).
**Asked:** Mark, 2026-11-29/30: *"we will want fully fledged apps running on ailang world, including
docparse our most useful ailang app so far"*, then *"yes do follow ups"*.

## §0 Answer first

docparse's offline formats now run in World as a typed action (`convert_local`, `! {IO, FS}`,
2026-11-30, episode `docparse-ap1`). Its AI half doesn't run there yet: PDFs, images, audio,
describe, summarize and generate-from-prompt all use AILANG's `AI` effect. World runs no app code
with `AI` today. The app law (`appmanifest.ail` §11.4) refuses `Model.Infer`, and `ailang-run`'s cap
set has no `AI`.

The proposal is to let an **action** use `AI` under a grant, with every model call **recorded by
World, budgeted, and replayable**. Most of it is built from what AILANG v0.64.1 already does,
measured below. One piece is an upstream ask.

## §1 What exists (measured 2026-11-30, AILANG v0.64.1, World `6f175fa8`)

| # | Fact | Evidence |
|---|---|---|
| A1 | AILANG's semantic trace records every `AI` effect with its op, arguments and result | `ailang run --caps IO,AI --ai-stub --emit-trace jsonl`: an `{"event":"effect","effect":{"effect_name":"AI","op_name":"call","args":["Say hello in one word."],"result":…}}` line per call |
| A2 | AILANG replays AI calls from a fixture file keyed by the request's SHA-256, and a miss is a hard error | `--ai-stub --ai-stub-fixtures F` → `E_AI_STUB_FIXTURE_MISS … sha256 18ec4684…` (= sha256 of the prompt bytes); format `{"version":1,"fixtures":[{"kind":"text","sha256":…,"response":…}]}` (`internal/effects/ai_stub_fixtures.go`, since v0.51.1) |
| A3 | Fixture kinds are `text`, `image` (generation) and `speech`. **Media-input requests** (a PDF or image sent to the model, `callMediaResult`) are **not** a fixture kind | the same file's key table |
| A4 | The provider key can come from a file AILANG never echoes | `--ai-key-file F` (also `AILANG_AI_KEY_FILE`); `--ai-no-adc` makes a missing key a hard error |
| A5 | World's `Model.Infer` handler exists (text prompt in, text out, through a fixed `std/ai call` program) but no service wiring constructs it | `host/broker/handlers_model.go`; no `NewModelHandler` call outside tests |
| A6 | docparse's AI entry points declare more than `AI` | `parseImage ! {FS, AI}`; `describeImages ! {AI, FS}`; `parsePdf ! {Clock, FS, AI, Net, Env}` (Gemini file upload) |

## §2 The design

1. **A grant, per app.** A new episode effect, `Ailang.RunAI` (scope `worktree`, a budget in
   **model calls**), plus an operator allowlist of models (`serve --run-ai-model M`, repeatable,
   with `--run-ai-key-file F` outside every workspace root). `ailang-run`'s caps gain `AI`, which
   is refused unless the session holds `Ailang.RunAI` and the model is allowlisted. The app
   manifest law admits `Ailang.RunAI` (an `appmanifest.ail` edit). `Model.Infer` stays refused,
   because an app's model calls are its own program's, recorded at the run.
2. **The run.** The handler adds `--ai M --ai-key-file F --ai-no-adc --emit-trace jsonl` and an
   `AI` budget equal to the grant's remaining calls (the policy's `[budgets]`). The key file is
   readable by the run, never by the agent, which has no host file access.
3. **The record.** After the run, the handler reads the trace's `AI` effect lines. It stores each
   request and response as objects (media by digest, never inline). It adds one child record per
   model call under the run's invocation record: model, op, request digest, response digest, and
   tokens when the provider reports them. It debits the grant by the number of calls. `why` on the
   run walks to each model call.
4. **Replay.** Replay writes a fixture file from the recorded calls and re-runs with
   `--ai-stub --ai-stub-fixtures`. A miss is an error, so replay is byte-equal or loud. That's A2
   for text. **Media input needs A3's gap closed upstream** (§4).
5. **The face.** Output blocks that came from a model render **AI** (row 151's CLAIMED rule), so a
   person can tell parsed text from model text.
6. **docparse's actions.** It needs narrow AI entries in ailang-parse, as `convert_local` was:
   - `describe_local` (`! {IO, FS, AI}`): image descriptions for an already-parsed document;
   - `parse_image_local` (`! {IO, FS, AI}`);
   - a PDF path without `Net`/`Env`/`Clock`, which means inline PDF bytes up to a size cap. Large
     PDFs that need Gemini's file upload stay out until network grants exist (rows 146/162).

## §3 D-WORLD-140: ruled B (attended 2026-11-30)

**How does an app action make model calls?**

- **A (recommended):** as §2. The run makes the calls under an `Ailang.RunAI` grant. World records
  them from AILANG's trace and replays them from AILANG's fixtures. It needs one upstream ask
  (media-input fixtures).
- **B (CHOSEN):** an AILANG host-handler protocol, where the interpreter forwards each `AI` effect to
  World, which makes the call itself. It's cleaner (World sees and can refuse the request before it
  leaves, and replays from its own record), but it's a new AILANG feature, requested upstream
  (§4.0).
- **C:** no AI in actions. An agent calls `Model.Infer` as a separate tool step and the app stays
  offline. That's simplest, but docparse's AI logic would have to be rebuilt outside AILANG.

## §4 Upstream asks (to `sunholo-data/ailang`, with an `ailang messages send` note)

0. **(B, the main ask) An AI host-handler.** A run flag (for example `--ai-host <socket|fd>`) that
   makes every `AI` effect op (`call`, `callJson*`, `callMediaResult`, `step*`, image and speech) a
   request to the host. The request carries the op, the model, the prompt, the options and media as
   (digest, mime, bytes or path in the sandbox). The response, or a typed error, comes back as the
   op's result. There's no provider, key or network inside the interpreter, and capability and
   `@limit` budgets apply as today. World then owns the provider call, the key, the recording and
   the replay. §2 steps 2–4 become World's handler and not trace scraping.

1. **Media-input fixtures:** a fixture kind keyed by sha256(prompt ‖ media digest ‖ mime) for
   `callMediaResult` and friends, so a recorded PDF/image parse replays.
2. **The trace carries a media digest, not the bytes,** for media arguments (or a flag for it), so
   a 20 MB PDF doesn't land in the trace.

## §5 Sequence

| Step | What | Who |
|---|---|---|
| S0 | Upstream: the AI host-handler (§4.0), with World's interface spec and tests | AILANG, requested 2026-11-30 |
| S1 | `Ailang.RunAI` grant + `--run-ai-model`/`--run-ai-key-file` + the run flags; the `appmanifest.ail` law edit | loop |
| S2 | Record and replay from the trace and fixtures (text); `why` children; the face's AI label | loop |
| S3 | docparse AI entries (ailang-parse) | attended or loop |
| S4 | Media replay, after the upstream fixture kind lands | loop |

Sits after row 274 M2 (actions) and row 276 (app mode), and before row 277 (connectors), which
reuses this record-and-replay shape.
