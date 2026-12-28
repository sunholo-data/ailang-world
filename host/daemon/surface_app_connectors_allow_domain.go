package daemon

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/sunholo-data/ailang-world/host/authority"
	"github.com/sunholo-data/ailang-world/host/connector"
	"github.com/sunholo-data/ailang-world/host/store"
)

const (
	// ConnectorAllowDomainPayloadSchema names the canonical Passkey-signed
	// payload authorizing the exact entries added to a connector's
	// allowed_domains.
	ConnectorAllowDomainPayloadSchema = "world/connector-allow-domain/v1"

	maxAllowDomainPostBytes       = 32 * 1024
	maxPreparedAllowDomain        = 64
	preparedAllowDomainTTLSeconds = 300
)

type connectorAllowDomainPayload struct {
	Schema       string   `json:"schema"`
	Connector    string   `json:"connector"`
	Domains      []string `json:"domains"`
	ConfigSHA256 string   `json:"config_sha256"`
	CreatedAt    int64    `json:"created_at"`
	ExpiresAt    int64    `json:"expires_at"`
}

type preparedAllowDomain struct {
	Connector    string
	Domains      []string
	ConfigPath   string
	ConfigSHA256 string
	Payload      []byte
	DigestHex    string
	ChallengeHex string
	CreatedAt    int64
	ExpiresAt    int64
}

type allowDomainChallengeStore struct {
	mu    sync.Mutex
	items map[string]preparedAllowDomain
}

func (s *allowDomainChallengeStore) put(now int64, p preparedAllowDomain) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.items == nil {
		s.items = map[string]preparedAllowDomain{}
	}
	for k, v := range s.items {
		if now >= v.ExpiresAt {
			delete(s.items, k)
		}
	}
	if len(s.items) >= maxPreparedAllowDomain {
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

func (s *allowDomainChallengeStore) take(now int64, challengeHex string) (preparedAllowDomain, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.items == nil {
		return preparedAllowDomain{}, false
	}
	p, ok := s.items[challengeHex]
	if !ok {
		return preparedAllowDomain{}, false
	}
	delete(s.items, challengeHex)
	if now >= p.ExpiresAt {
		return preparedAllowDomain{}, false
	}
	return p, true
}

// allowDomainConfigWrMu serialises edits of connector files.
var allowDomainConfigWrMu sync.Mutex

type surfaceConnectorAllowDomainBody struct {
	V         int             `json:"v"`
	Action    string          `json:"action"`
	Connector string          `json:"connector,omitempty"`
	Domain    string          `json:"domain,omitempty"`
	Wildcard  bool            `json:"wildcard,omitempty"`
	Challenge string          `json:"challenge,omitempty"`
	WebAuthn  json.RawMessage `json:"webauthn,omitempty"`
}

func containsAllowedDomain(domains []string, candidate string) bool {
	want := strings.ToLower(strings.TrimSpace(candidate))
	for _, d := range domains {
		if strings.ToLower(strings.TrimSpace(d)) == want {
			return true
		}
	}
	return false
}

func (d *Daemon) activePasskeyGroups(ctx context.Context) ([]surfaceAllowancePasskeyGroup, error) {
	groups := []surfaceAllowancePasskeyGroup{}
	if d.credentialsPath == "" {
		return groups, nil
	}
	ro, err := store.OpenCredentialsReadOnly(d.credentialsPath)
	if err != nil {
		return nil, err
	}
	defer func() { _ = ro.Close() }()

	active, err := ro.ActivePasskeys(ctx)
	if err != nil {
		if isOlderStore(err) {
			return groups, nil
		}
		return nil, err
	}
	byOrigin := map[string]int{}
	for _, e := range active {
		if e.Passkey.Origin == "" || len(e.Passkey.CredentialID) == 0 {
			continue
		}
		idx, ok := byOrigin[e.Passkey.Origin]
		if !ok {
			idx = len(groups)
			byOrigin[e.Passkey.Origin] = idx
			groups = append(groups, surfaceAllowancePasskeyGroup{
				Origin: e.Passkey.Origin,
				RP:     e.Passkey.RPID,
				Allow:  []string{},
			})
		}
		groups[idx].Allow = append(groups[idx].Allow, base64.RawURLEncoding.EncodeToString(e.Passkey.CredentialID))
	}
	return groups, nil
}

// handleSurfaceAppConnectorAllowDomain serves POST /surface/apps/connectors/allow-domain
// behind approvalRoute. It implements a Passkey-gated two-step ceremony:
//   - action="prepare": validates the candidate domain (with optional wildcard
//     subdomains) with connector.AllowDomainPatterns and returns the exact entries, a single-use WebAuthn challenge + enrolled passkey descriptors.
//   - action="confirm": verifies the WebAuthn assertion via authority.JudgeAssertion,
//     atomically updates allowed_domains in the connector's JSON file (mode 0600)
//     while preserving all other fields, and triggers a zero-restart reload of
//     d.connectors so Surface and active agent sessions accept the domain at once.
func (d *Daemon) handleSurfaceAppConnectorAllowDomain(w http.ResponseWriter, r *http.Request, origins []string) {
	setSurfaceInputHeaders(w)
	if r.URL.RawQuery != "" {
		writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", unknownSurfaceKeyMessage)
		return
	}
	origin, fetch, media := r.Header.Values("Origin"), r.Header.Values("Sec-Fetch-Site"), r.Header.Values("Content-Type")
	switch {
	case len(r.Header.Values("Authorization")) != 0 || len(r.Header.Values("Cookie")) != 0:
		writeApprovalRefusal(w, http.StatusForbidden, "Forbidden", "allow-domain does not accept cookies or authorization headers")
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

	r.Body = http.MaxBytesReader(w, r.Body, maxAllowDomainPostBytes)
	raw, err := io.ReadAll(r.Body)
	if err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			writeApprovalRefusal(w, http.StatusRequestEntityTooLarge, "TooLarge", "request body exceeds 32 KiB limit")
			return
		}
		writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", "failed to read request body")
		return
	}

	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	var body surfaceConnectorAllowDomainBody
	if err := dec.Decode(&body); err != nil {
		writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", "invalid JSON request: "+err.Error())
		return
	}
	if err := dec.Decode(&struct{}{}); err != io.EOF {
		writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", "unexpected trailing JSON data")
		return
	}
	if body.V != 1 {
		writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", fmt.Sprintf("unsupported version v=%d", body.V))
		return
	}

	switch body.Action {
	case "prepare":
		d.handleSurfaceConnectorAllowDomainPrepare(w, r, body)
	case "confirm":
		d.handleSurfaceConnectorAllowDomainConfirm(w, r, body)
	default:
		writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", "action must be prepare or confirm")
	}
}

