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

	// Files maps each source file path to its parsed HCL representation.
	Files map[string]*hcl.File

	// Errand holds the top-level errand block configuration.
	Errand struct {
		WorkingDir string
		declRange  hcl.Range
	}

	// Variable represents a declared input variable with an optional type
	// constraint and default value.
	Variable struct {
		Name         string
		Default      cty.Value
		Description  string
		Type         cty.Type
		concreteType cty.Type
		typeDefaults *typeexpr.Defaults
		declRange    hcl.Range
	}

	// Computed represents a named value derived from an HCL expression,
	// evaluated at runtime.
	Computed struct {
		Name        string
		Description string
		Expression  hcl.Expression
		declRange   hcl.Range
	}

	// Task represents a named unit of work with an ordered list of shell
	// commands, optional dependencies, and an optional run condition.
	Task struct {
		Name        string
		Description string
		Condition   hcl.Expression
		DependsOn   []hcl.Traversal
		WorkingDir  string
		Commands    []hcl.Expression
		declRange   hcl.Range
	}
)
