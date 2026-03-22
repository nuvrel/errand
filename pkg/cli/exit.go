package cli

import "errors"

var (
	_ error = (*SilentExit)(nil)
)

// SilentExit signals a specific process exit code to the process boundary.
// It is used when the error has already been rendered upstream and the caller
// only needs to communicate the exit code.
type SilentExit struct {
	Code int
}

func (e *SilentExit) Error() string { return "" }

// ExitCode returns the exit code from err.
// If err contains a SilentExit, its Code is returned. Otherwise it defaults to
// 1.
func ExitCode(err error) int {
	if exit, ok := errors.AsType[*SilentExit](err); ok {
		return exit.Code
	}

	return 1
}
