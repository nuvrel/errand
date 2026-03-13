package playbook_test

import (
	"path/filepath"
	"testing"

	"github.com/nuvrel/errand/internal/playbook"
	"github.com/nuvrel/errand/pkg/unittest"
	"github.com/stretchr/testify/assert"
	"github.com/zclconf/go-cty/cty"
)

func TestParseErrand(t *testing.T) {
	t.Parallel()

	valid := []struct {
		file    string
		asserts func(*testing.T, *playbook.Errand)
	}{
		{
			"testdata/errand/minimal.ern",
			func(t *testing.T, e *playbook.Errand) {
				assert.Equal(t, "", e.WorkingDir)
			},
		},
		{
			"testdata/errand/full.ern",
			func(t *testing.T, e *playbook.Errand) {
				assert.Equal(t, "/tmp/work", e.WorkingDir)
			},
		},
	}

	for _, c := range valid {
		t.Run(filepath.Base(c.file), func(t *testing.T) {
			t.Parallel()

			pb, diags := playbook.LoadFile(c.file)

			assert.False(t, diags.HasErrors(), diags.Error())
			assert.NotNil(t, pb.Errand)

			c.asserts(t, pb.Errand)
		})
	}

	invalid := []struct {
		path    string
		summary string
	}{
		{"testdata/invalid/errand-duplicate.ern", "Multiple errand blocks"},
	}

	for _, c := range invalid {
		t.Run(filepath.Base(c.path), func(t *testing.T) {
			t.Parallel()

			_, diags := playbook.Load(c.path)

			unittest.AssertDiagHasError(t, diags, c.summary)
		})
	}
}

func TestParseVariable(t *testing.T) {
	t.Parallel()

	valid := []struct {
		file    string
		asserts func(*testing.T, *playbook.Variable)
	}{
		{
			"testdata/variable/default-string.ern",
			func(t *testing.T, v *playbook.Variable) {
				assert.Equal(t, cty.StringVal("hello"), v.Default)
			},
		},
		{
			"testdata/variable/default-null.ern",
			func(t *testing.T, v *playbook.Variable) {
				assert.True(t, v.Default.IsNull())
			},
		},
		{
			"testdata/variable/optional-fallback.ern",
			func(t *testing.T, v *playbook.Variable) {
				age, _ := v.Default.GetAttr("age").AsBigFloat().Int64()

				assert.Equal(t, "Calmon", v.Default.GetAttr("name").AsString())
				assert.Equal(t, int64(31), age)
			},
		},
		{
			"testdata/variable/optional-no-fallback.ern",
			func(t *testing.T, v *playbook.Variable) {
				assert.True(t, v.Default.GetAttr("tag").IsNull())
			},
		},
		{
			"testdata/variable/optional-null.ern",
			func(t *testing.T, v *playbook.Variable) {
				assert.True(t, v.Default.IsNull())
			},
		},
		{
			"testdata/variable/optional-nested.ern",
			func(t *testing.T, v *playbook.Variable) {
				server := v.Default.GetAttr("server")
				port, _ := server.GetAttr("port").AsBigFloat().Int64()

				assert.Equal(t, "localhost", server.GetAttr("host").AsString())
				assert.Equal(t, int64(8080), port)
			},
		},
		{
			"testdata/variable/optional-caller.ern",
			func(t *testing.T, v *playbook.Variable) {
				port, _ := v.Default.GetAttr("port").AsBigFloat().Int64()

				assert.Equal(t, "db.example.com", v.Default.GetAttr("host").AsString())
				assert.Equal(t, int64(5433), port)
				assert.Equal(t, "require", v.Default.GetAttr("sslmode").AsString())
			},
		},
	}

	for _, c := range valid {
		t.Run(filepath.Base(c.file), func(t *testing.T) {
			t.Parallel()

			pb, diags := playbook.LoadFile(c.file)

			assert.False(t, diags.HasErrors(), diags.Error())
			assert.Len(t, pb.Variables, 1)

			c.asserts(t, pb.Variables[0])
		})
	}

	invalid := []struct {
		path    string
		summary string
	}{
		{"testdata/invalid/variable-duplicate.ern", "Multiple variable blocks"},
		{"testdata/invalid/variable-mismatch.ern", "Invalid variable default value"},
	}

	for _, c := range invalid {
		t.Run(filepath.Base(c.path), func(t *testing.T) {
			t.Parallel()

			_, diags := playbook.Load(c.path)

			unittest.AssertDiagHasError(t, diags, c.summary)
		})
	}
}

