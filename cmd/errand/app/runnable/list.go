package runnable

import (
	"errors"

	"github.com/nuvrel/errand/pkg/cli"
	"github.com/spf13/cobra"
)

// NewList returns a Runnable that lists the tasks defined in the playbook
// files.
func NewList() cli.Runnable {
	return func(cmd *cobra.Command, args []string) error {
		return errors.New("list unimplemented")
	}
}
