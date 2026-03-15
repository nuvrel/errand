//go:build !windows

package shell

import "mvdan.cc/sh/v3/interp"

func platformRunnerOptions() []interp.RunnerOption {
	return nil
}
