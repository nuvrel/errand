package listener

import (
	"io"
	"time"

	"github.com/hashicorp/hcl/v2"
)

// Listener receives execution events emitted by the runner.
// Implementations are responsible for rendering output and progress to the
// user.
type Listener interface {
	// Writers returns the stdout and stderr writers for a named node.
	// The runner pipes each command's output through these writers and
	// closes them after the command finishes to flush any buffered partial
	// lines.
	Writers(name string) (stdout, stderr io.WriteCloser)

	// CommandEcho is called before a shell command is executed, allowing the
	// listener to display the command source to the user.
	CommandEcho(name, src string)

	// NodeFinished is called after a node completes, whether it succeeded or
	// produced diagnostics.
	NodeFinished(name string, elapsed time.Duration, diags hcl.Diagnostics)
}
