package main

import (
	"os"

	"github.com/nuvrel/errand/cmd/errand/app/command"
	"github.com/nuvrel/errand/cmd/errand/app/runnable"
	"github.com/nuvrel/errand/pkg/cli"
	"github.com/nuvrel/errand/pkg/version"
)

func main() {
	root := command.NewRoot()

	root.AddCommand(
		command.NewInit(runnable.NewInit()),
		command.NewList(runnable.NewList()),
		command.NewRun(runnable.NewRun()),
		version.NewCommand(root.OutOrStdout()),
	)

	if err := root.Execute(); err != nil {
		os.Exit(cli.ExitCode(err))
	}
}
