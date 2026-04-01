package runner_test

import (
	"context"
	"slices"
	"testing"

	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/hclsyntax"
	"github.com/nuvrel/errand/internal/eval"
	"github.com/nuvrel/errand/internal/graph"
	"github.com/nuvrel/errand/internal/orchestrator"
	"github.com/nuvrel/errand/internal/orchestrator/listener"
	"github.com/nuvrel/errand/internal/orchestrator/runner"
	"github.com/nuvrel/errand/internal/playbook"
	"github.com/nuvrel/errand/internal/reference"
	"github.com/stretchr/testify/assert"
	"github.com/zclconf/go-cty/cty"
)

func TestRunner(t *testing.T) {
	t.Parallel()

	ectx := eval.NewContext(
		eval.WithVariables(eval.Values{"_": cty.StringVal("")}),
		eval.WithComputeds(eval.Values{"_": cty.StringVal("")}),
		eval.WithTasks(eval.Values{"_": cty.StringVal("")}),
	)

	t.Run("single task success", func(t *testing.T) {
		t.Parallel()

		cmd, _ := hclsyntax.ParseExpression([]byte(`"echo ok"`), "", hcl.InitialPos) //nolint:errcheck

		pb := playbook.Playbook{
			Errand: &playbook.Errand{},
			Tasks:  []*playbook.Task{{Name: "build", Commands: []hcl.Expression{cmd}}},
		}

		g, diags := graph.NewBuilder(pb).Build()
		assert.False(t, diags.HasErrors(), diags.Error())

		rt := &orchestrator.Runtime{
			Playbook:      playbook.Playbook{Errand: &playbook.Errand{}},
			EvalContext:   ectx,
			Listener:      &listener.Noop{},
			InvocationDir: t.TempDir(),
		}

		results := runner.New(g, rt, 0).Run(t.Context(),
			[]reference.Ref{{Kind: reference.KindTask, Name: "build"}},
		)

		assert.Len(t, results, 1)

		i := slices.IndexFunc(results, func(r orchestrator.Result) bool { return r.Name == "build" })

		if assert.GreaterOrEqual(t, i, 0) {
			assert.False(t, results[i].Skipped)
			assert.False(t, results[i].Failed)
		}
	})

	t.Run("single task failure returns error and exit code", func(t *testing.T) {
		t.Parallel()

		cmd, _ := hclsyntax.ParseExpression([]byte(`"exit 42"`), "", hcl.InitialPos) //nolint:errcheck

		pb := playbook.Playbook{
			Errand: &playbook.Errand{},
			Tasks:  []*playbook.Task{{Name: "build", Commands: []hcl.Expression{cmd}}},
		}

		g, diags := graph.NewBuilder(pb).Build()
		assert.False(t, diags.HasErrors(), diags.Error())

		rt := &orchestrator.Runtime{
			Playbook:      playbook.Playbook{Errand: &playbook.Errand{}},
			EvalContext:   ectx,
			Listener:      &listener.Noop{},
			InvocationDir: t.TempDir(),
		}

		results := runner.New(g, rt, 0).Run(t.Context(),
			[]reference.Ref{{Kind: reference.KindTask, Name: "build"}},
		)

		i := slices.IndexFunc(results, func(r orchestrator.Result) bool { return r.Name == "build" })

		if assert.GreaterOrEqual(t, i, 0) {
			assert.True(t, results[i].Failed)
			assert.Equal(t, 42, results[i].ExitCode)
		}
	})

	t.Run("dependency chain executes both tasks", func(t *testing.T) {
		t.Parallel()

		setupcmd, _ := hclsyntax.ParseExpression([]byte(`"echo setup"`), "", hcl.InitialPos) //nolint:errcheck
		buildcmd, _ := hclsyntax.ParseExpression([]byte(`"echo build"`), "", hcl.InitialPos) //nolint:errcheck
		setupdep, _ := hclsyntax.ParseTraversalAbs([]byte("task.setup"), "", hcl.InitialPos) //nolint:errcheck

		pb := playbook.Playbook{
			Errand: &playbook.Errand{},
			Tasks: []*playbook.Task{
				{Name: "setup", Commands: []hcl.Expression{setupcmd}},
				{Name: "build", Commands: []hcl.Expression{buildcmd}, DependsOn: []hcl.Traversal{setupdep}},
			},
		}

		g, diags := graph.NewBuilder(pb).Build()
		assert.False(t, diags.HasErrors(), diags.Error())

		rt := &orchestrator.Runtime{
			Playbook:      playbook.Playbook{Errand: &playbook.Errand{}},
			EvalContext:   ectx,
			Listener:      &listener.Noop{},
			InvocationDir: t.TempDir(),
		}

		results := runner.New(g, rt, 0).Run(t.Context(),
			[]reference.Ref{{Kind: reference.KindTask, Name: "build"}},
		)

		assert.Len(t, results, 2)

		assert.True(t, slices.ContainsFunc(results, func(r orchestrator.Result) bool {
			return r.Name == "setup" && !r.Failed
		}))

		assert.True(t, slices.ContainsFunc(results, func(r orchestrator.Result) bool {
			return r.Name == "build" && !r.Failed
		}))
	})

	t.Run("failure cascades to dependents", func(t *testing.T) {
		t.Parallel()

		setupcmd, _ := hclsyntax.ParseExpression([]byte(`"exit 1"`), "", hcl.InitialPos)     //nolint:errcheck
		buildcmd, _ := hclsyntax.ParseExpression([]byte(`"echo build"`), "", hcl.InitialPos) //nolint:errcheck
		testcmd, _ := hclsyntax.ParseExpression([]byte(`"echo test"`), "", hcl.InitialPos)   //nolint:errcheck
		setupdep, _ := hclsyntax.ParseTraversalAbs([]byte("task.setup"), "", hcl.InitialPos) //nolint:errcheck
		builddep, _ := hclsyntax.ParseTraversalAbs([]byte("task.build"), "", hcl.InitialPos) //nolint:errcheck

		pb := playbook.Playbook{
			Errand: &playbook.Errand{},
			Tasks: []*playbook.Task{
				{Name: "setup", Commands: []hcl.Expression{setupcmd}},
				{Name: "build", Commands: []hcl.Expression{buildcmd}, DependsOn: []hcl.Traversal{setupdep}},
				{Name: "test", Commands: []hcl.Expression{testcmd}, DependsOn: []hcl.Traversal{builddep}},
			},
		}

		g, diags := graph.NewBuilder(pb).Build()
		assert.False(t, diags.HasErrors(), diags.Error())

		rt := &orchestrator.Runtime{
			Playbook:      playbook.Playbook{Errand: &playbook.Errand{}},
			EvalContext:   ectx,
			Listener:      &listener.Noop{},
			InvocationDir: t.TempDir(),
		}

		results := runner.New(g, rt, 0).Run(t.Context(),
			[]reference.Ref{{Kind: reference.KindTask, Name: "test"}},
		)

		assert.Len(t, results, 3)

		assert.True(t, slices.ContainsFunc(results, func(r orchestrator.Result) bool {
			return r.Name == "setup" && r.Failed
		}))

		assert.True(t, slices.ContainsFunc(results, func(r orchestrator.Result) bool {
			return r.Name == "build" && r.Skipped
		}))

		assert.True(t, slices.ContainsFunc(results, func(r orchestrator.Result) bool {
			return r.Name == "test" && r.Skipped
		}))
	})

	t.Run("unrelated task runs despite failure in other branch", func(t *testing.T) {
		t.Parallel()

		brokencmd, _ := hclsyntax.ParseExpression([]byte(`"exit 1"`), "", hcl.InitialPos) //nolint:errcheck
		indepcmd, _ := hclsyntax.ParseExpression([]byte(`"echo ok"`), "", hcl.InitialPos) //nolint:errcheck

		pb := playbook.Playbook{
			Errand: &playbook.Errand{},
			Tasks: []*playbook.Task{
				{Name: "broken", Commands: []hcl.Expression{brokencmd}},
				{Name: "independent", Commands: []hcl.Expression{indepcmd}},
			},
		}

		g, diags := graph.NewBuilder(pb).Build()
		assert.False(t, diags.HasErrors(), diags.Error())

		rt := &orchestrator.Runtime{
			Playbook:      playbook.Playbook{Errand: &playbook.Errand{}},
			EvalContext:   ectx,
			Listener:      &listener.Noop{},
			InvocationDir: t.TempDir(),
		}

		results := runner.New(g, rt, 0).Run(t.Context(),
			[]reference.Ref{
				{Kind: reference.KindTask, Name: "broken"},
				{Kind: reference.KindTask, Name: "independent"},
			},
		)

		assert.True(t, slices.ContainsFunc(results, func(r orchestrator.Result) bool {
			return r.Name == "broken" && r.Failed
		}))

		i := slices.IndexFunc(results, func(r orchestrator.Result) bool { return r.Name == "independent" })

		if assert.GreaterOrEqual(t, i, 0) {
			assert.False(t, results[i].Failed)
			assert.False(t, results[i].Skipped)
		}
	})

	t.Run("condition false skips task and its dependents", func(t *testing.T) {
		t.Parallel()

		cond, _ := hclsyntax.ParseExpression([]byte("false"), "", hcl.InitialPos)            //nolint:errcheck
		downcmd, _ := hclsyntax.ParseExpression([]byte(`"echo ok"`), "", hcl.InitialPos)     //nolint:errcheck
		gateddep, _ := hclsyntax.ParseTraversalAbs([]byte("task.gated"), "", hcl.InitialPos) //nolint:errcheck

		pb := playbook.Playbook{
			Errand: &playbook.Errand{},
			Tasks: []*playbook.Task{
				{Name: "gated", Condition: cond},
				{Name: "downstream", Commands: []hcl.Expression{downcmd}, DependsOn: []hcl.Traversal{gateddep}},
			},
		}

		g, diags := graph.NewBuilder(pb).Build()
		assert.False(t, diags.HasErrors(), diags.Error())

		rt := &orchestrator.Runtime{
			Playbook:      playbook.Playbook{Errand: &playbook.Errand{}},
			EvalContext:   ectx,
			Listener:      &listener.Noop{},
			InvocationDir: t.TempDir(),
		}

		results := runner.New(g, rt, 0).Run(t.Context(),
			[]reference.Ref{{Kind: reference.KindTask, Name: "downstream"}},
		)

		gi := slices.IndexFunc(results, func(r orchestrator.Result) bool { return r.Name == "gated" })

		if assert.GreaterOrEqual(t, gi, 0) {
			assert.True(t, results[gi].Skipped)
			assert.True(t, results[gi].Condition)
		}

		di := slices.IndexFunc(results, func(r orchestrator.Result) bool { return r.Name == "downstream" })

		if assert.GreaterOrEqual(t, di, 0) {
			assert.True(t, results[di].Skipped)
			assert.False(t, results[di].Condition)
		}
	})

	t.Run("subgraph only runs relevant ancestors", func(t *testing.T) {
		t.Parallel()

		cmda, _ := hclsyntax.ParseExpression([]byte(`"echo a"`), "", hcl.InitialPos)         //nolint:errcheck
		cmdb, _ := hclsyntax.ParseExpression([]byte(`"echo b"`), "", hcl.InitialPos)         //nolint:errcheck
		cmdc, _ := hclsyntax.ParseExpression([]byte(`"echo c"`), "", hcl.InitialPos)         //nolint:errcheck
		cmdu, _ := hclsyntax.ParseExpression([]byte(`"echo unrelated"`), "", hcl.InitialPos) //nolint:errcheck
		depa, _ := hclsyntax.ParseTraversalAbs([]byte("task.a"), "", hcl.InitialPos)         //nolint:errcheck
		depb, _ := hclsyntax.ParseTraversalAbs([]byte("task.b"), "", hcl.InitialPos)         //nolint:errcheck

		pb := playbook.Playbook{
			Errand: &playbook.Errand{},
			Tasks: []*playbook.Task{
				{Name: "a", Commands: []hcl.Expression{cmda}},
				{Name: "b", Commands: []hcl.Expression{cmdb}, DependsOn: []hcl.Traversal{depa}},
				{Name: "c", Commands: []hcl.Expression{cmdc}, DependsOn: []hcl.Traversal{depb}},
				{Name: "unrelated", Commands: []hcl.Expression{cmdu}},
			},
		}

		g, diags := graph.NewBuilder(pb).Build()
		assert.False(t, diags.HasErrors(), diags.Error())

		rt := &orchestrator.Runtime{
			Playbook:      playbook.Playbook{Errand: &playbook.Errand{}},
			EvalContext:   ectx,
			Listener:      &listener.Noop{},
			InvocationDir: t.TempDir(),
		}

		results := runner.New(g, rt, 0).Run(t.Context(),
			[]reference.Ref{{Kind: reference.KindTask, Name: "c"}},
		)

		assert.Len(t, results, 3)
		assert.True(t, slices.ContainsFunc(results, func(r orchestrator.Result) bool { return r.Name == "a" }))
		assert.True(t, slices.ContainsFunc(results, func(r orchestrator.Result) bool { return r.Name == "b" }))
		assert.True(t, slices.ContainsFunc(results, func(r orchestrator.Result) bool { return r.Name == "c" }))
		assert.False(t, slices.ContainsFunc(results, func(r orchestrator.Result) bool { return r.Name == "unrelated" }))
	})

	t.Run("context cancellation skips pending tasks", func(t *testing.T) {
		t.Parallel()

		ctx, cancel := context.WithCancel(t.Context())
		cancel()

		cmd, _ := hclsyntax.ParseExpression([]byte(`"echo ok"`), "", hcl.InitialPos) //nolint:errcheck

		pb := playbook.Playbook{
			Errand: &playbook.Errand{},
			Tasks:  []*playbook.Task{{Name: "build", Commands: []hcl.Expression{cmd}}},
		}

		g, diags := graph.NewBuilder(pb).Build()
		assert.False(t, diags.HasErrors(), diags.Error())

		rt := &orchestrator.Runtime{
			Playbook:      playbook.Playbook{Errand: &playbook.Errand{}},
			EvalContext:   ectx,
			Listener:      &listener.Noop{},
			InvocationDir: t.TempDir(),
		}

		results := runner.New(g, rt, 0).Run(ctx,
			[]reference.Ref{{Kind: reference.KindTask, Name: "build"}},
		)

		assert.Len(t, results, 1)

		assert.True(t, slices.ContainsFunc(results, func(r orchestrator.Result) bool {
			return r.Name == "build" && r.Skipped
		}))
	})

	t.Run("empty targets returns no results", func(t *testing.T) {
		t.Parallel()

		cmd, _ := hclsyntax.ParseExpression([]byte(`"echo ok"`), "", hcl.InitialPos) //nolint:errcheck

		pb := playbook.Playbook{
			Errand: &playbook.Errand{},
			Tasks:  []*playbook.Task{{Name: "build", Commands: []hcl.Expression{cmd}}},
		}

		g, diags := graph.NewBuilder(pb).Build()
		assert.False(t, diags.HasErrors(), diags.Error())

		rt := &orchestrator.Runtime{
			Playbook:      playbook.Playbook{Errand: &playbook.Errand{}},
			EvalContext:   ectx,
			Listener:      &listener.Noop{},
			InvocationDir: t.TempDir(),
		}

		results := runner.New(g, rt, 0).Run(t.Context(), nil)

		assert.Empty(t, results)
	})
}
