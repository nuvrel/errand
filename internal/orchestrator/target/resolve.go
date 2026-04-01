package target

import (
	"fmt"

	"github.com/hashicorp/hcl/v2"
	"github.com/nuvrel/errand/internal/playbook"
	"github.com/nuvrel/errand/internal/reference"
	"github.com/nuvrel/errand/pkg/ds"
)

// Resolve maps each name in args to a task [reference.Ref], returning
// [hcl.Diagnostics] for any name not declared in [playbook.Playbook].
func Resolve(args []string, pb playbook.Playbook) ([]reference.Ref, hcl.Diagnostics) {
	declared := ds.NewSet[string](len(pb.Tasks))

	for _, task := range pb.Tasks {
		declared.Add(task.Name)
	}

	var (
		diags   hcl.Diagnostics
		targets = make([]reference.Ref, 0, len(args))
	)

	for _, arg := range args {
		if !declared.Has(arg) {
			diags = diags.Append(&hcl.Diagnostic{
				Severity: hcl.DiagError,
				Summary:  "Undeclared task",
				Detail:   fmt.Sprintf("No task named %q is declared in the playbook.", arg),
			})

			continue
		}

		targets = append(targets, reference.Ref{
			Kind: reference.KindTask,
			Name: arg,
		})
	}

	if diags.HasErrors() {
		return nil, diags
	}

	return targets, diags
}
