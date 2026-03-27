package render

import (
	"errors"
	"io"

	"charm.land/fang/v2"
	"github.com/nuvrel/errand/cmd/errand/app/ui/theme"
	"github.com/nuvrel/errand/pkg/cli"
	"github.com/nuvrel/errand/pkg/writer"
)

// FangHandler returns a fang.ErrorHandler that renders errors using the errand
// visual language.
func FangHandler(t theme.Theme) fang.ErrorHandler {
	return func(w io.Writer, _ fang.Styles, err error) {
		if _, ok := errors.AsType[*cli.SilentExit](err); ok {
			return
		}

		s := writer.NewStyled(w)

		s.Text("  ")
		s.Render(t.Error.UnsetBold(), "✗")
		s.Text("  ")
		s.Render(t.Error, err.Error())
		s.Newline()

		if _, ok := errors.AsType[*cli.UsageError](err); ok {
			s.Text("  ")
			s.Render(t.Muted, "↳")
			s.Text("  ")
			s.Render(t.Muted, "Try --help for usage.")
			s.Newline()
		}
	}
}
