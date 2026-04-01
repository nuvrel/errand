package cli

import "errors"

// SilentExitError signals a specific process exit code to the process
// boundary.
// It is used when the error has already been rendered upstream and the
// caller only needs to communicate the exit code.
type SilentExitError struct {
	Code int
}

func (e *SilentExitError) Error() string { return "" }

// ExitCode returns the exit code from an [error].
// If the error contains a [SilentExitError], its [SilentExitError.Code] is
// returned. Otherwise it defaults to 1.
func ExitCode(err error) int {
	if exit, ok := errors.AsType[*SilentExitError](err); ok {
		return exit.Code
	}

	return 1
}
