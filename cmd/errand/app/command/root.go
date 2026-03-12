package command

import (
	"github.com/nuvrel/errand/cmd/errand/app"
	"github.com/nuvrel/errand/pkg/version"
	"github.com/spf13/cobra"
)

// NewRoot returns the root cobra.Command.
func NewRoot() *cobra.Command {
	cmd := &cobra.Command{
		Use:     app.Name,
		Version: version.Get().String(),
	}

	{
		flags := cmd.PersistentFlags()

		flags.StringP(app.FlagDir, "d", ".", "directory containing playbook files")
	}

	return cmd
}
