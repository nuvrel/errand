package render_test

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/hashicorp/hcl/v2"
	"github.com/nuvrel/errand/cmd/errand/app/render"
	"github.com/nuvrel/errand/internal/orchestrator"
	"github.com/stretchr/testify/assert"
)

func TestText(t *testing.T) {
	t.Parallel()

	t.Run("diagnostics renders error diags to stderr", func(t *testing.T) {
		t.Parallel()

		var (
			stderr bytes.Buffer
		)

		r := render.NewText(&stderr)

		r.Diagnostics(hcl.Diagnostics{
			{Severity: hcl.DiagError, Summary: "file not found", Detail: "check the path"},
		})

		assert.Contains(t, stderr.String(), "error: file not found: check the path")
	})

	t.Run("diagnostics skips non-error diags", func(t *testing.T) {
		t.Parallel()

		var (
			stderr bytes.Buffer
		)

		r := render.NewText(&stderr)

		r.Diagnostics(hcl.Diagnostics{
			{Severity: hcl.DiagWarning, Summary: "deprecated usage"},
		})

		assert.Empty(t, stderr.String())
	})

	t.Run("diagnostics omits detail when empty", func(t *testing.T) {
		t.Parallel()

		var (
			stderr bytes.Buffer
		)

		r := render.NewText(&stderr)

		r.Diagnostics(hcl.Diagnostics{
			{Severity: hcl.DiagError, Summary: "no detail"},
		})

		assert.Equal(t, "error: no detail\n", stderr.String())
	})

	t.Run("finished renders summary table", func(t *testing.T) {
		t.Parallel()

		var (
			stderr bytes.Buffer
		)

		r := render.NewText(&stderr)

		r.Finished([]orchestrator.Result{
			{Name: "build", Elapsed: 500 * time.Millisecond},
			{Name: "test", Elapsed: 2 * time.Second, Failed: true},
			{Name: "lint", Skipped: true},
		})

		out := stderr.String()

		assert.Contains(t, out, "  ok    build")
		assert.Contains(t, out, "  fail  test")
		assert.Contains(t, out, "  skip  lint")
		assert.True(t, strings.Count(out, strings.Repeat("-", 40)) == 2)
	})

	t.Run("finished skips non-executed non-skipped nodes", func(t *testing.T) {
		t.Parallel()

		var (
			stderr bytes.Buffer
		)

		r := render.NewText(&stderr)

		r.Finished([]orchestrator.Result{
			{Name: "unreachable"},
			{Name: "build", Elapsed: 100 * time.Millisecond},
		})

		out := stderr.String()

		assert.NotContains(t, out, "unreachable")
		assert.Contains(t, out, "build")
	})
}
