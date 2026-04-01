package node

import (
	"context"
	"errors"
	"fmt"

	"github.com/hashicorp/hcl/v2"
	"github.com/nuvrel/errand/internal/orchestrator"
	"github.com/nuvrel/errand/internal/playbook"
	"github.com/nuvrel/errand/internal/reference"
	"github.com/nuvrel/errand/pkg/shell"
	"github.com/zclconf/go-cty/cty"
	"github.com/zclconf/go-cty/cty/convert"
	"mvdan.cc/sh/v3/syntax"
)

var (
	_ Referencer  = (*Task)(nil)
	_ Executable  = (*Task)(nil)
	_ Conditional = (*Task)(nil)
)

// Task is a graph node representing a named unit of shell work in a
// playbook.
type Task struct {
	concrete *playbook.Task
}

// NewTask returns a new [Task] node.
func NewTask(concrete *playbook.Task) *Task {
	return &Task{concrete: concrete}
}

// ID implements [Node].
func (t *Task) ID() string {
	return t.concrete.Name
}

// Ref implements [Node].
func (t *Task) Ref() reference.Ref {
	return reference.Ref{Kind: reference.KindTask, Name: t.ID()}
}

// DeclRange implements [Node].
func (t *Task) DeclRange() hcl.Range {
	return t.concrete.DeclRange
}

// References implements [Referencer].
func (t *Task) References() ([]reference.Located, hcl.Diagnostics) {
	var (
		refs  []reference.Located
		diags hcl.Diagnostics
	)

	if t.concrete.Condition != nil {
		conds, d := reference.FromExpr(t.concrete.Condition)
		diags = diags.Extend(d)

		refs = append(refs, conds...)
	}

	for _, cmd := range t.concrete.Commands {
		cmds, d := reference.FromExpr(cmd)
		diags = diags.Extend(d)

		refs = append(refs, cmds...)
	}

	for _, trav := range t.concrete.DependsOn {
		dep, d := reference.FromTraversal(trav)
		if diags = diags.Extend(d); d.HasErrors() {
			continue
		}

		refs = append(refs, dep)
	}

	return refs, diags
}

// Execute implements [Executable].
func (t *Task) Execute(ctx context.Context, rt *orchestrator.Runtime) (int, hcl.Diagnostics) {
	var diags hcl.Diagnostics

	dir := rt.WorkingDir(t.concrete.WorkingDir)

	for _, expr := range t.concrete.Commands {
		value, d := expr.Value(rt.EvalContext.ToHCLEvalContext(dir))
		if diags = diags.Extend(d); d.HasErrors() {
			continue
		}

		converted, err := convert.Convert(value, cty.String)
		if err != nil {
			diags = diags.Append(&hcl.Diagnostic{
				Severity: hcl.DiagError,
				Summary:  "Invalid command",
				Detail:   "Command must be a string value.",
				Subject:  expr.Range().Ptr(),
			})

			continue
		}

		if !converted.IsKnown() || converted.IsNull() {
			diags = diags.Append(&hcl.Diagnostic{
				Severity: hcl.DiagError,
				Summary:  "Unknown command",
				Detail:   "Command must be a known and non-null string value.",
				Subject:  expr.Range().Ptr(),
			})

			continue
		}

		src := converted.AsString()

		rt.Listener.CommandEcho(t.ID(), src)

		prog := &shell.Program{
			Name: t.ID(),
			Dir:  dir,
			Src:  src,
		}

		stdout, stderr := rt.Listener.Writers(t.ID())
		defer stdout.Close() //nolint:errcheck
		defer stderr.Close() //nolint:errcheck

		{
			err := shell.Run(ctx, prog, &shell.Streams{Stdout: stdout, Stderr: stderr})

			if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
				return 0, diags
			}

			//nolint:errcheck
			if _, ok := errors.AsType[syntax.ParseError](err); ok {
				diags = diags.Append(&hcl.Diagnostic{
					Severity: hcl.DiagError,
					Summary:  "The command could not be parsed",
					Subject:  expr.Range().Ptr(),
				})

				return 1, diags
			}

			if err != nil {
				code := shell.ExitCodeFrom(err)

				diags = diags.Append(&hcl.Diagnostic{
					Severity: hcl.DiagError,
					Summary:  "Command failed",
					Detail:   fmt.Sprintf("The command exited with status %d.", code),
					Subject:  expr.Range().Ptr(),
				})

				return code, diags
			}
		}
	}

	return 0, diags
}

// Condition implements [Conditional].
func (t *Task) Condition(rt *orchestrator.Runtime) (bool, hcl.Diagnostics) {
	if t.concrete.Condition == nil {
		return true, nil
	}

	dir := rt.WorkingDir(t.concrete.WorkingDir)

	value, diags := t.concrete.Condition.Value(rt.EvalContext.ToHCLEvalContext(dir))
	if diags.HasErrors() {
		return false, diags
	}

	converted, err := convert.Convert(value, cty.Bool)
	if err != nil {
		diags = diags.Append(&hcl.Diagnostic{
			Severity: hcl.DiagError,
			Summary:  "Invalid condition",
			Detail:   "Condition must be a boolean value.",
			Subject:  t.concrete.Condition.Range().Ptr(),
		})

		return false, diags
	}

	if !converted.IsKnown() || converted.IsNull() {
		diags = diags.Append(&hcl.Diagnostic{
			Severity: hcl.DiagError,
			Summary:  "Unknown condition",
			Detail:   "Condition must be a known and non-null boolean value.",
			Subject:  t.concrete.Condition.Range().Ptr(),
		})

		return false, diags
	}

	return converted.True(), nil
}
