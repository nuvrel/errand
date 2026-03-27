package cli

import "strings"

var (
	_ error = (*UsageError)(nil)
)

// UsageError wraps a command-line usage error (invalid flag, unknown command)
// so it can be detected by error handlers via Go's type system.
// Cobra does not expose typed errors for usage violations (see
// https://github.com/spf13/cobra/pull/2266), so this type fills that gap at the
// application boundary.
type UsageError struct {
	Err error
}

func (e *UsageError) Error() string {
	msg := e.Err.Error()

	if len(msg) == 0 {
		return msg
	}

	head := strings.ToUpper(msg[:1])
	tail := msg[1:]

	return head + tail
}
