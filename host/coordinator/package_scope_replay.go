package coordinator

import (
	"context"
	"fmt"
	"io/fs"
	"strings"

	"github.com/sunholo-data/ailang-world/host/approval"
	"github.com/sunholo-data/ailang-world/host/broker"
	"github.com/sunholo-data/ailang-world/host/hashref"
)

type selectorReplayRequest struct {
	inv   *broker.BoundInvoker
	store Store
}

func (r selectorReplayRequest) Request(ctx context.Context, req broker.EffectRequest, payload []byte) ([]byte, hashref.HashRef, error) {
	return r.inv.ReplayFileSelector(ctx, req, payload, r.store.GetObject)
}

func validateReplayFileTarget(e PlannedEffect, rec broker.EffectRecord) error {
	pkg := broker.IsReservedGrantScope(rec.Scope) && broker.ValidateGrantScope(rec.Effect, rec.Scope) == nil
	if rec.Effect != e.Requirement.Effect || rec.Cost != e.Requirement.Cost ||
		rec.Selector != approval.WorktreeFileScope || !broker.PackageEffectSelectable(rec.Effect, rec.Scope, pkg) ||
		rec.BudgetBefore < 0 || !rec.Allowed && rec.Denial != broker.LabelDeniedBudget {
		return fmt.Errorf("invalid concrete selector tuple or decision")
	}
	// Only a completed child can provide a package-relative path on failure.
	childRefused := pkg && rec.Failure == broker.FailPackageScopeDenied+": child-refused"
	unresolved := !rec.Allowed || rec.Failed && (!pkg ||
		strings.HasPrefix(rec.Failure, broker.FailPackageScopeDenied) && !childRefused)
	if unresolved || rec.Failed && !childRefused && rec.ResolvedRemainder == "" {
		if rec.ResolvedRemainder == "" {
			return nil
		}
		return fmt.Errorf("unresolved selector recorded a remainder")
	}
	fields, _ := objectMembers(e.Payload) // The archived plan has already been parsed.
	path, _ := jsonString(fields["path"])
	if pkg {
		dir := strings.TrimPrefix(rec.Scope, "package:")
		if !broker.PackageSourceContains(dir, path) {
			return fmt.Errorf("selector path is outside recorded package scope")
		}
		path = path[len(dir)+1:]
		if !fs.ValidPath(path) || path == "." || strings.ContainsAny(path, "\\:\x00") {
			return fmt.Errorf("invalid historical package path")
		}
	}
	if path == "" || rec.ResolvedRemainder != path {
		return fmt.Errorf("historical selector remainder mismatch")
	}
	return nil
}
