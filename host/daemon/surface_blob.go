package daemon

import (
	"bytes"
	"context"
	"errors"
	"mime"
	"net/http"
	"net/url"
	"path/filepath"
	"strings"
	"time"

	"github.com/sunholo-data/ailang-world/host/hashref"
	"github.com/sunholo-data/ailang-world/host/surface"
	"github.com/sunholo-data/ailang-world/host/surfacefollow"
	"github.com/sunholo-data/ailang-world/host/surfacepage"
)

const (
	surfaceBlobSchema = "world/surface-blob/v1"
	surfaceBlobCSP    = "default-src 'none'; sandbox"
)

// handleSurfaceBlob serves immutable, read-only bytes for outputs listed on
// the selected state or episode (row 188 N2d, w-world-surface-outputs.md §4).
// Only paths authorized as outputs of that state are served; symlinks,
// submodules, traversal, unlisted paths, and oversized blobs are refused.
func (d *Daemon) handleSurfaceBlob(w http.ResponseWriter, r *http.Request) {
	refuse := func(status int, reason string) {
		d.writeSurfaceJSON(w, r, status, surfaceBlobSchema, surfaceReason{Schema: surfaceBlobSchema, Reason: reason})
	}
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", http.MethodGet+", "+http.MethodHead)
		refuse(http.StatusMethodNotAllowed, "use GET for a committed file blob")
		return
	}
	if len(r.URL.RawQuery) > 4*surfacefollow.MaxPreviewPath {
		refuse(http.StatusBadRequest, "expected one brane, state and file path")
		return
	}
	q, err := url.ParseQuery(r.URL.RawQuery)
	path := q.Get("path")
	side := q.Get("side")
	sideCount := len(q["side"])
	source := q.Get("source")
	sourceCount := len(q["source"])
	download := q.Get("download")
	downloadCount := len(q["download"])
	if err != nil || len(q) != 3+sideCount+sourceCount+downloadCount ||
		sideCount > 1 || (sideCount == 1 && side != "before" && side != "after") ||
		sourceCount > 1 || (sourceCount == 1 && source != "episode-read" && source != "episode-write") ||
		downloadCount > 1 || (downloadCount == 1 && download != "1") ||
		len(q["brane"]) != 1 || len(q["at"]) != 1 || len(q["path"]) != 1 ||
		len(path) == 0 || len(path) > surfacefollow.MaxPreviewPath || strings.ContainsRune(path, 0) {
		refuse(http.StatusBadRequest, "expected one brane, state and file path")
		return
	}
	forceDownload := downloadCount == 1
	if sideCount == 0 {
		side = "after"
	}
	if sourceCount == 1 {
		if side == "before" {
			refuse(http.StatusNotFound, "no prior blob for episode file")
			return
		}
		d.handleSurfaceEpisodeBlob(w, r, q, path, source, forceDownload)
		return
	}
	repo, kind, id, idErr := surface.ParseQualifiedID(q.Get("at"))
	braneRepo, braneKind, lane, braneErr := surface.ParseQualifiedID(q.Get("brane"))
	if idErr != nil || braneErr != nil || repo != braneRepo || kind != "commit" || braneKind != "brane" {
		refuse(http.StatusBadRequest, "expected a commit and brane qualified by the same repository")
		return
	}
	if d.follow == nil {
		refuse(http.StatusNotFound, "no committed file blob for this selection")
		return
	}
	merge, change, ok := findLandedOutput(d.followSnapshot().Envelope, repo, lane, id, path)
	if !ok {
		refuse(http.StatusNotFound, "no committed file blob for this selection")
		return
	}
	for _, src := range d.follow.config.Repos {
		if src.ID != repo {
			continue
		}
		if d.follow.fileReads.Add(1) > 2 {
			d.follow.fileReads.Add(-1)
			refuse(http.StatusServiceUnavailable, "committed file blob is busy")
			return
		}
		defer d.follow.fileReads.Add(-1)
		blob, err := surfacefollow.ReadLandedBlob(r.Context(), src, merge, change, side)
		if err != nil {
			writeSurfaceBlobError(refuse, err)
			return
		}
		writeSurfaceBlob(w, r, blob, forceDownload)
		return
	}
	refuse(http.StatusNotFound, "no committed file blob for this selection")
}

