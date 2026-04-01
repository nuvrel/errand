package shell

import (
	"context"
	"fmt"
	"io"
	"strings"

	"mvdan.cc/sh/v3/interp"
	"mvdan.cc/sh/v3/syntax"
)

// Program holds the source and execution context for a shell program to be
// interpreted.
type Program struct {
	Name string
	Dir  string
	Src  string
}

// Streams holds the output writers used during program execution.
type Streams struct {
	Stdout io.Writer
	Stderr io.Writer
}

// Run parses and executes the shell program described by prog, writing
// output to the provided streams.
// It returns an [error] if the source cannot be parsed or if the program
// exits with a non-zero status.
func Run(ctx context.Context, prog *Program, streams *Streams) error {
	parser := syntax.NewParser()

	file, err := parser.Parse(strings.NewReader(prog.Src), prog.Name)
	if err != nil {
		return fmt.Errorf("parse program: %w", err)
	}

	plat := platformRunnerOptions()
	opts := make([]interp.RunnerOption, 0, len(plat)+2) //nolint:mnd

	opts = append(opts, interp.StdIO(nil, streams.Stdout, streams.Stderr), interp.Dir(prog.Dir))
	opts = append(opts, plat...)

	runner, err := interp.New(opts...)
	if err != nil {
		return fmt.Errorf("create runner: %w", err)
	}

	if err := runner.Run(ctx, file); err != nil {
		return fmt.Errorf("run program: %w", err)
	}

	return nil
}
