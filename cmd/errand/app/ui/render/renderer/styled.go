package renderer

import (
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"

	"github.com/hashicorp/hcl/v2"
	"github.com/nuvrel/diag"
	"github.com/nuvrel/errand/cmd/errand/app/ui/diagnostic"
	"github.com/nuvrel/errand/cmd/errand/app/ui/theme"
	"github.com/nuvrel/errand/internal/orchestrator"
	"github.com/nuvrel/errand/internal/playbook"
	"github.com/nuvrel/errand/pkg/writer"
)

var (
	_ Renderer = (*Styled)(nil)
)

// Styled is a Renderer that writes styled, colored output to stderr.
type Styled struct {
	stderr io.Writer
	theme  theme.Theme
	config diag.Config
	files  playbook.Files
}

// NewStyled creates a Styled renderer.
func NewStyled(stderr io.Writer, t theme.Theme, c diag.Config) *Styled {
	return &Styled{stderr: stderr, theme: t, config: c}
}

// SetFiles enables source-snippet rendering in diagnostic output.
func (s *Styled) SetFiles(files playbook.Files) {
	s.files = files
}

func (s *Styled) Diagnostics(diags hcl.Diagnostics) {
	converted := diagnostic.ConvertAll(diags, s.files)

	if len(converted) == 0 {
		return
	}

	pr := diag.NewPrinter(s.stderr, s.config)

	pr.Print(converted...)
}

func (s *Styled) Finished(results []orchestrator.Result) {
	w := writer.NewStyled(s.stderr)

	width := s.maxWidth(results)
	rule := "  " + s.theme.Rule.Render(strings.Repeat("─", 50))

	w.Newline()
	w.Text(rule)
	w.Newline()
	w.Newline()

	var (
		total     time.Duration
		succeeded int
		failed    int
		skipped   int
	)

	for _, r := range results {
		if r.Elapsed == 0 && !r.Skipped {
			continue
		}

		total += r.Elapsed

		switch {
		case r.Failed:
			failed++
		case r.Skipped:
			skipped++
		default:
			succeeded++
		}

		s.renderResult(w, r, width)
	}

	w.Newline()
	w.Text(rule)
	w.Newline()
	w.Newline()

	s.renderFooter(w, total, succeeded, failed, skipped)
}

func (s *Styled) maxWidth(results []orchestrator.Result) int {
	width := 0

	for _, r := range results {
		if r.Elapsed == 0 && !r.Skipped {
			continue
		}

		if len(r.Name) > width {
			width = len(r.Name)
		}
	}

	return width
}

func (s *Styled) renderResult(w *writer.Styled, r orchestrator.Result, width int) {
	name := fmt.Sprintf("%-*s", width, r.Name)

	switch {
	case r.Failed:
		w.Text("    ")
		w.Render(s.theme.Fail, "✗")
		w.Text("  ")
		w.Render(s.theme.Fail, name)
		w.Text("  ")
		w.Render(s.theme.Fail, r.Elapsed.String())
		w.Newline()
	case r.Skipped:
		w.Text("    ")
		w.Render(s.theme.Skip, "–")
		w.Text("  ")
		w.Render(s.theme.Skip, name)
		w.Text("  ")
		w.Render(s.theme.Skip, "skipped")
		w.Newline()
	default:
		w.Text("    ")
		w.Render(s.theme.Ok, "✓")
		w.Text("  ")
		w.Render(s.theme.Ok, name)
		w.Text("  ")
		w.Render(s.theme.Elapsed, r.Elapsed.String())
		w.Newline()
	}
}

func (s *Styled) renderFooter(w *writer.Styled, total time.Duration, succeeded, failed, skipped int) {
	w.Text("  ")
	w.Render(s.theme.Footer, "total  "+total.String())
	w.Render(s.theme.Sep, "  ·  ")
	w.Render(s.theme.Ok, strconv.Itoa(succeeded)+" succeeded")
	w.Render(s.theme.Sep, "  ·  ")
	w.Render(s.theme.Fail, strconv.Itoa(failed)+" failed")
	w.Render(s.theme.Sep, "  ·  ")
	w.Render(s.theme.Skip, strconv.Itoa(skipped)+" skipped")
	w.Newline()
}
