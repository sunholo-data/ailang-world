package connector

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

const verifyStateFilename = ".verify-state.json"

// VerifyStateSchema identifies the non-secret per-connector live verification
// status ledger stored alongside connector configs.
const VerifyStateSchema = "world/connector-verify-state/v1"

// ConnectorVerifyRecord captures the last live verification or live call
// outcome for one connector config digest. Never stores any secret value.
type ConnectorVerifyRecord struct {
	Digest       string `json:"digest,omitempty"`
	VerifiedLive bool   `json:"verified_live"`
	VerifiedAt   string `json:"verified_at,omitempty"`
	LastStatus   string `json:"last_status,omitempty"` // "ok" | "error" | "mismatch" | "unreachable" | "unauthenticated"
	LastError    string `json:"last_error,omitempty"`
	LastErrorAt  string `json:"last_error_at,omitempty"`
	VerifiedBy   string `json:"verified_by,omitempty"` // "doctor-online" | "live-call"
}

type verifyStateFile struct {
	Schema     string                           `json:"schema"`
	Connectors map[string]ConnectorVerifyRecord `json:"connectors"`
}

var verifyStateMu sync.Mutex

// ReadVerifyRecord returns the persisted live verification state for connName
// in connectorsDir. If the connector has never been verified, or its config
// digest has changed since verification, VerifiedLive is returned as false.
func ReadVerifyRecord(connectorsDir, connName, currentDigest string) ConnectorVerifyRecord {
	dir := strings.TrimSpace(connectorsDir)
	name := strings.TrimSpace(connName)
	if dir == "" || name == "" {
		return ConnectorVerifyRecord{}
	}
	verifyStateMu.Lock()
	defer verifyStateMu.Unlock()

	st := loadVerifyStateLocked(dir)
	rec, ok := st.Connectors[name]
	if !ok {
		return ConnectorVerifyRecord{}
	}
	// Editing a connector config invalidates any prior live verification.
	if currentDigest != "" && rec.Digest != "" && rec.Digest != currentDigest {
		rec.VerifiedLive = false
		rec.VerifiedAt = ""
	}
	return rec
}

// RecordLiveVerification persists the result of a live verification or live
// call for connName in connectorsDir (mode 0600, atomic rename). Never writes
// any secret value; callers must pass an already-redacted error string.
func RecordLiveVerification(connectorsDir, connName, digest string, ok bool, status, redactedErr, source string, now time.Time) error {
	dir := strings.TrimSpace(connectorsDir)
	name := strings.TrimSpace(connName)
	if dir == "" || name == "" {
		return nil
	}
	if now.IsZero() {
		now = time.Now().UTC()
	}
	ts := now.UTC().Format(time.RFC3339)

	verifyStateMu.Lock()
	defer verifyStateMu.Unlock()

	st := loadVerifyStateLocked(dir)
	if st.Connectors == nil {
		st.Connectors = map[string]ConnectorVerifyRecord{}
	}
	rec := st.Connectors[name]
	rec.Digest = digest
	rec.LastStatus = status
	rec.VerifiedBy = source
	if ok {
		rec.VerifiedLive = true
		rec.VerifiedAt = ts
		rec.LastError = ""
		rec.LastErrorAt = ""
	} else {
		if digest != "" && rec.Digest != digest {
			rec.VerifiedLive = false
			rec.VerifiedAt = ""
		}
		errText := boundUTF8Error(strings.TrimSpace(redactedErr), maxMCPErrorMessageBytes)
		rec.LastError = errText
		rec.LastErrorAt = ts
	}
	st.Schema = VerifyStateSchema
	st.Connectors[name] = rec

	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	raw, err := json.MarshalIndent(st, "", "  ")
	if err != nil {
		return err
	}
	raw = append(raw, '\n')
	dst := filepath.Join(dir, verifyStateFilename)
	tmp := dst + ".tmp"
	if err := os.WriteFile(tmp, raw, 0o600); err != nil {
		return err
	}
	if err := os.Chmod(tmp, 0o600); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	if err := os.Rename(tmp, dst); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return nil
}

func loadVerifyStateLocked(dir string) verifyStateFile {
	raw, err := os.ReadFile(filepath.Join(dir, verifyStateFilename))
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			return verifyStateFile{Schema: VerifyStateSchema}
		}
		return verifyStateFile{Schema: VerifyStateSchema}
	}
	var st verifyStateFile
	if err := json.Unmarshal(raw, &st); err != nil || st.Connectors == nil {
		return verifyStateFile{Schema: VerifyStateSchema}
	}
	return st
}
