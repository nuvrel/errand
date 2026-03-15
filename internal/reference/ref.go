package reference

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

// Ref is a resolved reference to a named playbook entity.
type Ref struct {
	Kind Kind
	Name string
}
