package renderer_test

import (
	"bytes"
	"testing"
	"time"

	"github.com/hashicorp/hcl/v2"
	"github.com/nuvrel/errand/cmd/errand/app/ui/render/renderer"
	"github.com/nuvrel/errand/cmd/errand/app/ui/theme"
	"github.com/nuvrel/errand/internal/orchestrator"
	"github.com/stretchr/testify/assert"
)

func TestStyledDiagnostics(t *testing.T) {
	t.Parallel()

	t.Run("renders error diagnostics", func(t *testing.T) {
		t.Parallel()

		var (
			stderr bytes.Buffer
		)

		th := theme.New()
		r := renderer.NewStyled(&stderr, th, theme.DiagConfig(th))

		r.Diagnostics(hcl.Diagnostics{
			{Severity: hcl.DiagError, Summary: "File not found", Detail: "open foo.ern: no such file"},
		})

		assert.Contains(t, stderr.String(), "✗")
		assert.Contains(t, stderr.String(), "File not found")
		assert.Contains(t, stderr.String(), "open foo.ern: no such file")
	})

	t.Run("silent when no errors or warnings", func(t *testing.T) {
		t.Parallel()

		var (
			stderr bytes.Buffer
		)

		th := theme.New()
		r := renderer.NewStyled(&stderr, th, theme.DiagConfig(th))

		r.Diagnostics(hcl.Diagnostics{
			{Severity: hcl.DiagInvalid, Summary: "Unknown severity"},
		})

		assert.Empty(t, stderr.String())
	})
}

func TestStyledFinished(t *testing.T) {
	t.Parallel()

	t.Run("renders success result with checkmark", func(t *testing.T) {
		t.Parallel()

		var (
			stderr bytes.Buffer
		)

		th := theme.New()
		r := renderer.NewStyled(&stderr, th, theme.DiagConfig(th))

		r.Finished(100*time.Millisecond, []orchestrator.Result{
			{Name: "build", Elapsed: 100 * time.Millisecond},
		})

		assert.Contains(t, stderr.String(), "✓")
		assert.Contains(t, stderr.String(), "build")
		assert.Contains(t, stderr.String(), "100ms")
	})

	t.Run("renders failure result with cross", func(t *testing.T) {
		t.Parallel()

		var (
			stderr bytes.Buffer
		)

		th := theme.New()
		r := renderer.NewStyled(&stderr, th, theme.DiagConfig(th))

		r.Finished(50*time.Millisecond, []orchestrator.Result{
			{Name: "deploy", Elapsed: 50 * time.Millisecond, Failed: true},
		})

		assert.Contains(t, stderr.String(), "✗")
		assert.Contains(t, stderr.String(), "deploy")
		assert.Contains(t, stderr.String(), "50ms")
	})

	t.Run("renders skipped result with dash", func(t *testing.T) {
		t.Parallel()

		var (
			stderr bytes.Buffer
		)

		th := theme.New()
		r := renderer.NewStyled(&stderr, th, theme.DiagConfig(th))

		r.Finished(0, []orchestrator.Result{
			{Name: "notify", Skipped: true},
		})

		assert.Contains(t, stderr.String(), "–")
		assert.Contains(t, stderr.String(), "notify")
		assert.Contains(t, stderr.String(), "skipped")
	})

	t.Run("footer shows elapsed and counts", func(t *testing.T) {
		t.Parallel()

		var (
			stderr bytes.Buffer
		)

		th := theme.New()
		r := renderer.NewStyled(&stderr, th, theme.DiagConfig(th))

		r.Finished(150*time.Millisecond, []orchestrator.Result{
			{Name: "build", Elapsed: 100 * time.Millisecond},
			{Name: "deploy", Elapsed: 50 * time.Millisecond, Failed: true},
			{Name: "notify", Skipped: true},
		})

		out := stderr.String()
		assert.Contains(t, out, "elapsed")
		assert.Contains(t, out, "150ms")
		assert.Contains(t, out, "1 succeeded")
		assert.Contains(t, out, "1 failed")
		assert.Contains(t, out, "1 skipped")
	})

	t.Run("unreachable results are omitted", func(t *testing.T) {
		t.Parallel()

		var (
			stderr bytes.Buffer
		)

		th := theme.New()
		r := renderer.NewStyled(&stderr, th, theme.DiagConfig(th))

		r.Finished(0, []orchestrator.Result{
			{Name: "unreachable"},
		})

		assert.NotContains(t, stderr.String(), "unreachable")
	})
}
