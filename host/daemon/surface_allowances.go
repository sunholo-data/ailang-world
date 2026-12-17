package daemon

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/sunholo-data/ailang-world/host/approval"
	"github.com/sunholo-data/ailang-world/host/authority"
	"github.com/sunholo-data/ailang-world/host/store"
)

const (
	surfaceAllowancesSchema       = "world/surface-allowances/v1"
	maxAllowancePostBytes         = 32 * 1024
	maxPreparedAllowances         = 64
	preparedAllowanceTTLSeconds   = 300
)

var safePresetNameRe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,63}$`)

type preparedAllowance struct {
	PresetName     string
	PresetSHA256   string
	ProfileProject string
	ProfileDigest  string
	Payload        []byte
	DigestHex      string
	ChallengeHex   string
	MaxPerDay      int
	ValidDays      int
	TTLS           int64
	CreatedAt      int64
	ExpiresAt      int64
	PrepareExpiry  int64
	Repo           string
	Grants         []string
}

type allowanceChallengeStore struct {
	mu    sync.Mutex
	items map[string]preparedAllowance
}

func (s *allowanceChallengeStore) put(now int64, p preparedAllowance) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.items == nil {
		s.items = map[string]preparedAllowance{}
	}
	for k, v := range s.items {
		if now >= v.PrepareExpiry {
			delete(s.items, k)
		}
	}
	if len(s.items) >= maxPreparedAllowances {
		var oldestKey string
		var oldestAt int64
		for k, v := range s.items {
			if oldestKey == "" || v.CreatedAt < oldestAt {
				oldestKey, oldestAt = k, v.CreatedAt
			}
		}
		if oldestKey != "" {
			delete(s.items, oldestKey)
		}
	}
	s.items[p.ChallengeHex] = p
}

func (s *allowanceChallengeStore) take(now int64, challengeHex string) (preparedAllowance, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.items == nil {
		return preparedAllowance{}, false
	}
	p, ok := s.items[challengeHex]
	if !ok {
		return preparedAllowance{}, false
	}
	delete(s.items, challengeHex)
	if now >= p.PrepareExpiry {
		return preparedAllowance{}, false
	}
	return p, true
}

type surfaceAllowanceItem struct {
	AllowanceID    string   `json:"allowance_id"`
	PresetName     string   `json:"preset_name"`
	PresetSHA256   string   `json:"preset_sha256"`
	ProfileProject string   `json:"profile_project,omitempty"`
	ProfileDigest  string   `json:"profile_digest,omitempty"`
	Repo           string   `json:"repo,omitempty"`
	Grants         []string `json:"grants"`
	MaxPerDay      int      `json:"max_per_day"`
	DrawsToday     int      `json:"draws_today"`
	TTLS           int64    `json:"ttl_s"`
	ApprovedAt     int64    `json:"approved_at"`
	ExpiresAt      int64    `json:"expires_at"`
	ApprovedBy     string   `json:"approved_by"`
	Stale          bool     `json:"stale,omitempty"`
	StaleReason    string   `json:"stale_reason,omitempty"`
}

func surfaceDirExists(path string) bool {
	if path == "" {
		return false
	}
	fi, err := os.Stat(path)
	return err == nil && fi.IsDir()
}

func (d *Daemon) checkSurfaceAllowanceStale(row store.StandingAllowanceRow, activeProfiles map[string]surfaceProfileEntry, presetsDirOK, profilesDirOK bool) (bool, string) {
	var reasons []string
	var presetProfile string

	if presetsDirOK {
		presetPath := filepath.Join(d.presetsDir, row.PresetName+".json")
		raw, err := os.ReadFile(presetPath)
		if err != nil {
			if errors.Is(err, os.ErrNotExist) {
				reasons = append(reasons, "preset missing")
			} else {
				reasons = append(reasons, "preset unreadable")
			}
		} else {
			sum := sha256.Sum256(raw)
			if hex.EncodeToString(sum[:]) != row.PresetSHA256 {
				reasons = append(reasons, "preset changed")
			}
			var doc struct {
				Profile string `json:"profile"`
			}
			if json.Unmarshal(raw, &doc) == nil {
				presetProfile = doc.Profile
			}
		}
	}

	targetProfile := row.ProfileProject
	if targetProfile == "" {
		targetProfile = presetProfile
	}
	if targetProfile != "" && (profilesDirOK || len(activeProfiles) > 0) {
		pr, ok := activeProfiles[targetProfile]
		if !ok {
			reasons = append(reasons, "exec profile missing")
		} else if pr.Error != "" {
			reasons = append(reasons, "exec profile invalid")
		} else if pr.Digest != row.ProfileDigest || row.ProfileProject == "" {
			reasons = append(reasons, "exec profile changed")
		}
	}

	if len(reasons) == 0 {
		return false, ""
	}
	return true, strings.Join(reasons, ", ")
}

type surfaceAllowancePasskeyGroup struct {
	Origin string   `json:"origin"`
	RP     string   `json:"rp"`
	Allow  []string `json:"allow"`
}

type surfaceAllowancesResponse struct {
	Schema     string                         `json:"schema"`
	Now        int64                          `json:"now"`
	Day        string                         `json:"day"`
	Allowances []surfaceAllowanceItem         `json:"allowances"`
	Passkeys   []surfaceAllowancePasskeyGroup `json:"passkeys"`
}

func (d *Daemon) openAllowanceWriter() (*store.Credentials, error) {
	return store.OpenCredentials(d.credentialsPath)
}

// handleSurfaceAllowances serves GET /surface/allowances.json behind approvalRoute.
func (d *Daemon) handleSurfaceAllowances(w http.ResponseWriter, r *http.Request, _ []string) {
	if r.URL.RawQuery != "" {
		writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", unknownSurfaceKeyMessage)
		return
	}
	now := d.approveNow()
	day := time.Unix(now, 0).UTC().Format("2006-01-02")
	resp := surfaceAllowancesResponse{
		Schema:     surfaceAllowancesSchema,
		Now:        now,
		Day:        day,
		Allowances: []surfaceAllowanceItem{},
		Passkeys:   []surfaceAllowancePasskeyGroup{},
	}
	ctx, cancel := d.readCtx(r)
	defer cancel()
	ro, err := store.OpenCredentialsReadOnly(d.credentialsPath)
	if err != nil {
		d.approvalInternal(w, r, err)
		return
	}
	defer func() { _ = ro.Close() }()

	rows, err := ro.ListAllowances(ctx, false)
	if err != nil && !isOlderStore(err) {
		d.approvalInternal(w, r, err)
		return
	}
	var activeProfiles map[string]surfaceProfileEntry
	presetsDirOK := surfaceDirExists(d.presetsDir)
	profilesDirOK := surfaceDirExists(d.execProfilesDir)
	if len(rows) > 0 {
		profiles := d.readSurfaceProfiles()
		activeProfiles = make(map[string]surfaceProfileEntry, len(profiles))
		for _, pr := range profiles {
			if pr.State == "active" {
				activeProfiles[pr.Project] = pr
			}
		}
	}
	for _, row := range rows {
		if now >= row.ExpiresAt {
			continue
		}
		draws, _ := ro.CountAllowanceDraws(ctx, row.AllowanceID, day)
		stale, staleReason := d.checkSurfaceAllowanceStale(row, activeProfiles, presetsDirOK, profilesDirOK)
		item := surfaceAllowanceItem{
			AllowanceID:    row.AllowanceID,
			PresetName:     row.PresetName,
			PresetSHA256:   row.PresetSHA256,
			ProfileProject: row.ProfileProject,
			ProfileDigest:  row.ProfileDigest,
			Grants:         []string{},
			MaxPerDay:      row.MaxPerDay,
			DrawsToday:     draws,
			TTLS:           row.TTLS,
			ApprovedAt:     row.ApprovedAt,
			ExpiresAt:      row.ExpiresAt,
			ApprovedBy:     row.ApprovedBy,
			Stale:          stale,
			StaleReason:    staleReason,
		}
		var al approval.StandingAllowance
		if json.Unmarshal(row.Payload, &al) == nil {
			if len(al.Repos) > 0 {
				item.Repo = al.Repos[0]
			}
			for _, g := range al.Grants {
				item.Grants = append(item.Grants, fmt.Sprintf("%s=%s:%d", g.Effect, g.Scope, g.Budget))
			}
		}
		resp.Allowances = append(resp.Allowances, item)
	}

	active, err := ro.ActivePasskeys(ctx)
	if err != nil && !isOlderStore(err) {
		d.approvalInternal(w, r, err)
		return
	}
	byOrigin := map[string]int{}
	for _, e := range active {
		i, ok := byOrigin[e.Passkey.Origin]
		if !ok {
			i = len(resp.Passkeys)
			byOrigin[e.Passkey.Origin] = i
			resp.Passkeys = append(resp.Passkeys, surfaceAllowancePasskeyGroup{
				Origin: e.Passkey.Origin,
				RP:     e.Passkey.RPID,
				Allow:  []string{},
			})
		}
		resp.Passkeys[i].Allow = append(resp.Passkeys[i].Allow, base64.RawURLEncoding.EncodeToString(e.Passkey.CredentialID))
	}
	writeApprovalJSON(w, http.StatusOK, resp)
}

type surfaceAllowancePostBody struct {
	V         int             `json:"v"`
	Action    string          `json:"action"`
	Preset    string          `json:"preset,omitempty"`
	MaxPerDay int             `json:"max_per_day,omitempty"`
	ValidDays int             `json:"valid_days,omitempty"`
	Challenge string          `json:"challenge,omitempty"`
	WebAuthn  json.RawMessage `json:"webauthn,omitempty"`
	ID        string          `json:"id,omitempty"`
	Reason    string          `json:"reason,omitempty"`
}

// handleSurfaceAllowancesPost serves POST /surface/allowances behind approvalRoute.
// Actions:
//   - "prepare": builds a canonical StandingAllowance for a preset and returns a single-use challenge.
//   - "grant": verifies a WebAuthn passkey assertion over the prepared challenge and inserts the allowance.
//   - "revoke": fail-safe one-click revocation of an active allowance.
func (d *Daemon) handleSurfaceAllowancesPost(w http.ResponseWriter, r *http.Request, o []string) {
	if origin := r.Header.Get("Origin"); !allowedApprovalOrigin(origin, o) {
		writeApprovalRefusal(w, http.StatusForbidden, "CrossOrigin", crossOriginReason(origin))
		return
	}
	if !sameOriginFetch(r.Header.Get("Sec-Fetch-Site")) {
		writeApprovalRefusal(w, http.StatusForbidden, "CrossOrigin", "Sec-Fetch-Site is not same-origin")
		return
	}
	if !jsonMediaType(r.Header.Get("Content-Type")) {
		writeApprovalRefusal(w, http.StatusUnsupportedMediaType, "UnsupportedMediaType", "the body must be application/json")
		return
	}
	raw, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxAllowancePostBytes))
	if err != nil {
		writeApprovalRefusal(w, http.StatusRequestEntityTooLarge, "TooLarge", fmt.Sprintf("the body is over %d bytes", maxAllowancePostBytes))
		return
	}
	dec := json.NewDecoder(strings.NewReader(string(raw)))
	dec.DisallowUnknownFields()
	var body surfaceAllowancePostBody
	if err := dec.Decode(&body); err != nil {
		writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", "invalid JSON body: "+err.Error())
		return
	}
	if body.V != 1 {
		writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", fmt.Sprintf("unsupported version v=%d", body.V))
		return
	}
	switch body.Action {
	case "prepare":
		d.handleSurfaceAllowancePrepare(w, r, body)
	case "grant":
		d.handleSurfaceAllowanceGrant(w, r, body)
	case "revoke":
		d.handleSurfaceAllowanceRevoke(w, r, body)
	default:
		writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", "action must be prepare, grant, or revoke")
	}
}

func (d *Daemon) handleSurfaceAllowancePrepare(w http.ResponseWriter, r *http.Request, body surfaceAllowancePostBody) {
	if !safePresetNameRe.MatchString(body.Preset) {
		writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", "invalid preset name")
		return
	}
	if d.presetsDir == "" {
		writeApprovalRefusal(w, http.StatusConflict, "NoPresets", "presets directory is not configured")
		return
	}
	presetPath := filepath.Join(d.presetsDir, body.Preset+".json")
	raw, err := os.ReadFile(presetPath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			writeApprovalRefusal(w, http.StatusNotFound, "NotFound", "preset "+body.Preset+" not found")
			return
		}
		d.approvalInternal(w, r, err)
		return
	}
	var doc struct {
		Name    string           `json:"name"`
		Repo    string           `json:"repo"`
		Profile string           `json:"profile"`
		TTLS    int64            `json:"ttl_s"`
		Grants  []approval.Grant `json:"grants"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", "preset JSON is malformed: "+err.Error())
		return
	}
	if doc.Repo == "" || len(doc.Grants) == 0 {
		writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", "preset must declare repo and grants")
		return
	}
	ttl := doc.TTLS
	if ttl <= 0 {
		ttl = 3600
	}
	if ttl > approval.AllowanceMaxTTLSeconds {
		writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", fmt.Sprintf("preset ttl_s %d exceeds ceiling %d", ttl, approval.AllowanceMaxTTLSeconds))
		return
	}
	maxPerDay := body.MaxPerDay
	if maxPerDay <= 0 {
		maxPerDay = approval.AllowanceMaxPerDay
	}
	if maxPerDay > approval.AllowanceMaxPerDay {
		writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", fmt.Sprintf("max_per_day %d exceeds ceiling %d", maxPerDay, approval.AllowanceMaxPerDay))
		return
	}
	validDays := body.ValidDays
	if validDays <= 0 {
		validDays = approval.AllowanceMaxValidDays
	}
	if validDays > approval.AllowanceMaxValidDays {
		writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", fmt.Sprintf("valid_days %d exceeds ceiling %d", validDays, approval.AllowanceMaxValidDays))
		return
	}

	var profileDigest string
	if doc.Profile != "" {
		for _, pr := range d.readSurfaceProfiles() {
			if pr.State == "active" && pr.Project == doc.Profile && pr.Digest != "" {
				profileDigest = pr.Digest
				break
			}
		}
		if profileDigest == "" {
			writeApprovalRefusal(w, http.StatusConflict, "ProfileMissing", "exec profile "+doc.Profile+" is not active on this daemon")
			return
		}
	}

	presetSum := sha256.Sum256(raw)
	presetHex := hex.EncodeToString(presetSum[:])
	wsRoot := d.cfg.WorkspaceRoot
	if wsRoot == "" {
		wsRoot = filepath.Dir(d.cfg.DBPath)
	}
	al := approval.StandingAllowance{
		Schema:             approval.AllowanceSchema,
		PresetName:         body.Preset,
		PresetSHA256:       presetHex,
		Profile:            approval.ProfileRef{Project: doc.Profile, Digest: profileDigest},
		Repos:              []string{filepath.Clean(doc.Repo)},
		Grants:             doc.Grants,
		TTLSeconds:         ttl,
		MaxPerDay:          maxPerDay,
		ValidDays:          validDays,
		WorldDB:            filepath.Clean(d.cfg.DBPath),
		CredentialsDB:      filepath.Clean(d.credentialsPath),
		WorkspaceRoot:      filepath.Clean(wsRoot),
		ExcludeMissionLoop: true,
	}
	payload, err := approval.CanonicalAllowance(al)
	if err != nil {
		writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", err.Error())
		return
	}
	digest, err := approval.AllowanceDigest(al)
	if err != nil {
		writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", err.Error())
		return
	}
	chalBytes := make([]byte, 32)
	if _, err := rand.Read(chalBytes); err != nil {
		d.approvalInternal(w, r, err)
		return
	}
	now := d.approveNow()
	expiresAt := now + int64(validDays)*86400
	grantStrs := make([]string, len(doc.Grants))
	for i, g := range doc.Grants {
		grantStrs[i] = fmt.Sprintf("%s=%s:%d", g.Effect, g.Scope, g.Budget)
	}
	prep := preparedAllowance{
		PresetName:     body.Preset,
		PresetSHA256:   presetHex,
		ProfileProject: doc.Profile,
		ProfileDigest:  profileDigest,
		Payload:        payload,
		DigestHex:      hex.EncodeToString(digest[:]),
		ChallengeHex:   hex.EncodeToString(chalBytes),
		MaxPerDay:      maxPerDay,
		ValidDays:      validDays,
		TTLS:           ttl,
		CreatedAt:      now,
		ExpiresAt:      expiresAt,
		PrepareExpiry:  now + preparedAllowanceTTLSeconds,
		Repo:           filepath.Clean(doc.Repo),
		Grants:         grantStrs,
	}
	d.allowanceChallenges.put(now, prep)
	writeApprovalJSON(w, http.StatusOK, map[string]any{
		"v":              1,
		"preset":         prep.PresetName,
		"preset_sha256":  "sha256:" + prep.PresetSHA256,
		"digest":         prep.DigestHex,
		"challenge":      prep.ChallengeHex,
		"expires_at":     prep.ExpiresAt,
		"max_per_day":    prep.MaxPerDay,
		"valid_days":     prep.ValidDays,
		"ttl_s":          prep.TTLS,
		"repo":           prep.Repo,
		"profile":        prep.ProfileProject,
		"profile_digest": prep.ProfileDigest,
		"grants":         prep.Grants,
	})
}

