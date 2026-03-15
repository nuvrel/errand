package node_test

import (
	"bytes"
	"context"
	"io"
	"testing"

	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/hclsyntax"
	"github.com/nuvrel/errand/internal/eval"
	"github.com/nuvrel/errand/internal/graph/node"
	"github.com/nuvrel/errand/internal/orchestrator"
	"github.com/nuvrel/errand/internal/playbook"
	"github.com/nuvrel/errand/internal/reference"
	"github.com/nuvrel/errand/pkg/unittest"
	"github.com/stretchr/testify/assert"
	"github.com/zclconf/go-cty/cty"
)

var (
	_ orchestrator.Output = (*output)(nil)
)

type output struct {
	stdout bytes.Buffer
	stderr bytes.Buffer
}

func (o *output) Stdout() io.Writer { return &o.stdout }
func (o *output) Stderr() io.Writer { return &o.stderr }

func TestTaskReferences(t *testing.T) {
	t.Parallel()

	t.Run("no references", func(t *testing.T) {
		t.Parallel()

		cmd, _ := hclsyntax.ParseExpression([]byte(`"go build ./..."`), "", hcl.InitialPos)

		task := node.NewTask(&playbook.Task{
			Name:     "build",
			Commands: []hcl.Expression{cmd},
		})

		refs, diags := task.References()

		assert.False(t, diags.HasErrors(), diags.Error())
		assert.Empty(t, refs)
	})

	t.Run("condition reference", func(t *testing.T) {
		t.Parallel()

		cond, _ := hclsyntax.ParseExpression([]byte("var.enabled"), "", hcl.InitialPos)
		cmd, _ := hclsyntax.ParseExpression([]byte(`"go build ./..."`), "", hcl.InitialPos)

		task := node.NewTask(&playbook.Task{
			Name:      "build",
			Condition: cond,
			Commands:  []hcl.Expression{cmd},
		})

		refs, diags := task.References()

		assert.False(t, diags.HasErrors(), diags.Error())
		assert.Len(t, refs, 1)
		assert.Equal(t, reference.KindVariable, refs[0].Kind)
		assert.Equal(t, "enabled", refs[0].Name)
	})

	t.Run("command reference", func(t *testing.T) {
		t.Parallel()

		cmd, _ := hclsyntax.ParseExpression([]byte("computed.version"), "", hcl.InitialPos)

		task := node.NewTask(&playbook.Task{
			Name:     "deploy",
			Commands: []hcl.Expression{cmd},
		})

		refs, diags := task.References()

		assert.False(t, diags.HasErrors(), diags.Error())
		assert.Len(t, refs, 1)
		assert.Equal(t, reference.KindComputed, refs[0].Kind)
		assert.Equal(t, "version", refs[0].Name)
	})

	t.Run("depends_on reference", func(t *testing.T) {
		t.Parallel()

		trv, _ := hclsyntax.ParseTraversalAbs([]byte("task.build"), "", hcl.InitialPos)
		cmd, _ := hclsyntax.ParseExpression([]byte(`"go test ./..."`), "", hcl.InitialPos)

		task := node.NewTask(&playbook.Task{
			Name:      "deploy",
			DependsOn: []hcl.Traversal{trv},
			Commands:  []hcl.Expression{cmd},
		})

		refs, diags := task.References()

		assert.False(t, diags.HasErrors(), diags.Error())
		assert.Len(t, refs, 1)
		assert.Equal(t, reference.KindTask, refs[0].Kind)
		assert.Equal(t, "build", refs[0].Name)
	})

	t.Run("invalid reference type in command", func(t *testing.T) {
		t.Parallel()

		cmd, _ := hclsyntax.ParseExpression([]byte("env.name"), "", hcl.InitialPos)

		task := node.NewTask(&playbook.Task{
			Name:     "build",
			Commands: []hcl.Expression{cmd},
		})

		_, diags := task.References()

		unittest.AssertDiagHasError(t, diags, "Invalid reference type")
	})
}

