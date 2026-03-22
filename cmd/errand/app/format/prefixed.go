package format

import (
	"fmt"
	"io"
	"time"

	"github.com/hashicorp/hcl/v2"
	"github.com/nuvrel/errand/internal/orchestrator/listener"
	"github.com/nuvrel/errand/pkg/writer"
)

var (
	_ listener.Listener = (*Prefixed)(nil)
)

// Prefixed is a Listener that writes each line of output prefixed with the node
// name.
type Prefixed struct {
	stdout io.Writer
	stderr io.Writer
	echo   bool
}

// NewPrefixed creates a Prefixed listener that writes stdout and stderr output
// prefixed with the node name.
// When echo is true, each command source is also printed to stderr before
// execution.
func NewPrefixed(stdout, stderr io.Writer, echo bool) *Prefixed {
	return &Prefixed{stdout: stdout, stderr: stderr, echo: echo}
}

func (p *Prefixed) Writers(name string) (io.Writer, io.Writer) {
	prefix := fmt.Sprintf("[%s] | ", name)

	return writer.NewLine(p.stdout, prefix), writer.NewLine(p.stderr, prefix)
}

func (p *Prefixed) CommandEcho(name, src string) {
	if !p.echo {
		return
	}

	fmt.Fprintf(p.stderr, "[%s] $ %s\n", name, src)
}

func (p *Prefixed) NodeFinished(name string, _ time.Duration, diags hcl.Diagnostics) {
	for _, d := range diags {
		var (
			level string
		)

		switch d.Severity {
		case hcl.DiagError:
			level = "error"
		case hcl.DiagWarning:
			level = "warning"
		default:
			continue
		}

		msg := d.Summary

		if d.Detail != "" {
			msg += ": " + d.Detail
		}

		fmt.Fprintf(p.stderr, "[%s] %s: %s\n", name, level, msg)
	}
}
