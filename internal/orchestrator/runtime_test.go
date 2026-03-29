package orchestrator_test

import (
	"path/filepath"
	"testing"

	"github.com/nuvrel/errand/internal/orchestrator"
	"github.com/nuvrel/errand/internal/playbook"
	"github.com/stretchr/testify/assert"
)

func TestRuntimeWorkingDir(t *testing.T) {
	t.Parallel()

	base := t.TempDir()
	invoke := filepath.Join(base, "invoke")
	errand := filepath.Join(base, "errand")

	t.Run("absolute working dir is returned as-is", func(t *testing.T) {
		t.Parallel()

		rt := &orchestrator.Runtime{
			Playbook:      playbook.Playbook{Errand: &playbook.Errand{}},
			InvocationDir: invoke,
		}

		abs := filepath.Join(base, "abs", "path")

		assert.Equal(t, abs, rt.WorkingDir(abs))
	})

	t.Run("errand working dir takes precedence over invocation dir", func(t *testing.T) {
		t.Parallel()

		rt := &orchestrator.Runtime{
			Playbook: playbook.Playbook{
				Errand: &playbook.Errand{WorkingDir: errand},
			},
			InvocationDir: invoke,
		}

		assert.Equal(t, errand, rt.WorkingDir(""))
	})

	t.Run("explicit working dir takes precedence over errand working dir", func(t *testing.T) {
		t.Parallel()

		rt := &orchestrator.Runtime{
			Playbook: playbook.Playbook{
				Errand: &playbook.Errand{WorkingDir: errand},
			},
			InvocationDir: invoke,
		}

		task := filepath.Join(base, "task")

		assert.Equal(t, task, rt.WorkingDir(task))
	})

	t.Run("invocation dir is used when errand working dir is empty", func(t *testing.T) {
		t.Parallel()

		rt := &orchestrator.Runtime{
			Playbook:      playbook.Playbook{Errand: &playbook.Errand{}},
			InvocationDir: invoke,
		}

		assert.Equal(t, invoke, rt.WorkingDir(""))
	})

	t.Run("relative working dir is joined with invocation dir", func(t *testing.T) {
		t.Parallel()

		rt := &orchestrator.Runtime{
			Playbook:      playbook.Playbook{Errand: &playbook.Errand{}},
			InvocationDir: invoke,
		}

		assert.Equal(t, filepath.Join(invoke, "sub", "dir"), rt.WorkingDir("sub/dir"))
	})
}
