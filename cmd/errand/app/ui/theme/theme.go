package theme

import (
	"image/color"
	"os"
	"strings"

	"charm.land/fang/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/colorprofile"
	"github.com/charmbracelet/x/exp/charmtone"
	"github.com/nuvrel/diag"
)

// Theme holds the pre-built lipgloss styles used across all rendering layers
// of the errand CLI.
type Theme struct {
	// Listener styles used during live task execution.
	Name   lipgloss.Style
	Echo   lipgloss.Style
	Sigil  lipgloss.Style
	Dot    lipgloss.Style
	Output lipgloss.Style

	// Summary styles used in the post-run table.
	Rule    lipgloss.Style
	Ok      lipgloss.Style
	Fail    lipgloss.Style
	Skip    lipgloss.Style
	Elapsed lipgloss.Style
	Footer  lipgloss.Style
	Sep     lipgloss.Style

	// Diagnostic styles mapped into [diag.Theme].
	Error   lipgloss.Style
	Warning lipgloss.Style
	Message lipgloss.Style
	Detail  lipgloss.Style
	Muted   lipgloss.Style
}

// New creates a [Theme] with the default color palette.
func New() Theme {
	return Theme{
		Name:   lipgloss.NewStyle().Bold(true),
		Echo:   lipgloss.NewStyle(),
		Sigil:  lipgloss.NewStyle().Foreground(charmtone.Squid),
		Dot:    lipgloss.NewStyle().Foreground(charmtone.Oyster),
		Output: lipgloss.NewStyle().Foreground(charmtone.Squid),

		Rule:    lipgloss.NewStyle().Foreground(charmtone.Oyster),
		Ok:      lipgloss.NewStyle().Foreground(charmtone.Guac).Bold(true),
		Fail:    lipgloss.NewStyle().Foreground(charmtone.Coral),
		Skip:    lipgloss.NewStyle().Foreground(charmtone.Squid),
		Elapsed: lipgloss.NewStyle().Foreground(charmtone.Squid),
		Footer:  lipgloss.NewStyle().Foreground(charmtone.Squid),
		Sep:     lipgloss.NewStyle().Foreground(charmtone.Oyster),

		Error:   lipgloss.NewStyle().Foreground(charmtone.Coral).Bold(true),
		Warning: lipgloss.NewStyle().Foreground(charmtone.Tang).Bold(true),
		Message: lipgloss.NewStyle().Bold(true),
		Detail:  lipgloss.NewStyle(),
		Muted:   lipgloss.NewStyle().Foreground(charmtone.Squid),
	}
}

// DiagConfig builds a [diag.Config] that maps the given [Theme] into the
// diagnostic printer's visual settings.
//
//nolint:mnd
func DiagConfig(t Theme) diag.Config {
	return diag.Config{
		Profile:        colorprofile.Detect(os.Stdout, os.Environ()),
		Characters:     diag.DefaultCharacters(),
		Prefixes:       diag.DefaultPrefixes(),
		SeverityLabels: diag.DefaultSeverityLabels(),
		DetailPad:      2,
		Margin:         2,
		Theme: diag.Theme{
			Error:   t.Error,
			Warning: t.Warning,
			Message: t.Message,
			Detail:  t.Detail,
			Help:    lipgloss.NewStyle().Foreground(charmtone.Malibu),
			Note:    t.Muted,
			Muted:   t.Muted,
		},
		HeaderFunc: func(sev diag.Severity, _, _, message string) string {
			var (
				sigil string
				style lipgloss.Style
			)

			switch sev {
			case diag.SeverityError:
				sigil, style = "✗", t.Error
			case diag.SeverityWarning:
				sigil, style = "⚠", t.Warning
			}

			return style.UnsetBold().Render(sigil) + "  " + style.Render(message)
		},
		DetailFunc: func(detail []string) string {
			return t.Muted.Render("↳") + "  " + t.Detail.Render(strings.Join(detail, "\n"))
		},
	}
}

// FangScheme builds a [fang.ColorScheme] that adapts to the terminal's light
// or dark background using the provided color resolver.
func FangScheme(c lipgloss.LightDarkFunc) fang.ColorScheme {
	return fang.ColorScheme{
		Base:           c(charmtone.Charcoal, charmtone.Ash),
		Title:          charmtone.Squid,
		Description:    c(charmtone.Charcoal, charmtone.Ash),
		Codeblock:      c(charmtone.Salt, lipgloss.Color("#2F2E36")),
		Program:        charmtone.Squid,
		DimmedArgument: c(charmtone.Squid, charmtone.Oyster),
		Comment:        c(charmtone.Squid, lipgloss.Color("#747282")),
		Flag:           charmtone.Squid,
		FlagDefault:    charmtone.Oyster,
		Command:        charmtone.Squid,
		QuotedString:   charmtone.Oyster,
		Argument:       c(charmtone.Charcoal, charmtone.Ash),
		Help:           c(charmtone.Charcoal, charmtone.Ash),
		Dash:           c(charmtone.Charcoal, charmtone.Ash),
		ErrorHeader:    [2]color.Color{charmtone.Butter, charmtone.Cherry},
		ErrorDetails:   charmtone.Squid,
	}
}
