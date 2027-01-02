package daemon

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"mime"
	"net/http"
	"net/url"
	"path/filepath"
	"sort"
	"strings"

	"github.com/sunholo-data/ailang-world/host/approval"
	"github.com/sunholo-data/ailang-world/host/store"
	"github.com/sunholo-data/ailang-world/host/surface"
	"github.com/sunholo-data/ailang-world/host/worktree"
)

// Row 295 M2 (design_docs/planned/w-evidence-backed-approvals.md §4 & §6 M2):
// GET /surface/approval-evidence.json?episode=<id> (and ?brane=<brane>&at=<at>)
// assembles a deterministic, digest-pinned world/approval-evidence/v1 manifest
// over the episode's verified A2UI views, outputs/artifacts, checks, and
// worktree diff summary, sealed with evidence_digest = sha256(canonical_json).

const surfaceApprovalEvidenceCSP = "default-src 'none'; frame-ancestors 'none'"

func evidenceSHA256Hex(raw []byte) string {
	sum := sha256.Sum256(raw)
	return "sha256:" + hex.EncodeToString(sum[:])
}

func evidenceCanonicalDigest(v any) (string, error) {
	raw, err := json.Marshal(v)
	if err != nil {
		return "", err
	}
	return evidenceSHA256Hex(raw), nil
}

func evidenceKindForPath(p string) string {
	switch strings.ToLower(filepath.Ext(p)) {
	case ".png", ".jpg", ".jpeg", ".gif", ".webp", ".svg", ".avif":
		return "image"
	default:
		return "artifact"
	}
}

func evidenceMimeForPath(p string) string {
	ext := strings.ToLower(filepath.Ext(p))
	switch ext {
	case ".md", ".markdown", ".mdx":
		return "text/markdown"
	case ".json":
		return "application/json"
	case ".txt", ".log":
		return "text/plain"
	}
	if m := mime.TypeByExtension(ext); m != "" {
		if semi := strings.IndexByte(m, ';'); semi >= 0 {
			return strings.TrimSpace(m[:semi])
		}
		return m
	}
	return ""
}

func normalizeEvidenceSHA256(raw string) string {
	s := strings.ToLower(strings.TrimSpace(raw))
	if s == "" {
		return ""
	}
	if !strings.HasPrefix(s, "sha256:") {
		s = "sha256:" + s
	}
	if !approval.EvidenceDigestOk(s) {
		return ""
	}
	return s
}

func isVerificationEffect(effect string) bool {
	switch effect {
	case "Workspace.Exec", "Workspace.ExecLong", "Ailang.Check", "Ailang.Test", "Ailang.Verify":
		return true
	default:
		return false
	}
}

func (d *Daemon) resolveEpisodeEvidenceHeadSHA(ctx context.Context, start *store.EpisodeStart, finish *EpisodeFinish) string {
	if finish != nil && strings.TrimSpace(finish.Commit) != "" {
		return strings.TrimSpace(finish.Commit)
	}
	if start != nil && strings.TrimSpace(start.Repo) != "" && strings.TrimSpace(start.Branch) != "" {
		out, err := worktree.Output(ctx, "git", []string{"-C", start.Repo, "rev-parse", "--verify", "refs/heads/" + start.Branch})
		if err == nil {
			if sha := strings.TrimSpace(string(out)); sha != "" {
				return sha
			}
		}
	}
	if start != nil && strings.TrimSpace(start.Base.SHA) != "" {
		return strings.TrimSpace(start.Base.SHA)
	}
	return ""
}

