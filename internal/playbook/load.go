package playbook

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/hclparse"
)

// FileExtension is the file extension used for playbook files.
const FileExtension = ".ern"

// Load loads a [Playbook] from target, which may be a single playbook file
// or a directory.
// Directories are loaded with [LoadDir]; files are loaded with [LoadFile].
func Load(target string) (Playbook, hcl.Diagnostics) {
	info, err := os.Stat(target)
	if err != nil {
		return Playbook{}, hcl.Diagnostics{
			{
				Severity: hcl.DiagError,
				Summary:  "Cannot access playbook path",
				Detail:   fmt.Sprintf("The path %q could not be accessed: %s.", target, err),
			},
		}
	}

	if info.IsDir() {
		return LoadDir(target)
	}

	return LoadFile(target)
}

// LoadFile parses a single playbook file and returns the resulting
// [Playbook].
func LoadFile(path string) (Playbook, hcl.Diagnostics) {
	parser := hclparse.NewParser()

	_, diags := parser.ParseHCLFile(path)
	if diags.HasErrors() {
		return Playbook{}, diags
	}

	playbook, d := newParser().parse(parser.Files())
	if diags = diags.Extend(d); d.HasErrors() {
		return Playbook{}, diags
	}

	return playbook, diags
}

// LoadDir parses all playbook files in dir and merges them into a single
// [Playbook].
func LoadDir(dir string) (Playbook, hcl.Diagnostics) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return Playbook{}, hcl.Diagnostics{
			{
				Severity: hcl.DiagError,
				Summary:  "Cannot read playbook directory",
				Detail:   fmt.Sprintf("The directory %q could not be read: %s.", dir, err),
			},
		}
	}

	files := make([]string, 0, len(entries))

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		name := entry.Name()

		if filepath.Ext(name) != FileExtension {
			continue
		}

		files = append(files, filepath.Join(dir, name))
	}

	if len(files) == 0 {
		return Playbook{}, hcl.Diagnostics{
			{
				Severity: hcl.DiagError,
				Summary:  "No playbooks found",
				Detail:   fmt.Sprintf("Directory %q contains no %s files.", dir, FileExtension),
			},
		}
	}

	parser := hclparse.NewParser()

	var diags hcl.Diagnostics

	for _, f := range files {
		_, d := parser.ParseHCLFile(f)
		if diags = diags.Extend(d); d.HasErrors() {
			continue
		}
	}

	if diags.HasErrors() {
		return Playbook{}, diags
	}

	playbook, d := newParser().parse(parser.Files())
	if diags = diags.Extend(d); d.HasErrors() {
		return Playbook{}, diags
	}

	return playbook, diags
}
