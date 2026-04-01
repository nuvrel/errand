package node_test

import (
	"bytes"
	"io"
	"testing"
	"time"

	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/hclsyntax"
	"github.com/nuvrel/errand/internal/eval"
	"github.com/nuvrel/errand/internal/graph/node"
	"github.com/nuvrel/errand/internal/orchestrator"
	"github.com/nuvrel/errand/internal/orchestrator/listener"
	"github.com/nuvrel/errand/internal/playbook"
	"github.com/nuvrel/errand/internal/reference"
	"github.com/nuvrel/errand/pkg/unittest"
	"github.com/stretchr/testify/assert"
	"github.com/zclconf/go-cty/cty"
)

var (
	_ io.WriteCloser    = (*closable)(nil)
	_ listener.Listener = (*capturing)(nil)
)

type closable struct {
	buf *bytes.Buffer
}

//nolint:wrapcheck
func (c closable) Write(p []byte) (int, error) { return c.buf.Write(p) }
func (c closable) Close() error                { return nil }

type capturing struct {
	out bytes.Buffer
	err bytes.Buffer
}

func (c *capturing) Writers(string) (io.WriteCloser, io.WriteCloser) {
	return closable{buf: &c.out}, closable{buf: &c.err}
}

func (c *capturing) CommandEcho(string, string)                          {}
func (c *capturing) NodeFinished(string, time.Duration, hcl.Diagnostics) {}
func (c *capturing) output() string                                      { return c.out.String() }

