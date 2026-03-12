package runnable

import (
	"errors"

	"github.com/nuvrel/errand/pkg/cli"
	"github.com/spf13/cobra"
)

// NewInit returns a Runnable that initialises a new playbook file in the target
// directory.
func NewInit() cli.Runnable {
	return func(cmd *cobra.Command, args []string) error {
		return errors.New("init unimplemented")
	}
}
