package command

import (
	"github.com/nuvrel/errand/cmd/errand/app"
	"github.com/nuvrel/errand/pkg/cli"
	"github.com/spf13/cobra"
)

// NewInit returns the cobra.Command for the "init" sub-command.
func NewInit(r cli.Runnable) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "init",
		Short: "Initialises a new playbook file in the target directory",
		Args:  cobra.NoArgs,
		RunE:  r,
	}

	{
		flags := cmd.Flags()

		flags.BoolP(app.FlagForce, "f", false, "overwrite an existing playbook file")
	}

	return cmd
}
