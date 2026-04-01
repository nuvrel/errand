package command

import (
	"fmt"

	"github.com/nuvrel/errand/cmd/errand/app"
	"github.com/nuvrel/errand/pkg/cli"
	"github.com/nuvrel/errand/pkg/version"
	"github.com/spf13/cobra"
)

// NewRoot returns the root [cobra.Command].
func NewRoot() *cobra.Command {
	cmd := &cobra.Command{
		Use:     app.Name,
		Version: version.Get().String(),
		Args: func(_ *cobra.Command, args []string) error {
			if len(args) > 0 {
				return &cli.UsageError{
					Err: fmt.Errorf("unknown command %q", args[0]),
				}
			}

			return nil
		},
		RunE: func(cmd *cobra.Command, _ []string) error {
			return cmd.Help()
		},
	}

	cmd.SetFlagErrorFunc(func(_ *cobra.Command, err error) error {
		return &cli.UsageError{Err: err}
	})

	{
		flags := cmd.PersistentFlags()

		flags.StringP(app.FlagDir, "d", ".", "directory containing playbook files")
	}

	return cmd
}
