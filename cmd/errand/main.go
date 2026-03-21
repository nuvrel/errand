package main

import (
	"context"
	"errors"
	"io"
	"os"

	"charm.land/fang/v2"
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

	handler := func(w io.Writer, styles fang.Styles, err error) {
		if _, ok := errors.AsType[*cli.SilentExit](err); ok {
			return
		}

		fang.DefaultErrorHandler(w, styles, err)
	}

	if err := fang.Execute(context.Background(), root, fang.WithErrorHandler(handler)); err != nil {
		os.Exit(cli.ExitCode(err))
	}
}