func (d *Daemon) buildApprovalEvidence(ctx context.Context, ep string, start *store.EpisodeStart) (approval.ApprovalEvidenceManifest, bool, error) {
	rep, hasReport, err := d.episodeReport(ctx, ep)
	if err != nil {
		return approval.ApprovalEvidenceManifest{}, false, err
	}
	views, err := d.readEpisodeViews(ctx, ep)
	if err != nil {
		return approval.ApprovalEvidenceManifest{}, false, err
	}
	if start == nil && !hasReport && len(views) == 0 {
		return approval.ApprovalEvidenceManifest{}, false, nil
	}
	if start == nil && rep.Start != nil {
		start = rep.Start
	}

	headSHA := d.resolveEpisodeEvidenceHeadSHA(ctx, start, rep.Finish)
	items := make([]approval.ApprovalEvidenceItem, 0, len(views)+len(rep.Outputs)+len(rep.Effects)+2)

	// 1. Verified A2UI v1.0 views committed to the store.
	viewsSource := "/surface/episode-views.json?episode=" + url.QueryEscape(ep)
	for _, rev := range views {
		dig, err := evidenceCanonicalDigest(rev)
		if err != nil {
			return approval.ApprovalEvidenceManifest{}, false, err
		}
		title := strings.TrimSpace(rev.View.Title)
		if title == "" {
			title = rev.Purpose
		}
		items = append(items, approval.ApprovalEvidenceItem{
			Kind:     "a2ui",
			ID:       "ev-a2ui-" + rev.Purpose,
			Title:    title,
			Source:   viewsSource,
			Digest:   dig,
			Verified: true,
		})
	}

	// 2. Verified declared outputs (images & artifacts) and attached output checks.
	for _, out := range rep.Outputs {
		dig := normalizeEvidenceSHA256(out.SHA256)
		if dig == "" || strings.TrimSpace(out.Path) == "" {
			continue
		}
		kind := evidenceKindForPath(out.Path)
		items = append(items, approval.ApprovalEvidenceItem{
			Kind:     kind,
			ID:       "ev-" + kind + "-" + out.Path,
			Title:    filepath.Base(out.Path),
			Path:     out.Path,
			Mime:     evidenceMimeForPath(out.Path),
			Digest:   dig,
			Verified: true,
		})
		if strings.TrimSpace(out.Check) != "" {
			chkDigest, err := evidenceCanonicalDigest(struct {
				Path   string `json:"path"`
				Check  string `json:"check"`
				Result string `json:"result"`
				SHA256 string `json:"sha256"`
			}{out.Path, out.Check, out.CheckResult, dig})
			if err != nil {
				return approval.ApprovalEvidenceManifest{}, false, err
			}
			status := strings.TrimSpace(out.CheckResult)
			if status == "" {
				status = "recorded"
			}
			items = append(items, approval.ApprovalEvidenceItem{
				Kind:     "check",
				ID:       "ev-chk-output-" + out.Path + "-" + out.Check,
				Title:    out.Check + " (" + out.Path + ")",
				Path:     out.Path,
				Status:   status,
				Digest:   chkDigest,
				Verified: true,
			})
		}
	}

	// 3. Verified execution & language check effects from the episode report.
	for _, eff := range rep.Effects {
		if !isVerificationEffect(eff.Effect) || eff.Count <= 0 {
			continue
		}
		chkDigest, err := evidenceCanonicalDigest(eff)
		if err != nil {
			return approval.ApprovalEvidenceManifest{}, false, err
		}
		status := "recorded"
		switch eff.Decision {
		case "allowed":
			status = "pass"
		case "failed":
			status = "fail"
		default:
			if strings.HasPrefix(eff.Decision, "denied:") {
				status = eff.Decision
			}
		}
		items = append(items, approval.ApprovalEvidenceItem{
			Kind:     "check",
			ID:       fmt.Sprintf("ev-chk-effect-%s-%s", eff.Effect, eff.Decision),
			Title:    fmt.Sprintf("%s (%s ×%d)", eff.Effect, eff.Decision, eff.Count),
			Status:   status,
			Digest:   chkDigest,
			Verified: true,
		})
	}
	if rep.Finish != nil {
		for idx, chk := range rep.Finish.Checks {
			trimmed := strings.TrimSpace(chk)
			if trimmed == "" {
				continue
			}
			chkDigest, err := evidenceCanonicalDigest(struct {
				Index int    `json:"index"`
				Check string `json:"check"`
			}{idx, trimmed})
			if err != nil {
				return approval.ApprovalEvidenceManifest{}, false, err
			}
			items = append(items, approval.ApprovalEvidenceItem{
				Kind:     "check",
				ID:       fmt.Sprintf("ev-chk-finish-%d", idx+1),
				Title:    trimmed,
				Status:   "pass",
				Digest:   chkDigest,
				Verified: true,
			})
		}
	}

	// 4. Verified worktree diff summary over recorded written/produced files.
	type diffFileSummary struct {
		Path       string `json:"path"`
		Kind       string `json:"kind"`
		Count      int    `json:"count"`
		FirstEntry int64  `json:"first_entry"`
	}
	var diffFiles []diffFileSummary
	seenPaths := map[string]struct{}{}
	for _, w := range rep.Writes.Written {
		if w.Path == "" {
			continue
		}
		seenPaths[w.Path] = struct{}{}
		diffFiles = append(diffFiles, diffFileSummary{Path: w.Path, Kind: "written", Count: w.Count, FirstEntry: w.FirstEntry})
	}
	for _, p := range rep.Writes.Produced {
		if p.Path == "" {
			continue
		}
		seenPaths[p.Path] = struct{}{}
		diffFiles = append(diffFiles, diffFileSummary{Path: p.Path, Kind: "produced", Count: p.Count, FirstEntry: p.FirstEntry})
	}
	if len(diffFiles) > 0 {
		sort.Slice(diffFiles, func(i, j int) bool {
			if diffFiles[i].Path != diffFiles[j].Path {
				return diffFiles[i].Path < diffFiles[j].Path
			}
			if diffFiles[i].Kind != diffFiles[j].Kind {
				return diffFiles[i].Kind < diffFiles[j].Kind
			}
			return diffFiles[i].FirstEntry < diffFiles[j].FirstEntry
		})
		diffDigest, err := evidenceCanonicalDigest(diffFiles)
		if err != nil {
			return approval.ApprovalEvidenceManifest{}, false, err
		}
		fileCount := len(seenPaths)
		noun := "files"
		if fileCount == 1 {
			noun = "file"
		}
		items = append(items, approval.ApprovalEvidenceItem{
			Kind:     "diff",
			ID:       "ev-diff-worktree",
			Title:    fmt.Sprintf("Worktree diff (%d %s)", fileCount, noun),
			Files:    fileCount,
			Digest:   diffDigest,
			Verified: true,
		})
	}

	manifest, err := approval.BuildApprovalEvidenceManifest(ep, headSHA, items)
	if err != nil {
		return approval.ApprovalEvidenceManifest{}, false, err
	}
	return manifest, true, nil
}

