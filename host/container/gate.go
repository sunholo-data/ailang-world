package container

import (
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"fmt"
	"net"
	"os"
	"path"
	"regexp"
	"runtime"
	"strings"
)

// DefaultSentinelPath is the container-build sentinel inside /opt/harness.
const DefaultSentinelPath = "/opt/harness/.ple-container-sentinel"

// cloudRunIDRe matches canonical GCP Cloud Run Job and Execution names
// (lowercase alphanumeric + hyphens, 1..63 chars, no whitespace or path chars).
var cloudRunIDRe = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,62}$`)

// ExpectedSentinelDigest may be set at build time via -ldflags
// (-X github.com/sunholo-data/ailang-world/host/container.ExpectedSentinelDigest=<sha256hex>)
// for PLE submission container builds. When empty, only a read-only root
// filesystem (ST_RDONLY) satisfies the container isolation check.
var ExpectedSentinelDigest string

// maxSentinelBytes caps sentinel reads so a hostile file cannot exhaust memory.
const maxSentinelBytes = 64 << 10

// ErrContainerGateRefused is wrapped by every refusal from CheckGate.
var ErrContainerGateRefused = errors.New("ephemeral-container gate refused")

// ContainerEnv captures the runtime environment facts checked by CheckGate.
// Every field is injectable for deterministic tests.
type ContainerEnv struct {
	GOOS                   string
	Addr                   string
	RootReadOnly           bool
	SentinelPath           string
	ExpectedSentinelDigest string
	CloudRunJob            string
	CloudRunExecution      string
	DBPath                 string
	CredentialsPath        string
	WorkspaceRoot          string
}

// ProbeEnv collects the live host's ContainerEnv facts for the given paths and
// listener/daemon address.
func ProbeEnv(addr, dbPath, credentialsPath, workspaceRoot string) ContainerEnv {
	return ContainerEnv{
		GOOS:                   runtime.GOOS,
		Addr:                   addr,
		RootReadOnly:           isRootReadOnly(),
		SentinelPath:           DefaultSentinelPath,
		ExpectedSentinelDigest: ExpectedSentinelDigest,
		CloudRunJob:            os.Getenv("CLOUD_RUN_JOB"),
		CloudRunExecution:      os.Getenv("CLOUD_RUN_EXECUTION"),
		DBPath:                 dbPath,
		CredentialsPath:        credentialsPath,
		WorkspaceRoot:          workspaceRoot,
	}
}

// CheckRuntimeGate probes the live runtime environment and applies CheckGate.
func CheckRuntimeGate(addr, dbPath, credentialsPath, workspaceRoot string) error {
	return CheckGate(ProbeEnv(addr, dbPath, credentialsPath, workspaceRoot))
}

// CheckGate enforces the multi-condition ephemeral container gate
// (w-ple-competition-container-and-workers §4 M1, AC1, §6 Risks;
// ailang-world#1278 Cloud Run Job admission).
//
// It refuses UNLESS ALL of the following hold:
//  1. GOOS == "linux"
//  2. Addr is canonical loopback (127.0.0.1 or [::1])
//  3. Container isolation proof holds:
//     - Root "/" is mounted read-only (ST_RDONLY), OR
//     - SentinelPath is a regular file whose SHA-256 digest matches ExpectedSentinelDigest, OR
//     - Both CLOUD_RUN_JOB and CLOUD_RUN_EXECUTION are valid Cloud Run Job identifiers
//       (Cloud Run Jobs mount a writable overlayfs rootfs)
//  4. DBPath, CredentialsPath, and WorkspaceRoot all lie strictly under /tmp/
//     (clean absolute path under /tmp/, no "..", never under $HOME).
func CheckGate(env ContainerEnv) error {
	if env.GOOS != "linux" {
		return fmt.Errorf("%w: requires GOOS=linux (got %q)", ErrContainerGateRefused, env.GOOS)
	}
	if !isCanonicalLoopbackAddr(env.Addr) {
		return fmt.Errorf("%w: addr %q is not canonical loopback (127.0.0.1 or [::1])", ErrContainerGateRefused, env.Addr)
	}
	if !env.RootReadOnly && !sentinelMatchesDigest(env.SentinelPath, env.ExpectedSentinelDigest) && !isCloudRunContainer(env) {
		return fmt.Errorf("%w: root filesystem is not read-only (ST_RDONLY), container sentinel %q does not match expected build digest, and Cloud Run Job environment (CLOUD_RUN_JOB + CLOUD_RUN_EXECUTION) is not present",
			ErrContainerGateRefused, env.SentinelPath)
	}
	for _, item := range []struct {
		flag string
		val  string
	}{
		{"--db", env.DBPath},
		{"--credentials-db", env.CredentialsPath},
		{"--workspace-root", env.WorkspaceRoot},
	} {
		if !pathStrictlyUnderTmp(item.val) {
			return fmt.Errorf("%w: %s %q must be a clean absolute path strictly under /tmp/", ErrContainerGateRefused, item.flag, item.val)
		}
	}
	return nil
}

// isCloudRunContainer reports whether both Cloud Run Job execution identifiers
// are present and conform to the strict Cloud Run identifier grammar.
func isCloudRunContainer(env ContainerEnv) bool {
	return cloudRunIDRe.MatchString(env.CloudRunJob) && cloudRunIDRe.MatchString(env.CloudRunExecution)
}

// isCanonicalLoopbackAddr reports whether addr names canonical loopback IP
// 127.0.0.1 or ::1 (optionally with http:// scheme and/or :port). "localhost"
// is intentionally rejected to match the canonical IP requirement.
func isCanonicalLoopbackAddr(addr string) bool {
	a := strings.TrimSpace(addr)
	if a == "" {
		return false
	}
	a = strings.TrimPrefix(a, "http://")
	a = strings.TrimSuffix(a, "/")
	if strings.Contains(a, "/") {
		return false
	}
	host := a
	if h, _, err := net.SplitHostPort(a); err == nil {
		host = h
	} else if strings.HasPrefix(a, "[") && strings.HasSuffix(a, "]") {
		host = strings.TrimSuffix(strings.TrimPrefix(a, "["), "]")
	}
	return host == "127.0.0.1" || host == "::1"
}

// pathStrictlyUnderTmp reports whether p is a clean, NUL-free absolute path
// strictly beneath /tmp/ (never /tmp itself, never containing "..", never
// outside /tmp/).
func pathStrictlyUnderTmp(p string) bool {
	if p == "" || strings.ContainsRune(p, 0) {
		return false
	}
	if !strings.HasPrefix(p, "/tmp/") {
		return false
	}
	cleaned := path.Clean(p)
	if cleaned != p {
		return false
	}
	// Reject any segment equal to ".." defensively even though Clean already resolved it.
	for _, seg := range strings.Split(p, "/") {
		if seg == ".." || seg == "." {
			return false
		}
	}
	return len(p) > len("/tmp/")
}

func normalizeSHA256Hex(s string) (string, bool) {
	s = strings.TrimSpace(s)
	s = strings.TrimPrefix(s, "sha256:")
	s = strings.ToLower(s)
	if len(s) != 64 {
		return "", false
	}
	if _, err := hex.DecodeString(s); err != nil {
		return "", false
	}
	return s, true
}

func sentinelMatchesDigest(sentinelPath, expected string) bool {
	want, ok := normalizeSHA256Hex(expected)
	if !ok || sentinelPath == "" {
		return false
	}
	info, err := os.Lstat(sentinelPath)
	if err != nil || !info.Mode().IsRegular() || info.Size() > maxSentinelBytes {
		return false
	}
	raw, err := os.ReadFile(sentinelPath)
	if err != nil {
		return false
	}
	sum := sha256.Sum256(raw)
	got := hex.EncodeToString(sum[:])
	return subtle.ConstantTimeCompare([]byte(got), []byte(want)) == 1
}
