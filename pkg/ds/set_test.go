package ds_test

import (
	"testing"

	"github.com/nuvrel/errand/pkg/ds"
	"github.com/stretchr/testify/assert"
)

func TestSetAdd(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		ops  func(ds.Set[string])
		item string
		want bool
	}{
		{
			"item is present after add",
			func(s ds.Set[string]) { s.Add("a") },
			"a",
			true,
		},
		{
			"absent item is not present",
			func(s ds.Set[string]) { s.Add("a") },
			"b",
			false,
		},
		{
			"duplicate add is idempotent",
			func(s ds.Set[string]) { s.Add("a"); s.Add("a") },
			"a",
			true,
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()

			s := ds.NewSet[string]()
			c.ops(s)

			assert.Equal(t, c.want, s.Has(c.item))
		})
	}
}

func TestSetRemove(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		ops  func(ds.Set[string])
		item string
	}{
		{
			"item is absent after remove",
			func(s ds.Set[string]) { s.Add("a"); s.Remove("a") },
			"a",
		},
		{
			"removing absent item is no-op",
			func(s ds.Set[string]) { s.Remove("missing") },
			"missing",
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()

			s := ds.NewSet[string]()
			c.ops(s)

			assert.False(t, s.Has(c.item))
		})
	}
}