func (d *Daemon) handleSurfaceEpisodeBlob(w http.ResponseWriter, r *http.Request, query url.Values, path, source string, forceDownload bool) {
	refuse := func(status int, reason string) {
		d.writeSurfaceJSON(w, r, status, surfaceBlobSchema, surfaceReason{Schema: surfaceBlobSchema, Reason: reason})
	}
	if d.follow == nil {
		refuse(http.StatusNotFound, "no recorded episode blob for this selection")
		return
	}
	if d.follow.fileReads.Add(1) > 2 {
		d.follow.fileReads.Add(-1)
		refuse(http.StatusServiceUnavailable, "episode file blob is busy")
		return
	}
	defer d.follow.fileReads.Add(-1)
	ctx, cancel := d.readCtx(r)
	defer cancel()
	env := d.followSnapshot().Envelope
	selection, through, err := selectSurfaceEpisode(env, query.Get("brane"), query.Get("at"), time.Now())
	if errors.Is(err, errSurfaceEpisodeAddress) {
		refuse(http.StatusBadRequest, errSurfaceEpisodeAddress.Error())
		return
	}
	if err != nil {
		refuse(http.StatusNotFound, "no recorded episode blob for this selection")
		return
	}
	start := d.readFollowEpisodeStart(ctx, env, selection)
	if start == nil {
		refuse(http.StatusNotFound, "no recorded episode blob for this selection")
		return
	}
	evidence := buildEpisodeFileActivity(ctx, d.intents, d.reads, start.Episode, through)
	rows := evidence.Reads
	if source == "episode-write" {
		rows = evidence.Writes
	}
	for _, row := range rows {
		if row.Path != path {
			continue
		}
		for _, repo := range d.follow.config.Repos {
			if repo.ID == selection.Repo {
				blob, err := d.episodeFileBlob(ctx, env, selection, repo, start.Episode, start.Base.SHA, row, source)
				if err != nil {
					writeSurfaceBlobError(refuse, err)
					return
				}
				writeSurfaceBlob(w, r, blob, forceDownload)
				return
			}
		}
	}
	refuse(http.StatusNotFound, "no recorded episode blob for this selection")
}

func (d *Daemon) episodeFileBlob(ctx context.Context, env surface.FollowIndex, selection surfacepage.FollowStack,
	repo surfacefollow.Repo, episode, base string, row surfaceFileUse, source string) (surfacefollow.Blob, error) {
	ctx, cancel := context.WithTimeout(ctx, surfacefollow.CallTimeout)
	defer cancel()
	if source == "episode-read" {
		digest := d.episodeFileDigest(ctx, episode, row.Path, "read", row.FirstEntry)
		snapshot, baseErr := surfacefollow.ReadCommittedBlob(ctx, repo, base, row.Path, hashref.HashRef{})
		if baseErr == nil && !digest.IsZero() && hashref.SumSHA256(snapshot.Data) == digest {
			return snapshot, nil
		}
		if !digest.IsZero() {
			finish := d.episodeFileFinishCommit(ctx, selection, episode)
			for _, commit := range episodeFileCommitCandidates(env, selection, finish) {
				if commit == base {
					continue
				}
				blob, err := surfacefollow.ReadCommittedBlob(ctx, repo, commit, row.Path, digest)
				if err == nil {
					return blob, nil
				}
				if errors.Is(err, surfacefollow.ErrBlobTooLarge) {
					return surfacefollow.Blob{}, err
				}
			}
		}
		if baseErr == nil {
			return snapshot, nil
		}
		return surfacefollow.Blob{}, baseErr
	}

	finishCommit := d.episodeFileFinishCommit(ctx, selection, episode)
	var digest hashref.HashRef
	if row.Op == "write" {
		digest = d.episodeFileDigest(ctx, episode, row.Path, "write", row.lastEntry)
	}
	if !digest.IsZero() {
		for _, commit := range episodeFileCommitCandidates(env, selection, finishCommit) {
			blob, err := surfacefollow.ReadCommittedBlob(ctx, repo, commit, row.Path, digest)
			if err == nil {
				return blob, nil
			}
			if errors.Is(err, surfacefollow.ErrBlobTooLarge) {
				return surfacefollow.Blob{}, err
			}
		}
	}
	if finishCommit != "" {
		return surfacefollow.ReadCommittedBlob(ctx, repo, finishCommit, row.Path, hashref.HashRef{})
	}
	return surfacefollow.Blob{}, surfacefollow.ErrBlobNotFound
}

func writeSurfaceBlobError(refuse func(int, string), err error) {
	switch {
	case errors.Is(err, surfacefollow.ErrBlobNotFound):
		refuse(http.StatusNotFound, "committed file blob not found")
	case errors.Is(err, surfacefollow.ErrBlobTooLarge):
		refuse(http.StatusRequestEntityTooLarge, "committed file blob exceeds size cap")
	default:
		refuse(http.StatusServiceUnavailable, "committed file blob could not be read")
	}
}

func writeSurfaceBlob(w http.ResponseWriter, r *http.Request, blob surfacefollow.Blob, forceDownload bool) {
	w.Header().Set("Content-Type", blob.ContentType)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Security-Policy", surfaceBlobCSP)
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Referrer-Policy", "no-referrer")
	if forceDownload {
		w.Header().Set("Content-Disposition", `attachment; filename="`+safeBlobFilename(blob.Path)+`"`)
	} else if blob.Inline {
		w.Header().Set("Content-Disposition", "inline")
	} else {
		disp := mime.FormatMediaType("attachment", map[string]string{"filename": safeBlobFilename(blob.Path)})
		if disp == "" {
			disp = "attachment"
		}
		w.Header().Set("Content-Disposition", disp)
	}
	http.ServeContent(w, r, "", time.Time{}, bytes.NewReader(blob.Data))
}

func safeBlobFilename(path string) string {
	base := filepath.Base(strings.ReplaceAll(path, "\\", "/"))
	var b strings.Builder
	for _, r := range base {
		if r < 0x20 || r >= 0x7f || r == '"' || r == '\\' || r == '/' || r == ';' {
			b.WriteByte('_')
			continue
		}
		b.WriteRune(r)
	}
	name := strings.TrimSpace(b.String())
	if name == "" || name == "." || name == ".." {
		return "blob"
	}
	return name
}
