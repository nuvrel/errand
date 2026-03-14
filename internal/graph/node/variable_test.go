package node_test

import (
	"testing"

	"github.com/nuvrel/errand/internal/graph/node"
	"github.com/nuvrel/errand/internal/playbook"
	"github.com/nuvrel/errand/internal/reference"
	"github.com/stretchr/testify/assert"
)

func TestVariable(t *testing.T) {
	t.Parallel()

	v := node.NewVariable(&playbook.Variable{Name: "region"})

	assert.Equal(t, "region", v.ID())
	assert.Equal(t, reference.KindVariable, v.Ref().Kind)
	assert.Equal(t, "region", v.Ref().Name)
}
