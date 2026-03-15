package target

import (
	"fmt"

	"github.com/nuvrel/errand/internal/playbook"
	"github.com/nuvrel/errand/internal/reference"
	"github.com/nuvrel/errand/pkg/ds"
)

// Resolve maps each name in args to a task Ref, returning an error if any name
// is not declared in pb.
func Resolve(args []string, pb *playbook.Playbook) ([]reference.Ref, error) {
	declared := ds.NewSet[string](len(pb.Tasks))

	for _, task := range pb.Tasks {
		declared.Add(task.Name)
	}

	targets := make([]reference.Ref, 0, len(args))

	for _, arg := range args {
		if !declared.Has(arg) {
			return nil, fmt.Errorf("task %q is not declared", arg)
		}

		targets = append(targets, reference.Ref{
			Kind: reference.KindTask,
			Name: arg,
		})
	}

	return targets, nil
}
