package clonefile

import (
	"os"

	"golang.org/x/sys/unix"
)

// fclone makes dst a copy-on-write clone of the opened src. It works on the
// descriptor, so the bytes cloned are the file the caller opened, whatever its
// path names by now. It fails with EXDEV across volumes and ENOTSUP on a
// filesystem that cannot clone.
//
// A clone also carries extended attributes, which a byte copy does not. A
// quarantined source is therefore left to the copy: its clone would be
// quarantined too, and macOS could refuse to run it.
func fclone(src *os.File, dst string) error {
	fd := int(src.Fd())
	if _, err := unix.Fgetxattr(fd, "com.apple.quarantine", nil); err == nil {
		return unix.ENOTSUP
	}
	return unix.Fclonefileat(fd, unix.AT_FDCWD, dst, unix.CLONE_NOOWNERCOPY)
}
