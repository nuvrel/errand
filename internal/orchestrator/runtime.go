package orchestrator

import "github.com/nuvrel/errand/internal/eval"

// Runtime holds shared state that is threaded through node execution.
// It is passed to Executable, Evaluatable, and Conditional nodes so they can
// read and write values during graph traversal.
type Runtime struct {
	// EvalContext is the live evaluation context for HCL expression resolution.
	EvalContext *eval.Context
}
