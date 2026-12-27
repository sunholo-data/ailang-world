package main

import (
	"os"

	"golang.org/x/sys/unix"
)

// disableTerminalEcho turns echo off on tty and returns the call that restores
// the previous settings. It fails when tty is not a terminal.
func disableTerminalEcho(tty *os.File) (func() error, error) {
	fd := int(tty.Fd())
	saved, err := unix.IoctlGetTermios(fd, termiosGet)
	if err != nil {
		return nil, err
	}
	hidden := *saved
	hidden.Lflag &^= unix.ECHO
	if err := unix.IoctlSetTermios(fd, termiosSet, &hidden); err != nil {
		return nil, err
	}
	return func() error { return unix.IoctlSetTermios(fd, termiosSet, saved) }, nil
}
