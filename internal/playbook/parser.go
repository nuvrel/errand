package playbook

import (
	"fmt"

	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/ext/typeexpr"
	"github.com/hashicorp/hcl/v2/gohcl"
	"github.com/nuvrel/errand/pkg/ds"
	"github.com/zclconf/go-cty/cty"
	"github.com/zclconf/go-cty/cty/convert"
)

type parser struct {
	errand    bool
	variables ds.Set[string]
	computeds ds.Set[string]
	tasks     ds.Set[string]
}

func newParser() *parser {
	return &parser{
		variables: ds.New[string](),
		computeds: ds.New[string](),
		tasks:     ds.New[string](),
	}
}

func (p *parser) parse(fs Files) (*Playbook, hcl.Diagnostics) {
	bodies := make([]hcl.Body, 0, len(fs))

	for _, f := range fs {
		bodies = append(bodies, f.Body)
	}

	body := hcl.MergeBodies(bodies)

	content, diags := body.Content(PlaybookSchema())

	playbook := &Playbook{
		Files: fs,
	}

	for _, b := range content.Blocks {
		switch b.Type {
		case "errand":
			{
				d := p.declareErrandBlock(b)
				if diags = diags.Extend(d); d.HasErrors() {
					continue
				}

				errand, d := p.parseErrandBlock(b)
				if diags = diags.Extend(d); d.HasErrors() {
					continue
				}

				playbook.Errand = errand
			}
		case "variable":
			{
				d := p.declareVariableBlock(b)
				if diags = diags.Extend(d); d.HasErrors() {
					continue
				}

				variable, d := p.parseVariableBlock(b)
				if diags = diags.Extend(d); d.HasErrors() {
					continue
				}

				playbook.Variables = append(playbook.Variables, variable)
			}
		case "computed":
			{
				d := p.declareComputedBlock(b)
				if diags = diags.Extend(d); d.HasErrors() {
					continue
				}

				computed, d := p.parseComputedBlock(b)
				if diags = diags.Extend(d); d.HasErrors() {
					continue
				}

				playbook.Computeds = append(playbook.Computeds, computed)
			}
		case "task":
			{
				d := p.declareTaskBlock(b)
				if diags = diags.Extend(d); d.HasErrors() {
					continue
				}

				task, d := p.parseTaskBlock(b)
				if diags = diags.Extend(d); d.HasErrors() {
					continue
				}

				playbook.Tasks = append(playbook.Tasks, task)
			}
		}
	}

	if diags.HasErrors() {
		return nil, diags
	}

	return playbook, diags
}

func (p *parser) declareErrandBlock(b *hcl.Block) hcl.Diagnostics {
	if !p.errand {
		p.errand = true

		return nil
	}

	return hcl.Diagnostics{
		{
			Severity: hcl.DiagError,
			Summary:  "Multiple errand blocks",
			Detail:   "Only one errand block is allowed per playbook.",
			Subject:  b.DefRange.Ptr(),
		},
	}
}

func (p *parser) parseErrandBlock(b *hcl.Block) (*Errand, hcl.Diagnostics) {
	errand := &Errand{
		DeclRange: b.DefRange,
	}

	content, diags := b.Body.Content(ErrandSchema())

	if attr, exists := content.Attributes["working_dir"]; exists {
		diags = diags.Extend(gohcl.DecodeExpression(attr.Expr, nil, &errand.WorkingDir))
	}

	if diags.HasErrors() {
		return nil, diags
	}

	return errand, diags
}

func (p *parser) declareVariableBlock(b *hcl.Block) hcl.Diagnostics {
	name := b.Labels[0]

	if !p.variables.Has(name) {
		p.variables.Add(name)

		return nil
	}

	return hcl.Diagnostics{
		{
			Severity: hcl.DiagError,
			Summary:  "Multiple variable blocks",
			Detail:   "You cannot declare the same variable more than once.",
			Subject:  b.DefRange.Ptr(),
		},
	}
}

