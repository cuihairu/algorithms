package sorts

import (
	"math"
	"reflect"
	"sort"
	"testing"
)

func TestBucketSort(t *testing.T) {
	t.Log("test bucket sort")
	arr := []int{-10, -9, -8, -7, -6, -5, -4, -3, -2, -1, 0}
	t.Logf("before sort: %+v", arr)
	BucketSort(arr)
	t.Logf("after sort: %+v", arr)
	if !sort.IntsAreSorted(arr) {
		t.Fatalf("bucket sort failed: %+v", arr)
	}
}

func TestBucketSortSparse(t *testing.T) {
	arr := []int{0, 100}
	BucketSort(arr)
	if !sort.IntsAreSorted(arr) || arr[0] != 0 || arr[1] != 100 {
		t.Fatalf("bucket sort failed: %+v", arr)
	}
}

// Regression: full-range input used to wrap max-min to a negative value in T,
// drive bucketSize down to 0 and panic with an integer divide by zero (verified
// out-of-repo with int64{MaxInt64,0,MinInt64} and int8{127,0,-128}).
func TestBucketSortFullRange(t *testing.T) {
	i64 := []int64{math.MaxInt64, 0, math.MinInt64}
	want := []int64{math.MinInt64, 0, math.MaxInt64}
	BucketSort(i64)
	if !reflect.DeepEqual(i64, want) {
		t.Fatalf("BucketSort(int64 full range) = %v, want %v", i64, want)
	}

	i8 := []int8{math.MaxInt8, 0, math.MinInt8}
	want8 := []int8{math.MinInt8, 0, math.MaxInt8}
	BucketSort(i8)
	if !reflect.DeepEqual(i8, want8) {
		t.Fatalf("BucketSort(int8 full range) = %v, want %v", i8, want8)
	}

	u := []uint{0, math.MaxUint}
	wantU := []uint{0, math.MaxUint}
	BucketSort(u)
	if !reflect.DeepEqual(u, wantU) {
		t.Fatalf("BucketSort(uint full range) = %v, want %v", u, wantU)
	}

	i := []int{math.MaxInt, 0, math.MinInt}
	wantI := []int{math.MinInt, 0, math.MaxInt}
	BucketSort(i)
	if !reflect.DeepEqual(i, wantI) {
		t.Fatalf("BucketSort(int full range) = %v, want %v", i, wantI)
	}
}

// Regression: a huge-but-not-wrapping span must not attempt a bucket allocation
// proportional to the span (OOM / near-hang); it falls back to a comparison sort.
func TestBucketSortLargeSpan(t *testing.T) {
	u := []uint{0, 1 << 31} // 1<<31 stays representable on 32-bit platforms
	BucketSort(u)
	if u[0] != 0 || u[1] != 1<<31 {
		t.Fatalf("BucketSort(uint{0,1<<31}) = %v, want [0 2147483648]", u)
	}

	u2 := []uint{1 << 31, 0, math.MaxUint}
	want := []uint{0, 1 << 31, math.MaxUint}
	BucketSort(u2)
	if !reflect.DeepEqual(u2, want) {
		t.Fatalf("BucketSort(uint large span) = %v, want %v", u2, want)
	}
}

// Boundary branch selection: the bucketing/fallback paths have identical output,
// so the predicate itself must be asserted to catch a span >= maxBucketRange
// regression into > (off-by-one or flipped threshold).
func TestBucketSortRangeThresholds(t *testing.T) {
	if bucketRangeFits(maxBucketRange-1) != true {
		t.Fatalf("bucketRangeFits(%d) = false, want true (largest span on the bucketing path)", maxBucketRange-1)
	}
	if bucketRangeFits(maxBucketRange) != false {
		t.Fatalf("bucketRangeFits(%d) = true, want false (first span on the fallback path)", maxBucketRange)
	}

	cases := [][]int{
		{maxBucketRange - 1, 0}, // last span on the bucketing path
		{maxBucketRange, 0},     // first span on the fallback path
	}
	for _, in := range cases {
		got := append([]int(nil), in...)
		want := append([]int(nil), in...)
		BucketSort(got)
		sort.Ints(want)
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("BucketSort(%v) = %v, want %v", in, got, want)
		}
	}
}
