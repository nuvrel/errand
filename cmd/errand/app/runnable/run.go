package runnable

import (
	"fmt"
	"os"
	"slices"
	"time"

	"github.com/hashicorp/hcl/v2"
	"github.com/nuvrel/errand/cmd/errand/app"
	"github.com/nuvrel/errand/cmd/errand/app/ui/format"
	"github.com/nuvrel/errand/cmd/errand/app/ui/render/renderer"
	"github.com/nuvrel/errand/cmd/errand/app/ui/theme"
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

// NewRun returns a [cli.Runnable] that executes the requested tasks from the
// playbook files.
func NewRun() cli.Runnable {
	return func(cmd *cobra.Command, args []string) error {
		names := args

		if len(names) == 0 {
			names = []string{"default"}
		}

		dir, _ := cmd.Flags().GetString(app.FlagDir)              //nolint:errcheck
		vals, _ := cmd.Flags().GetStringToString(app.FlagVar)     //nolint:errcheck
		concurrency, _ := cmd.Flags().GetInt(app.FlagConcurrency) //nolint:errcheck
		echo, _ := cmd.Flags().GetBool(app.FlagEcho)              //nolint:errcheck
		forward, _ := cmd.Flags().GetBool(app.FlagExitCode)       //nolint:errcheck

		cwd, err := os.Getwd()
		if err != nil {
			return fmt.Errorf("get working directory: %w", err)
		}

		t := theme.New()
		c := theme.DiagConfig(t)

		rdr := renderer.NewStyled(cmd.ErrOrStderr(), t, c)
		lst := format.NewPrefixed(cmd.OutOrStdout(), cmd.ErrOrStderr(), echo, t, c)

		fail := func(diags hcl.Diagnostics) error {
			rdr.Diagnostics(diags)

			return &cli.SilentExitError{Code: 1}
		}

		pb, diags := playbook.LoadDir(dir)
		if diags.HasErrors() {
			return fail(diags)
		}

		rdr.SetFiles(pb.Files)
		lst.SetFiles(pb.Files)
		lst.SetNames(pb.TaskNames())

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

		rt := &orchestrator.Runtime{
			Playbook:      pb,
			EvalContext:   eval.NewContext(eval.WithVariables(vars)),
			Listener:      lst,
			InvocationDir: cwd,
		}

		r := runner.New(g, rt, concurrency)

		started := time.Now()
		results := r.Run(cmd.Context(), targets)
		elapsed := time.Since(started)

		rdr.Finished(elapsed, results)

		if !slices.ContainsFunc(results, func(r orchestrator.Result) bool { return r.Failed }) {
			return nil
		}

		return app.ExitCode(results, forward)
	}
}