func (p *parser) parseVariableBlock(b *hcl.Block) (*Variable, hcl.Diagnostics) {
	variable := &Variable{
		Name:      b.Labels[0],
		DeclRange: b.DefRange,
	}

	content, diags := b.Body.Content(VariableSchema())

	if attr, exists := content.Attributes["description"]; exists {
		diags = diags.Extend(gohcl.DecodeExpression(attr.Expr, nil, &variable.Description))
	}

	if attr, exists := content.Attributes["type"]; exists {
		ty, defaults, d := typeexpr.TypeConstraintWithDefaults(attr.Expr)
		if diags = diags.Extend(d); !d.HasErrors() {
			variable.Type = ty
			variable.ConcreteType = ty.WithoutOptionalAttributesDeep()
			variable.TypeDefaults = defaults
		}
	}

	if attr, exists := content.Attributes["default"]; exists {
		value, d := attr.Expr.Value(nil)
		if diags = diags.Extend(d); !d.HasErrors() {
			hasType := variable.Type != cty.NilType

			if hasType && variable.TypeDefaults != nil && !value.IsNull() {
				value = variable.TypeDefaults.Apply(value)
			}

			if !hasType {
				variable.Default = value
			}

			if hasType {
				converted, err := convert.Convert(value, variable.Type)
				if err != nil {
					diags = diags.Append(&hcl.Diagnostic{
						Severity: hcl.DiagError,
						Summary:  "Invalid variable default value",
						Detail:   fmt.Sprintf("The default value is not compatible with type: %s.", variable.Type.FriendlyName()),
						Subject:  attr.Expr.Range().Ptr(),
					})
				}

				variable.Default = converted
			}
		}
	}

	if diags.HasErrors() {
		return nil, diags
	}

	return variable, diags
}

func (p *parser) declareComputedBlock(b *hcl.Block) hcl.Diagnostics {
	name := b.Labels[0]

	if !p.computeds.Has(name) {
		p.computeds.Add(name)

		return nil
	}

	return hcl.Diagnostics{
		{
			Severity: hcl.DiagError,
			Summary:  "Multiple computed blocks",
			Detail:   "You cannot declare the same computed more than once.",
			Subject:  b.DefRange.Ptr(),
		},
	}
}

func (p *parser) parseComputedBlock(b *hcl.Block) (*Computed, hcl.Diagnostics) {
	computed := &Computed{
		Name:      b.Labels[0],
		DeclRange: b.DefRange,
	}

	content, diags := b.Body.Content(ComputedSchema())

	if attr, exists := content.Attributes["description"]; exists {
		diags = diags.Extend(gohcl.DecodeExpression(attr.Expr, nil, &computed.Description))
	}

	if attr, exists := content.Attributes["expression"]; exists {
		computed.Expression = attr.Expr
	}

	if diags.HasErrors() {
		return nil, diags
	}

	return computed, diags
}

func (p *parser) declareTaskBlock(b *hcl.Block) hcl.Diagnostics {
	name := b.Labels[0]

	if !p.tasks.Has(name) {
		p.tasks.Add(name)

		return nil
	}

	return hcl.Diagnostics{
		{
			Severity: hcl.DiagError,
			Summary:  "Multiple task blocks",
			Detail:   "You cannot declare the same task more than once.",
			Subject:  b.DefRange.Ptr(),
		},
	}
}

func (p *parser) parseTaskBlock(b *hcl.Block) (*Task, hcl.Diagnostics) {
	task := &Task{
		Name:      b.Labels[0],
		DeclRange: b.DefRange,
	}

	content, diags := b.Body.Content(TaskSchema())

	if attr, exists := content.Attributes["description"]; exists {
		diags = diags.Extend(gohcl.DecodeExpression(attr.Expr, nil, &task.Description))
	}

	if attr, exists := content.Attributes["working_dir"]; exists {
		diags = diags.Extend(gohcl.DecodeExpression(attr.Expr, nil, &task.WorkingDir))
	}

	if attr, exists := content.Attributes["condition"]; exists {
		task.Condition = attr.Expr
	}

	if attr, exists := content.Attributes["depends_on"]; exists {
		exprs, d := hcl.ExprList(attr.Expr)
		if diags = diags.Extend(d); !d.HasErrors() {
			deps := make([]hcl.Traversal, 0, len(exprs))

			for _, expr := range exprs {
				traversal, d := hcl.AbsTraversalForExpr(expr)
				if diags = diags.Extend(d); d.HasErrors() {
					continue
				}

				deps = append(deps, traversal)
			}

			task.DependsOn = deps
		}
	}

	if attr, exists := content.Attributes["commands"]; exists {
		exprs, d := hcl.ExprList(attr.Expr)
		if diags = diags.Extend(d); !d.HasErrors() {
			task.Commands = exprs
		}
	}

	if diags.HasErrors() {
		return nil, diags
	}

	return task, diags
}
