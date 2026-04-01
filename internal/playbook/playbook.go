package playbook

import (
	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/ext/typeexpr"
	"github.com/zclconf/go-cty/cty"
)

type (
	// Playbook is the parsed representation of one or more playbook files.
	Playbook struct {
		Errand    *Errand
		Variables []*Variable
		Computeds []*Computed
		Tasks     []*Task
		Files     Files
	}

	// Files maps each source file path to its parsed [hcl.File]
	// representation.
	Files map[string]*hcl.File

	// Errand holds the top-level errand block configuration.
	Errand struct {
		WorkingDir string
		DeclRange  hcl.Range
	}

	// Variable represents a declared input variable with an optional type
	// constraint and default value.
	Variable struct {
		Name         string
		Default      cty.Value
		Description  string
		Type         cty.Type
		ConcreteType cty.Type
		TypeDefaults *typeexpr.Defaults
		DeclRange    hcl.Range
	}

	// Computed represents a named value derived from an [hcl.Expression],
	// evaluated at runtime.
	Computed struct {
		Name        string
		Description string
		Expression  hcl.Expression
		DeclRange   hcl.Range
	}

	// Task represents a named unit of work with an ordered list of shell
	// commands, optional [hcl.Traversal] dependencies, and an optional run
	// condition.
	Task struct {
		Name        string
		Description string
		Condition   hcl.Expression
		DependsOn   []hcl.Traversal
		WorkingDir  string
		Commands    []hcl.Expression
		DeclRange   hcl.Range
	}
)

// WorkingDir returns the playbook-level working directory, or an empty
// string when no errand block is declared.
func (p *Playbook) WorkingDir() string {
	if p.Errand != nil {
		return p.Errand.WorkingDir
	}

	return ""
}

// TaskNames returns the names of all tasks in declaration order.
func (p *Playbook) TaskNames() []string {
	names := make([]string, len(p.Tasks))

	for i, t := range p.Tasks {
		names[i] = t.Name
	}

	return names
}
