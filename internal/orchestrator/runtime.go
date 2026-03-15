package orchestrator

import (
	"cmp"
	"io"
	"path/filepath"

	"github.com/nuvrel/errand/internal/eval"
	"github.com/nuvrel/errand/internal/playbook"
)

// Output provides writers for a task's stdout and stderr streams.
type Output interface {
	Stdout() io.Writer
	Stderr() io.Writer
}

// Runtime holds shared state that is threaded through node execution.
// It is passed to Executable, Evaluatable, and Conditional nodes so they can
// read and write values during graph traversal.
type Runtime struct {
	// Playbook is the parsed playbook being executed.
	Playbook *playbook.Playbook

	// EvalContext is the live evaluation context for HCL expression resolution.
	EvalContext *eval.Context

	// Output routes task stdout and stderr during execution.
	Output Output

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
