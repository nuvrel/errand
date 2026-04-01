package node

import (
	"context"

	"github.com/hashicorp/hcl/v2"
	"github.com/nuvrel/errand/internal/orchestrator"
	"github.com/nuvrel/errand/internal/reference"
)

// Node is the base interface for all graph nodes.
// Every node has a unique string ID, a resolved [reference.Ref], and a
// declaration source range.
type Node interface {
	ID() string
	Ref() reference.Ref
	DeclRange() hcl.Range
}

// Referencer is a [Node] that declares references to other nodes, used to
// build dependency edges in the graph.
type Referencer interface {
	Node

	References() ([]reference.Located, hcl.Diagnostics)
}

// Executable is a [Node] that can run shell commands.
// It returns the shell exit code and any diagnostics produced during
// execution.
type Executable interface {
	Node

	Execute(ctx context.Context, rt *orchestrator.Runtime) (int, hcl.Diagnostics)
}

// Conditional is a [Node] whose execution is guarded by a boolean condition.
type Conditional interface {
	Node

	Condition(rt *orchestrator.Runtime) (bool, hcl.Diagnostics)
}

// Evaluatable is a [Node] whose value is computed lazily at runtime.
type Evaluatable interface {
	Node

	Evaluate(rt *orchestrator.Runtime) hcl.Diagnostics
}

// Noopable is a [Node] that can be skipped without side effects.
type Noopable interface {
	Node

	Noop()
}
