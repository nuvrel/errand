package function_test

import (
	"testing"

	"github.com/nuvrel/errand/internal/eval/function"
	"github.com/stretchr/testify/assert"
	"github.com/zclconf/go-cty/cty"
)

func TestEndsWith(t *testing.T) {
	t.Parallel()

	t.Run("matches suffix", func(t *testing.T) {
		t.Parallel()

		result, err := function.EndsWith().Call([]cty.Value{
			cty.StringVal("hello world"),
			cty.StringVal("world"),
		})

		assert.NoError(t, err)
		assert.Equal(t, cty.True, result)
	})

	t.Run("rejects non matching suffix", func(t *testing.T) {
		t.Parallel()

		result, err := function.EndsWith().Call([]cty.Value{
			cty.StringVal("hello world"),
			cty.StringVal("hello"),
		})

		assert.NoError(t, err)
		assert.Equal(t, cty.False, result)
	})

	t.Run("empty suffix matches any string", func(t *testing.T) {
		t.Parallel()

		result, err := function.EndsWith().Call([]cty.Value{
			cty.StringVal("hello"),
			cty.StringVal(""),
		})

		assert.NoError(t, err)
		assert.Equal(t, cty.True, result)
	})
}
