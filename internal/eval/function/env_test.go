package function_test

import (
	"testing"

	"github.com/nuvrel/errand/internal/eval/function"
	"github.com/stretchr/testify/assert"
	"github.com/zclconf/go-cty/cty"
)

//nolint:paralleltest
func TestEnv(t *testing.T) {
	t.Run("reads existing variable", func(t *testing.T) {
		t.Setenv("ERRAND_TEST_VAR", "hello")

		result, err := function.Env().Call([]cty.Value{
			cty.StringVal("ERRAND_TEST_VAR"),
		})

		assert.NoError(t, err)
		assert.Equal(t, cty.StringVal("hello"), result)
	})

	t.Run("returns empty string for missing variable", func(t *testing.T) {
		result, err := function.Env().Call([]cty.Value{
			cty.StringVal("ERRAND_DEFINITELY_NOT_SET_12345"),
		})

		assert.NoError(t, err)
		assert.Equal(t, cty.StringVal(""), result)
	})

	t.Run("returns default for missing variable", func(t *testing.T) {
		result, err := function.Env().Call([]cty.Value{
			cty.StringVal("ERRAND_DEFINITELY_NOT_SET_12345"),
			cty.StringVal("fallback"),
		})

		assert.NoError(t, err)
		assert.Equal(t, cty.StringVal("fallback"), result)
	})

	t.Run("ignores default when variable is set", func(t *testing.T) {
		t.Setenv("ERRAND_TEST_VAR", "real")

		result, err := function.Env().Call([]cty.Value{
			cty.StringVal("ERRAND_TEST_VAR"),
			cty.StringVal("fallback"),
		})

		assert.NoError(t, err)
		assert.Equal(t, cty.StringVal("real"), result)
	})

	t.Run("rejects more than one default", func(t *testing.T) {
		_, err := function.Env().Call([]cty.Value{
			cty.StringVal("ERRAND_TEST_VAR"),
			cty.StringVal("one"),
			cty.StringVal("two"),
		})

		assert.Error(t, err)
	})

	t.Run("reads empty string value as set", func(t *testing.T) {
		t.Setenv("ERRAND_TEST_EMPTY", "")

		result, err := function.Env().Call([]cty.Value{
			cty.StringVal("ERRAND_TEST_EMPTY"),
			cty.StringVal("fallback"),
		})

		assert.NoError(t, err)
		assert.Equal(t, cty.StringVal(""), result)
	})
}
