package main

import (
	"errors"
	"io"
	"os"

	"golang.org/x/sys/unix"
)

func onboardingPathRefusal(shape, inside bool, depth int, walked, current bool) string {
	switch {
	case !shape:
		return "shape"
	case !inside:
		return "outside"
	case depth < 1 || depth > 64:
		return "depth"
	case !walked:
		return "unsafe"
	case !current:
		return "identity"
	default:
		return ""
	}
}

type obFS struct {
	Base *os.File
	At   string
	UID  uint64
	Open operatorOpenat
	Hit  func(string, int) error
}

const obDirFlags = unix.O_RDONLY | unix.O_DIRECTORY | unix.O_NOFOLLOW | unix.O_CLOEXEC

func (f obFS) names(parent int) ([]string, error) {
	// A fresh open has an independent directory cursor.
	fd, err := f.Open(parent, ".", obDirFlags, 0)
	if err != nil {
		return nil, errors.New("unsafe")
	}
	stream := os.NewFile(uintptr(fd), ".")
	defer stream.Close()
	names, err := stream.Readdirnames(8193)
	if len(names) > 8192 || err != nil && !(err == io.EOF && len(names) == 0) {
		return nil, errors.New("unsafe")
	}
	return names, nil
}

func exactEntry(names []string, name string) bool {
	for _, entry := range names {
		if entry == name {
			return true
		}
	}
	return false
}
