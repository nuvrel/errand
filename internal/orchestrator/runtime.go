package orchestrator

import (
	"cmp"
	"path/filepath"

	"github.com/nuvrel/errand/internal/eval"
	"github.com/nuvrel/errand/internal/playbook"
)

// Runtime holds shared state that is threaded through node execution.
// It is passed to Executable, Evaluatable, and Conditional nodes so they can
// read and write values during graph traversal.
type Runtime struct {
	// EvalContext is the live evaluation context for HCL expression resolution.
	EvalContext *eval.Context

	// Playbook is the parsed playbook being executed.
	Playbook *playbook.Playbook

	// InvocationDir is the directory from which errand was invoked.
	// It is used as the base for resolving relative working directories.
	InvocationDir string
}

// WorkingDir resolves the effective working directory.
func (r *Runtime) WorkingDir(workingDir string) string {
	dir := cmp.Or(workingDir, r.Playbook.Errand.WorkingDir, r.InvocationDir)

	if filepath.IsAbs(dir) {
		return filepath.Clean(dir)
	}

	return filepath.Clean(filepath.Join(r.InvocationDir, dir))
}
