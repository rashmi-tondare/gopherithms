// Package hashset provides a hash set data structure that supports items of any comparable type.
// Collisions are resolved via chaining i.e. each bucket holds a linked list of items that hashed
// to the same index.
package hashset

import (
	"errors"
	"fmt"
	"hash/fnv"
)

type node struct {
	item any
	next *node
}

// HashSet is a set backed by a fixed-size array of buckets.
// It is not safe for concurrent use.
type HashSet struct {
	nodes []*node
	size  int
}

// New initializes a HashSet with the given number of buckets.
// A prime number is recommended for size as it reduces
// clustering when items are distributed across buckets.
func New(size int) *HashSet {
	return &HashSet{
		nodes: make([]*node, size),
		size:  size,
	}
}

// hash returns the bucket index for item using FNV-1a 64-bit hashing.
//
// The item is first serialized to a string via fmt.Sprintf so that any type
// can be hashed without reflection or unsafe. FNV-1a XORs each byte into the
// hash before multiplying, giving better bit avalanche than FNV-1 (which
// multiplies first). The 64-bit variant is used over 32-bit to keep collision
// probability negligible at realistic set sizes. The error return from Write is
// intentionally ignored as the FNV implementation never errors, the signature
// exists only to satisfy the io.Writer interface.
func (h *HashSet) hash(item any) int {
	hh := fnv.New64a()
	_, _ = hh.Write([]byte(fmt.Sprintf("%v", item)))
	return int(hh.Sum64() % uint64(h.size))
}

// Add inserts item into the set. If item is already present, it is a no-op.
// Returns an error if item is nil.
//
// Note: equality is determined using Go's == operator, so item must be a
// comparable type. Passing a non-comparable type (e.g. a slice or map) will
// panic at runtime.
func (h *HashSet) Add(item any) error {
	if item == nil {
		return errors.New("item cannot be nil")
	}

	index := h.hash(item)
	current := h.nodes[index]

	if current == nil {
		h.nodes[index] = &node{item: item}
		return nil
	}

	// Walk the chain checking for duplicates. The loop is structured to
	// inspect each node before advancing so the last node is always checked
	// before a new one is appended.
	for {
		if current.item == item {
			return nil
		}
		if current.next == nil {
			break
		}
		current = current.next
	}

	current.next = &node{item: item}
	return nil
}

// Remove deletes item from the set. If item is not present, it is a no-op.
// Returns an error if item is nil.
func (h *HashSet) Remove(item any) error {
	if item == nil {
		return errors.New("item cannot be nil")
	}

	index := h.hash(item)
	current := h.nodes[index]

	if current == nil {
		return nil
	}

	// If the head of chain matches, point the bucket directly at the next node.
	if current.item == item {
		h.nodes[index] = current.next
		return nil
	}

	// Walk the chain using current.next as the lookahead so that current
	// always holds the predecessor, allowing the target node to be spliced out.
	for current.next != nil {
		if current.next.item == item {
			current.next = current.next.next
			return nil
		}
		current = current.next
	}
	return nil
}

// Contains reports whether item is present in the set.
// Returns an error if item is nil.
func (h *HashSet) Contains(item any) (bool, error) {
	if item == nil {
		return false, errors.New("item cannot be nil")
	}

	index := h.hash(item)
	current := h.nodes[index]

	for current != nil {
		if current.item == item {
			return true, nil
		}
		current = current.next
	}
	return false, nil
}
