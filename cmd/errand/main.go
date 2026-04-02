package main

import (
	"context"
	"os"

	"charm.land/fang/v2"
	"github.com/nuvrel/errand/cmd/errand/app/command"
	"github.com/nuvrel/errand/cmd/errand/app/runnable"
	"github.com/nuvrel/errand/cmd/errand/app/ui/render"
	"github.com/nuvrel/errand/cmd/errand/app/ui/theme"
	"github.com/nuvrel/errand/pkg/cli"
)

func main() {
	root := command.NewRoot()

	root.AddCommand(
		command.NewRun(runnable.NewRun()),
	)

	t := theme.New()

	if err := fang.Execute(
		context.Background(),
		root,
		fang.WithoutVersion(),
		fang.WithColorSchemeFunc(theme.FangScheme),
		fang.WithErrorHandler(render.FangHandler(t)),
	); err != nil {
		os.Exit(cli.ExitCode(err))
	}
}
