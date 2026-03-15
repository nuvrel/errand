package graph

import (
	"errors"

	"github.com/dominikbraun/graph"
	"github.com/hashicorp/hcl/v2"
	"github.com/nuvrel/errand/internal/graph/node"
	"github.com/nuvrel/errand/internal/playbook"
	"github.com/nuvrel/errand/internal/reference"
	"github.com/nuvrel/errand/pkg/ds"
)

// Builder constructs the dependency graph for a playbook in three phases:
// populating vertices, collecting references, and connecting edges.
type Builder struct {
	graph      Graph
	playbook   *playbook.Playbook
	variables  []*node.Variable
	computeds  []*node.Computed
	tasks      []*node.Task
	references map[reference.Ref][]reference.Ref
}

// NewBuilder returns a Builder for the given playbook backed by a directed,
// cycle-preventing graph.
func NewBuilder(pb *playbook.Playbook) *Builder {
	hash := func(n node.Node) reference.Ref { return n.Ref() }

	return &Builder{
		graph:      graph.New(hash, graph.Directed(), graph.PreventCycles()),
		playbook:   pb,
		variables:  make([]*node.Variable, 0, len(pb.Variables)),
		computeds:  make([]*node.Computed, 0, len(pb.Computeds)),
		tasks:      make([]*node.Task, 0, len(pb.Tasks)),
		references: make(map[reference.Ref][]reference.Ref, len(pb.Variables)+len(pb.Computeds)),
	}
}

// Build populates vertices, collects references, and connects edges. It stops
// and returns nil with diagnostics if any phase fails.
func (b *Builder) Build() (Graph, hcl.Diagnostics) {
	var (
		diags hcl.Diagnostics
	)

	d := b.populateGraph()
	if diags = diags.Extend(d); d.HasErrors() {
		return nil, diags
	}

	d = b.collectReferences()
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

	for _, computed := range b.computeds {
		refs, d := computed.References()
		if diags = diags.Extend(d); d.HasErrors() {
			continue
		}

		b.references[computed.Ref()] = refs
	}

	for _, task := range b.tasks {
		refs, d := task.References()
		if diags = diags.Extend(d); d.HasErrors() {
			continue
		}

		b.references[task.Ref()] = refs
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

		for _, ref := range refs {
			if unique.Has(ref) {
				continue
			}

			unique.Add(ref)

			switch err := b.graph.AddEdge(ref, n.Ref()); {
			case errors.Is(err, graph.ErrEdgeAlreadyExists):
				continue
			case errors.Is(err, graph.ErrVertexNotFound):
				diags = diags.Append(&hcl.Diagnostic{
					Severity: hcl.DiagError,
					Summary:  "Undefined reference",
					Detail:   "Reference points to a node that is not declared.",
					Subject:  n.DeclRange().Ptr(),
				})

				continue
			case errors.Is(err, graph.ErrEdgeCreatesCycle):
				diags = diags.Append(&hcl.Diagnostic{
					Severity: hcl.DiagError,
					Summary:  "Cyclic dependency",
					Detail:   "Dependency creates a cycle in the graph.",
					Subject:  n.DeclRange().Ptr(),
				})

				continue
			case err != nil:
				diags = diags.Append(&hcl.Diagnostic{
					Severity: hcl.DiagError,
					Summary:  "Failed to connect reference",
					Detail:   "An error occurred while connecting a reference.",
					Subject:  n.DeclRange().Ptr(),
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

func (b *Builder) populateGraph() hcl.Diagnostics {
	var (
		diags hcl.Diagnostics
	)

	for _, v := range b.playbook.Variables {
		n := node.NewVariable(v)

		if err := b.graph.AddVertex(n); err != nil {
			diags = diags.Append(&hcl.Diagnostic{
				Severity: hcl.DiagError,
				Summary:  "Failed to add node to graph",
				Detail:   "An error occurred while adding a variable node to the dependency graph.",
				Subject:  n.DeclRange().Ptr(),
			})

			continue
		}

		b.variables = append(b.variables, n)
	}

	for _, c := range b.playbook.Computeds {
		n := node.NewComputed(c)

		if err := b.graph.AddVertex(n); err != nil {
			diags = diags.Append(&hcl.Diagnostic{
				Severity: hcl.DiagError,
				Summary:  "Failed to add node to graph",
				Detail:   "An error occurred while adding a computed node to the dependency graph.",
				Subject:  n.DeclRange().Ptr(),
			})

			continue
		}

		b.computeds = append(b.computeds, n)
	}

	for _, t := range b.playbook.Tasks {
		n := node.NewTask(t)

		if err := b.graph.AddVertex(n); err != nil {
			diags = diags.Append(&hcl.Diagnostic{
				Severity: hcl.DiagError,
				Summary:  "Failed to add node to graph",
				Detail:   "An error occurred while adding a task node to the dependency graph.",
				Subject:  n.DeclRange().Ptr(),
			})

			continue
		}

		b.tasks = append(b.tasks, n)
	}

	return diags
}
