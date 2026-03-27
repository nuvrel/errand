package graph

import (
	"errors"
	"fmt"

	"github.com/hashicorp/hcl/v2"
	"github.com/nuvrel/errand/internal/graph/node"
	"github.com/nuvrel/errand/internal/playbook"
	"github.com/nuvrel/errand/internal/reference"
	"github.com/nuvrel/errand/pkg/ds"
	"github.com/nuvrel/errand/pkg/ds/dag"
)

// Builder constructs the dependency graph for a playbook in three phases:
// populating vertices, collecting references, and connecting edges.
type Builder struct {
	graph      *Graph
	playbook   playbook.Playbook
	variables  []*node.Variable
	computeds  []*node.Computed
	tasks      []*node.Task
	references map[reference.Ref][]reference.Located
}

// NewBuilder returns a Builder for the given playbook.
func NewBuilder(pb playbook.Playbook) *Builder {
	return &Builder{
		graph:      dag.New[reference.Ref, node.Node](),
		playbook:   pb,
		variables:  make([]*node.Variable, 0, len(pb.Variables)),
		computeds:  make([]*node.Computed, 0, len(pb.Computeds)),
		tasks:      make([]*node.Task, 0, len(pb.Tasks)),
		references: make(map[reference.Ref][]reference.Located, len(pb.Variables)+len(pb.Computeds)),
	}
}

// Build populates vertices, collects references, and connects edges. It stops
// and returns nil with diagnostics if any phase fails.
func (b *Builder) Build() (*Graph, hcl.Diagnostics) {
	var (
		diags hcl.Diagnostics
	)

	b.populateGraph()

	d := b.collectReferences()
	if diags = diags.Extend(d); d.HasErrors() {
		return nil, diags
	}

	d = b.connectReferences()
	if diags = diags.Extend(d); d.HasErrors() {
		return nil, diags
	}

	return b.graph, diags
}

func (b *Builder) collectReferences() hcl.Diagnostics {
	var (
		diags hcl.Diagnostics
	)

	diags = diags.Extend(collectRefs(b.computeds, b.references))
	diags = diags.Extend(collectRefs(b.tasks, b.references))

	return diags
}

func collectRefs[N node.Referencer](nodes []N, refs map[reference.Ref][]reference.Located) hcl.Diagnostics {
	var (
		diags hcl.Diagnostics
	)

	for _, n := range nodes {
		r, d := n.References()
		if diags = diags.Extend(d); d.HasErrors() {
			continue
		}

		refs[n.Ref()] = r
	}

	return diags
}

func (b *Builder) connectReferences() hcl.Diagnostics {
	var (
		diags hcl.Diagnostics
	)

	connect := func(n node.Node) {
		refs := b.references[n.Ref()]
		unique := ds.NewSet[reference.Ref](len(refs))

		for _, loc := range refs {
			if unique.Has(loc.Ref) {
				continue
			}

			unique.Add(loc.Ref)

			switch err := b.graph.AddEdge(loc.Ref, n.Ref()); {
			case errors.Is(err, dag.ErrEdgeAlreadyExists):
				continue
			case errors.Is(err, dag.ErrVertexNotFound):
				diags = diags.Append(&hcl.Diagnostic{
					Severity: hcl.DiagError,
					Summary:  "Undefined reference",
					Detail:   "Reference points to a node that is not declared.",
					Subject:  loc.Range.Ptr(),
				})

				continue
			case errors.Is(err, dag.ErrCycle):
				diags = diags.Append(&hcl.Diagnostic{
					Severity: hcl.DiagError,
					Summary:  "Cyclic dependency",
					Detail:   "Dependency creates a cycle in the graph.",
					Subject:  loc.Range.Ptr(),
				})

				continue
			case err != nil:
				diags = diags.Append(&hcl.Diagnostic{
					Severity: hcl.DiagError,
					Summary:  "Failed to connect reference",
					Detail:   fmt.Sprintf("An unexpected error occurred while connecting this reference: %s.", err),
					Subject:  loc.Range.Ptr(),
				})
			}
		}
	}

	for _, computed := range b.computeds {
		connect(computed)
	}

	for _, task := range b.tasks {
		connect(task)
	}

	return diags
}

func (b *Builder) populateGraph() {
	for _, v := range b.playbook.Variables {
		n := node.NewVariable(v)

		b.graph.AddVertex(n.Ref(), n)
		b.variables = append(b.variables, n)
	}

	for _, c := range b.playbook.Computeds {
		n := node.NewComputed(c)

		b.graph.AddVertex(n.Ref(), n)
		b.computeds = append(b.computeds, n)
	}

	for _, t := range b.playbook.Tasks {
		n := node.NewTask(t)

		b.graph.AddVertex(n.Ref(), n)
		b.tasks = append(b.tasks, n)
	}
}
