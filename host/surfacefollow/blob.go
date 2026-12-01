package surfacefollow

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"github.com/sunholo-data/ailang-world/host/hashref"
	"github.com/sunholo-data/ailang-world/host/surface"
	"github.com/sunholo-data/ailang-world/host/worktree"
)

// MaxBlobBytes bounds any single blob served by GET /surface/blob (8 MiB),
// matching worktree.Output's stdout cap so reads stay on the scrubbed git seam.
const MaxBlobBytes = worktree.MaxStdout

var (
	ErrBlobNotFound    = errors.New("committed blob not found")
	ErrBlobTooLarge    = errors.New("committed blob exceeds size cap")
	ErrBlobUnavailable = errors.New("committed blob unavailable")
)

// Blob is a verified, immutable Git object ready for read-only HTTP serving.
type Blob struct {
	Path        string
	Side        string
	Commit      string
	Kind        string
	ContentType string
	Inline      bool
	Size        int64
	SHA256      string
	Data        []byte
}

// ReadLandedBlob reads either the first-parent ("before") or merge ("after")
// bytes of an authorized landed output. Symlinks and submodules are refused.
func ReadLandedBlob(ctx context.Context, repo Repo, merge string, change surface.Change, side string) (Blob, error) {
	if side != "before" && side != "after" {
		return Blob{}, ErrBlobNotFound
	}
	if !filepath.IsLocal(change.Path) || len(change.Path) > MaxPreviewPath || strings.ContainsRune(change.Path, 0) {
		return Blob{}, ErrBlobNotFound
	}
	rev := merge
	if side == "before" {
		if change.Status == "A" {
			return Blob{}, ErrBlobNotFound
		}
		rev = merge + "^1"
	} else if change.Status == "D" {
		return Blob{}, ErrBlobNotFound
	}
	blob, err := readBlobAtRev(ctx, repo, rev, merge, change.Path, hashref.HashRef{})
	if err != nil {
		return Blob{}, err
	}
	blob.Side = side
	return blob, nil
}

// ReadCommittedBlob reads one exact path at one commit, optionally verifying
// its SHA-256 digest against want. Symlinks and submodules are refused.
func ReadCommittedBlob(ctx context.Context, repo Repo, commit, path string, want hashref.HashRef) (Blob, error) {
	blob, err := readBlobAtRev(ctx, repo, commit, commit, path, want)
	if err != nil {
		return Blob{}, err
	}
	blob.Side = "after"
	return blob, nil
}

func readBlobAtRev(ctx context.Context, repo Repo, rev, commitID, path string, want hashref.HashRef) (Blob, error) {
	qualified, err := surface.QualifyID(repo.ID, "commit", commitID)
	if err != nil || !filepath.IsLocal(path) || len(path) > MaxPreviewPath || strings.ContainsRune(path, 0) {
		return Blob{}, ErrBlobNotFound
	}
	ctx, cancel := context.WithTimeout(ctx, CallTimeout)
	defer cancel()
	git := previewGit(ctx, repo)
	out, err := git("ls-tree", "-lz", "--full-tree", rev, "--", path)
	if err != nil {
		return Blob{}, ErrBlobUnavailable
	}
	entry, ok := parsePreviewEntry(out, path)
	if !ok {
		return Blob{}, ErrBlobUnavailable
	}
	if entry.oid == "" || entry.mode == "120000" || entry.mode == "160000" {
		return Blob{}, ErrBlobNotFound
	}
	if entry.mode != "100644" && entry.mode != "100755" {
		return Blob{}, ErrBlobNotFound
	}
	if entry.size == nil {
		return Blob{}, ErrBlobUnavailable
	}
	if *entry.size > MaxBlobBytes {
		return Blob{}, ErrBlobTooLarge
	}
	raw, err := git("cat-file", "blob", entry.oid)
	if err != nil || int64(len(raw)) != *entry.size {
		return Blob{}, ErrBlobUnavailable
	}
	data := []byte(raw)
	if !want.IsZero() && hashref.SumSHA256(data) != want {
		return Blob{}, ErrBlobNotFound
	}
	sum := sha256.Sum256(data)
	kind, contentType, inline := classifyBlob(path, data)
	return Blob{
		Path:        path,
		Commit:      qualified,
		Kind:        kind,
		ContentType: contentType,
		Inline:      inline,
		Size:        *entry.size,
		SHA256:      hex.EncodeToString(sum[:]),
		Data:        data,
	}, nil
}

