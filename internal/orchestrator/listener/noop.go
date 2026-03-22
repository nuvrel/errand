package listener

import (
	"io"
	"time"

	"github.com/hashicorp/hcl/v2"
)

var (
	_ Listener = (*Noop)(nil)
)

// Noop is a Listener that discards all events.
type Noop struct{}

func (Noop) Writers(string) (io.Writer, io.Writer)               { return io.Discard, io.Discard }
func (Noop) CommandEcho(string, string)                          {}
func (Noop) NodeFinished(string, time.Duration, hcl.Diagnostics) {}