func (d *Daemon) handleSurfaceConnectorAllowDomainPrepare(w http.ResponseWriter, r *http.Request, body surfaceConnectorAllowDomainBody) {
	connName := strings.ToLower(strings.TrimSpace(body.Connector))
	if connName == "" {
		connName = "browser"
	}
	if !appRunNameRe.MatchString(connName) {
		writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", "invalid connector name")
		return
	}
	cfgPath, cfg, found, err := d.findInstalledSurfaceConnector(connName)
	if err != nil {
		writeApprovalRefusal(w, http.StatusBadGateway, "ConnectorConfigInvalid", sanitizeConnectorLoadError(err, ""))
		return
	}
	if !found || cfg == nil || cfgPath == "" {
		writeApprovalRefusal(w, http.StatusNotFound, "NotFound", fmt.Sprintf("connector %q is not installed", connName))
		return
	}
	if cfg.Name != "browser" && len(cfg.AllowedDomains) == 0 && !cfg.SessionScoped {
		writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", fmt.Sprintf("connector %q does not use allowed_domains", connName))
		return
	}

	patterns, err := connector.AllowDomainPatterns(body.Domain, body.Wildcard)
	if err != nil {
		writeApprovalRefusal(w, http.StatusBadRequest, "InvalidDomain", "invalid domain: "+err.Error())
		return
	}
	var domains []string
	for _, p := range patterns {
		if !containsAllowedDomain(cfg.AllowedDomains, p) {
			domains = append(domains, p)
		}
	}
	if len(domains) == 0 {
		writeApprovalRefusal(w, http.StatusConflict, "AlreadyAllowed", fmt.Sprintf("%s is already allowed for %s", strings.Join(patterns, ", "), connName))
		return
	}

	ctx, cancel := d.readCtx(r)
	defer cancel()
	passkeys, err := d.activePasskeyGroups(ctx)
	if err != nil {
		d.approvalInternal(w, r, err)
		return
	}
	if len(passkeys) == 0 {
		writeApprovalRefusal(w, http.StatusConflict, "NoPasskey", "no Passkey is enrolled; enrol a Passkey to approve adding allowed domains")
		return
	}

	now := d.approveNow()
	expiresAt := now + preparedAllowDomainTTLSeconds
	payloadObj := connectorAllowDomainPayload{
		Schema:       ConnectorAllowDomainPayloadSchema,
		Connector:    cfg.Name,
		Domains:      domains,
		ConfigSHA256: cfg.Digest,
		CreatedAt:    now,
		ExpiresAt:    expiresAt,
	}
	payloadBytes, err := json.Marshal(payloadObj)
	if err != nil {
		d.approvalInternal(w, r, err)
		return
	}
	digest := sha256.Sum256(payloadBytes)
	var chal [32]byte
	if _, err := rand.Read(chal[:]); err != nil {
		d.approvalInternal(w, r, err)
		return
	}

	prep := preparedAllowDomain{
		Connector:    cfg.Name,
		Domains:      domains,
		ConfigPath:   cfgPath,
		ConfigSHA256: cfg.Digest,
		Payload:      payloadBytes,
		DigestHex:    hex.EncodeToString(digest[:]),
		ChallengeHex: hex.EncodeToString(chal[:]),
		CreatedAt:    now,
		ExpiresAt:    expiresAt,
	}
	d.allowDomainPrepared.put(now, prep)

	writeApprovalJSON(w, http.StatusOK, map[string]any{
		"v":               1,
		"connector":       prep.Connector,
		"domains":         prep.Domains,
		"config_sha256":   prep.ConfigSHA256,
		"digest":          prep.DigestHex,
		"challenge":       prep.ChallengeHex,
		"created_at":      prep.CreatedAt,
		"expires_at":      prep.ExpiresAt,
		"allowed_domains": append([]string(nil), cfg.AllowedDomains...),
		"passkeys":        passkeys,
	})
}

