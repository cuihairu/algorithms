package sorts

import (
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
