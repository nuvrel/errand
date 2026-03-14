package version_test

import (
	"bytes"
	"testing"

	"github.com/nuvrel/errand/pkg/version"
	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
)

func TestCommand(t *testing.T) {
	t.Parallel()

	v := version.Version{
		Version: "v0.1.0",
		Commit:  "a1b2c3d4",
		Date:    "2026-01-01T00:00:00Z",
	}

	root := &cobra.Command{
		Version: v.String(),
	}

	root.SetArgs([]string{"version"})

	var (
		buf bytes.Buffer
	)

	cmd := version.NewCommand(&buf)

	root.AddCommand(cmd)

	assert.NoError(t, root.Execute())
	assert.Contains(t, buf.String(), "version v0.1.0, commit a1b2c3d4, built at 2026-01-01T00:00:00Z.")
}
