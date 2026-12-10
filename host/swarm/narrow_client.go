package swarm

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strings"
	"time"
)

// Default per-worker budgets carved from the parent session when not overridden
// in WorkerSpec.BudgetOverrides.
const (
	DefaultWriteBudget int64 = 50
	DefaultReadBudget  int64 = 200

	maxNarrowResponseBytes = 256 * 1024
)

// NarrowGrantSpec mirrors host/approval.NarrowGrantSpec on the
// POST /v1/session/narrow wire format.
type NarrowGrantSpec struct {
	Effect string `json:"effect"`
	Scope  string `json:"scope"`
	Budget int64  `json:"budget"`
}

// NarrowRequest describes a worker token narrowing request to World's M3
// session/narrow endpoint.
type NarrowRequest struct {
	WorldURL        string
	ParentToken     string
	PackageDir      string
	BudgetOverrides map[string]int64
	TTLSeconds      int64
}

// NarrowedChild holds the minted child bearer credential and metadata returned
// by POST /v1/session/narrow.
type NarrowedChild struct {
	Episode            string
	ParentCredentialID string
	ChildCredentialID  string
	Token              string
	PackageDir         string
	ExpiresAt          int64
	EventRef           string
}

// RevokeRequest describes a child revocation request to World's M3
// POST /v1/session/revoke-child endpoint.
type RevokeRequest struct {
	WorldURL          string
	ParentToken       string
	ChildCredentialID string
	Reclaim           bool
}

// Narrower abstracts World's M3 session narrowing and child revocation APIs.
type Narrower interface {
	Narrow(ctx context.Context, req NarrowRequest) (NarrowedChild, error)
	Revoke(ctx context.Context, req RevokeRequest) error
}

// BuildNarrowGrants constructs the deterministic grant list for a worker bound
// to package:<packageDir> write confinement plus worktree read access and any
// additional budget overrides.
func BuildNarrowGrants(packageDir string, overrides map[string]int64) []NarrowGrantSpec {
	writeBudget := DefaultWriteBudget
	if b, ok := overrides["Workspace.Write"]; ok && b > 0 {
		writeBudget = b
	}
	readBudget := DefaultReadBudget
	if b, ok := overrides["Workspace.Read"]; ok && b > 0 {
		readBudget = b
	}

	grants := []NarrowGrantSpec{
		{Effect: "Workspace.Write", Scope: "package:" + packageDir, Budget: writeBudget},
		{Effect: "Workspace.Read", Scope: "worktree", Budget: readBudget},
	}

	if len(overrides) > 0 {
		extras := make([]string, 0, len(overrides))
		for eff := range overrides {
			if eff == "Workspace.Write" || eff == "Workspace.Read" {
				continue
			}
			extras = append(extras, eff)
		}
		sort.Strings(extras)
		for _, eff := range extras {
			if b := overrides[eff]; b > 0 {
				grants = append(grants, NarrowGrantSpec{
					Effect: eff,
					Scope:  "worktree",
					Budget: b,
				})
			}
		}
	}
	return grants
}

// HTTPNarrower implements Narrower against a World daemon's HTTP endpoints:
// POST /v1/session/narrow and POST /v1/session/revoke-child.
type HTTPNarrower struct {
	Client *http.Client
}

type wireSessionNarrowRequest struct {
	Grants     []NarrowGrantSpec `json:"grants"`
	TTLSeconds int64             `json:"ttl_seconds,omitempty"`
}

type wireSessionNarrowResponse struct {
	Episode            string `json:"episode"`
	ParentCredentialID string `json:"parent_credential_id"`
	ChildCredentialID  string `json:"child_credential_id"`
	Token              string `json:"token"`
	PackageDir         string `json:"package_dir,omitempty"`
	ExpiresAt          int64  `json:"expires_at"`
	EventRef           string `json:"event_ref"`
}

type wireSessionRevokeChildRequest struct {
	ChildCredentialID string `json:"child_credential_id"`
	Reclaim           *bool  `json:"reclaim,omitempty"`
}

