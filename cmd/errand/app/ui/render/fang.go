package render

import (
	"bytes"
	"errors"
	"io"

	"charm.land/fang/v2"
	"github.com/nuvrel/errand/cmd/errand/app/ui/theme"
	"github.com/nuvrel/errand/pkg/cli"
)

// FangHandler returns a [fang.ErrorHandler] that renders errors using the
// errand visual language.
func FangHandler(t theme.Theme) fang.ErrorHandler {
	return func(w io.Writer, _ fang.Styles, err error) {
		//nolint:errcheck
		if _, ok := errors.AsType[*cli.SilentExitError](err); ok {
			return
		}

		var buf bytes.Buffer

		buf.WriteString("  ")
		buf.WriteString(t.Error.UnsetBold().Render("✗"))
		buf.WriteString("  ")
		buf.WriteString(t.Error.Render(err.Error()))
		buf.WriteByte('\n')

		//nolint:errcheck
		if _, ok := errors.AsType[*cli.UsageError](err); ok {
			buf.WriteString("  ")
			buf.WriteString(t.Muted.Render("↳"))
			buf.WriteString("  ")
			buf.WriteString(t.Muted.Render("Try --help for usage."))
			buf.WriteByte('\n')
		}

		w.Write(buf.Bytes()) //nolint:errcheck
	}
}
