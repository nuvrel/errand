package node

import (
	"github.com/hashicorp/hcl/v2"
	"github.com/nuvrel/errand/internal/playbook"
	"github.com/nuvrel/errand/internal/reference"
)

var _ Noopable = (*Variable)(nil)

// Variable is a graph node representing a declared input variable in a
// playbook.
type Variable struct {
	concrete *playbook.Variable
}

// NewVariable returns a new [Variable] node.
func NewVariable(concrete *playbook.Variable) *Variable {
	return &Variable{concrete: concrete}
}

// ID implements [Node].
func (v *Variable) ID() string {
	return v.concrete.Name
}

// Ref implements [Node].
func (v *Variable) Ref() reference.Ref {
	return reference.Ref{Kind: reference.KindVariable, Name: v.ID()}
}

// DeclRange implements [Node].
func (v *Variable) DeclRange() hcl.Range {
	return v.concrete.DeclRange
}

// Noop implements [Noopable].
func (v *Variable) Noop() {}
