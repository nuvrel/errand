package graph_test

import (
	"testing"

	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/hclsyntax"
	"github.com/nuvrel/errand/internal/graph"
	"github.com/nuvrel/errand/internal/playbook"
	"github.com/nuvrel/errand/internal/reference"
	"github.com/nuvrel/errand/pkg/unittest"
	"github.com/stretchr/testify/assert"
)

func TestBuild(t *testing.T) {
	t.Parallel()

	t.Run("empty playbook yields empty graph", func(t *testing.T) {
		t.Parallel()

		g, diags := graph.NewBuilder(playbook.Playbook{}).Build()

		assert.False(t, diags.HasErrors(), diags.Error())
		assert.Equal(t, 0, g.Len())
	})

	t.Run("variable is added as a vertex", func(t *testing.T) {
		t.Parallel()

		pb := playbook.Playbook{
			Variables: []*playbook.Variable{{Name: "region"}},
		}

		g, diags := graph.NewBuilder(pb).Build()

		assert.False(t, diags.HasErrors(), diags.Error())
		assert.True(t, g.HasVertex(reference.Ref{Kind: reference.KindVariable, Name: "region"}))
	})

	t.Run("computed referencing variable creates edge", func(t *testing.T) {
		t.Parallel()

		expr, _ := hclsyntax.ParseExpression([]byte("var.region"), "", hcl.InitialPos) //nolint:errcheck

		pb := playbook.Playbook{
			Variables: []*playbook.Variable{{Name: "region"}},
			Computeds: []*playbook.Computed{{Name: "result", Expression: expr}},
		}

		g, diags := graph.NewBuilder(pb).Build()

		assert.False(t, diags.HasErrors(), diags.Error())

		refvar := reference.Ref{Kind: reference.KindVariable, Name: "region"}
		refcomputed := reference.Ref{Kind: reference.KindComputed, Name: "result"}

		assert.True(t, g.HasEdge(refvar, refcomputed))
	})

	t.Run("task referencing computed creates edge", func(t *testing.T) {
		t.Parallel()

		exprcomputed, _ := hclsyntax.ParseExpression([]byte(`"v1.0"`), "", hcl.InitialPos)      //nolint:errcheck
		exprcmd, _ := hclsyntax.ParseExpression([]byte("computed.version"), "", hcl.InitialPos) //nolint:errcheck

		pb := playbook.Playbook{
			Computeds: []*playbook.Computed{{Name: "version", Expression: exprcomputed}},
			Tasks:     []*playbook.Task{{Name: "deploy", Commands: []hcl.Expression{exprcmd}}},
		}

		g, diags := graph.NewBuilder(pb).Build()

		assert.False(t, diags.HasErrors(), diags.Error())

		refcomputed := reference.Ref{Kind: reference.KindComputed, Name: "version"}
		reftask := reference.Ref{Kind: reference.KindTask, Name: "deploy"}

		assert.True(t, g.HasEdge(refcomputed, reftask))
	})

	t.Run("undefined reference is an error", func(t *testing.T) {
		t.Parallel()

		expr, _ := hclsyntax.ParseExpression([]byte("var.missing"), "", hcl.InitialPos) //nolint:errcheck

		pb := playbook.Playbook{
			Computeds: []*playbook.Computed{{Name: "result", Expression: expr}},
		}

		_, diags := graph.NewBuilder(pb).Build()

		unittest.AssertDiagHasError(t, diags, "Undefined reference")
	})

	t.Run("cyclic dependency is an error", func(t *testing.T) {
		t.Parallel()

		expra, _ := hclsyntax.ParseExpression([]byte("computed.b"), "", hcl.InitialPos) //nolint:errcheck
		exprb, _ := hclsyntax.ParseExpression([]byte("computed.a"), "", hcl.InitialPos) //nolint:errcheck

		pb := playbook.Playbook{
			Computeds: []*playbook.Computed{
				{Name: "a", Expression: expra},
				{Name: "b", Expression: exprb},
			},
		}

		_, diags := graph.NewBuilder(pb).Build()

		unittest.AssertDiagHasError(t, diags, "Cyclic dependency")
	})
}
