package runner

import (
	"context"
	"sync"
	"time"

	"github.com/nuvrel/errand/internal/graph"
	"github.com/nuvrel/errand/internal/graph/node"
	"github.com/nuvrel/errand/internal/orchestrator"
	"github.com/nuvrel/errand/internal/reference"
	"github.com/nuvrel/errand/pkg/ds"
)

type completion struct {
	ref    reference.Ref
	result orchestrator.Result
}

// Runner executes a subgraph of nodes in dependency order using a bounded
// worker pool.
type Runner struct {
	graph       *graph.Graph
	runtime     *orchestrator.Runtime
	concurrency int
}

// New creates a [Runner] for the given graph and runtime.
func New(g *graph.Graph, rt *orchestrator.Runtime, concurrency int) *Runner {
	return &Runner{
		graph:       g,
		runtime:     rt,
		concurrency: concurrency,
	}
}

// Run executes all ancestors of [reference.Ref]s (including the targets
// themselves) and returns one [orchestrator.Result] per node that was
// reached.
// It returns nil when targets is empty or resolves to no nodes.
func (r *Runner) Run(ctx context.Context, targets []reference.Ref) []orchestrator.Result {
	scope := r.graph.Ancestors(targets)

	if len(scope) == 0 {
		return nil
	}

	degree := r.graph.InDegree(scope)
	succrs := r.graph.Successors(scope)

	jobs := make(chan reference.Ref, len(scope))
	done := make(chan completion, len(scope))

	workers := max(r.workers(scope), 1)

	var wg sync.WaitGroup

	for range workers {
		wg.Go(func() {
			for ref := range jobs {
				done <- completion{ref: ref, result: r.execute(ctx, r.graph.Vertex(ref))}
			}
		})
	}

	var (
		results []orchestrator.Result
		enqueue func(ref reference.Ref)
	)

	failed := ds.NewSet[reference.Ref]()
	remaining := len(scope)

	finish := func(ref reference.Ref, result orchestrator.Result) {
		results = append(results, result)

		remaining--

		if result.Failed || result.Skipped {
			failed.Add(ref)
		}

		for _, s := range succrs[ref] {
			degree[s]--

			if degree[s] == 0 {
				enqueue(s)
			}
		}
	}

	enqueue = func(ref reference.Ref) {
		if ctx.Err() != nil {
			finish(ref, orchestrator.Result{Name: ref.Name, Skipped: true})

			return
		}

		for pred := range r.graph.Predecessors(ref) {
			if scope.Has(pred) && failed.Has(pred) {
				finish(ref, orchestrator.Result{Name: ref.Name, Skipped: true})

				return
			}
		}

		jobs <- ref
	}

	for ref := range scope {
		if degree[ref] == 0 {
			enqueue(ref)
		}
	}

	for remaining > 0 {
		d := <-done

		finish(d.ref, d.result)
	}

	close(jobs)

	wg.Wait()

	return results
}

func (r *Runner) workers(scope ds.Set[reference.Ref]) int {
	if r.concurrency == 0 {
		return len(scope)
	}

	return min(r.concurrency, len(scope))
}

func (r *Runner) execute(ctx context.Context, n node.Node) orchestrator.Result {
	if cond, ok := n.(node.Conditional); ok {
		run, diags := cond.Condition(r.runtime)
		if diags.HasErrors() {
			r.runtime.Listener.NodeFinished(n.ID(), 0, diags)

			return orchestrator.Result{Name: n.ID(), Failed: true}
		}

		if !run {
			return orchestrator.Result{Name: n.ID(), Skipped: true, Condition: true}
		}
	}

	start := time.Now()

	switch v := n.(type) {
	case node.Noopable:
		v.Noop()

		return orchestrator.Result{Name: n.ID()}
	case node.Evaluatable:
		diags := v.Evaluate(r.runtime)
		elapsed := time.Since(start)

		r.runtime.Listener.NodeFinished(n.ID(), elapsed, diags)

		return orchestrator.Result{
			Name:    n.ID(),
			Elapsed: elapsed,
			Failed:  diags.HasErrors(),
		}
	case node.Executable:
		code, diags := v.Execute(ctx, r.runtime)
		elapsed := time.Since(start)

		r.runtime.Listener.NodeFinished(n.ID(), elapsed, diags)

		return orchestrator.Result{
			Name:     n.ID(),
			Elapsed:  elapsed,
			ExitCode: code,
			Failed:   diags.HasErrors(),
		}
	}

	return orchestrator.Result{Name: n.ID()}
}