func TestTaskCondition(t *testing.T) {
	t.Parallel()

	t.Run("nil condition", func(t *testing.T) {
		t.Parallel()

		task := node.NewTask(&playbook.Task{Name: "build"})

		rt := &orchestrator.Runtime{
			EvalContext: eval.NewContext(
				eval.WithVariables(eval.Values{"_": cty.StringVal("")}),
				eval.WithComputeds(eval.Values{"_": cty.StringVal("")}),
				eval.WithTasks(eval.Values{"_": cty.StringVal("")}),
			),
		}

		ok, diags := task.Condition(rt)

		assert.False(t, diags.HasErrors(), diags.Error())
		assert.True(t, ok)
	})

	t.Run("true expression", func(t *testing.T) {
		t.Parallel()

		expr, _ := hclsyntax.ParseExpression([]byte("true"), "", hcl.InitialPos)

		task := node.NewTask(&playbook.Task{Name: "build", Condition: expr})

		rt := &orchestrator.Runtime{
			EvalContext: eval.NewContext(
				eval.WithVariables(eval.Values{"_": cty.StringVal("")}),
				eval.WithComputeds(eval.Values{"_": cty.StringVal("")}),
				eval.WithTasks(eval.Values{"_": cty.StringVal("")}),
			),
		}

		ok, diags := task.Condition(rt)

		assert.False(t, diags.HasErrors(), diags.Error())
		assert.True(t, ok)
	})

	t.Run("false expression", func(t *testing.T) {
		t.Parallel()

		expr, _ := hclsyntax.ParseExpression([]byte("false"), "", hcl.InitialPos)

		task := node.NewTask(&playbook.Task{Name: "build", Condition: expr})

		rt := &orchestrator.Runtime{
			EvalContext: eval.NewContext(
				eval.WithVariables(eval.Values{"_": cty.StringVal("")}),
				eval.WithComputeds(eval.Values{"_": cty.StringVal("")}),
				eval.WithTasks(eval.Values{"_": cty.StringVal("")}),
			),
		}

		ok, diags := task.Condition(rt)

		assert.False(t, diags.HasErrors(), diags.Error())
		assert.False(t, ok)
	})

	t.Run("non-boolean expression", func(t *testing.T) {
		t.Parallel()

		expr, _ := hclsyntax.ParseExpression([]byte(`"not-a-bool"`), "", hcl.InitialPos)

		task := node.NewTask(&playbook.Task{Name: "build", Condition: expr})

		rt := &orchestrator.Runtime{
			EvalContext: eval.NewContext(
				eval.WithVariables(eval.Values{"_": cty.StringVal("")}),
				eval.WithComputeds(eval.Values{"_": cty.StringVal("")}),
				eval.WithTasks(eval.Values{"_": cty.StringVal("")}),
			),
		}

		_, diags := task.Condition(rt)

		unittest.AssertDiagHasError(t, diags, "Invalid condition")
	})
}

func TestTaskExecute(t *testing.T) {
	t.Parallel()

	ctx := eval.NewContext(
		eval.WithVariables(eval.Values{"_": cty.StringVal("")}),
		eval.WithComputeds(eval.Values{"_": cty.StringVal("")}),
		eval.WithTasks(eval.Values{"_": cty.StringVal("")}),
	)

	t.Run("runs commands successfully", func(t *testing.T) {
		t.Parallel()

		cmd, _ := hclsyntax.ParseExpression([]byte(`"echo hello"`), "", hcl.InitialPos)

		task := node.NewTask(&playbook.Task{
			Name:     "build",
			Commands: []hcl.Expression{cmd},
		})

		out := &output{}

		rt := &orchestrator.Runtime{
			Playbook:      &playbook.Playbook{Errand: &playbook.Errand{}},
			InvocationDir: t.TempDir(),
			EvalContext:   ctx,
			Output:        out,
		}

		diags := task.Execute(context.Background(), rt)

		assert.False(t, diags.HasErrors(), diags.Error())
		assert.Contains(t, out.stdout.String(), "hello")
	})

	t.Run("command failure produces a diag", func(t *testing.T) {
		t.Parallel()

		cmd, _ := hclsyntax.ParseExpression([]byte(`"exit 1"`), "", hcl.InitialPos)

		task := node.NewTask(&playbook.Task{
			Name:     "build",
			Commands: []hcl.Expression{cmd},
		})

		rt := &orchestrator.Runtime{
			Playbook:      &playbook.Playbook{Errand: &playbook.Errand{}},
			InvocationDir: t.TempDir(),
			EvalContext:   ctx,
			Output:        &output{},
		}

		diags := task.Execute(context.Background(), rt)

		unittest.AssertDiagHasError(t, diags, "Command execution failed")
	})

	t.Run("stops at first command failure", func(t *testing.T) {
		t.Parallel()

		fail, _ := hclsyntax.ParseExpression([]byte(`"exit 1"`), "", hcl.InitialPos)
		second, _ := hclsyntax.ParseExpression([]byte(`"echo second"`), "", hcl.InitialPos)

		task := node.NewTask(&playbook.Task{
			Name:     "build",
			Commands: []hcl.Expression{fail, second},
		})

		out := &output{}

		rt := &orchestrator.Runtime{
			Playbook:      &playbook.Playbook{Errand: &playbook.Errand{}},
			InvocationDir: t.TempDir(),
			EvalContext:   ctx,
			Output:        out,
		}

		diags := task.Execute(context.Background(), rt)

		assert.Len(t, diags, 1)
		assert.Empty(t, out.stdout.String())
	})
}
