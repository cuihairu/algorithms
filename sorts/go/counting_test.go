package sorts

import (
	"math"
	"reflect"
	"sort"
	"testing"
)

func TestCountingSort(t *testing.T) {
	t.Log("test counting sort")
	arr := []int{-10, -9, -8, -7, -6, -5, -4, -3, -2, -1, 0}
	t.Logf("before sort: %+v", arr)
	CountingSort(arr)
	t.Logf("after sort: %+v", arr)
	if !sort.IntsAreSorted(arr) {
		t.Fatalf("counting sort failed: %+v", arr)
	}
}

// Regression: a smoke test using only t.Log once masked the MergeSort P0 bug,
// so here ascending/descending/duplicates/boundary are all asserted.
func TestCountingSortCorrectness(t *testing.T) {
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
		CountingSort(got)
		sort.Ints(want)
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("CountingSort(%v) = %v, want %v", in, got, want)
		}
	}
}

// Regression: with an oversized value range (max-min+1 overflowing to 0) the old
// implementation did make([]int,0) and then panicked on the out-of-bounds count[arr[i]-min].
func TestCountingSortOverflowRange(t *testing.T) {
	cases := [][]int{
		{math.MinInt, math.MaxInt},
		{math.MaxInt, math.MinInt},
		{0, math.MaxInt},
		{math.MinInt, 0},
		{math.MinInt, math.MaxInt, 0},
	}
	for _, in := range cases {
		got := append([]int(nil), in...)
		want := append([]int(nil), in...)
		CountingSort(got)
		sort.Ints(want)
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("CountingSort(%v) = %v, want %v", in, got, want)
		}
	}
}

func TestCountingSortOverflowTypedRanges(t *testing.T) {
	signed := [][]int8{
		{math.MinInt8, math.MaxInt8},
		{math.MinInt8, 50},
		{math.MaxInt8, math.MinInt8},
	}
	for _, in := range signed {
		got := append([]int8(nil), in...)
		want := append([]int8(nil), in...)
		CountingSort(got)
		sort.Slice(want, func(i, j int) bool { return want[i] < want[j] })
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("CountingSort(%v) = %v, want %v", in, got, want)
		}
	}

	unsigned := [][]uint{
		{0, math.MaxUint},
		{math.MaxUint, 0},
		{1 << 31, 0, math.MaxUint},
	}
	for _, in := range unsigned {
		got := append([]uint(nil), in...)
		want := append([]uint(nil), in...)
		CountingSort(got)
		sort.Slice(want, func(i, j int) bool { return want[i] < want[j] })
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("CountingSort(%v) = %v, want %v", in, got, want)
		}
	}
}

func TestCountingSortRangeThresholds(t *testing.T) {
	// Boundary branch selection: the counting/fallback paths have identical output,
	// so the predicate itself must be asserted directly to catch an off-by-one
	// regression of span >= maxCountingRange to >, or a threshold flip.
	if countingRangeFits(maxCountingRange-1) != true {
		t.Fatalf("countingRangeFits(%d) = false, want true (counting max span boundary)", maxCountingRange-1)
	}
	if countingRangeFits(maxCountingRange) != false {
		t.Fatalf("countingRangeFits(%d) = true, want false (first fallback boundary)", maxCountingRange)
	}

	cases := [][]int{
		{maxCountingRange - 1, 0},
		{maxCountingRange, 0},
	}
	for _, in := range cases {
		got := append([]int(nil), in...)
		want := append([]int(nil), in...)
		CountingSort(got)
		sort.Ints(want)
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("CountingSort(%v) = %v, want %v", in, got, want)
		}
	}
}
