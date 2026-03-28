package function

import (
	"runtime"

	"github.com/zclconf/go-cty/cty"
	"github.com/zclconf/go-cty/cty/function"
)

// OS returns a function that produces the operating system name, such as
// "linux", "darwin", or "windows".
func OS() function.Function {
	return function.New(&function.Spec{
		Description: "Return the operating system name.",
		Params:      []function.Parameter{},
		Type:        function.StaticReturnType(cty.String),
		Impl: func(_ []cty.Value, _ cty.Type) (cty.Value, error) {
			return cty.StringVal(runtime.GOOS), nil
		},
	})
}

// Arch returns a function that produces the CPU architecture name, such as
// "amd64" or "arm64".
func Arch() function.Function {
	return function.New(&function.Spec{
		Description: "Return the CPU architecture name.",
		Params:      []function.Parameter{},
		Type:        function.StaticReturnType(cty.String),
		Impl: func(_ []cty.Value, _ cty.Type) (cty.Value, error) {
			return cty.StringVal(runtime.GOARCH), nil
		},
	})
}
