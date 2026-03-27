package renderer

import (
	"github.com/hashicorp/hcl/v2"
	"github.com/nuvrel/errand/internal/orchestrator"
)

// Renderer displays run output and results to the user.
type Renderer interface {
	// Diagnostics renders HCL diagnostics produced before or during a run.
	Diagnostics(diags hcl.Diagnostics)

	// Finished renders the final result summary after all nodes have completed.
	Finished(results []orchestrator.Result)
}
