package app

// Name is the canonical CLI binary name.
const Name = "errand"

// Flag name constants used to register and look up CLI flags.
const (
	FlagDir         = "dir"
	FlagVar         = "var"
	FlagForce       = "force"
	FlagNames       = "names"
	FlagConcurrency = "concurrency"
	FlagOutput      = "output"
	FlagEcho        = "echo"
	FlagExitCode    = "exit-code"
)
