package app

import (
	"github.com/nuvrel/errand/internal/orchestrator"
	"github.com/nuvrel/errand/pkg/cli"
)

// ExitCode resolves the process exit code for a failed run.
// When exactly one task failed and forward is true, the task's shell exit
// code is forwarded. When multiple tasks failed, 2 is returned to signal a
// multi-task failure distinct from any single exit code. Otherwise 1 is
// returned.
func ExitCode(results []orchestrator.Result, forward bool) *cli.SilentExitError {
	var failed []orchestrator.Result

	for _, r := range results {
		if r.Failed {
			failed = append(failed, r)
		}
	}

	switch {
	case len(failed) == 1 && forward && failed[0].ExitCode != 0:
		return &cli.SilentExitError{Code: failed[0].ExitCode}
	//nolint:mnd
	case len(failed) >= 2:
		return &cli.SilentExitError{Code: 2}
	default:
		return &cli.SilentExitError{Code: 1}
	}
}
