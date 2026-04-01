package eval

import (
	"github.com/hashicorp/hcl/v2"
	"github.com/nuvrel/errand/internal/eval/function"
	"github.com/puzpuzpuz/xsync/v4"
	"github.com/zclconf/go-cty/cty"
)

// Context holds the runtime state needed to evaluate HCL expressions during
// playbook execution.
type Context struct {
	variables *xsync.Map[string, cty.Value]
	computeds *xsync.Map[string, cty.Value]
	tasks     *xsync.Map[string, cty.Value]
}

// Values is a map of name -> [cty.Value] used to seed or query a [Context].
type Values map[string]cty.Value

// ContextOption is a functional option for [NewContext].
type ContextOption func(*Context)

// WithVariables seeds the context with the given variable values.
func WithVariables(vars Values) ContextOption {
	return func(c *Context) {
		for name, value := range vars {
			c.variables.Store(name, value)
		}
	}
}

// WithComputeds seeds the context with the given computed values.
func WithComputeds(computeds Values) ContextOption {
	return func(c *Context) {
		for name, value := range computeds {
			c.computeds.Store(name, value)
		}
	}
}

// WithTasks seeds the context with the given task output values.
func WithTasks(tasks Values) ContextOption {
	return func(c *Context) {
		for name, value := range tasks {
			c.tasks.Store(name, value)
		}
	}
}

// NewContext creates a new empty [Context] and applies any provided options.
func NewContext(opts ...ContextOption) *Context {
	c := &Context{
		variables: xsync.NewMap[string, cty.Value](),
		computeds: xsync.NewMap[string, cty.Value](),
		tasks:     xsync.NewMap[string, cty.Value](),
	}

	for _, opt := range opts {
		opt(c)
	}

	return c
}

// SetVariable stores a variable value by name.
func (c *Context) SetVariable(name string, value cty.Value) {
	c.variables.Store(name, value)
}

// Variable retrieves a variable value by name, returning false if not set.
func (c *Context) Variable(name string) (cty.Value, bool) {
	return c.variables.Load(name)
}

// SetComputed stores a computed value by name.
func (c *Context) SetComputed(name string, value cty.Value) {
	c.computeds.Store(name, value)
}

// Computed retrieves a computed value by name, returning false if not set.
func (c *Context) Computed(name string) (cty.Value, bool) {
	return c.computeds.Load(name)
}

// SetTask stores a task output value by name.
func (c *Context) SetTask(name string, value cty.Value) {
	c.tasks.Store(name, value)
}

// Task retrieves a task output value by name, returning false if not set.
func (c *Context) Task(name string) (cty.Value, bool) {
	return c.tasks.Load(name)
}

// ToHCLEvalContext converts the [Context] into an [hcl.EvalContext].
func (c *Context) ToHCLEvalContext(workingDir string) *hcl.EvalContext {
	return &hcl.EvalContext{
		Variables: Values{
			"var":      cty.ObjectVal(xsync.ToPlainMap(c.variables)),
			"computed": cty.ObjectVal(xsync.ToPlainMap(c.computeds)),
			"task":     cty.ObjectVal(xsync.ToPlainMap(c.tasks)),
		},
		Functions: function.Registry(workingDir),
	}
}
