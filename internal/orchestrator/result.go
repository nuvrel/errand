package orchestrator

import "time"

// Result holds the outcome of executing a single graph node.
type Result struct {
	Name    string
	Elapsed time.Duration
	Skipped bool

	// Condition is true when the node was skipped because its own condition
	// expression evaluated to false. It is false for cascade skips caused by
	// a failed or skipped predecessor, and for cancellation skips.
	Condition bool

	Failed   bool
	ExitCode int
}
