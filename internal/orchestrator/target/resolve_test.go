package target_test

import (
	"testing"

	"github.com/nuvrel/errand/internal/orchestrator/target"
	"github.com/nuvrel/errand/internal/playbook"
	"github.com/nuvrel/errand/internal/reference"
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

		refs, err := target.Resolve([]string{"build", "test"}, pb)

		assert.NoError(t, err)
		assert.Equal(t, []reference.Ref{
			{Kind: reference.KindTask, Name: "build"},
			{Kind: reference.KindTask, Name: "test"},
		}, refs)
	})

	t.Run("returns error for undeclared task", func(t *testing.T) {
		t.Parallel()

		_, err := target.Resolve([]string{"deploy"}, pb)

		assert.ErrorContains(t, err, `"deploy"`)
	})

	t.Run("returns error on first undeclared task", func(t *testing.T) {
		t.Parallel()

		_, err := target.Resolve([]string{"build", "unknown"}, pb)

		assert.ErrorContains(t, err, `"unknown"`)
	})

	t.Run("empty args returns empty slice", func(t *testing.T) {
		t.Parallel()

		refs, err := target.Resolve([]string{}, pb)

		assert.NoError(t, err)
		assert.Empty(t, refs)
	})
}
