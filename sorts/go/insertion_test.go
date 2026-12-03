package sorts

import (
	"reflect"
	"sort"
	"testing"
)

func TestInsertionSort(t *testing.T) {
	t.Log("test insertion sort")
	arr := []int{10, 9, 8, 7, 6, 5, 4, 3, 2, 1, 0}
	t.Logf("before sort: %+v", arr)
	InsertionSort(arr)
	t.Logf("after sort: %+v", arr)
	if !sort.IntsAreSorted(arr) {
		t.Fatalf("insertion sort failed: %+v", arr)
	}
}

// Regression: a smoke test using only t.Log once masked the MergeSort P0 bug,
// so here ascending/descending/duplicates/boundary are all asserted.
func TestInsertionSortCorrectness(t *testing.T) {
	cases := [][]int{
		{1, 2, 3, 4, 5},          // ascending
		{5, 4, 3, 2, 1},          // descending
		{3, 1, 4, 1, 5, 9, 2, 6}, // random with duplicates
		{2, 2, 2, 2},             // all-equal
		{1},                      // single element
		{},                       // empty
		{0, -5, 3, -1, 2},        // contains negatives
	}
	for _, in := range cases {
		got := append([]int(nil), in...)
		want := append([]int(nil), in...)
		InsertionSort(got)
		sort.Ints(want)
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("InsertionSort(%v) = %v, want %v", in, got, want)
		}
	}
}
