package renderer

import (
	"bytes"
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
)

var _ Renderer = (*Styled)(nil)

// Styled is a [Renderer] that writes styled, colored output to stderr.
type Styled struct {
	stderr io.Writer
	theme  theme.Theme
	config diag.Config
	files  playbook.Files
}

// NewStyled creates a [Styled] renderer.
func NewStyled(stderr io.Writer, t theme.Theme, c diag.Config) *Styled {
	return &Styled{stderr: stderr, theme: t, config: c}
}

// SetFiles enables source-snippet rendering in diagnostic output.
func (s *Styled) SetFiles(files playbook.Files) {
	s.files = files
}

// Diagnostics implements [Renderer].
func (s *Styled) Diagnostics(diags hcl.Diagnostics) {
	converted := diagnostic.ConvertAll(diags, s.files)

	if len(converted) == 0 {
		return
	}

	pr := diag.NewPrinter(s.stderr, s.config)

	pr.Print(converted...) //nolint:errcheck
}

// Finished implements [Renderer].
func (s *Styled) Finished(elapsed time.Duration, results []orchestrator.Result) {
	width := s.maxWidth(results)
	rule := "  " + s.theme.Rule.Render(strings.Repeat("─", 50)) //nolint:mnd

	var (
		buf       bytes.Buffer
		succeeded int
		failed    int
		skipped   int
	)

	buf.WriteByte('\n')
	buf.WriteString(rule)
	buf.WriteByte('\n')
	buf.WriteByte('\n')

	for _, r := range results {
		if r.Elapsed == 0 && !r.Skipped {
			continue
		}

		switch {
		case r.Failed:
			failed++
		case r.Skipped:
			skipped++
		default:
			succeeded++
		}

		s.renderResult(&buf, r, width)
	}

	buf.WriteByte('\n')
	buf.WriteString(rule)
	buf.WriteByte('\n')
	buf.WriteByte('\n')

	s.renderFooter(&buf, elapsed, succeeded, failed, skipped)

	s.stderr.Write(buf.Bytes()) //nolint:errcheck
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

func (s *Styled) renderResult(buf *bytes.Buffer, r orchestrator.Result, width int) {
	name := fmt.Sprintf("%-*s", width, r.Name)

	switch {
	case r.Failed:
		buf.WriteString("    ")
		buf.WriteString(s.theme.Fail.Render("✗"))
		buf.WriteString("  ")
		buf.WriteString(s.theme.Fail.Render(name))
		buf.WriteString("  ")
		buf.WriteString(s.theme.Fail.Render(r.Elapsed.String()))
		buf.WriteByte('\n')
	case r.Skipped:
		buf.WriteString("    ")
		buf.WriteString(s.theme.Skip.Render("–"))
		buf.WriteString("  ")
		buf.WriteString(s.theme.Skip.Render(name))
		buf.WriteString("  ")
		buf.WriteString(s.theme.Skip.Render("skipped"))
		buf.WriteByte('\n')
	default:
		buf.WriteString("    ")
		buf.WriteString(s.theme.Ok.Render("✓"))
		buf.WriteString("  ")
		buf.WriteString(s.theme.Ok.Render(name))
		buf.WriteString("  ")
		buf.WriteString(s.theme.Elapsed.Render(r.Elapsed.String()))
		buf.WriteByte('\n')
	}
}

func (s *Styled) renderFooter(buf *bytes.Buffer, elapsed time.Duration, succeeded, failed, skipped int) {
	buf.WriteString("  ")
	buf.WriteString(s.theme.Footer.Render("elapsed  " + elapsed.String()))
	buf.WriteString(s.theme.Sep.Render("  ·  "))
	buf.WriteString(s.theme.Ok.Render(strconv.Itoa(succeeded) + " succeeded"))
	buf.WriteString(s.theme.Sep.Render("  ·  "))
	buf.WriteString(s.theme.Fail.Render(strconv.Itoa(failed) + " failed"))
	buf.WriteString(s.theme.Sep.Render("  ·  "))
	buf.WriteString(s.theme.Skip.Render(strconv.Itoa(skipped) + " skipped"))
	buf.WriteByte('\n')
}
