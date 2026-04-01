package reference

import "github.com/hashicorp/hcl/v2"

// Kind identifies the type of entity a reference points to.
type Kind string

const (
	// KindVariable references a declared input variable (var.<name>).
	KindVariable Kind = "variable"

	// KindComputed references a computed value (computed.<name>).
	KindComputed Kind = "computed"

	// KindTask references a task (task.<name>).
	KindTask Kind = "task"
)

// Ref is a resolved reference to a named playbook entity. It serves as the
// identity key for map lookups and DAG vertices.
type Ref struct {
	Kind Kind
	Name string
}

// Located pairs a [Ref] with the source range where the reference was
// written, so [hcl.Diagnostic] can point to the exact position.
type Located struct {
	Ref   Ref
	Range hcl.Range
}
