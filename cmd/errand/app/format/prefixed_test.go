package format_test

import (
	"bytes"
	"fmt"
	"testing"
	"time"

	"github.com/hashicorp/hcl/v2"
	"github.com/nuvrel/errand/cmd/errand/app/format"
	"github.com/stretchr/testify/assert"
)

func TestPrefixed(t *testing.T) {
	t.Parallel()

	t.Run("writers returns prefixed line writers", func(t *testing.T) {
		t.Parallel()

		var (
			stdout bytes.Buffer
		)

		p := format.NewPrefixed(&stdout, &bytes.Buffer{}, false)

		out, _ := p.Writers("build")
		fmt.Fprintln(out, "hello")

		assert.Equal(t, "[build] | hello\n", stdout.String())
	})

	t.Run("command echo prints to stderr when enabled", func(t *testing.T) {
		t.Parallel()

		var (
			stderr bytes.Buffer
		)

		p := format.NewPrefixed(&bytes.Buffer{}, &stderr, true)

		p.CommandEcho("build", "go build ./...")

		assert.Equal(t, "[build] $ go build ./...\n", stderr.String())
	})

	t.Run("command echo is silent when disabled", func(t *testing.T) {
		t.Parallel()

		var (
			stderr bytes.Buffer
		)

		p := format.NewPrefixed(&bytes.Buffer{}, &stderr, false)

		p.CommandEcho("build", "go build ./...")

		assert.Empty(t, stderr.String())
	})

	t.Run("node finished renders error diags with task name", func(t *testing.T) {
		t.Parallel()

		var (
			stderr bytes.Buffer
		)

		p := format.NewPrefixed(&bytes.Buffer{}, &stderr, false)

		p.NodeFinished("build", time.Second, hcl.Diagnostics{
			{Severity: hcl.DiagError, Summary: "command failed", Detail: "exit status 1"},
		})

		assert.Equal(t, "[build] error: command failed: exit status 1\n", stderr.String())
	})

	t.Run("node finished renders warning diags with task name", func(t *testing.T) {
		t.Parallel()

		var (
			stderr bytes.Buffer
		)

		p := format.NewPrefixed(&bytes.Buffer{}, &stderr, false)

		p.NodeFinished("build", time.Second, hcl.Diagnostics{
			{Severity: hcl.DiagWarning, Summary: "deprecated", Detail: "use foo instead"},
		})

		assert.Equal(t, "[build] warning: deprecated: use foo instead\n", stderr.String())
	})

	t.Run("node finished skips invalid severity diags", func(t *testing.T) {
		t.Parallel()

		var (
			stderr bytes.Buffer
		)

		p := format.NewPrefixed(&bytes.Buffer{}, &stderr, false)

		p.NodeFinished("build", time.Second, hcl.Diagnostics{
			{Severity: hcl.DiagInvalid, Summary: "unknown"},
		})

		assert.Empty(t, stderr.String())
	})
}