func TestParseTask(t *testing.T) {
	t.Parallel()

	valid := []struct {
		file    string
		asserts func(*testing.T, *playbook.Task)
	}{
		{
			"testdata/task/minimal.ern",
			func(t *testing.T, task *playbook.Task) {
				assert.Equal(t, "build", task.Name)
				assert.Len(t, task.Commands, 1)
				assert.Nil(t, task.Condition)
				assert.Empty(t, task.DependsOn)
			},
		},
		{
			"testdata/task/full.ern",
			func(t *testing.T, task *playbook.Task) {
				assert.Equal(t, "build the project", task.Description)
				assert.Equal(t, "/src", task.WorkingDir)
				assert.NotNil(t, task.Condition)
				assert.Len(t, task.DependsOn, 1)
				assert.Equal(t, "task", task.DependsOn[0].RootName())
				assert.Len(t, task.Commands, 2)
			},
		},
		{
			"testdata/task/multi-deps.ern",
			func(t *testing.T, task *playbook.Task) {
				assert.Len(t, task.DependsOn, 2)
				assert.Equal(t, "task", task.DependsOn[0].RootName())
				assert.Equal(t, "task", task.DependsOn[1].RootName())
			},
		},
	}

	for _, c := range valid {
		t.Run(filepath.Base(c.file), func(t *testing.T) {
			t.Parallel()

			pb, diags := playbook.LoadFile(c.file)

			assert.False(t, diags.HasErrors(), diags.Error())
			assert.Len(t, pb.Tasks, 1)

			c.asserts(t, pb.Tasks[0])
		})
	}

	invalid := []struct {
		path    string
		summary string
	}{
		{"testdata/invalid/task-duplicate.ern", "Multiple task blocks"},
	}

	for _, c := range invalid {
		t.Run(filepath.Base(c.path), func(t *testing.T) {
			t.Parallel()

			_, diags := playbook.Load(c.path)

			unittest.AssertDiagHasError(t, diags, c.summary)
		})
	}
}

func TestParseComputed(t *testing.T) {
	t.Parallel()

	valid := []struct {
		file    string
		asserts func(*testing.T, *playbook.Computed)
	}{
		{
			"testdata/computed/minimal.ern",
			func(t *testing.T, c *playbook.Computed) {
				assert.Equal(t, "result", c.Name)
				assert.NotNil(t, c.Expression)
				assert.Empty(t, c.Description)
			},
		},
		{
			"testdata/computed/full.ern",
			func(t *testing.T, c *playbook.Computed) {
				assert.Equal(t, "content hash", c.Description)
				assert.NotNil(t, c.Expression)
			},
		},
	}

	for _, c := range valid {
		t.Run(filepath.Base(c.file), func(t *testing.T) {
			t.Parallel()

			pb, diags := playbook.LoadFile(c.file)

			assert.False(t, diags.HasErrors(), diags.Error())
			assert.Len(t, pb.Computeds, 1)

			c.asserts(t, pb.Computeds[0])
		})
	}

	invalid := []struct {
		path    string
		summary string
	}{
		{"testdata/invalid/computed-duplicate.ern", "Multiple computed blocks"},
	}

	for _, c := range invalid {
		t.Run(filepath.Base(c.path), func(t *testing.T) {
			t.Parallel()

			_, diags := playbook.Load(c.path)

			unittest.AssertDiagHasError(t, diags, c.summary)
		})
	}
}

func TestLoad(t *testing.T) {
	t.Parallel()

	t.Run("merges files from directory", func(t *testing.T) {
		t.Parallel()

		pb, diags := playbook.LoadDir("testdata/merge/variables")

		assert.False(t, diags.HasErrors(), diags.Error())
		assert.Len(t, pb.Variables, 2)
	})

	t.Run("accumulates diagnostics across block types", func(t *testing.T) {
		t.Parallel()

		_, diags := playbook.Load("testdata/invalid/diags-accumulate.ern")

		assert.True(t, diags.HasErrors())
		unittest.AssertDiagHasError(t, diags, "Multiple errand blocks")
		unittest.AssertDiagHasError(t, diags, "Multiple variable blocks")
		unittest.AssertDiagHasError(t, diags, "Multiple task blocks")
	})
}
