package node

import (
	"github.com/hashicorp/hcl/v2"
	"github.com/nuvrel/errand/internal/orchestrator"
	"github.com/nuvrel/errand/internal/playbook"
	"github.com/nuvrel/errand/internal/reference"
)

var (
	_ Referencer  = (*Computed)(nil)
	_ Evaluatable = (*Computed)(nil)
)

// Computed is a graph node representing a named expression evaluated at
// runtime.
type Computed struct {
	concrete *playbook.Computed
}

// NewComputed returns a new [Computed] node.
func NewComputed(concrete *playbook.Computed) *Computed {
	return &Computed{concrete: concrete}
}

// ID implements [Node].
func (c *Computed) ID() string {
	return c.concrete.Name
}

// Ref implements [Node].
func (c *Computed) Ref() reference.Ref {
	return reference.Ref{Kind: reference.KindComputed, Name: c.ID()}
}

// DeclRange implements [Node].
func (c *Computed) DeclRange() hcl.Range {
	return c.concrete.DeclRange
}

// References implements [Referencer].
func (c *Computed) References() ([]reference.Located, hcl.Diagnostics) {
	return reference.FromExpr(c.concrete.Expression)
}

// Evaluate implements [Evaluatable].
func (c *Computed) Evaluate(rt *orchestrator.Runtime) hcl.Diagnostics {
	val, diags := c.concrete.Expression.Value(rt.EvalContext.ToHCLEvalContext(rt.WorkingDir("")))
	if diags.HasErrors() {
		return diags
	}

	rt.EvalContext.SetComputed(c.ID(), val)

	return nil
}
