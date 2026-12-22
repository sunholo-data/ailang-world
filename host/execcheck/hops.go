package execcheck

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// PathHops observes the literal path and each full spelling reached by
// following a component link, retaining the observations on error.
func PathHops(path string) ([]string, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	hops := []string{abs}
	pending := strings.Split(abs, "/")
	prefix := "/"
	for links := 0; len(pending) > 0; {
		part := pending[0]
		pending = pending[1:]
		switch part {
		case "", ".":
			continue
		case "..":
			prefix = filepath.Dir(prefix)
			continue
		}
		candidate := filepath.Join(prefix, part)
		info, err := os.Lstat(candidate)
		if err != nil {
			return hops, err
		}
		if info.Mode()&os.ModeSymlink == 0 {
			prefix = candidate
			continue
		}
		links++
		if links > 40 {
			return hops, fmt.Errorf("%s: too many symlinks", path)
		}
		target, err := os.Readlink(candidate)
		if err != nil {
			return hops, err
		}
		if filepath.IsAbs(target) {
			prefix = "/"
		}
		pending = append(strings.Split(target, "/"), pending...)
		hops = append(hops, strings.TrimSuffix(prefix, "/")+"/"+strings.TrimLeft(strings.Join(pending, "/"), "/"))
	}
	if hops[len(hops)-1] != prefix {
		hops = append(hops, prefix)
	}
	return hops, nil
}
