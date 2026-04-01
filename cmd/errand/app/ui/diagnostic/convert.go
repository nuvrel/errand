package diagnostic

import (
	"github.com/hashicorp/hcl/v2"
	"github.com/nuvrel/diag"
	"github.com/nuvrel/errand/internal/playbook"
)

// Convert translates a single [hcl.Diagnostic] into a [diag.Diagnostic].
// When files is non-nil and the diagnostic has a source range, a code
// snippet is attached using the source bytes from the matching file.
func Convert(d *hcl.Diagnostic, files playbook.Files) diag.Diagnostic {
	var out diag.Diagnostic

	//nolint:exhaustive
	switch d.Severity {
	case hcl.DiagError:
		out = diag.NewError(d.Summary)
	case hcl.DiagWarning:
		out = diag.NewWarning(d.Summary)
	}

	if d.Detail != "" {
		out = out.Detail(d.Detail)
	}

	if d.Subject == nil {
		return out
	}

	f, ok := files[d.Subject.Filename]
	if !ok {
		return out
	}

	snippet := diag.NewSnippet(f.Bytes).
		File(d.Subject.Filename).
		From(d.Subject.Start.Line, d.Subject.Start.Column).
		To(d.Subject.End.Line, d.Subject.End.Column)

	return out.Snippet(snippet)
}

// ConvertAll translates a slice of [hcl.Diagnostics] into
// [diag.Diagnostics], skipping non-error and non-warning entries.
func ConvertAll(diags hcl.Diagnostics, files playbook.Files) []diag.Diagnostic {
	out := make([]diag.Diagnostic, 0, len(diags))

	for _, d := range diags {
		if d.Severity != hcl.DiagError && d.Severity != hcl.DiagWarning {
			continue
		}

		out = append(out, Convert(d, files))
	}

	return out
}
