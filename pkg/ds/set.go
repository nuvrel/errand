package ds

// Set is a generic unordered collection of unique values backed by a map.
type Set[T comparable] map[T]struct{}

// NewSet creates an empty [Set].
// An optional capacity hint pre-allocates the underlying map to reduce
// allocations when the expected size is known.
func NewSet[T comparable](capacity ...int) Set[T] {
	if len(capacity) > 0 {
		return make(Set[T], capacity[0])
	}

	return make(Set[T])
}

// Add inserts item into the set. No-op if item is already present.
func (s Set[T]) Add(item T) {
	s[item] = struct{}{}
}

// Has reports whether item is present in the set.
func (s Set[T]) Has(item T) bool {
	_, exists := s[item]

	return exists
}

// Remove deletes item from the set. No-op if item is not present.
func (s Set[T]) Remove(item T) {
	delete(s, item)
}
