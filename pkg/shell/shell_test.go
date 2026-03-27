package shell_test

import (
	"bytes"
	"context"
	"errors"
	"testing"

	"github.com/nuvrel/errand/pkg/shell"
	"github.com/stretchr/testify/assert"
	"mvdan.cc/sh/v3/syntax"
)

func TestRun(t *testing.T) {
	t.Parallel()

	t.Run("writes stdout", func(t *testing.T) {
		t.Parallel()

		var (
			stdout bytes.Buffer
			stderr bytes.Buffer
		)

		prog := &shell.Program{Name: "test", Src: `echo hello`}
		streams := &shell.Streams{Stdout: &stdout, Stderr: &stderr}

		assert.NoError(t, shell.Run(context.Background(), prog, streams))
		assert.Contains(t, stdout.String(), "hello")
	})

	t.Run("writes stderr", func(t *testing.T) {
		t.Parallel()

		var (
			stdout bytes.Buffer
			stderr bytes.Buffer
		)

		prog := &shell.Program{Name: "test", Src: `echo error >&2`}
		streams := &shell.Streams{Stdout: &stdout, Stderr: &stderr}

		assert.NoError(t, shell.Run(context.Background(), prog, streams))
		assert.Contains(t, stderr.String(), "error")
	})

	t.Run("returns parse error on invalid syntax", func(t *testing.T) {
		t.Parallel()

		var (
			buf bytes.Buffer
		)

		prog := &shell.Program{Name: "test", Src: `if`}
		streams := &shell.Streams{Stdout: &buf, Stderr: &buf}

		_, ok := errors.AsType[syntax.ParseError](shell.Run(context.Background(), prog, streams))
		assert.True(t, ok)
	})

	t.Run("returns error on non-zero exit", func(t *testing.T) {
		t.Parallel()

		var (
			buf bytes.Buffer
		)

		prog := &shell.Program{Name: "test", Src: `exit 1`}
		streams := &shell.Streams{Stdout: &buf, Stderr: &buf}

		assert.Equal(t, 1, shell.ExitCodeFrom(shell.Run(context.Background(), prog, streams)))
	})

	t.Run("runs in the given directory", func(t *testing.T) {
		t.Parallel()

		dir := t.TempDir()

		var (
			stdout bytes.Buffer
		)

		prog := &shell.Program{Name: "test", Dir: dir, Src: `pwd`}
		streams := &shell.Streams{Stdout: &stdout, Stderr: &stdout}

		assert.NoError(t, shell.Run(context.Background(), prog, streams))
		assert.Contains(t, stdout.String(), dir)
	})
}
