package variable

import (
	"fmt"
	"maps"
	"slices"

	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/hclsyntax"
	"github.com/nuvrel/errand/internal/eval"
	"github.com/nuvrel/errand/internal/playbook"
	"github.com/nuvrel/errand/pkg/cli"
	"github.com/nuvrel/errand/pkg/ds"
	"github.com/zclconf/go-cty/cty"
	"github.com/zclconf/go-cty/cty/convert"
)

// PrepareValues resolves CLI-supplied raw strings against the declared variable
// list, applying defaults, type conversion, and validation.
// It returns a map of resolved cty values and any diagnostics encountered,
// including errors for missing required variables or undeclared names.
func PrepareValues(vars []*playbook.Variable, values cli.Values) (eval.Values, hcl.Diagnostics) {
	var (
		diags hcl.Diagnostics
	)

	prepared := make(eval.Values, len(vars))
	declared := ds.NewSet[string](len(vars))

	for _, variable := range vars {
		declared.Add(variable.Name)

		raw, provided := values[variable.Name]
		if !provided {
			if variable.Default != cty.NilVal {
				prepared[variable.Name] = variable.Default

				continue
			}

			diags = diags.Append(&hcl.Diagnostic{
				Severity: hcl.DiagError,
				Summary:  "No value for required variable",
				Detail:   "This variable has no value and no default.",
				Subject:  variable.DeclRange.Ptr(),
			})

			prepared[variable.Name] = unknownValue(variable)

			continue
		}

		value, d := parseCLIValue(variable, raw)
		if diags = diags.Extend(d); d.HasErrors() {
			prepared[variable.Name] = unknownValue(variable)

			continue
		}

		if variable.Type != cty.NilType {
			if variable.TypeDefaults != nil && !value.IsNull() {
				value = variable.TypeDefaults.Apply(value)
			}

			converted, err := convert.Convert(value, variable.Type)
			if err != nil {
				diags = diags.Append(&hcl.Diagnostic{
					Severity: hcl.DiagError,
					Summary:  "Invalid value for variable",
					Detail:   "The provided value does not match the declared variable type.",
					Subject:  variable.DeclRange.Ptr(),
				})

				prepared[variable.Name] = unknownValue(variable)

				continue
			}

			value = converted
		}

		prepared[variable.Name] = value
	}

	undeclared := slices.DeleteFunc(slices.Collect(maps.Keys(values)), declared.Has)

	for _, name := range undeclared {
		diags = diags.Append(&hcl.Diagnostic{
			Severity: hcl.DiagError,
			Summary:  "Value for undeclared variable",
			Detail:   fmt.Sprintf("A value was provided for variable %q, but no variable with that name is declared.", name),
		})
	}

	return prepared, diags
}

func parseCLIValue(v *playbook.Variable, raw string) (cty.Value, hcl.Diagnostics) {
	if v.Type == cty.NilType || v.Type.IsPrimitiveType() {
		return cty.StringVal(raw), nil
	}

	filename := fmt.Sprintf("<value for var.%s>", v.Name)

	expr, diags := hclsyntax.ParseExpression([]byte(raw), filename, hcl.InitialPos)
	if diags.HasErrors() {
		return cty.DynamicVal, diags
	}

	value, d := expr.Value(nil)
	if diags = diags.Extend(d); d.HasErrors() {
		return cty.DynamicVal, diags
	}

	return value, diags
}

func unknownValue(v *playbook.Variable) cty.Value {
	if v.ConcreteType != cty.NilType {
		return cty.UnknownVal(v.ConcreteType)
	}

	if v.Type != cty.NilType {
		return cty.UnknownVal(v.Type.WithoutOptionalAttributesDeep())
	}

	return cty.DynamicVal
}
