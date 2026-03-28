package listener

import (
	"io"
	"time"

	"github.com/hashicorp/hcl/v2"
)

var (
	_ io.WriteCloser = (*discard)(nil)
	_ Listener       = (*Noop)(nil)
)

type discard struct{}

func (discard) Write(p []byte) (int, error) { return len(p), nil }
func (discard) Close() error                { return nil }

// Noop is a Listener that discards all events.
type Noop struct{}

func (Noop) Writers(string) (io.WriteCloser, io.WriteCloser)     { return discard{}, discard{} }
func (Noop) CommandEcho(string, string)                          {}
func (Noop) NodeFinished(string, time.Duration, hcl.Diagnostics) {}
