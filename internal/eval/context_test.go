package eval_test

import (
	"testing"

	"github.com/nuvrel/errand/internal/eval"
	"github.com/stretchr/testify/assert"
	"github.com/zclconf/go-cty/cty"
)

func TestNewContext(t *testing.T) {
	t.Parallel()

	t.Run("no options yields empty context", func(t *testing.T) {
		t.Parallel()

		ectx := eval.NewContext()

		_, ok := ectx.Variable("x")

		assert.False(t, ok)
	})

	t.Run("with variables seeds variable map", func(t *testing.T) {
		t.Parallel()

		ectx := eval.NewContext(eval.WithVariables(eval.Values{"name": cty.StringVal("calmon")}))

		v, ok := ectx.Variable("name")

		assert.True(t, ok)
		assert.Equal(t, cty.StringVal("calmon"), v)
	})

	t.Run("with computeds seeds computed map", func(t *testing.T) {
		t.Parallel()

		ectx := eval.NewContext(eval.WithComputeds(eval.Values{"result": cty.StringVal("ok")}))

		v, ok := ectx.Computed("result")

		assert.True(t, ok)
		assert.Equal(t, cty.StringVal("ok"), v)
	})

	t.Run("with tasks seeds task map", func(t *testing.T) {
		t.Parallel()

		ectx := eval.NewContext(eval.WithTasks(eval.Values{"build": cty.StringVal("done")}))

		v, ok := ectx.Task("build")

		assert.True(t, ok)
		assert.Equal(t, cty.StringVal("done"), v)
	})
}

func TestSetVariable(t *testing.T) {
	t.Parallel()

	ectx := eval.NewContext()
	ectx.SetVariable("region", cty.StringVal("sa-east-1"))

	v, ok := ectx.Variable("region")

	assert.True(t, ok)
	assert.Equal(t, cty.StringVal("sa-east-1"), v)
}

func TestSetComputed(t *testing.T) {
	t.Parallel()

	ectx := eval.NewContext()
	ectx.SetComputed("hash", cty.StringVal("abc123"))

	v, ok := ectx.Computed("hash")

	assert.True(t, ok)
	assert.Equal(t, cty.StringVal("abc123"), v)
}

func TestSetTask(t *testing.T) {
	t.Parallel()

	ectx := eval.NewContext()
	ectx.SetTask("build", cty.StringVal("done"))

	v, ok := ectx.Task("build")

	assert.True(t, ok)
	assert.Equal(t, cty.StringVal("done"), v)
}

func TestToHCLEvalContext(t *testing.T) {
	t.Parallel()

	ectx := eval.NewContext(
		eval.WithVariables(eval.Values{"name": cty.StringVal("calmon")}),
		eval.WithComputeds(eval.Values{"result": cty.StringVal("ok")}),
		eval.WithTasks(eval.Values{"build": cty.StringVal("done")}),
	)

	hcl := ectx.ToHCLEvalContext()

	assert.Equal(t, cty.StringVal("calmon"), hcl.Variables["var"].GetAttr("name"))
	assert.Equal(t, cty.StringVal("ok"), hcl.Variables["computed"].GetAttr("result"))
	assert.Equal(t, cty.StringVal("done"), hcl.Variables["task"].GetAttr("build"))
}
