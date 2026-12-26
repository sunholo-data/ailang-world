// Package clonefile stages a verified temporary copy of a file, sharing its
// blocks with the source where the filesystem can (APFS copy-on-write) and
// copying the bytes everywhere else. World keeps the same ~65 MB interpreter in
// several places (the pin directories, each store's archive); a clone makes the
// second and later ones free without making them the same inode.
//
// It is a leaf package: no store, no network, no subprocess.
package clonefile

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
)

// Staged is a new 0600 file holding a copy of a source's bytes. The caller owns
// it: close File, then rename or remove File.Name().
type Staged struct {
	File   *os.File
	SHA256 string // lowercase hex digest of the staged bytes
	Size   int64
	Cloned bool // the bytes share blocks with the source
}

// cloneFile is a var only so a test can force the copy path.
var cloneFile = fclone

// Stage copies the freshly opened src into a new temporary file in dir, named
// by os.CreateTemp's pattern rule. The digest is of the STAGED bytes: a clone is
// read back, a copy is hashed as it is written.
//
// Any clone failure falls back to the copy. Cloning is only an optimisation: a
// real fault (a full disk, an unreadable source) fails the copy too, and is
// reported from there.
func Stage(src *os.File, dir, pattern string) (staged Staged, err error) {
	tmp, err := os.CreateTemp(dir, pattern)
	if err != nil {
		return Staged{}, fmt.Errorf("clonefile: create temp file in %q: %w", dir, err)
	}
	path := tmp.Name()
	defer func() {
		if err != nil {
			_ = tmp.Close()
			_ = os.Remove(path)
		}
	}()

	hasher := sha256.New()
	if cloneOver(src, path) {
		// path is now the clone; the handle above names the replaced file.
		_ = tmp.Close()
		if tmp, err = os.OpenFile(path, os.O_RDWR, 0); err != nil {
			return Staged{}, fmt.Errorf("clonefile: open clone: %w", err)
		}
		size, err := io.Copy(hasher, tmp)
		if err != nil {
			return Staged{}, fmt.Errorf("clonefile: hash clone %q: %w", path, err)
		}
		return Staged{File: tmp, SHA256: hex.EncodeToString(hasher.Sum(nil)), Size: size, Cloned: true}, nil
	}
	size, err := io.Copy(io.MultiWriter(tmp, hasher), src)
	if err != nil {
		return Staged{}, fmt.Errorf("clonefile: copy %q: %w", src.Name(), err)
	}
	return Staged{File: tmp, SHA256: hex.EncodeToString(hasher.Sum(nil)), Size: size}, nil
}

// cloneOver replaces the reserved temporary file at path with a clone of src,
// and reports whether it did. The clone call needs a name that does not exist,
// so it is made beside path and renamed over it; path is never absent.
func cloneOver(src *os.File, path string) bool {
	clone := path + ".clone"
	if err := cloneFile(src, clone); err != nil {
		return false
	}
	// A clone carries the source's mode; give it a temporary file's.
	if os.Chmod(clone, 0o600) != nil || os.Rename(clone, path) != nil {
		_ = os.Remove(clone)
		return false
	}
	return true
}
