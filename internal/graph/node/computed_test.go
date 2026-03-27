package node_test

import (
	"testing"

	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/hclsyntax"
	"github.com/nuvrel/errand/internal/eval"
	"github.com/nuvrel/errand/internal/graph/node"
	"github.com/nuvrel/errand/internal/orchestrator"
	"github.com/nuvrel/errand/internal/playbook"
	"github.com/nuvrel/errand/internal/reference"
	"github.com/stretchr/testify/assert"
	"github.com/zclconf/go-cty/cty"
)

func TestComputedReferences(t *testing.T) {
	t.Parallel()

	valid := []struct {
		expr    string
		asserts func(*testing.T, []reference.Located)
	}{
		{
			"var.name",
			func(t *testing.T, refs []reference.Located) {
				assert.Len(t, refs, 1)
				assert.Equal(t, reference.KindVariable, refs[0].Ref.Kind)
				assert.Equal(t, "name", refs[0].Ref.Name)
			},
		},
		{
			"var.foo + var.bar",
			func(t *testing.T, refs []reference.Located) {
				assert.Len(t, refs, 2)
				assert.Equal(t, reference.KindVariable, refs[0].Ref.Kind)
				assert.Equal(t, "foo", refs[0].Ref.Name)
				assert.Equal(t, reference.KindVariable, refs[1].Ref.Kind)
				assert.Equal(t, "bar", refs[1].Ref.Name)
			},
		},
	}

	for _, c := range valid {
		t.Run(c.expr, func(t *testing.T) {
			t.Parallel()

			expr, diags := hclsyntax.ParseExpression([]byte(c.expr), "", hcl.InitialPos)
			assert.False(t, diags.HasErrors(), diags.Error())

			computed := node.NewComputed(&playbook.Computed{Name: "result", Expression: expr})

			refs, diags := computed.References()
			assert.False(t, diags.HasErrors(), diags.Error())

			c.asserts(t, refs)
		})
	}
}

func TestComputedEvaluate(t *testing.T) {
	t.Parallel()

	t.Run("literal expression stores value", func(t *testing.T) {
		t.Parallel()

		expr, diags := hclsyntax.ParseExpression([]byte(`"hello"`), "", hcl.InitialPos)
		assert.False(t, diags.HasErrors(), diags.Error())

		computed := node.NewComputed(&playbook.Computed{Name: "result", Expression: expr})

		rt := &orchestrator.Runtime{
			EvalContext: eval.NewContext(
				eval.WithVariables(eval.Values{"_": cty.StringVal("")}),
				eval.WithComputeds(eval.Values{"_": cty.StringVal("")}),
				eval.WithTasks(eval.Values{"_": cty.StringVal("")}),
			),
		}

		diags = computed.Evaluate(rt)
		assert.False(t, diags.HasErrors(), diags.Error())

		v, ok := rt.EvalContext.Computed("result")
		assert.True(t, ok)
		assert.Equal(t, cty.StringVal("hello"), v)
	})

	t.Run("variable reference resolves and stores value", func(t *testing.T) {
		t.Parallel()

		expr, diags := hclsyntax.ParseExpression([]byte("var.greeting"), "", hcl.InitialPos)
		assert.False(t, diags.HasErrors(), diags.Error())

		computed := node.NewComputed(&playbook.Computed{Name: "result", Expression: expr})

		rt := &orchestrator.Runtime{
			EvalContext: eval.NewContext(
				eval.WithVariables(eval.Values{"greeting": cty.StringVal("hi")}),
				eval.WithComputeds(eval.Values{"_": cty.StringVal("")}),
				eval.WithTasks(eval.Values{"_": cty.StringVal("")}),
			),
		}

		diags = computed.Evaluate(rt)
		assert.False(t, diags.HasErrors(), diags.Error())

		v, ok := rt.EvalContext.Computed("result")
		assert.True(t, ok)
		assert.Equal(t, cty.StringVal("hi"), v)
	})
}
