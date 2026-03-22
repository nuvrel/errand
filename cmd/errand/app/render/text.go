package render

import (
	"fmt"
	"io"
	"strings"

	"github.com/hashicorp/hcl/v2"
	"github.com/nuvrel/errand/internal/orchestrator"
)

var (
	_ Renderer = (*Text)(nil)
)

// Text is a Renderer that writes plain-text output to stderr.
type Text struct {
	stderr io.Writer
}

// NewText creates a Text renderer that writes to stderr.
func NewText(stderr io.Writer) *Text {
	return &Text{stderr: stderr}
}

func (t *Text) Diagnostics(diags hcl.Diagnostics) {
	for _, d := range diags {
		if d.Severity != hcl.DiagError {
			continue
		}

		msg := d.Summary

		if d.Detail != "" {
			msg += ": " + d.Detail
		}

		fmt.Fprintf(t.stderr, "error: %s\n", msg)
	}
}

func (t *Text) Finished(results []orchestrator.Result) {
	fmt.Fprintln(t.stderr)
	fmt.Fprintln(t.stderr, strings.Repeat("-", 40))

	for _, r := range results {
		if r.Elapsed == 0 && !r.Skipped {
			continue
		}

		switch {
		case r.Skipped:
			fmt.Fprintf(t.stderr, "  skip  %s\n", r.Name)
		case r.Failed:
			fmt.Fprintf(t.stderr, "  fail  %s  %s\n", r.Name, r.Elapsed)
		default:
			fmt.Fprintf(t.stderr, "  ok    %s  %s\n", r.Name, r.Elapsed)
		}
	}

	fmt.Fprintln(t.stderr, strings.Repeat("-", 40))
}
