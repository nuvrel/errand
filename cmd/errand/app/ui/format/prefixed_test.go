package format_test

import (
	"bytes"
	"fmt"
	"testing"
	"time"

	"github.com/hashicorp/hcl/v2"
	"github.com/nuvrel/errand/cmd/errand/app/ui/format"
	"github.com/nuvrel/errand/cmd/errand/app/ui/theme"
	"github.com/stretchr/testify/assert"
)

func TestPrefixed(t *testing.T) {
	t.Parallel()

	t.Run("writers returns prefixed line writers", func(t *testing.T) {
		t.Parallel()

		var stdout bytes.Buffer

		th := theme.New()
		p := format.NewPrefixed(&stdout, &bytes.Buffer{}, false, th, theme.DiagConfig(th))
		p.SetNames([]string{"build"})

		out, _ := p.Writers("build")
		fmt.Fprintln(out, "hello") //nolint:errcheck
		assert.NoError(t, out.Close())

		assert.Contains(t, stdout.String(), "build")
		assert.Contains(t, stdout.String(), "·")
		assert.Contains(t, stdout.String(), "hello")
	})

	t.Run("command echo prints to stderr when enabled", func(t *testing.T) {
		t.Parallel()

		var stderr bytes.Buffer

		th := theme.New()
		p := format.NewPrefixed(&bytes.Buffer{}, &stderr, true, th, theme.DiagConfig(th))
		p.SetNames([]string{"build"})

		p.CommandEcho("build", "go build ./...")

		assert.Contains(t, stderr.String(), "build")
		assert.Contains(t, stderr.String(), "$")
		assert.Contains(t, stderr.String(), "go build ./...")
	})

	t.Run("command echo is silent when disabled", func(t *testing.T) {
		t.Parallel()

		var stderr bytes.Buffer

		th := theme.New()
		p := format.NewPrefixed(&bytes.Buffer{}, &stderr, false, th, theme.DiagConfig(th))

		p.CommandEcho("build", "go build ./...")

		assert.Empty(t, stderr.String())
	})

	t.Run("node finished renders error diagnostics", func(t *testing.T) {
		t.Parallel()

		var stderr bytes.Buffer

		th := theme.New()
		p := format.NewPrefixed(&bytes.Buffer{}, &stderr, false, th, theme.DiagConfig(th))

		p.NodeFinished("build", time.Second, hcl.Diagnostics{
			{Severity: hcl.DiagError, Summary: "Command failed", Detail: "The command exited with status 1."},
		})

		assert.Contains(t, stderr.String(), "✗")
		assert.Contains(t, stderr.String(), "Command failed")
		assert.Contains(t, stderr.String(), "The command exited with status 1.")
	})

	t.Run("node finished skips non-error diagnostics", func(t *testing.T) {
		t.Parallel()

		var stderr bytes.Buffer

		th := theme.New()
		p := format.NewPrefixed(&bytes.Buffer{}, &stderr, false, th, theme.DiagConfig(th))

		p.NodeFinished("build", time.Second, hcl.Diagnostics{
			{Severity: hcl.DiagWarning, Summary: "Deprecated"},
			{Severity: hcl.DiagInvalid, Summary: "Unknown severity"},
		})

		assert.Empty(t, stderr.String())
	})

	t.Run("close flushes partial line without trailing newline", func(t *testing.T) {
		t.Parallel()

		var stdout bytes.Buffer

		th := theme.New()
		p := format.NewPrefixed(&stdout, &bytes.Buffer{}, false, th, theme.DiagConfig(th))
		p.SetNames([]string{"build"})

		out, _ := p.Writers("build")
		fmt.Fprint(out, "partial") //nolint:errcheck
		assert.NoError(t, out.Close())

		assert.Contains(t, stdout.String(), "build")
		assert.Contains(t, stdout.String(), "partial")
	})
}
