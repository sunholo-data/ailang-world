package main

// Row 243 V4 S10b M1 (design §4.3 F1 step 3, S10 plan §1.5 premises 2 and 4): the pure parts the
// runner's V3 issuance uses. One canonical finish argv, the V3 CLI's, so a surface finish and the
// same typed command freeze byte-identical cards; and the journal's check receipts as the terminal
// body's check rows. M2 of this sprint, the runner's issuance, is their first caller.

import (
	"errors"

	"github.com/sunholo-data/ailang-world/host/approval"
	"github.com/sunholo-data/ailang-world/host/store"
)

var errOperatorFinishJournalBody = errors.New("finish journal does not match its pinned checks; the PR body cannot be rendered")

// operatorFinishVerbArgv is canonicalFinishArgv's line for an admitted surface finish: the
// flags in fs.Visit's lexical order (--confirm-on-surface, --preset, --ready), never
// approval.OperatorArgv's review order.
func operatorFinishVerbArgv(episode string, o approval.OperatorOptions) []string {
	argv := []string{"ailang-worldd", "episode", "finish", episode}
	if o.ConfirmOnSurface {
		argv = append(argv, "--confirm-on-surface")
	}
	argv = append(argv, "--preset", o.Preset)
	if o.Ready {
		argv = append(argv, "--ready")
	}
	return argv
}

// operatorFinishBodyChecks maps the runner journal's check receipts onto the terminal body's
// rows. The journal must hold one receipt per pinned check, in order and by name. A runner never
// runs an unsandboxed check, so such a pin is refused here as well.
func operatorFinishBodyChecks(journal []store.OperatorFinishCheck, pinned []store.StartCheck) ([]finishCheckResult, error) {
	if len(journal) != len(pinned) {
		return nil, errOperatorFinishJournalBody
	}
	out := make([]finishCheckResult, 0, len(journal))
	for i, receipt := range journal {
		if receipt.Name != pinned[i].Name || pinned[i].Unsandboxed || receipt.Result != "passed" && receipt.Result != "failed" {
			return nil, errOperatorFinishJournalBody
		}
		out = append(out, finishCheckResult{Name: receipt.Name, Passed: receipt.Result == "passed", Entry: receipt.Entry, Ref: receipt.Ref})
	}
	return out, nil
}
