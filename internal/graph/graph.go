package graph

import (
	"github.com/dominikbraun/graph"
	"github.com/nuvrel/errand/internal/graph/node"
	"github.com/nuvrel/errand/internal/reference"
)

// Graph is the directed, acyclic dependency graph that connects playbook nodes
// by their resolved references.
type Graph = graph.Graph[reference.Ref, node.Node]
