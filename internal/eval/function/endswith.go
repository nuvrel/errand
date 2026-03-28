package function

import (
	"strings"

	"github.com/zclconf/go-cty/cty"
	"github.com/zclconf/go-cty/cty/function"
)

// EndsWith returns a function that checks whether a string ends with the given
// suffix.
func EndsWith() function.Function {
	return function.New(&function.Spec{
		Description: "Check whether a string ends with the given suffix.",
		Params: []function.Parameter{
			{
				Name:        "str",
				Description: "The string to check.",
				Type:        cty.String,
			},
			{
				Name:        "suffix",
				Description: "The suffix to test for.",
				Type:        cty.String,
			},
		},
		Type: function.StaticReturnType(cty.Bool),
		Impl: func(args []cty.Value, _ cty.Type) (cty.Value, error) {
			str := args[0].AsString()
			suffix := args[1].AsString()

			return cty.BoolVal(strings.HasSuffix(str, suffix)), nil
		},
	})
}
