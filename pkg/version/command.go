package version

import (
	"fmt"
	"io"

	"github.com/spf13/cobra"
)

// NewCommand returns a [cobra.Command] that prints the version and build
// information to the given [io.Writer].
func NewCommand(w io.Writer) *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print the version",
		Long:  "Print the version and build information.",
		RunE: func(cmd *cobra.Command, args []string) error {
			_, err := fmt.Fprintln(w, cmd.Root().Version)
			if err != nil {
				return fmt.Errorf("write version: %w", err)
			}

			return nil
		},
	}
}
