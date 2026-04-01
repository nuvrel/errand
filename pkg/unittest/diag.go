package unittest

import (
	"slices"
	"testing"

	"github.com/hashicorp/hcl/v2"
)

// AssertDiagHasError asserts that diags contains at least one error
// [hcl.Diagnostic] with the given summary.
// On failure it reports the missing summary and logs all summaries present
// in diags.
func AssertDiagHasError(t *testing.T, diags hcl.Diagnostics, want string) {
	t.Helper()

	if slices.ContainsFunc(diags, func(d *hcl.Diagnostic) bool {
		return d.Severity == hcl.DiagError && d.Summary == want
	}) {
		return
	}

	got := make([]string, len(diags))

	for i, d := range diags {
		got[i] = d.Summary
	}

	t.Errorf("missing diagnostic %q, got: %q", want, got)
}
