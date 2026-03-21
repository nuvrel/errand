package shell_test

import (
	"context"
	"errors"
	"io"
	"testing"

	"github.com/nuvrel/errand/pkg/shell"
	"github.com/stretchr/testify/assert"
)

func TestExitCodeFrom(t *testing.T) {
	t.Parallel()

	t.Run("extracts code from shell exit error", func(t *testing.T) {
		t.Parallel()

		prog := &shell.Program{Name: "test", Src: "exit 42"}
		streams := &shell.Streams{Stdout: io.Discard, Stderr: io.Discard}

		err := shell.Run(context.Background(), prog, streams)

		assert.Equal(t, 42, shell.ExitCodeFrom(err))
	})

	t.Run("returns zero for non-shell error", func(t *testing.T) {
		t.Parallel()

		assert.Equal(t, 0, shell.ExitCodeFrom(errors.New("something went wrong")))
	})
}
