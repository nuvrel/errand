//go:build windows

package shell

import (
	"mvdan.cc/sh/moreinterp/coreutils"
	"mvdan.cc/sh/v3/interp"
)

func platformRunnerOptions() []interp.RunnerOption {
	return []interp.RunnerOption{
		interp.ExecHandlers(coreutils.ExecHandler),
	}
}
