package format

import (
	"bytes"
	"fmt"
	"io"
	"strings"
	"time"

	"charm.land/lipgloss/v2"
	"github.com/hashicorp/hcl/v2"
	"github.com/nuvrel/diag"
	"github.com/nuvrel/errand/cmd/errand/app/ui/diagnostic"
	"github.com/nuvrel/errand/cmd/errand/app/ui/theme"
	"github.com/nuvrel/errand/internal/orchestrator/listener"
	"github.com/nuvrel/errand/internal/playbook"
	"github.com/nuvrel/errand/pkg/writer"
)

var (
	_ listener.Listener = (*Prefixed)(nil)
)

// Prefixed is a Listener that writes each line of task output prefixed with the
// styled task name.
type Prefixed struct {
	stdout io.Writer
	stderr io.Writer
	echo   bool
	theme  theme.Theme
	config diag.Config
	pad    int
	files  playbook.Files
}

// NewPrefixed creates a Prefixed listener.
func NewPrefixed(stdout, stderr io.Writer, echo bool, t theme.Theme, c diag.Config) *Prefixed {
	return &Prefixed{
		stdout: stdout,
		stderr: stderr,
		echo:   echo,
		theme:  t,
		config: c,
	}
}

// SetNames computes the name padding from the provided task names.
// It must be called before execution begins to ensure consistent column
// alignment.
func (p *Prefixed) SetNames(names []string) {
	for _, n := range names {
		if len(n) > p.pad {
			p.pad = len(n)
		}
	}
}

// SetFiles enables source-snippet rendering in diagnostic output.
func (p *Prefixed) SetFiles(files playbook.Files) {
	p.files = files
}

func (p *Prefixed) Writers(name string) (io.WriteCloser, io.WriteCloser) {
	prefix := p.prefix(name)
	dot := p.theme.Dot.Render("·")

	stdout := &line{w: writer.NewStyled(p.stdout), prefix: prefix, dot: dot, style: p.theme.Output}
	stderr := &line{w: writer.NewStyled(p.stderr), prefix: prefix, dot: dot, style: p.theme.Output}

	return stdout, stderr
}

func (p *Prefixed) CommandEcho(name, src string) {
	if !p.echo {
		return
	}

	w := writer.NewStyled(p.stderr)

	w.Text(p.prefix(name))
	w.Render(p.theme.Sigil, "$")
	w.Text("  ")
	w.Render(p.theme.Echo, src)
	w.Newline()
}

func (p *Prefixed) NodeFinished(name string, _ time.Duration, diags hcl.Diagnostics) {
	var (
		errors hcl.Diagnostics
	)

	for _, d := range diags {
		if d.Severity == hcl.DiagError {
			errors = append(errors, d)
		}
	}

	if len(errors) == 0 {
		return
	}

	p.renderErrors(name, errors)
}

func (p *Prefixed) renderErrors(name string, diags hcl.Diagnostics) {
	p.config.SkipHeader = true
	p.config.SkipDetail = true

	w := writer.NewStyled(p.stderr)
	pr := diag.NewPrinter(p.stderr, p.config)

	prefix := p.prefix(name)
	indent := strings.Repeat(" ", p.pad+4)

	for _, d := range diags {
		w.Text(prefix)
		w.Render(p.theme.Error.UnsetBold(), "✗")
		w.Text("  ")
		w.Render(p.theme.Error, d.Summary)
		w.Newline()

		if d.Detail != "" {
			w.Text(indent)
			w.Render(p.theme.Muted, "↳")
			w.Text("  ")
			w.Render(p.theme.Detail, d.Detail)
			w.Newline()
		}

		pr.Print(diagnostic.Convert(d, p.files))
	}
}

func (p *Prefixed) prefix(name string) string {
	return "  " + p.theme.Name.Render(fmt.Sprintf("%-*s", p.pad, name)) + "  "
}

type line struct {
	w      *writer.Styled
	prefix string
	dot    string
	style  lipgloss.Style
	buf    []byte
}

func (l *line) Write(p []byte) (int, error) {
	l.buf = append(l.buf, p...)

	for {
		i := bytes.IndexByte(l.buf, '\n')

		if i < 0 {
			break
		}

		l.writeLine(string(l.buf[:i]))

		l.buf = l.buf[i+1:]
	}

	return len(p), nil
}

// Close flushes any remaining buffered bytes as a final prefixed line.
func (l *line) Close() error {
	if len(l.buf) == 0 {
		return nil
	}

	l.writeLine(string(l.buf))

	l.buf = nil

	return nil
}

func (l *line) writeLine(text string) {
	l.w.Text(l.prefix)
	l.w.Text(l.dot)
	l.w.Text("  ")
	l.w.Render(l.style, text)
	l.w.Newline()
}
