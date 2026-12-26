//go:build !darwin

package clonefile

import (
	"errors"
	"os"
)

// fclone always refuses here: only the darwin clone is implemented.
func fclone(*os.File, string) error { return errors.ErrUnsupported }
