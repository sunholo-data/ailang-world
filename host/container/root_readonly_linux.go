//go:build linux

package container

import "syscall"

// stRdOnly is Linux ST_RDONLY / MS_RDONLY (0x1) in statfs.Flags.
const stRdOnly = 0x1

func isRootReadOnly() bool {
	var st syscall.Statfs_t
	if err := syscall.Statfs("/", &st); err != nil {
		return false
	}
	return st.Flags&stRdOnly != 0
}
