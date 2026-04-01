package dag

import (
	"errors"

	"github.com/nuvrel/errand/pkg/ds"
)

var (
	// ErrVertexNotFound is returned when an operation references a vertex
	// that has not been added to the [DAG].
	ErrVertexNotFound = errors.New("vertex not found")

	// ErrEdgeAlreadyExists is returned when attempting to add a duplicate
	// directed edge between two vertices.
	ErrEdgeAlreadyExists = errors.New("edge already exists")

	// ErrCycle is returned when adding an edge would introduce a cycle,
	// violating the acyclic property.
	ErrCycle = errors.New("cycle detected")
)

// DAG is a generic directed acyclic graph.
// Vertices are identified by unique keys of type K and carry a payload of
// type V.
// The graph tracks both successor and predecessor adjacency lists so
// traversal in either direction is constant-time per neighbour.
type DAG[K comparable, V any] struct {
	vertices map[K]V
	succ     map[K]ds.Set[K]
	pred     map[K]ds.Set[K]
}

// New creates an empty [DAG].
func New[K comparable, V any]() *DAG[K, V] {
	return &DAG[K, V]{
		vertices: make(map[K]V),
		succ:     make(map[K]ds.Set[K]),
		pred:     make(map[K]ds.Set[K]),
	}
}

// AddVertex inserts a vertex with the given key and value.
// If a vertex with the same key already exists the call is a no-op and the
// original value is preserved.
func (d *DAG[K, V]) AddVertex(key K, v V) {
	if _, ok := d.vertices[key]; ok {
		return
	}

	d.vertices[key] = v
	d.succ[key] = ds.NewSet[K]()
	d.pred[key] = ds.NewSet[K]()
}

// AddEdge creates a directed edge from src to dst.
// It returns [ErrVertexNotFound] if either endpoint is missing,
// [ErrEdgeAlreadyExists] if the edge is a duplicate, or [ErrCycle] if the
// edge would introduce a cycle.
func (d *DAG[K, V]) AddEdge(src, dst K) error {
	if _, ok := d.vertices[src]; !ok {
		return ErrVertexNotFound
	}

	if _, ok := d.vertices[dst]; !ok {
		return ErrVertexNotFound
	}

	if d.succ[src].Has(dst) {
		return ErrEdgeAlreadyExists
	}

	if d.reachable(dst, src) {
		return ErrCycle
	}

	d.succ[src].Add(dst)
	d.pred[dst].Add(src)

	return nil
}

// Vertex returns the value associated with key. If the key does not exist
// the zero value of V is returned.
//
//nolint:ireturn
func (d *DAG[K, V]) Vertex(key K) V {
	return d.vertices[key]
}

// HasVertex reports whether a vertex with the given key exists.
func (d *DAG[K, V]) HasVertex(key K) bool {
	_, ok := d.vertices[key]

	return ok
}

// HasEdge reports whether a directed edge from src to dst exists.
func (d *DAG[K, V]) HasEdge(src, dst K) bool {
	return d.succ[src].Has(dst)
}

// Len returns the number of vertices in the graph.
func (d *DAG[K, V]) Len() int {
	return len(d.vertices)
}

// Ancestors returns the set of all vertices that are transitive predecessors
// of targets, including the targets themselves.
func (d *DAG[K, V]) Ancestors(targets []K) ds.Set[K] {
	visited := ds.NewSet[K]()

	var visit func(key K)

	visit = func(key K) {
		if visited.Has(key) {
			return
		}

		visited.Add(key)

		for p := range d.pred[key] {
			visit(p)
		}
	}

	for _, t := range targets {
		visit(t)
	}

	return visited
}

// Predecessors returns the set of direct predecessors of key.
func (d *DAG[K, V]) Predecessors(key K) ds.Set[K] {
	return d.pred[key]
}

// InDegree returns the in-degree of every vertex in scope, counting only
// edges whose source is also in scope.
func (d *DAG[K, V]) InDegree(scope ds.Set[K]) map[K]int {
	deg := make(map[K]int, len(scope))

	for key := range scope {
		for p := range d.pred[key] {
			if scope.Has(p) {
				deg[key]++
			}
		}
	}

	return deg
}

// Successors returns the direct successors of every vertex in scope,
// including only successors that are themselves in scope.
func (d *DAG[K, V]) Successors(scope ds.Set[K]) map[K][]K {
	succs := make(map[K][]K, len(scope))

	for key := range scope {
		for s := range d.succ[key] {
			if scope.Has(s) {
				succs[key] = append(succs[key], s)
			}
		}
	}

	return succs
}

func (d *DAG[K, V]) reachable(from, to K) bool {
	if from == to {
		return true
	}

	visited := ds.NewSet[K]()
	stack := []K{from}

	for len(stack) > 0 {
		key := stack[len(stack)-1]
		stack = stack[:len(stack)-1]

		if visited.Has(key) {
			continue
		}

		visited.Add(key)

		for s := range d.succ[key] {
			if s == to {
				return true
			}

			stack = append(stack, s)
		}
	}

	return false
}
