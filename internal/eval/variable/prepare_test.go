package variable_test

import (
	"testing"

	"github.com/nuvrel/errand/internal/eval/variable"
	"github.com/nuvrel/errand/internal/playbook"
	"github.com/nuvrel/errand/pkg/cli"
	"github.com/nuvrel/errand/pkg/unittest"
	"github.com/stretchr/testify/assert"
	"github.com/zclconf/go-cty/cty"
)

func TestPrepareValues(t *testing.T) {
	t.Parallel()

	t.Run("provided value is returned as string", func(t *testing.T) {
		t.Parallel()

		vars := []*playbook.Variable{{Name: "region"}}
		values, diags := variable.PrepareValues(vars, cli.Values{"region": "sa-east-1"})

		assert.False(t, diags.HasErrors(), diags.Error())
		assert.Equal(t, cty.StringVal("sa-east-1"), values["region"])
	})

	t.Run("default used when no value provided", func(t *testing.T) {
		t.Parallel()

		vars := []*playbook.Variable{
			{Name: "env", Default: cty.StringVal("dev")},
		}
		values, diags := variable.PrepareValues(vars, cli.Values{})

		assert.False(t, diags.HasErrors(), diags.Error())
		assert.Equal(t, cty.StringVal("dev"), values["env"])
	})

	t.Run("missing required variable is an error", func(t *testing.T) {
		t.Parallel()

		vars := []*playbook.Variable{{Name: "region"}}
		_, diags := variable.PrepareValues(vars, cli.Values{})

		unittest.AssertDiagHasError(t, diags, "No value for required variable")
	})

	t.Run("typed variable is converted", func(t *testing.T) {
		t.Parallel()

		vars := []*playbook.Variable{{Name: "count", Type: cty.Number}}
		values, diags := variable.PrepareValues(vars, cli.Values{"count": "3"})

		assert.False(t, diags.HasErrors(), diags.Error())

		n, _ := values["count"].AsBigFloat().Int64()
		assert.Equal(t, int64(3), n)
	})

	t.Run("type mismatch is an error", func(t *testing.T) {
		t.Parallel()

		vars := []*playbook.Variable{{Name: "count", Type: cty.Number}}
		_, diags := variable.PrepareValues(vars, cli.Values{"count": "not-a-number"})

		unittest.AssertDiagHasError(t, diags, "Invalid value for variable")
	})

	t.Run("undeclared variable is an error", func(t *testing.T) {
		t.Parallel()

		vars := []*playbook.Variable{{Name: "region"}}
		_, diags := variable.PrepareValues(vars, cli.Values{
			"region": "sa-east-1",
			"extra":  "surprise",
		})

		unittest.AssertDiagHasError(t, diags, "Value for undeclared variable")
	})
}
