package command

import (
	"github.com/nuvrel/errand/cmd/errand/app"
	"github.com/nuvrel/errand/pkg/cli"
	"github.com/spf13/cobra"
)

// NewList returns the cobra.Command for the "list" sub-command.
func NewList(r cli.Runnable) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: "Lists the tasks defined in the playbook files",
		Args:  cobra.NoArgs,
		RunE:  r,
	}

	{
		flags := cmd.Flags()

		flags.BoolP(app.FlagNames, "n", false, "print only task names, one per line")
	}

	return cmd
}
