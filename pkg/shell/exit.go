package shell

import (
	"errors"

	"mvdan.cc/sh/v3/interp"
)

// ExitCodeFrom extracts the shell exit status from a shell execution error.
// It returns the exit code when err wraps an [interp.ExitStatus], or 0 for
// any other error.
func ExitCodeFrom(err error) int {
	if status, ok := errors.AsType[interp.ExitStatus](err); ok {
		return int(status)
	}

	return 0
}