func (d *Daemon) handleSurfaceConnectorAllowDomainConfirm(w http.ResponseWriter, r *http.Request, body surfaceConnectorAllowDomainBody) {
	if len(body.Challenge) != 64 || len(body.WebAuthn) == 0 {
		writeApprovalRefusal(w, http.StatusBadRequest, "BadRequest", "confirm requires a 64-hex challenge and webauthn assertion")
		return
	}
	now := d.approveNow()
	prep, ok := d.allowDomainPrepared.take(now, body.Challenge)
	if !ok {
		writeApprovalRefusal(w, http.StatusConflict, "Conflict", "prepared allow-domain challenge expired or unknown; try again")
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
		EpisodeID: "connector:" + prep.Connector,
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
		writeApprovalRefusal(w, http.StatusUnprocessableEntity, "NotApproved", "passkey assertion does not approve domain update: "+err.Error())
		return
	}

	updatedCfg, err := appendConnectorAllowedDomainAtomic(prep.ConfigPath, prep.ConfigSHA256, prep.Domains)
	if err != nil {
		if errors.Is(err, errConnectorConfigChanged) {
			writeApprovalRefusal(w, http.StatusConflict, "ConfigChanged", "connector config changed before confirmation; retry allow-domain")
			return
		}
		d.approvalInternal(w, r, err)
		return
	}

	// Zero-restart reload into live daemonConnectors + active episode gateways.
	if d.connectors != nil {
		d.connectors.Reload()
	}

	writeApprovalJSON(w, http.StatusOK, map[string]any{
		"v":               1,
		"ok":              true,
		"connector":       updatedCfg.Name,
		"domains":         prep.Domains,
		"allowed_domains": append([]string(nil), updatedCfg.AllowedDomains...),
		"digest":          updatedCfg.Digest,
		"approved_by":     signed.ApprovedBy(),
	})
}

var errConnectorConfigChanged = errors.New("connector config digest changed")

func appendConnectorAllowedDomainAtomic(cfgPath, expectedDigest string, patterns []string) (*connector.Config, error) {
	allowDomainConfigWrMu.Lock()
	defer allowDomainConfigWrMu.Unlock()

	raw, err := os.ReadFile(cfgPath)
	if err != nil {
		return nil, fmt.Errorf("read connector config: %w", err)
	}
	curCfg, err := connector.ParseConfig(raw)
	if err != nil {
		return nil, fmt.Errorf("parse connector config: %w", err)
	}
	if expectedDigest != "" && curCfg.Digest != expectedDigest {
		return nil, errConnectorConfigChanged
	}

	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		return nil, fmt.Errorf("decode connector JSON: %w", err)
	}
	nextDomains := append([]string(nil), curCfg.AllowedDomains...)
	for _, p := range patterns {
		if !containsAllowedDomain(nextDomains, p) {
			nextDomains = append(nextDomains, p)
		}
	}
	doc["allowed_domains"] = nextDomains

	updatedBytes, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("encode updated connector JSON: %w", err)
	}
	updatedBytes = append(updatedBytes, '\n')

	updatedCfg, err := connector.ParseConfig(updatedBytes)
	if err != nil {
		return nil, fmt.Errorf("validate updated connector config: %w", err)
	}

	dir := filepath.Dir(cfgPath)
	tmp, err := os.CreateTemp(dir, ".connector-allow-*.tmp")
	if err != nil {
		return nil, fmt.Errorf("create temp connector config: %w", err)
	}
	tmpPath := tmp.Name()
	cleanupTmp := func() {
		_ = tmp.Close()
		_ = os.Remove(tmpPath)
	}
	if err := tmp.Chmod(0o600); err != nil {
		cleanupTmp()
		return nil, fmt.Errorf("chmod temp connector config: %w", err)
	}
	if _, err := tmp.Write(updatedBytes); err != nil {
		cleanupTmp()
		return nil, fmt.Errorf("write temp connector config: %w", err)
	}
	if err := tmp.Sync(); err != nil {
		cleanupTmp()
		return nil, fmt.Errorf("sync temp connector config: %w", err)
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmpPath)
		return nil, fmt.Errorf("close temp connector config: %w", err)
	}
	if err := os.Rename(tmpPath, cfgPath); err != nil {
		_ = os.Remove(tmpPath)
		return nil, fmt.Errorf("replace connector config: %w", err)
	}
	return updatedCfg, nil
}
