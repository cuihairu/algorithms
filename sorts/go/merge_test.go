package sorts

import (
	"reflect"
	"sort"
	"testing"
)

func TestMergeSort(t *testing.T) {
	t.Log("merge sort")
	arr := []int{10, 9, 8, 7, 6, 5, 4, 3, 2, 1, 0}
	t.Logf("before sort: %+v", arr)
	MergeSort(arr)
	t.Logf("after sort: %+v", arr)
	if !sort.IntsAreSorted(arr) {
		t.Fatalf("not sorted: %+v", arr)
	}
}

// Regression: merge forgot to i++ when taking the left-side element, so with left <= right
// it spun forever until an out-of-bounds panic; a non-asserting smoke test masked this,
// so ascending/descending/duplicates/random/boundary are all asserted here.
func TestMergeSortCorrectness(t *testing.T) {
	cases := [][]int{
		{1, 2, 3, 4, 5},          // ascending (triggers the original panic)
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
		MergeSort(got)
		sort.Ints(want)
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("MergeSort(%v) = %v, want %v", in, got, want)
		}
	}
}
