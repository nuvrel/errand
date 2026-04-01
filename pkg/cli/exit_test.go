package cli_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/nuvrel/errand/pkg/cli"
	"github.com/stretchr/testify/assert"
)

func TestExitCode(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		err  error
		want int
	}{
		{"returns code from exit error", &cli.SilentExitError{Code: 2}, 2},
		{"defaults to 1 for generic error", errors.New("fail"), 1},
		{"returns code from wrapped exit error", fmt.Errorf("wrap: %w", &cli.SilentExitError{Code: 3}), 3},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, c.want, cli.ExitCode(c.err))
		})
	}
}
