package function_test

import (
	"runtime"
	"testing"

	"github.com/nuvrel/errand/internal/eval/function"
	"github.com/stretchr/testify/assert"
	"github.com/zclconf/go-cty/cty"
)

func TestOS(t *testing.T) {
	t.Parallel()

	result, err := function.OS().Call(nil)

	assert.NoError(t, err)
	assert.Equal(t, cty.StringVal(runtime.GOOS), result)
}

func TestArch(t *testing.T) {
	t.Parallel()

	result, err := function.Arch().Call(nil)

	assert.NoError(t, err)
	assert.Equal(t, cty.StringVal(runtime.GOARCH), result)
}