// Narrow calls POST /v1/session/narrow to mint a narrowed child token confined
// to package:<req.PackageDir>.
func (h *HTTPNarrower) Narrow(ctx context.Context, req NarrowRequest) (NarrowedChild, error) {
	if strings.TrimSpace(req.ParentToken) == "" {
		return NarrowedChild{}, errors.New("swarm: parent token is required for session narrow")
	}
	normDir, err := NormalizePackageDir(req.PackageDir)
	if err != nil {
		return NarrowedChild{}, fmt.Errorf("swarm: narrow: %w", err)
	}

	payload := wireSessionNarrowRequest{
		Grants:     BuildNarrowGrants(normDir, req.BudgetOverrides),
		TTLSeconds: req.TTLSeconds,
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return NarrowedChild{}, fmt.Errorf("swarm: marshal narrow request: %w", err)
	}

	endpoint := normalizeWorldURL(req.WorldURL) + "/v1/session/narrow"
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return NarrowedChild{}, fmt.Errorf("swarm: build narrow request: %w", err)
	}
	httpReq.Header.Set("Authorization", "Bearer "+req.ParentToken)
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := h.httpClient().Do(httpReq)
	if err != nil {
		return NarrowedChild{}, fmt.Errorf("swarm: narrow request failed: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	respBody, err := io.ReadAll(io.LimitReader(resp.Body, maxNarrowResponseBytes))
	if err != nil {
		return NarrowedChild{}, fmt.Errorf("swarm: read narrow response: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		return NarrowedChild{}, fmt.Errorf("swarm: POST /v1/session/narrow returned %d: %s", resp.StatusCode, strings.TrimSpace(string(respBody)))
	}

	var wire wireSessionNarrowResponse
	if err := json.Unmarshal(respBody, &wire); err != nil {
		return NarrowedChild{}, fmt.Errorf("swarm: decode narrow response: %w", err)
	}
	if wire.Token == "" || wire.ChildCredentialID == "" {
		return NarrowedChild{}, errors.New("swarm: narrow response missing child token or credential id")
	}
	pkgDir := wire.PackageDir
	if pkgDir == "" {
		pkgDir = normDir
	}
	return NarrowedChild{
		Episode:            wire.Episode,
		ParentCredentialID: wire.ParentCredentialID,
		ChildCredentialID:  wire.ChildCredentialID,
		Token:              wire.Token,
		PackageDir:         pkgDir,
		ExpiresAt:          wire.ExpiresAt,
		EventRef:           wire.EventRef,
	}, nil
}

// Revoke calls POST /v1/session/revoke-child to revoke a narrowed child token
// and optionally reclaim its unused budget back to the parent session.
func (h *HTTPNarrower) Revoke(ctx context.Context, req RevokeRequest) error {
	if strings.TrimSpace(req.ParentToken) == "" {
		return errors.New("swarm: parent token is required for session revoke")
	}
	if strings.TrimSpace(req.ChildCredentialID) == "" {
		return errors.New("swarm: child_credential_id is required for session revoke")
	}

	reclaim := req.Reclaim
	payload := wireSessionRevokeChildRequest{
		ChildCredentialID: req.ChildCredentialID,
		Reclaim:           &reclaim,
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("swarm: marshal revoke request: %w", err)
	}

	endpoint := normalizeWorldURL(req.WorldURL) + "/v1/session/revoke-child"
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("swarm: build revoke request: %w", err)
	}
	httpReq.Header.Set("Authorization", "Bearer "+req.ParentToken)
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := h.httpClient().Do(httpReq)
	if err != nil {
		return fmt.Errorf("swarm: revoke request failed: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	respBody, err := io.ReadAll(io.LimitReader(resp.Body, maxNarrowResponseBytes))
	if err != nil {
		return fmt.Errorf("swarm: read revoke response: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("swarm: POST /v1/session/revoke-child returned %d: %s", resp.StatusCode, strings.TrimSpace(string(respBody)))
	}
	return nil
}

func (h *HTTPNarrower) httpClient() *http.Client {
	if h != nil && h.Client != nil {
		return h.Client
	}
	return &http.Client{Timeout: 30 * time.Second}
}

func normalizeWorldURL(raw string) string {
	u := strings.TrimRight(strings.TrimSpace(raw), "/")
	if u != "" && !strings.HasPrefix(u, "http://") && !strings.HasPrefix(u, "https://") {
		u = "http://" + u
	}
	return u
}
