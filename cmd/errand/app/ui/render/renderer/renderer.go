package renderer

import (
	"time"

	"github.com/hashicorp/hcl/v2"
	"github.com/nuvrel/errand/internal/orchestrator"
)

// Renderer displays run output and results to the user.
type Renderer interface {
	// Diagnostics renders HCL diagnostics produced before or during a run.
	Diagnostics(diags hcl.Diagnostics)

	// Finished renders the final result summary after all nodes have
	// completed.
	// The elapsed duration is the wall-clock time of the entire run.
	Finished(elapsed time.Duration, results []orchestrator.Result)
}
