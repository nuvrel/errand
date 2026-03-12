package runnable

import (
	"errors"

	"github.com/nuvrel/errand/pkg/cli"
	"github.com/spf13/cobra"
)

// NewRun returns a Runnable that executes the requested tasks from the playbook
// files.
func NewRun() cli.Runnable {
	return func(cmd *cobra.Command, args []string) error {
		return errors.New("run unimplemented")
	}
}
