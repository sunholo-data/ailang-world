package approval

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"github.com/sunholo-data/ailang-world/host/sketchtest"
)

// Row 275 follow-up A (coding-standards S3, D-WORLD-127): the approver trust laws are bound to
// design_docs/sketches/approvallaw.ail by replaying the sketch's own rows through CheckRevoke,
// NewApprover (its E1-E7 order and ApproverNamePattern) and ParseCeremonyOrigin (and its
// originHost grammar). Go keeps the key parse and the key bytes; the law holds the order.

// enrolKeyFile builds the key file an enrolRefusal row describes: keyBytes 0 or out of range is
// that many bytes of a padded valid line; otherwise the facts choose a PEM private key, two key
// lines, an unparseable line, or ed25519.pub's own line.
func enrolKeyFile(t *testing.T, keyBytes int, pem, twoLines, parses bool) []byte {
	good := bytes.TrimSuffix(fixtureBytes(t, "ed25519.pub"), []byte("\n"))
	switch {
	case keyBytes == 0:
		return nil
	case keyBytes >= MaxKeyFileBytes:
		return paddedKeyLine(t, keyBytes)
	case pem:
		return []byte("-----BEGIN OPENSSH PRIVATE KEY-----\nAAAA\n-----END OPENSSH PRIVATE KEY-----\n")
	case twoLines:
		return append(append(bytes.Clone(good), '\n'), good...)
	case !parses:
		return []byte("ssh-ed25519 !!not-base64!!")
	}
	return append(bytes.Clone(good), '\n')
}

func enrolCode(tb testing.TB, keyFile []byte, err error) string {
	tb.Helper()
	switch {
	case err == nil:
		return ""
	case errors.Is(err, ErrApproverName):
		return "E1"
	case errors.Is(err, ErrUseRegistration):
		return "E2"
	case errors.Is(err, ErrApproverFormat):
		return "E3"
	case errors.Is(err, ErrApproverKeyFile):
		// E4 and E6 share the error; the file's size says which step refused it.
		if len(keyFile) == 0 || len(keyFile) > MaxKeyFileBytes {
			return "E4"
		}
		return "E6"
	case errors.Is(err, ErrPrivateKeyFile):
		return "E5"
	case errors.Is(err, ErrKeyType), errors.Is(err, ErrAuthorizedKey), errors.Is(err, ErrBase64):
		return "E7"
	}
	tb.Fatalf("unmapped enrolment refusal: %v", err)
	return ""
}

func originCode(tb testing.TB, rp string, err error) string {
	tb.Helper()
	switch {
	case err == nil:
		return "rp:" + rp
	case errors.Is(err, ErrOriginHost):
		return "O2"
	case !errors.Is(err, ErrOrigin):
		tb.Fatalf("unmapped origin refusal: %v", err)
	case strings.Contains(err.Error(), "http is accepted for localhost only"):
		return "O1-http"
	case strings.Contains(err.Error(), "the port must be 1 to 65535"):
		return "O3-port"
	case strings.Contains(err.Error(), "leave out the default port"):
		return "O3-default"
	}
	return "O1"
}

func TestTrustLaws(t *testing.T) {
	laws := approvalLawSketch(t, "revokeRefusal", "enrolRefusal", "approverNameOk", "ceremonyOrigin", "originHostOk")
	n := sketchtest.Replay(t, laws, map[string]sketchtest.Mirror{
		"revokeRefusal": func(tb testing.TB, a []any) any {
			err := CheckRevoke(Approver{RevokedAt: sketchtest.Int(tb, a, 0), EnrolledAt: sketchtest.Int(tb, a, 2)}, sketchtest.Int(tb, a, 1))
			switch {
			case err == nil:
				return ""
			case errors.Is(err, ErrApproverRevoked):
				return "R1"
			case errors.Is(err, ErrApproverClockBehind):
				return "R2"
			}
			tb.Fatalf("unmapped revoke refusal: %v", err)
			return ""
		},
		"enrolRefusal": func(tb testing.TB, a []any) any {
			name := "mark"
			if !sketchtest.Bool(tb, a, 0) {
				name = "Mark!"
			}
			keyBytes := int(sketchtest.Int(tb, a, 2))
			file := enrolKeyFile(t, keyBytes, sketchtest.Bool(tb, a, 3), sketchtest.Bool(tb, a, 4), sketchtest.Bool(tb, a, 5))
			inRange := keyBytes >= 1 && keyBytes <= MaxKeyFileBytes
			if (len(file) >= 1 && len(file) <= MaxKeyFileBytes) != inRange {
				tb.Fatalf("built a %d-byte key file for a row of %d bytes", len(file), keyBytes)
			}
			a2, err := NewApprover(name, sketchtest.Str(tb, a, 1), file, 1000)
			if err == nil && (a2.Name != name || a2.Format != FormatSSH || a2.EnrolledAt != 1000) {
				tb.Fatalf("accepted approver %+v", a2)
			}
			return enrolCode(tb, file, err)
		},
		"approverNameOk": func(tb testing.TB, a []any) any {
			name := sketchtest.Str(tb, a, 0)
			_, err := NewApprover(name, FormatSSH, nil, 1)
			if errors.Is(err, ErrApproverName) == ApproverNamePattern.MatchString(name) {
				tb.Fatalf("NewApprover's E1 and ApproverNamePattern disagree on %q", name)
			}
			return ApproverNamePattern.MatchString(name)
		},
		"ceremonyOrigin": func(tb testing.TB, a []any) any {
			rp, err := ParseCeremonyOrigin(sketchtest.Str(tb, a, 0))
			return originCode(tb, rp, err)
		},
		"originHostOk": func(tb testing.TB, a []any) any {
			host := sketchtest.Str(tb, a, 0)
			return len(host) <= 253 && originHost.MatchString(host)
		},
	}, 60)
	t.Logf("evaluated %d trust law rows", n)
}
