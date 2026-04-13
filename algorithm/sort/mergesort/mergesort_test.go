package mergesort

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestMergeSort_Ints(t *testing.T) {
	tests := []struct {
		name  string
		input []int
		want  []int
	}{
		{"empty slice", []int{}, []int{}},
		{"single element", []int{42}, []int{42}},
		{"already sorted", []int{1, 2, 3, 4, 5}, []int{1, 2, 3, 4, 5}},
		{"reverse sorted", []int{5, 4, 3, 2, 1}, []int{1, 2, 3, 4, 5}},
		{"all equal", []int{7, 7, 7, 7}, []int{7, 7, 7, 7}},
		{"with negatives", []int{-3, -1, -2, 0, 2, 1}, []int{-3, -2, -1, 0, 1, 2}},
		{"with duplicates", []int{2, 1, 2, 3, 1}, []int{1, 1, 2, 2, 3}},
		{"large input", []int{10, 9, 8, 7, 6, 5, 4, 3, 2, 1}, []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := MergeSort(tt.input)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestMergeSort_Strings(t *testing.T) {
	tests := []struct {
		name  string
		input []string
		want  []string
	}{
		{"empty slice", []string{}, []string{}},
		{"single element", []string{"a"}, []string{"a"}},
		{"already sorted", []string{"a", "b", "c"}, []string{"a", "b", "c"}},
		{"reverse sorted", []string{"c", "b", "a"}, []string{"a", "b", "c"}},
		{"with duplicates", []string{"b", "a", "b", "c"}, []string{"a", "b", "b", "c"}},
		{"with empty strings", []string{"", "a", ""}, []string{"", "", "a"}},
		{"mixed case", []string{"B", "a", "A", "b"}, []string{"A", "B", "a", "b"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := MergeSort(tt.input)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestMergeSort_Floats(t *testing.T) {
	tests := []struct {
		name  string
		input []float64
		want  []float64
	}{
		{"empty slice", []float64{}, []float64{}},
		{"single element", []float64{3.14}, []float64{3.14}},
		{"already sorted", []float64{1.1, 2.2, 3.3, 4.4}, []float64{1.1, 2.2, 3.3, 4.4}},
		{"reverse sorted", []float64{4.4, 3.3, 2.2, 1.1}, []float64{1.1, 2.2, 3.3, 4.4}},
		{"with negatives", []float64{-2.5, 0.0, 2.5, -1.1}, []float64{-2.5, -1.1, 0.0, 2.5}},
		{"with duplicates", []float64{2.2, 1.1, 2.2, 3.3, 1.1}, []float64{1.1, 1.1, 2.2, 2.2, 3.3}},
		{"with zeros", []float64{0.0, -0.0, 1.0, -1.0}, []float64{-1.0, 0.0, 0.0, 1.0}},
		{"large input", []float64{10.5, 9.4, 8.3, 7.2, 6.1, 5.0, 4.9, 3.8, 2.7, 1.6}, []float64{1.6, 2.7, 3.8, 4.9, 5.0, 6.1, 7.2, 8.3, 9.4, 10.5}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := MergeSort(tt.input)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestMergeSortFunc_Ints(t *testing.T) {
	tests := []struct {
		name  string
		input []int
		want  []int
	}{
		{"empty slice", []int{}, []int{}},
		{"single element", []int{42}, []int{42}},
		{"already sorted", []int{1, 2, 3, 4, 5}, []int{1, 2, 3, 4, 5}},
		{"reverse sorted", []int{5, 4, 3, 2, 1}, []int{1, 2, 3, 4, 5}},
		{"all equal", []int{7, 7, 7, 7}, []int{7, 7, 7, 7}},
		{"with negatives", []int{-3, -1, -2, 0, 2, 1}, []int{-3, -2, -1, 0, 1, 2}},
		{"with duplicates", []int{2, 1, 2, 3, 1}, []int{1, 1, 2, 2, 3}},
		{"large input", []int{10, 9, 8, 7, 6, 5, 4, 3, 2, 1}, []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}},
	}
	cmp := func(a, b int) int {
		if a < b {
			return -1
		} else if a > b {
			return 1
		}
		return 0
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := MergeSortFunc(tt.input, cmp)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestMergeSortFunc_Floats(t *testing.T) {
	tests := []struct {
		name  string
		input []float64
		want  []float64
	}{
		{"empty slice", []float64{}, []float64{}},
		{"single element", []float64{3.14}, []float64{3.14}},
		{"already sorted", []float64{1.1, 2.2, 3.3, 4.4}, []float64{1.1, 2.2, 3.3, 4.4}},
		{"reverse sorted", []float64{4.4, 3.3, 2.2, 1.1}, []float64{1.1, 2.2, 3.3, 4.4}},
		{"with negatives", []float64{-2.5, 0.0, 2.5, -1.1}, []float64{-2.5, -1.1, 0.0, 2.5}},
		{"with duplicates", []float64{2.2, 1.1, 2.2, 3.3, 1.1}, []float64{1.1, 1.1, 2.2, 2.2, 3.3}},
		{"with zeros", []float64{0.0, -0.0, 1.0, -1.0}, []float64{-1.0, 0.0, 0.0, 1.0}},
		{"large input", []float64{10.5, 9.4, 8.3, 7.2, 6.1, 5.0, 4.9, 3.8, 2.7, 1.6}, []float64{1.6, 2.7, 3.8, 4.9, 5.0, 6.1, 7.2, 8.3, 9.4, 10.5}},
	}
	cmp := func(a, b float64) int {
		if a < b {
			return -1
		} else if a > b {
			return 1
		}
		return 0
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := MergeSortFunc(tt.input, cmp)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestMergeSortFunc_Strings(t *testing.T) {
	tests := []struct {
		name  string
		input []string
		want  []string
	}{
		{"empty slice", []string{}, []string{}},
		{"single element", []string{"a"}, []string{"a"}},
		{"already sorted", []string{"a", "b", "c"}, []string{"a", "b", "c"}},
		{"reverse sorted", []string{"c", "b", "a"}, []string{"a", "b", "c"}},
		{"with duplicates", []string{"b", "a", "b", "c"}, []string{"a", "b", "b", "c"}},
		{"with empty strings", []string{"", "a", ""}, []string{"", "", "a"}},
		{"mixed case", []string{"B", "a", "A", "b"}, []string{"A", "B", "a", "b"}},
	}
	cmp := func(a, b string) int {
		if a < b {
			return -1
		} else if a > b {
			return 1
		}
		return 0
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := MergeSortFunc(tt.input, cmp)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestMergeSortFunc_CustomStruct(t *testing.T) {
	type Person struct {
		Name string
		Age  int
	}
	tests := []struct {
		name  string
		input []Person
		want  []Person
	}{
		{"empty slice", []Person{}, []Person{}},
		{"single element", []Person{{"Alice", 30}}, []Person{{"Alice", 30}}},
		{"already sorted", []Person{{"Bob", 20}, {"Alice", 25}, {"Eve", 30}}, []Person{{"Bob", 20}, {"Alice", 25}, {"Eve", 30}}},
		{"reverse sorted", []Person{{"Eve", 30}, {"Alice", 25}, {"Bob", 20}}, []Person{{"Bob", 20}, {"Alice", 25}, {"Eve", 30}}},
		{"with duplicates", []Person{{"Bob", 20}, {"Alice", 25}, {"Bob", 20}}, []Person{{"Bob", 20}, {"Bob", 20}, {"Alice", 25}}},
	}
	cmp := func(a, b Person) int {
		if a.Age < b.Age {
			return -1
		} else if a.Age > b.Age {
			return 1
		}
		return 0
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := MergeSortFunc(tt.input, cmp)
			assert.Equal(t, tt.want, got)
		})
	}
}
