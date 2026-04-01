package playbook

import "github.com/hashicorp/hcl/v2"

// Schema returns the top-level [hcl.BodySchema] accepted by a playbook file.
func Schema() *hcl.BodySchema {
	return &hcl.BodySchema{
		Attributes: []hcl.AttributeSchema{},
		Blocks: []hcl.BlockHeaderSchema{
			{
				Type: "errand",
			},
			{
				Type:       "variable",
				LabelNames: []string{"name"},
			},
			{
				Type:       "computed",
				LabelNames: []string{"name"},
			},
			{
				Type:       "task",
				LabelNames: []string{"name"},
			},
		},
	}
}

// ErrandSchema returns the [hcl.BodySchema] for an errand block.
func ErrandSchema() *hcl.BodySchema {
	return &hcl.BodySchema{
		Attributes: []hcl.AttributeSchema{
			{Name: "working_dir"},
		},
	}
}

// VariableSchema returns the [hcl.BodySchema] for a variable block.
func VariableSchema() *hcl.BodySchema {
	return &hcl.BodySchema{
		Attributes: []hcl.AttributeSchema{
			{Name: "description"},
			{Name: "type"},
			{Name: "default"},
		},
	}
}

// ComputedSchema returns the [hcl.BodySchema] for a computed block.
func ComputedSchema() *hcl.BodySchema {
	return &hcl.BodySchema{
		Attributes: []hcl.AttributeSchema{
			{Name: "description"},
			{Name: "expression", Required: true},
		},
	}
}

// TaskSchema returns the [hcl.BodySchema] for a task block.
func TaskSchema() *hcl.BodySchema {
	return &hcl.BodySchema{
		Attributes: []hcl.AttributeSchema{
			{Name: "description"},
			{Name: "working_dir"},
			{Name: "condition"},
			{Name: "depends_on"},
			{Name: "commands", Required: true},
		},
	}
}