func (d *Daemon) handleSurfaceAllowanceGrant(w http.ResponseWriter, r *http.Request, body surfaceAllowancePostBody) {
	if len(body.Challenge) != 64 || len(body.WebAuthn) == 0 {
		writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", "grant requires a 64-hex challenge and webauthn assertion")
		return
	}
	now := d.approveNow()
	prep, ok := d.allowanceChallenges.take(now, body.Challenge)
	if !ok {
		writeApprovalRefusal(w, http.StatusConflict, "Conflict", "prepared allowance challenge expired or unknown; try again")
		return
	}
	ctx, cancel := d.readCtx(r)
	defer cancel()
	ro, err := store.OpenCredentialsReadOnly(d.credentialsPath)
	if err != nil {
		d.approvalInternal(w, r, err)
		return
	}
	defer func() { _ = ro.Close() }()

	syntheticRow := store.MintRequestRow{
		RequestID: "mr-0000000000000000",
		Request:   prep.Payload,
		Digest:    prep.DigestHex,
		Challenge: prep.ChallengeHex,
		EpisodeID: prep.PresetName,
		CreatedAt: prep.CreatedAt,
		ExpiresAt: prep.ExpiresAt,
	}
	signed, err := authority.JudgeAssertion(ctx, ro, syntheticRow, []byte(body.WebAuthn), now)
	if err != nil {
		var je *authority.JudgeError
		if errors.As(err, &je) && je.Step == authority.JudgeStepStore {
			d.approvalStoreError(w, r, err)
			return
		}
		writeApprovalRefusal(w, http.StatusUnprocessableEntity, "NotApproved", "passkey assertion does not approve allowance: "+err.Error())
		return
	}

	idBytes := make([]byte, 8)
	if _, err := rand.Read(idBytes); err != nil {
		d.approvalInternal(w, r, err)
		return
	}
	allowanceID := "sa-" + hex.EncodeToString(idBytes)

	wr, err := d.openAllowanceWriter()
	if err != nil {
		d.approvalStoreError(w, r, err)
		return
	}
	err = wr.GrantAllowance(ctx, store.StandingAllowanceRow{
		AllowanceID:    allowanceID,
		PresetName:     prep.PresetName,
		PresetSHA256:   prep.PresetSHA256,
		ProfileProject: prep.ProfileProject,
		ProfileDigest:  prep.ProfileDigest,
		Payload:        prep.Payload,
		Digest:         prep.DigestHex,
		Challenge:      prep.ChallengeHex,
		MaxPerDay:      prep.MaxPerDay,
		TTLS:           prep.TTLS,
		ApprovedAt:     now,
		ExpiresAt:      prep.ExpiresAt,
		ApprovedBy:     signed.ApprovedBy(),
		Artifact:       []byte(body.WebAuthn),
	})
	_ = wr.Close()
	if err != nil {
		if errors.Is(err, store.ErrAllowanceExists) {
			writeApprovalRefusal(w, http.StatusConflict, "Conflict", "an active standing allowance already exists for preset "+prep.PresetName+"; revoke it first")
			return
		}
		d.approvalStoreError(w, r, err)
		return
	}
	writeApprovalJSON(w, http.StatusOK, map[string]any{
		"v":            1,
		"allowance_id": allowanceID,
		"preset_name":  prep.PresetName,
		"approved_by":  signed.ApprovedBy(),
		"expires_at":   prep.ExpiresAt,
	})
}

