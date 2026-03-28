package function

import (
	"strings"

	"github.com/zclconf/go-cty/cty"
	"github.com/zclconf/go-cty/cty/function"
)

// StartsWith returns a function that checks whether a string begins with the
// given prefix.
func StartsWith() function.Function {
	return function.New(&function.Spec{
		Description: "Check whether a string starts with the given prefix.",
		Params: []function.Parameter{
			{
				Name:        "str",
				Description: "The string to check.",
				Type:        cty.String,
			},
			{
				Name:        "prefix",
				Description: "The prefix to test for.",
				Type:        cty.String,
			},
		},
		Type: function.StaticReturnType(cty.Bool),
		Impl: func(args []cty.Value, _ cty.Type) (cty.Value, error) {
			str := args[0].AsString()
			prefix := args[1].AsString()

			return cty.BoolVal(strings.HasPrefix(str, prefix)), nil
		},
	})
}