func TestTaskReferences(t *testing.T) {
	t.Parallel()

	t.Run("no references", func(t *testing.T) {
		t.Parallel()

		cmd, _ := hclsyntax.ParseExpression([]byte(`"go build ./..."`), "", hcl.InitialPos) //nolint:errcheck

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

		cond, _ := hclsyntax.ParseExpression([]byte("var.enabled"), "", hcl.InitialPos)     //nolint:errcheck
		cmd, _ := hclsyntax.ParseExpression([]byte(`"go build ./..."`), "", hcl.InitialPos) //nolint:errcheck

		task := node.NewTask(&playbook.Task{
			Name:      "build",
			Condition: cond,
			Commands:  []hcl.Expression{cmd},
		})

		refs, diags := task.References()

		assert.False(t, diags.HasErrors(), diags.Error())
		assert.Len(t, refs, 1)
		assert.Equal(t, reference.KindVariable, refs[0].Ref.Kind)
		assert.Equal(t, "enabled", refs[0].Ref.Name)
	})

	t.Run("command reference", func(t *testing.T) {
		t.Parallel()

		cmd, _ := hclsyntax.ParseExpression([]byte("computed.version"), "", hcl.InitialPos) //nolint:errcheck

		task := node.NewTask(&playbook.Task{
			Name:     "deploy",
			Commands: []hcl.Expression{cmd},
		})

		refs, diags := task.References()

		assert.False(t, diags.HasErrors(), diags.Error())
		assert.Len(t, refs, 1)
		assert.Equal(t, reference.KindComputed, refs[0].Ref.Kind)
		assert.Equal(t, "version", refs[0].Ref.Name)
	})

	t.Run("depends_on reference", func(t *testing.T) {
		t.Parallel()

		trv, _ := hclsyntax.ParseTraversalAbs([]byte("task.build"), "", hcl.InitialPos)    //nolint:errcheck
		cmd, _ := hclsyntax.ParseExpression([]byte(`"go test ./..."`), "", hcl.InitialPos) //nolint:errcheck

		task := node.NewTask(&playbook.Task{
			Name:      "deploy",
			DependsOn: []hcl.Traversal{trv},
			Commands:  []hcl.Expression{cmd},
		})

		refs, diags := task.References()

		assert.False(t, diags.HasErrors(), diags.Error())
		assert.Len(t, refs, 1)
		assert.Equal(t, reference.KindTask, refs[0].Ref.Kind)
		assert.Equal(t, "build", refs[0].Ref.Name)
	})

	t.Run("invalid reference type in command", func(t *testing.T) {
		t.Parallel()

		cmd, _ := hclsyntax.ParseExpression([]byte("env.name"), "", hcl.InitialPos) //nolint:errcheck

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

	ectx := eval.NewContext(
		eval.WithVariables(eval.Values{"_": cty.StringVal("")}),
		eval.WithComputeds(eval.Values{"_": cty.StringVal("")}),
		eval.WithTasks(eval.Values{"_": cty.StringVal("")}),
	)

	t.Run("nil condition", func(t *testing.T) {
		t.Parallel()

		task := node.NewTask(&playbook.Task{Name: "build"})

		rt := &orchestrator.Runtime{
			EvalContext: ectx,
		}

		ok, diags := task.Condition(rt)

		assert.False(t, diags.HasErrors(), diags.Error())
		assert.True(t, ok)
	})

	t.Run("true expression", func(t *testing.T) {
		t.Parallel()

		expr, _ := hclsyntax.ParseExpression([]byte("true"), "", hcl.InitialPos) //nolint:errcheck

		task := node.NewTask(&playbook.Task{Name: "build", Condition: expr})

		rt := &orchestrator.Runtime{
			EvalContext: ectx,
		}

		ok, diags := task.Condition(rt)

		assert.False(t, diags.HasErrors(), diags.Error())
		assert.True(t, ok)
	})

	t.Run("false expression", func(t *testing.T) {
		t.Parallel()

		expr, _ := hclsyntax.ParseExpression([]byte("false"), "", hcl.InitialPos) //nolint:errcheck

		task := node.NewTask(&playbook.Task{Name: "build", Condition: expr})

		rt := &orchestrator.Runtime{
			EvalContext: ectx,
		}

		ok, diags := task.Condition(rt)

		assert.False(t, diags.HasErrors(), diags.Error())
		assert.False(t, ok)
	})

	t.Run("non-boolean expression", func(t *testing.T) {
		t.Parallel()

		expr, _ := hclsyntax.ParseExpression([]byte(`"not-a-bool"`), "", hcl.InitialPos) //nolint:errcheck

		task := node.NewTask(&playbook.Task{Name: "build", Condition: expr})

		rt := &orchestrator.Runtime{
			EvalContext: ectx,
		}

		_, diags := task.Condition(rt)

		unittest.AssertDiagHasError(t, diags, "Invalid condition")
	})
}

func TestTaskExecute(t *testing.T) {
	t.Parallel()

	ectx := eval.NewContext(
		eval.WithVariables(eval.Values{"_": cty.StringVal("")}),
		eval.WithComputeds(eval.Values{"_": cty.StringVal("")}),
		eval.WithTasks(eval.Values{"_": cty.StringVal("")}),
	)

	t.Run("runs commands successfully", func(t *testing.T) {
		t.Parallel()

		cmd, _ := hclsyntax.ParseExpression([]byte(`"echo hello"`), "", hcl.InitialPos) //nolint:errcheck

		task := node.NewTask(&playbook.Task{
			Name:     "build",
			Commands: []hcl.Expression{cmd},
		})

		listener := &capturing{}

		rt := &orchestrator.Runtime{
			Playbook:      playbook.Playbook{Errand: &playbook.Errand{}},
			EvalContext:   ectx,
			Listener:      listener,
			InvocationDir: t.TempDir(),
		}

		_, diags := task.Execute(t.Context(), rt)

		assert.False(t, diags.HasErrors(), diags.Error())
		assert.Contains(t, listener.output(), "hello")
	})

	t.Run("command failure produces a diag", func(t *testing.T) {
		t.Parallel()

		cmd, _ := hclsyntax.ParseExpression([]byte(`"exit 1"`), "", hcl.InitialPos) //nolint:errcheck

		task := node.NewTask(&playbook.Task{
			Name:     "build",
			Commands: []hcl.Expression{cmd},
		})

		rt := &orchestrator.Runtime{
			Playbook:      playbook.Playbook{Errand: &playbook.Errand{}},
			EvalContext:   ectx,
			Listener:      &listener.Noop{},
			InvocationDir: t.TempDir(),
		}

		_, diags := task.Execute(t.Context(), rt)

		unittest.AssertDiagHasError(t, diags, "Command failed")
	})

	t.Run("invalid shell syntax produces a diag", func(t *testing.T) {
		t.Parallel()

		cmd, _ := hclsyntax.ParseExpression([]byte(`"echo 'unclosed"`), "", hcl.InitialPos) //nolint:errcheck

		task := node.NewTask(&playbook.Task{
			Name:     "build",
			Commands: []hcl.Expression{cmd},
		})

		rt := &orchestrator.Runtime{
			Playbook:      playbook.Playbook{Errand: &playbook.Errand{}},
			EvalContext:   ectx,
			Listener:      &listener.Noop{},
			InvocationDir: t.TempDir(),
		}

		_, diags := task.Execute(t.Context(), rt)

		unittest.AssertDiagHasError(t, diags, "The command could not be parsed")
	})

	t.Run("stops at first command failure", func(t *testing.T) {
		t.Parallel()

		fail, _ := hclsyntax.ParseExpression([]byte(`"exit 1"`), "", hcl.InitialPos)        //nolint:errcheck
		second, _ := hclsyntax.ParseExpression([]byte(`"echo second"`), "", hcl.InitialPos) //nolint:errcheck

		task := node.NewTask(&playbook.Task{
			Name:     "build",
			Commands: []hcl.Expression{fail, second},
		})

		listener := &capturing{}

		rt := &orchestrator.Runtime{
			Playbook:      playbook.Playbook{Errand: &playbook.Errand{}},
			EvalContext:   ectx,
			Listener:      listener,
			InvocationDir: t.TempDir(),
		}

		_, diags := task.Execute(t.Context(), rt)

		assert.Len(t, diags, 1)
		assert.Empty(t, listener.output())
	})
}
