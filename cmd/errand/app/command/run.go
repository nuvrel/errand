package command

import (
	"github.com/nuvrel/errand/cmd/errand/app"
	"github.com/nuvrel/errand/pkg/cli"
	"github.com/spf13/cobra"
)

// NewRun returns the cobra.Command for the "run" sub-command.
func NewRun(r cli.Runnable) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "run",
		Short: "Runs the tasks defined in the playbook files",
		RunE:  r,
	}

	{
		flags := cmd.Flags()

		flags.StringToStringP(app.FlagVar, "v", nil, "set a variable value (name=value)")
		flags.Int64P(app.FlagConcurrency, "c", 1, "max concurrent tasks (1 = sequential, 0 = unlimited)")
		flags.BoolP(app.FlagEcho, "e", true, "echo commands before executing")
		flags.BoolP(app.FlagExitCode, "x", false, "forward exit code of failed tasks")
	}

	return cmd
}
