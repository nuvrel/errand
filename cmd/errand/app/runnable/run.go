package runnable

import (
	"fmt"
	"os"
	"slices"

	"github.com/hashicorp/hcl/v2"
	"github.com/nuvrel/errand/cmd/errand/app"
	"github.com/nuvrel/errand/cmd/errand/app/format"
	"github.com/nuvrel/errand/cmd/errand/app/render"
	"github.com/nuvrel/errand/internal/eval"
	"github.com/nuvrel/errand/internal/eval/variable"
	"github.com/nuvrel/errand/internal/graph"
	"github.com/nuvrel/errand/internal/orchestrator"
	"github.com/nuvrel/errand/internal/orchestrator/runner"
	"github.com/nuvrel/errand/internal/orchestrator/target"
	"github.com/nuvrel/errand/internal/playbook"
	"github.com/nuvrel/errand/pkg/cli"
	"github.com/spf13/cobra"
)

// NewRun returns a Runnable that executes the requested tasks from the playbook
// files.
func NewRun() cli.Runnable {
	return func(cmd *cobra.Command, args []string) error {
		names := args

		if len(names) == 0 {
			names = []string{"default"}
		}

		dir, _ := cmd.Flags().GetString(app.FlagDir)
		vals, _ := cmd.Flags().GetStringToString(app.FlagVar)
		concurrency, _ := cmd.Flags().GetInt(app.FlagConcurrency)
		echo, _ := cmd.Flags().GetBool(app.FlagEcho)
		forward, _ := cmd.Flags().GetBool(app.FlagExitCode)

		cwd, err := os.Getwd()
		if err != nil {
			return fmt.Errorf("get working directory: %w", err)
		}

		renderer := render.NewText(cmd.ErrOrStderr())

		fail := func(diags hcl.Diagnostics) error {
			renderer.Diagnostics(diags)

			return &cli.SilentExit{Code: 1}
		}

		pb, diags := playbook.LoadDir(dir)
		if diags.HasErrors() {
			return fail(diags)
		}

		vars, diags := variable.PrepareValues(pb.Variables, cli.Values(vals))
		if diags.HasErrors() {
			return fail(diags)
		}

		g, diags := graph.NewBuilder(pb).Build()
		if diags.HasErrors() {
			return fail(diags)
		}

		targets, diags := target.Resolve(names, pb)
		if diags.HasErrors() {
			return fail(diags)
		}

		lst := format.NewPrefixed(cmd.OutOrStdout(), cmd.ErrOrStderr(), echo)

		rt := &orchestrator.Runtime{
			Playbook:      pb,
			EvalContext:   eval.NewContext(eval.WithVariables(vars)),
			Listener:      lst,
			InvocationDir: cwd,
		}

		r := runner.New(g, rt, concurrency)

		results := r.Run(cmd.Context(), targets)

		renderer.Finished(results)

		if !slices.ContainsFunc(results, func(r orchestrator.Result) bool { return r.Failed }) {
			return nil
		}

		return app.ExitCode(results, forward)
	}
}
