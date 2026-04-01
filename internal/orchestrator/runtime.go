package orchestrator

import (
	"cmp"
	"path/filepath"

	"github.com/nuvrel/errand/internal/eval"
	"github.com/nuvrel/errand/internal/orchestrator/listener"
	"github.com/nuvrel/errand/internal/playbook"
)

// Runtime holds the shared execution context passed to every node during a
// run.
type Runtime struct {
	// Playbook is the parsed [playbook.Playbook] being executed.
	Playbook playbook.Playbook

	// EvalContext is the [hcl.EvalContext] for the playbook.
	EvalContext *eval.Context

	// Listener is the [listener.Listener] for execution events.
	Listener listener.Listener

	// InvocationDir is the directory from which errand was invoked.
	InvocationDir string
}

// WorkingDir resolves the effective working directory for a node.
func (r *Runtime) WorkingDir(dir string) string {
	resolved := cmp.Or(dir, r.Playbook.WorkingDir(), r.InvocationDir)

	if filepath.IsAbs(resolved) {
		return filepath.Clean(resolved)
	}

	return filepath.Clean(filepath.Join(r.InvocationDir, resolved))
}
