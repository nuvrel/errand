package cli

import "errors"

var (
	_ error = (*Exit)(nil)
)

// Exit signals a specific process exit code to the process boundary.
type Exit struct {
	Code int
}

func (e *Exit) Error() string { return "" }

// ExitCode returns the exit code from err.
// If err contains an Exit, its Code is returned. Otherwise it defaults to 1.
func ExitCode(err error) int {
	if exit, ok := errors.AsType[*Exit](err); ok {
		return exit.Code
	}

	return 1
}
