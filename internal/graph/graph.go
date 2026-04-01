package graph

import (
	"github.com/nuvrel/errand/internal/graph/node"
	"github.com/nuvrel/errand/internal/reference"
	"github.com/nuvrel/errand/pkg/ds/dag"
)

// Graph is the directed acyclic dependency graph that connects playbook
// nodes by their resolved [reference.Ref]s.
type Graph = dag.DAG[reference.Ref, node.Node]