func isMediaExtension(path string) bool {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".png", ".jpg", ".jpeg", ".gif", ".webp", ".avif", ".svg",
		".mp4", ".webm", ".mov",
		".wav", ".mp3", ".ogg":
		return true
	default:
		return false
	}
}

// classifyBlob checks the file extension against the bytes' magic number.
// On any disagreement or non-allowlisted extension, inline is false and the
// blob is served as application/octet-stream attachment.
func classifyBlob(path string, data []byte) (kind, contentType string, inline bool) {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".png":
		if bytes.HasPrefix(data, []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n'}) {
			return "image", "image/png", true
		}
	case ".jpg", ".jpeg":
		if len(data) >= 3 && data[0] == 0xff && data[1] == 0xd8 && data[2] == 0xff {
			return "image", "image/jpeg", true
		}
	case ".gif":
		if bytes.HasPrefix(data, []byte("GIF87a")) || bytes.HasPrefix(data, []byte("GIF89a")) {
			return "image", "image/gif", true
		}
	case ".webp":
		if len(data) >= 12 && string(data[:4]) == "RIFF" && string(data[8:12]) == "WEBP" {
			return "image", "image/webp", true
		}
	case ".avif":
		if len(data) >= 12 && string(data[4:8]) == "ftyp" && (string(data[8:12]) == "avif" || string(data[8:12]) == "avis") {
			return "image", "image/avif", true
		}
	case ".svg":
		if isSVGBytes(data) {
			return "image", "image/svg+xml", true
		}
	case ".mp4":
		if len(data) >= 12 && string(data[4:8]) == "ftyp" {
			return "video", "video/mp4", true
		}
	case ".webm":
		if bytes.HasPrefix(data, []byte{0x1a, 0x45, 0xdf, 0xa3}) {
			return "video", "video/webm", true
		}
	case ".mov":
		if len(data) >= 8 {
			box := string(data[4:8])
			if box == "ftyp" || box == "moov" || box == "mdat" || box == "wide" || box == "free" {
				return "video", "video/quicktime", true
			}
		}
	case ".wav":
		if len(data) >= 12 && string(data[:4]) == "RIFF" && string(data[8:12]) == "WAVE" {
			return "audio", "audio/wav", true
		}
	case ".mp3":
		if bytes.HasPrefix(data, []byte("ID3")) || (len(data) >= 2 && data[0] == 0xff && (data[1]&0xe0) == 0xe0) {
			return "audio", "audio/mpeg", true
		}
	case ".ogg":
		if bytes.HasPrefix(data, []byte("OggS")) {
			return "audio", "audio/ogg", true
		}
	}
	return "binary", "application/octet-stream", false
}

// isSVGBytes checks that data is valid UTF-8 without NUL bytes and opens with
// an <svg root element after optional UTF-8 BOM, whitespace, XML declarations,
// comments, or DOCTYPE.
func isSVGBytes(data []byte) bool {
	if len(data) == 0 || bytes.IndexByte(data, 0) >= 0 || !utf8.Valid(data) {
		return false
	}
	s := strings.TrimPrefix(string(data), "\xef\xbb\xbf")
	for {
		s = strings.TrimLeft(s, " \t\r\n")
		switch {
		case strings.HasPrefix(s, "<?"):
			end := strings.Index(s, "?>")
			if end < 0 {
				return false
			}
			s = s[end+2:]
		case strings.HasPrefix(s, "<!--"):
			end := strings.Index(s, "-->")
			if end < 0 {
				return false
			}
			s = s[end+3:]
		case strings.HasPrefix(strings.ToUpper(s), "<!DOCTYPE"):
			end := strings.IndexByte(s, '>')
			if end < 0 {
				return false
			}
			s = s[end+1:]
		default:
			if len(s) < 4 {
				return false
			}
			head := strings.ToLower(s[:4])
			if head != "<svg" {
				return false
			}
			if len(s) == 4 {
				return true
			}
			next := s[4]
			return next == ' ' || next == '\t' || next == '\r' || next == '\n' || next == '>' || next == '/'
		}
	}
}