func (d *Daemon) handleSurfaceAllowanceRevoke(w http.ResponseWriter, r *http.Request, body surfaceAllowancePostBody) {
	target := strings.TrimSpace(body.ID)
	if target == "" {
		writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", "revoke requires id (allowance_id or preset name)")
		return
	}
	reason := strings.TrimSpace(body.Reason)
	if reason == "" {
		reason = "revoked from surface"
	}
	ctx, cancel := d.readCtx(r)
	defer cancel()
	wr, err := d.openAllowanceWriter()
	if err != nil {
		d.approvalStoreError(w, r, err)
		return
	}
	row, err := wr.RevokeAllowance(ctx, target, d.approveNow(), "surface", reason)
	_ = wr.Close()
	if err != nil {
		switch {
		case errors.Is(err, store.ErrAllowanceNotFound):
			writeApprovalRefusal(w, http.StatusNotFound, "NotFound", "standing allowance not found: "+target)
		case errors.Is(err, store.ErrAllowanceRevoked):
			writeApprovalRefusal(w, http.StatusConflict, "Conflict", "standing allowance already revoked: "+target)
		default:
			d.approvalStoreError(w, r, err)
		}
		return
	}
	writeApprovalJSON(w, http.StatusOK, map[string]any{
		"v":            1,
		"revoked":      true,
		"allowance_id": row.AllowanceID,
		"preset_name":  row.PresetName,
	})
}
