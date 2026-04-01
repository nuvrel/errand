package app_test

import (
	"testing"

	"github.com/nuvrel/errand/cmd/errand/app"
	"github.com/nuvrel/errand/internal/orchestrator"
	"github.com/nuvrel/errand/pkg/cli"
	"github.com/stretchr/testify/assert"
)

func TestExitCode(t *testing.T) {
	t.Parallel()

	t.Run("single failure forwards exit code when flag is set", func(t *testing.T) {
		t.Parallel()

		got := app.ExitCode([]orchestrator.Result{{Name: "build", ExitCode: 42, Failed: true}}, true)

		assert.Equal(t, &cli.SilentExitError{Code: 42}, got)
	})

	t.Run("single failure with zero shell exit code returns 1", func(t *testing.T) {
		t.Parallel()

		got := app.ExitCode([]orchestrator.Result{{Name: "build", Failed: true}}, true)

		assert.Equal(t, &cli.SilentExitError{Code: 1}, got)
	})

	t.Run("single failure without forward flag returns 1", func(t *testing.T) {
		t.Parallel()

		got := app.ExitCode([]orchestrator.Result{{Name: "build", ExitCode: 42, Failed: true}}, false)

		assert.Equal(t, &cli.SilentExitError{Code: 1}, got)
	})

	t.Run("multiple failures return 2", func(t *testing.T) {
		t.Parallel()

		got := app.ExitCode([]orchestrator.Result{
			{Name: "build", ExitCode: 1, Failed: true},
			{Name: "test", ExitCode: 2, Failed: true},
		}, true)

		assert.Equal(t, &cli.SilentExitError{Code: 2}, got)
	})

	t.Run("multiple failures return 2 regardless of forward flag", func(t *testing.T) {
		t.Parallel()

		got := app.ExitCode([]orchestrator.Result{
			{Name: "build", ExitCode: 1, Failed: true},
			{Name: "test", ExitCode: 2, Failed: true},
		}, false)

		assert.Equal(t, &cli.SilentExitError{Code: 2}, got)
	})

	t.Run("no failures return 1 as safe default", func(t *testing.T) {
		t.Parallel()

		got := app.ExitCode([]orchestrator.Result{{Name: "build"}}, true)

		assert.Equal(t, &cli.SilentExitError{Code: 1}, got)
	})
}
