package playbook

import (
	"fmt"
	"os"
	"path"

	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/hclparse"
)

// FileExtension is the file extension used for playbook files.
const FileExtension = ".ern"

// Load loads a playbook from target, which may be a single playbook file or a
// directory.
// Directories are loaded with LoadDir; files are loaded with LoadFile.
func Load(target string) (*Playbook, hcl.Diagnostics) {
	info, err := os.Stat(target)
	if err != nil {
		return nil, hcl.Diagnostics{
			{
				Severity: hcl.DiagError,
				Summary:  "Failed to stat target",
				Detail:   fmt.Sprintf("It was not possible to stat target %q.", target),
			},
		}
	}

	if info.IsDir() {
		return LoadDir(target)
	}

	return LoadFile(target)
}

// LoadFile parses a single playbook file and returns the resulting Playbook.
func LoadFile(path string) (*Playbook, hcl.Diagnostics) {
	parser := hclparse.NewParser()

	_, diags := parser.ParseHCLFile(path)
	if diags.HasErrors() {
		return nil, diags
	}

	playbook, d := newParser().parse(parser.Files())
	if diags = diags.Extend(d); d.HasErrors() {
		return nil, diags
	}

	return playbook, diags
}

// LoadDir parses all playbook files in dir and merges them into a single
// Playbook.
func LoadDir(dir string) (*Playbook, hcl.Diagnostics) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, hcl.Diagnostics{
			{
				Severity: hcl.DiagError,
				Summary:  "Failed to read directory",
				Detail:   fmt.Sprintf("It was not possible to read directory %q.", dir),
			},
		}
	}

	files := make([]string, 0, len(entries))

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		name := entry.Name()

		if path.Ext(name) != FileExtension {
			continue
		}

		files = append(files, path.Join(dir, name))
	}

	if len(files) == 0 {
		return nil, hcl.Diagnostics{
			{
				Severity: hcl.DiagError,
				Summary:  "No playbooks found",
				Detail:   fmt.Sprintf("No playbooks found in directory %q.", dir),
			},
		}
	}

	parser := hclparse.NewParser()

	var (
		diags hcl.Diagnostics
	)

	for _, f := range files {
		_, d := parser.ParseHCLFile(f)
		if diags = diags.Extend(d); d.HasErrors() {
			continue
		}
	}

	if diags.HasErrors() {
		return nil, diags
	}

	playbook, d := newParser().parse(parser.Files())
	if diags = diags.Extend(d); d.HasErrors() {
		return nil, diags
	}

	return playbook, diags
}
