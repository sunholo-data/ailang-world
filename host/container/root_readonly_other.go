//go:build !linux

package container

func isRootReadOnly() bool {
	return false
}
