package dag_test

import (
	"testing"

	"github.com/nuvrel/errand/pkg/ds"
	"github.com/nuvrel/errand/pkg/ds/dag"
	"github.com/stretchr/testify/assert"
)

func TestAddVertex(t *testing.T) {
	t.Parallel()

	t.Run("adds a vertex", func(t *testing.T) {
		t.Parallel()

		g := dag.New[string, int]()
		g.AddVertex("a", 1)

		assert.True(t, g.HasVertex("a"))
		assert.Equal(t, 1, g.Len())
	})

	t.Run("duplicate is a no-op", func(t *testing.T) {
		t.Parallel()

		g := dag.New[string, int]()
		g.AddVertex("a", 1)
		g.AddVertex("a", 2)

		assert.Equal(t, 1, g.Vertex("a"))
		assert.Equal(t, 1, g.Len())
	})
}

func TestAddEdge(t *testing.T) {
	t.Parallel()

	t.Run("adds an edge", func(t *testing.T) {
		t.Parallel()

		g := dag.New[string, int]()
		g.AddVertex("a", 1)
		g.AddVertex("b", 2)

		err := g.AddEdge("a", "b")

		assert.NoError(t, err)
		assert.True(t, g.HasEdge("a", "b"))
		assert.False(t, g.HasEdge("b", "a"))
	})

	t.Run("missing source vertex", func(t *testing.T) {
		t.Parallel()

		g := dag.New[string, int]()
		g.AddVertex("b", 2)

		err := g.AddEdge("a", "b")

		assert.ErrorIs(t, err, dag.ErrVertexNotFound)
	})

	t.Run("missing destination vertex", func(t *testing.T) {
		t.Parallel()

		g := dag.New[string, int]()
		g.AddVertex("a", 1)

		err := g.AddEdge("a", "b")

		assert.ErrorIs(t, err, dag.ErrVertexNotFound)
	})

	t.Run("duplicate edge", func(t *testing.T) {
		t.Parallel()

		g := dag.New[string, int]()
		g.AddVertex("a", 1)
		g.AddVertex("b", 2)
		g.AddEdge("a", "b") //nolint:errcheck

		err := g.AddEdge("a", "b")

		assert.ErrorIs(t, err, dag.ErrEdgeAlreadyExists)
	})

	t.Run("direct cycle", func(t *testing.T) {
		t.Parallel()

		g := dag.New[string, int]()
		g.AddVertex("a", 1)
		g.AddVertex("b", 2)
		g.AddEdge("a", "b") //nolint:errcheck

		err := g.AddEdge("b", "a")

		assert.ErrorIs(t, err, dag.ErrCycle)
	})

	t.Run("indirect cycle", func(t *testing.T) {
		t.Parallel()

		g := dag.New[string, int]()
		g.AddVertex("a", 1)
		g.AddVertex("b", 2)
		g.AddVertex("c", 3)
		g.AddEdge("a", "b") //nolint:errcheck
		g.AddEdge("b", "c") //nolint:errcheck

		err := g.AddEdge("c", "a")

		assert.ErrorIs(t, err, dag.ErrCycle)
	})

	t.Run("self loop", func(t *testing.T) {
		t.Parallel()

		g := dag.New[string, int]()
		g.AddVertex("a", 1)

		err := g.AddEdge("a", "a")

		assert.ErrorIs(t, err, dag.ErrCycle)
	})
}

func TestAncestors(t *testing.T) {
	t.Parallel()

	t.Run("single target with no predecessors", func(t *testing.T) {
		t.Parallel()

		g := dag.New[string, int]()
		g.AddVertex("a", 1)

		anc := g.Ancestors([]string{"a"})

		assert.True(t, anc.Has("a"))
		assert.Len(t, anc, 1)
	})

	t.Run("transitive predecessors", func(t *testing.T) {
		t.Parallel()

		// a -> b -> c
		g := dag.New[string, int]()
		g.AddVertex("a", 1)
		g.AddVertex("b", 2)
		g.AddVertex("c", 3)
		g.AddEdge("a", "b") //nolint:errcheck
		g.AddEdge("b", "c") //nolint:errcheck

		anc := g.Ancestors([]string{"c"})

		assert.True(t, anc.Has("a"))
		assert.True(t, anc.Has("b"))
		assert.True(t, anc.Has("c"))
		assert.Len(t, anc, 3)
	})

	t.Run("excludes unrelated vertices", func(t *testing.T) {
		t.Parallel()

		// a -> b, c (unrelated)
		g := dag.New[string, int]()
		g.AddVertex("a", 1)
		g.AddVertex("b", 2)
		g.AddVertex("c", 3)
		g.AddEdge("a", "b") //nolint:errcheck

		anc := g.Ancestors([]string{"b"})

		assert.True(t, anc.Has("a"))
		assert.True(t, anc.Has("b"))
		assert.False(t, anc.Has("c"))
	})
}

func TestPredecessors(t *testing.T) {
	t.Parallel()

	// a -> c, b -> c
	g := dag.New[string, int]()
	g.AddVertex("a", 1)
	g.AddVertex("b", 2)
	g.AddVertex("c", 3)
	g.AddEdge("a", "c") //nolint:errcheck
	g.AddEdge("b", "c") //nolint:errcheck

	preds := g.Predecessors("c")

	assert.True(t, preds.Has("a"))
	assert.True(t, preds.Has("b"))
	assert.Len(t, preds, 2)
}

func TestInDegree(t *testing.T) {
	t.Parallel()

	// a -> b -> c, a -> c
	g := dag.New[string, int]()
	g.AddVertex("a", 1)
	g.AddVertex("b", 2)
	g.AddVertex("c", 3)
	g.AddEdge("a", "b") //nolint:errcheck
	g.AddEdge("b", "c") //nolint:errcheck
	g.AddEdge("a", "c") //nolint:errcheck

	scope := ds.NewSet[string]()
	scope.Add("a")
	scope.Add("b")
	scope.Add("c")

	deg := g.InDegree(scope)

	assert.Equal(t, 0, deg["a"])
	assert.Equal(t, 1, deg["b"])
	assert.Equal(t, 2, deg["c"])
}

func TestSuccessors(t *testing.T) {
	t.Parallel()

	// a -> b, a -> c, a -> d (d out of scope)
	g := dag.New[string, int]()
	g.AddVertex("a", 1)
	g.AddVertex("b", 2)
	g.AddVertex("c", 3)
	g.AddVertex("d", 4)
	g.AddEdge("a", "b") //nolint:errcheck
	g.AddEdge("a", "c") //nolint:errcheck
	g.AddEdge("a", "d") //nolint:errcheck

	scope := ds.NewSet[string]()
	scope.Add("a")
	scope.Add("b")
	scope.Add("c")

	succs := g.Successors(scope)

	assert.ElementsMatch(t, []string{"b", "c"}, succs["a"])
	assert.Empty(t, succs["b"])
	assert.Empty(t, succs["c"])
}
