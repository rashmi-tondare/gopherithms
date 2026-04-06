package hashset

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// helpers
func newWithItems(t *testing.T, size int, items ...any) *HashSet {
	t.Helper()
	hs := New(size)
	for _, item := range items {
		err := hs.Add(item)
		assert.NoError(t, err)
	}
	return hs
}

func mustContain(t *testing.T, hs *HashSet, item any) {
	t.Helper()
	ok, err := hs.Contains(item)
	assert.NoError(t, err)
	assert.True(t, ok)
}

func mustNotContain(t *testing.T, hs *HashSet, item any) {
	t.Helper()
	ok, err := hs.Contains(item)
	assert.NoError(t, err)
	assert.False(t, ok)
}

func TestHashSet_Add(t *testing.T) {
	tests := []struct {
		name        string
		setup       []any // items to add before the test item
		add         any
		wantErr     bool
		wantPresent bool
	}{
		{
			name:        "add nil returns error",
			add:         nil,
			wantErr:     true,
			wantPresent: false,
		},
		{
			name:        "add integer",
			add:         42,
			wantPresent: true,
		},
		{
			name:        "add string",
			add:         "hello",
			wantPresent: true,
		},
		{
			name:        "add float",
			add:         3.14,
			wantPresent: true,
		},
		{
			name:        "add bool",
			add:         true,
			wantPresent: true,
		},
		{
			name:        "add struct",
			add:         struct{ X, Y int }{1, 2},
			wantPresent: true,
		},
		{
			name:        "add zero value int",
			add:         0,
			wantPresent: true,
		},
		{
			name:        "add empty string",
			add:         "",
			wantPresent: true,
		},
		{
			name:        "duplicate is silently ignored",
			setup:       []any{42},
			add:         42,
			wantErr:     false,
			wantPresent: true,
		},
		{
			name:        "duplicate string is silently ignored",
			setup:       []any{"hello"},
			add:         "hello",
			wantErr:     false,
			wantPresent: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			hs := newWithItems(t, 97, tt.setup...)
			err := hs.Add(tt.add)

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
			if tt.wantPresent {
				mustContain(t, hs, tt.add)
			}
		})
	}
}

func TestHashSet_Add_DuplicateDoesNotGrowChain(t *testing.T) {
	hs := New(1) // size 1 forces everything into the same bucket
	err := hs.Add("a")
	assert.NoError(t, err)
	err = hs.Add("a")
	assert.NoError(t, err)
	err = hs.Add("a")
	assert.NoError(t, err)

	count := 0
	current := hs.nodes[0]
	for current != nil {
		count++
		current = current.next
	}

	assert.Equal(t, 1, count)
}

func TestHashSet_Remove(t *testing.T) {
	tests := []struct {
		name             string
		setup            []any
		remove           any
		wantErr          bool
		wantAbsent       []any
		wantStillPresent []any
	}{
		{
			name:    "remove nil returns error",
			setup:   []any{1},
			remove:  nil,
			wantErr: true,
		},
		{
			name:       "remove only item",
			setup:      []any{42},
			remove:     42,
			wantAbsent: []any{42},
		},
		{
			name:             "remove head of chain",
			setup:            []any{1, 2, 3},
			remove:           1,
			wantAbsent:       []any{1},
			wantStillPresent: []any{2, 3},
		},
		{
			name:             "remove middle of chain",
			setup:            []any{1, 2, 3},
			remove:           2,
			wantAbsent:       []any{2},
			wantStillPresent: []any{1, 3},
		},
		{
			name:             "remove tail of chain",
			setup:            []any{1, 2, 3},
			remove:           3,
			wantAbsent:       []any{3},
			wantStillPresent: []any{1, 2},
		},
		{
			name:             "remove non-existent item is a no-op",
			setup:            []any{1, 2, 3},
			remove:           99,
			wantStillPresent: []any{1, 2, 3},
		},
		{
			name:   "remove from empty hashset is a no-op",
			setup:  []any{},
			remove: 42,
		},
		{
			name:             "remove string",
			setup:            []any{"hello", "world"},
			remove:           "hello",
			wantAbsent:       []any{"hello"},
			wantStillPresent: []any{"world"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			hs := newWithItems(t, 97, tt.setup...)
			err := hs.Remove(tt.remove)

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
			for _, item := range tt.wantAbsent {
				mustNotContain(t, hs, item)
			}
			for _, item := range tt.wantStillPresent {
				mustContain(t, hs, item)
			}
		})
	}
}

func TestHashSet_Contains(t *testing.T) {
	tests := []struct {
		name      string
		setup     []any
		check     any
		wantFound bool
		wantErr   bool
	}{
		{
			name:    "contains nil returns error",
			setup:   []any{1},
			check:   nil,
			wantErr: true,
		},
		{
			name:      "item is present",
			setup:     []any{42},
			check:     42,
			wantFound: true,
		},
		{
			name:      "item is absent",
			setup:     []any{1, 2, 3},
			check:     99,
			wantFound: false,
		},
		{
			name:      "empty hashset returns false",
			setup:     []any{},
			check:     42,
			wantFound: false,
		},
		{
			name:      "string present",
			setup:     []any{"hello"},
			check:     "hello",
			wantFound: true,
		},
		{
			name:      "string absent",
			setup:     []any{"hello"},
			check:     "world",
			wantFound: false,
		},
		{
			name:      "zero value int is findable",
			setup:     []any{0},
			check:     0,
			wantFound: true,
		},
		{
			name:      "empty string is findable",
			setup:     []any{""},
			check:     "",
			wantFound: true,
		},
		{
			name:      "bool true is findable",
			setup:     []any{true},
			check:     true,
			wantFound: true,
		},
		{
			name:      "type mismatch: int 1 vs bool true",
			setup:     []any{1},
			check:     true,
			wantFound: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			hs := newWithItems(t, 97, tt.setup...)
			found, err := hs.Contains(tt.check)

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
			assert.Equal(t, tt.wantFound, found)
		})
	}
}

func TestHashSet_Integration(t *testing.T) {
	hs := New(11) // small prime — encourages collisions to stress chaining

	// phase 1: add a mix of types
	items := []any{1, 2, 3, "alpha", "beta", "gamma", 3.14, true, false, 0, ""}
	for _, item := range items {
		err := hs.Add(item)
		assert.NoError(t, err)
	}

	// all items must be present after bulk add
	for _, item := range items {
		mustContain(t, hs, item)
	}

	// phase 2: duplicate adds must not change state
	for _, item := range items {
		err := hs.Add(item)
		assert.NoError(t, err)
	}
	for _, item := range items {
		mustContain(t, hs, item)
	}

	// phase 3: remove half the items
	toRemove := items[:len(items)/2]
	toKeep := items[len(items)/2:]

	for _, item := range toRemove {
		err := hs.Remove(item)
		assert.NoError(t, err)
	}

	for _, item := range toRemove {
		mustNotContain(t, hs, item)
	}
	for _, item := range toKeep {
		mustContain(t, hs, item)
	}

	// phase 4: re-add removed items
	for _, item := range toRemove {
		err := hs.Add(item)
		assert.NoError(t, err)
	}
	for _, item := range items {
		mustContain(t, hs, item)
	}

	// phase 5: remove all items
	for _, item := range items {
		err := hs.Remove(item)
		assert.NoError(t, err)
	}
	for _, item := range items {
		mustNotContain(t, hs, item)
	}

	// phase 6: hashset should accept new items cleanly after being emptied
	err := hs.Add("fresh")
	assert.NoError(t, err)
	mustContain(t, hs, "fresh")
}