// handleSurfaceApprovalEvidence serves GET /surface/approval-evidence.json?episode=<ep>
// (and ?brane=<brane>&at=<at>) behind approvalRoute.
func (d *Daemon) handleSurfaceApprovalEvidence(w http.ResponseWriter, r *http.Request, _ []string) {
	w.Header().Set("Content-Security-Policy", surfaceApprovalEvidenceCSP)
	w.Header().Set("Referrer-Policy", "no-referrer")

	refuse := func(status int, reason string) {
		d.writeSurfaceJSON(w, r, status, approval.ApprovalEvidenceSchema, surfaceReason{
			Schema:  approval.ApprovalEvidenceSchema,
			Refused: status >= http.StatusInternalServerError,
			Reason:  reason,
		})
	}
	if len(r.URL.RawQuery) > 2048 {
		refuse(http.StatusBadRequest, "expected episode or brane and state")
		return
	}
	q, err := url.ParseQuery(r.URL.RawQuery)
	if err != nil {
		refuse(http.StatusBadRequest, "expected episode or brane and state")
		return
	}

	ctx, cancel := d.readCtx(r)
	defer cancel()

	var (
		ep    string
		start *store.EpisodeStart
	)
	start, _, _, status, reason := d.resolveSurfaceLiveEpisode(ctx, q)
	if status == http.StatusOK {
		ep = start.Episode
	} else if d.follow == nil && status == http.StatusNotFound && len(q) == 1 && len(q["episode"]) == 1 && surface.EpisodeGrammar.MatchString(q.Get("episode")) {
		ep = q.Get("episode")
		start = nil
	} else {
		refuse(status, reason)
		return
	}

	manifest, found, err := d.buildApprovalEvidence(ctx, ep, start)
	if err != nil {
		if errors.Is(err, errCorruptEpisodeView) {
			refuse(http.StatusServiceUnavailable, "approval evidence views failed validation")
			return
		}
		if timedOut(ctx, err) {
			refuse(http.StatusServiceUnavailable, "approval evidence read timed out")
			return
		}
		d.writeInternalErrorLog(r, err)
		refuse(http.StatusServiceUnavailable, "approval evidence could not be assembled")
		return
	}
	if !found {
		refuse(http.StatusNotFound, "no verified episode for this id")
		return
	}
	d.writeSurfaceJSON(w, r, http.StatusOK, approval.ApprovalEvidenceSchema, manifest)
}
