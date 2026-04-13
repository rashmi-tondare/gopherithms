// Package mergesort provides generic merge sort implementations for slices.
package mergesort

import "cmp"

// MergeSort sorts a slice of ordered elements using merge sort and returns a new sorted slice.
func MergeSort[S ~[]E, E cmp.Ordered](arr S) S {
	if len(arr) < 2 {
		return arr
	}

	mid := len(arr) / 2
	left := MergeSort[S, E](arr[:mid])
	right := MergeSort[S, E](arr[mid:])

	return merge(left, right, cmp.Compare)
}

// MergeSortFunc sorts a slice using a custom comparison function and returns a new sorted slice.
func MergeSortFunc[S ~[]E, E any](arr S, cmp func(a, b E) int) S {
	if len(arr) < 2 {
		return arr
	}

	mid := len(arr) / 2
	left := MergeSortFunc[S, E](arr[:mid], cmp)
	right := MergeSortFunc[S, E](arr[mid:], cmp)

	return merge(left, right, cmp)
}

// merge merges two sorted slices into a single sorted slice using the provided comparison function.
func merge[S ~[]E, E any](left, right S, cmp func(a, b E) int) S {
	result := make(S, len(left)+len(right))
	var i, j int

	// Merge elements from left and right slices in sorted order by comparing the current elements.
	// The smaller element is placed into the result, and the corresponding index is incremented.
	for i < len(left) && j < len(right) {
		if cmp(left[i], right[j]) <= 0 {
			result[i+j] = left[i]
			i++
		} else {
			result[i+j] = right[j]
			j++
		}
	}

	for i < len(left) {
		result[i+j] = left[i]
		i++
	}
	for j < len(right) {
		result[i+j] = right[j]
		j++
	}

	return result
}
