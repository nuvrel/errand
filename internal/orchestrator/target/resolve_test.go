package target_test

import (
	"testing"

	"github.com/nuvrel/errand/internal/orchestrator/target"
	"github.com/nuvrel/errand/internal/playbook"
	"github.com/nuvrel/errand/internal/reference"
	"github.com/nuvrel/errand/pkg/unittest"
	"github.com/stretchr/testify/assert"
)

func TestResolve(t *testing.T) {
	t.Parallel()

	pb := &playbook.Playbook{
		Tasks: []*playbook.Task{
			{Name: "build"},
			{Name: "test"},
		},
	}

	t.Run("resolves declared tasks", func(t *testing.T) {
		t.Parallel()

		refs, diags := target.Resolve([]string{"build", "test"}, pb)

		assert.False(t, diags.HasErrors(), diags.Error())
		assert.Equal(t, []reference.Ref{
			{Kind: reference.KindTask, Name: "build"},
			{Kind: reference.KindTask, Name: "test"},
		}, refs)
	})

	t.Run("reports undeclared task", func(t *testing.T) {
		t.Parallel()

		_, diags := target.Resolve([]string{"deploy"}, pb)

		unittest.AssertDiagHasError(t, diags, "Undeclared task")
	})

	t.Run("accumulates all undeclared tasks", func(t *testing.T) {
		t.Parallel()

		_, diags := target.Resolve([]string{"build", "unknown", "missing"}, pb)

		assert.Len(t, diags, 2)
		unittest.AssertDiagHasError(t, diags, "Undeclared task")
	})

	t.Run("empty args returns empty slice", func(t *testing.T) {
		t.Parallel()

		refs, diags := target.Resolve([]string{}, pb)

		assert.False(t, diags.HasErrors(), diags.Error())
		assert.Empty(t, refs)
	})
}
