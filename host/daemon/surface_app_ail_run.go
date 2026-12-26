package daemon

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/sunholo-data/ailang-world/host/worldappail"
)

// appAILSearchDirs returns the ordered directories where live app.ail modules
// are resolved before falling back to apps/embed.go:
//  1. d.appsDir (~/.ailang-world/apps — operator overrides)
//  2. <preset.Repo>/apps for each valid installed preset whose checkout contains
//     an apps/ directory (enables zero-restart hot-reload when editing or landing
//     apps/<slug>/app.ail in the workspace repo).
func (d *Daemon) appAILSearchDirs() []string {
	dirs := make([]string, 0, 4)
	if trimmed := strings.TrimSpace(d.appsDir); trimmed != "" {
		dirs = append(dirs, trimmed)
	}
	for _, p := range d.readSurfacePresets() {
		if p.Error != "" || strings.TrimSpace(p.Repo) == "" {
			continue
		}
		cand := filepath.Join(p.Repo, "apps")
		if st, err := os.Stat(cand); err == nil && st.IsDir() {
			dirs = append(dirs, cand)
		}
	}
	return dirs
}

const (
	// SurfaceAppAILRunSchema is the response schema for POST /surface/apps/run-ail.
	SurfaceAppAILRunSchema = "world/surface-app-ail-run/v1"

	maxSurfaceAppAILRunBytes = 64 * 1024 // 64 KiB
)

type surfaceAppAILRunRequest struct {
	App    string         `json:"app"`
	Action string         `json:"action,omitempty"`
	Params map[string]any `json:"params,omitempty"`
}

type surfaceAppAILRunReply struct {
	Schema string               `json:"schema"`
	App    string               `json:"app"`
	Action string               `json:"action"`
	Result worldappail.Response `json:"result"`
}

// handleSurfaceAppAILRun serves POST /surface/apps/run-ail behind approvalRoute.
// It provides one thin generic bridge for any World App (`apps/<slug>/app.ail`)
// to execute its pure planning, chaining, and A2UI card logic live in AILANG
// under `--caps IO` only (zero FS/Net/Env caps) without adding per-app Go handlers.
func (d *Daemon) handleSurfaceAppAILRun(w http.ResponseWriter, r *http.Request, origins []string) {
	setSurfaceInputHeaders(w)
	if r.URL.RawQuery != "" {
		writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", unknownSurfaceKeyMessage)
		return
	}
	origin, fetch, media := r.Header.Values("Origin"), r.Header.Values("Sec-Fetch-Site"), r.Header.Values("Content-Type")
	switch {
	case len(r.Header.Values("Authorization")) != 0 || len(r.Header.Values("Cookie")) != 0:
		writeApprovalRefusal(w, http.StatusForbidden, "Forbidden", "app ail runner does not accept cookies or authorization headers")
		return
	case len(origin) != 1 || !allowedApprovalOrigin(r.Header.Get("Origin"), origins):
		writeApprovalRefusal(w, http.StatusForbidden, "CrossOrigin", crossOriginReason(r.Header.Get("Origin")))
		return
	case len(fetch) > 1 || !sameOriginFetch(r.Header.Get("Sec-Fetch-Site")):
		writeApprovalRefusal(w, http.StatusForbidden, "CrossOrigin", "Sec-Fetch-Site must be same-origin when sent")
		return
	}
	if len(media) != 1 {
		writeApprovalRefusal(w, http.StatusUnsupportedMediaType, "UnsupportedMediaType", "use application/json")
		return
	}
	mediaType, _, err := mime.ParseMediaType(media[0])
	if err != nil || mediaType != "application/json" {
		writeApprovalRefusal(w, http.StatusUnsupportedMediaType, "UnsupportedMediaType", "use application/json")
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxSurfaceAppAILRunBytes)
	bodyBytes, err := io.ReadAll(r.Body)
	if err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			writeApprovalRefusal(w, http.StatusRequestEntityTooLarge, "TooLarge", "request body exceeds 64 KiB limit")
			return
		}
		writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", "failed to read request body")
		return
	}

	dec := json.NewDecoder(bytes.NewReader(bodyBytes))
	dec.DisallowUnknownFields()
	var req surfaceAppAILRunRequest
	if err := dec.Decode(&req); err != nil {
		writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", "invalid JSON request: "+err.Error())
		return
	}
	if err := dec.Decode(&struct{}{}); err != io.EOF {
		writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", "unexpected trailing JSON data")
		return
	}

	slug := strings.ToLower(strings.TrimSpace(req.App))
	if slug == "" {
		writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", "app is required")
		return
	}
	action := strings.TrimSpace(req.Action)
	if action == "" {
		action = "describe"
	}

	bin := d.resolveAssistantAilangBin()
	if bin == "" {
		writeApprovalRefusal(w, http.StatusServiceUnavailable, "AilangUnavailable", "no pinned ailang binary configured")
		return
	}

	res, err := worldappail.RunInDirs(r.Context(), bin, d.appAILSearchDirs(), worldappail.Request{
		App:    slug,
		Action: action,
		Params: req.Params,
	})
	if err != nil {
		if strings.Contains(err.Error(), "invalid app slug") {
			writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", err.Error())
			return
		}
		if strings.Contains(err.Error(), "no app.ail found") {
			writeApprovalRefusal(w, http.StatusNotFound, "NotFound", err.Error())
			return
		}
		writeApprovalRefusal(w, http.StatusBadGateway, "AppRunFailed", err.Error())
		return
	}

	writeApprovalJSON(w, http.StatusOK, surfaceAppAILRunReply{
		Schema: SurfaceAppAILRunSchema,
		App:    slug,
		Action: action,
		Result: res,
	})
}
