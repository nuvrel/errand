package function

import (
	"os"

	"github.com/zclconf/go-cty/cty"
	"github.com/zclconf/go-cty/cty/function"
)

// Env returns a function that reads an environment variable by name, returning
// an empty string when the variable is not set.
// An optional second argument provides a fallback value used instead of the
// empty string.
func Env() function.Function {
	return function.New(&function.Spec{
		Description: "Read an environment variable, with an optional default.",
		Params: []function.Parameter{
			{
				Name:        "name",
				Description: "The environment variable name.",
				Type:        cty.String,
			},
		},
		VarParam: &function.Parameter{
			Name:        "default",
			Description: "Fallback value when the variable is not set.",
			Type:        cty.String,
		},
		Type: function.StaticReturnType(cty.String),
		Impl: func(args []cty.Value, _ cty.Type) (cty.Value, error) {
			name := args[0].AsString()
			fallback := args[1:]

			if len(fallback) > 1 {
				return cty.UnknownVal(cty.String), function.NewArgErrorf(
					1, "expected at most one default value, got %d",
					len(fallback),
				)
			}

			if val, ok := os.LookupEnv(name); ok {
				return cty.StringVal(val), nil
			}

			if len(fallback) != 0 {
				return fallback[0], nil
			}

			return cty.StringVal(""), nil
		},
	})
}
