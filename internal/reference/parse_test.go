package reference_test

import (
	"testing"

	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/hclsyntax"
	"github.com/nuvrel/errand/internal/reference"
	"github.com/nuvrel/errand/pkg/unittest"
	"github.com/stretchr/testify/assert"
)

func TestFromTraversal(t *testing.T) {
	t.Parallel()

	valid := []struct {
		expr string
		kind reference.Kind
		name string
	}{
		{"var.name", reference.KindVariable, "name"},
		{"computed.result", reference.KindComputed, "result"},
		{"task.build", reference.KindTask, "build"},
	}

	for _, c := range valid {
		t.Run(c.expr, func(t *testing.T) {
			t.Parallel()

			traversal, diags := hclsyntax.ParseTraversalAbs([]byte(c.expr), "", hcl.InitialPos)
			assert.False(t, diags.HasErrors(), diags.Error())

			loc, diags := reference.FromTraversal(traversal)
			assert.False(t, diags.HasErrors(), diags.Error())

			assert.Equal(t, c.kind, loc.Ref.Kind)
			assert.Equal(t, c.name, loc.Ref.Name)
		})
	}

	invalid := []struct {
		expr    string
		summary string
	}{
		{"var", "Invalid reference"},
		{"var[0]", "Invalid reference name"},
		{"env.name", "Invalid reference type"},
	}

	for _, c := range invalid {
		t.Run(c.expr, func(t *testing.T) {
			t.Parallel()

			traversal, _ := hclsyntax.ParseTraversalAbs([]byte(c.expr), "", hcl.InitialPos) //nolint:errcheck
			_, diags := reference.FromTraversal(traversal)

			unittest.AssertDiagHasError(t, diags, c.summary)
		})
	}
}

func TestFromExpr(t *testing.T) {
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
			"var.foo + task.bar",
			func(t *testing.T, refs []reference.Located) {
				assert.Len(t, refs, 2)
				assert.Equal(t, reference.KindVariable, refs[0].Ref.Kind)
				assert.Equal(t, "foo", refs[0].Ref.Name)
				assert.Equal(t, reference.KindTask, refs[1].Ref.Kind)
				assert.Equal(t, "bar", refs[1].Ref.Name)
			},
		},
	}

	for _, c := range valid {
		t.Run(c.expr, func(t *testing.T) {
			t.Parallel()

			expr, diags := hclsyntax.ParseExpression([]byte(c.expr), "", hcl.InitialPos)
			assert.False(t, diags.HasErrors(), diags.Error())

			refs, diags := reference.FromExpr(expr)
			assert.False(t, diags.HasErrors(), diags.Error())

			c.asserts(t, refs)
		})
	}

	invalid := []struct {
		expr    string
		summary string
	}{
		{"env.name", "Invalid reference type"},
	}

	for _, c := range invalid {
		t.Run(c.expr, func(t *testing.T) {
			t.Parallel()

			expr, _ := hclsyntax.ParseExpression([]byte(c.expr), "", hcl.InitialPos) //nolint:errcheck
			_, diags := reference.FromExpr(expr)

			unittest.AssertDiagHasError(t, diags, c.summary)
		})
	}
}
