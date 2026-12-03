package sorts

import (
	"sort"

	"golang.org/x/exp/constraints"
)

func getMinAndMax[T constraints.Integer](arr []T) (T, T) {
	max := arr[0]
	min := max
	for i := 1; i < len(arr); i++ {
		v := arr[i]
		if v > max {
			max = v
		} else if v < min {
			min = v
		}
	}
	return min, max
}

const maxBucketRange = 1 << 20

// bucketRangeFits reports whether the value-range span fits the bucketing main path (span < maxBucketRange).
// Extracted as an independent predicate so tests can directly assert the boundary branch choice:
// the bucketing/fallback paths have identical output,
// and the sorted output alone cannot distinguish an off-by-one regression of span >= maxBucketRange vs >.
func bucketRangeFits(span uint64) bool {
	return span < maxBucketRange
}

func BucketSort[T constraints.Integer](arr []T) {
	n := len(arr)
	if n <= 1 {
		return
	}
	min, max := getMinAndMax(arr)

	// span is measured in uint64 so it never wraps even for a full-range input, where
	// max-min would be negative in T and drive bucketSize down to 0 (divide by zero).
	// Beyond the threshold, fall back to a stable comparison sort instead of allocating
	// an unbounded number of buckets; the guard also sidesteps the arithmetic wrap of
	// narrow integer types (e.g. int8).
	span := uint64(max) - uint64(min)
	if !bucketRangeFits(span) {
		sort.SliceStable(arr, func(i, j int) bool { return arr[i] < arr[j] })
		return
	}

	// span < 1<<20 so narrowing to int cannot overflow in practice
	nBuckets := int(span)/n + 1          // #nosec G115
	bucketSize := int(span)/nBuckets + 1 // #nosec G115
	buckets := make([][]T, nBuckets)     // two-dimensional slice

	for i := 0; i < n; i++ {
		v := arr[i]
		// Bucket index computed by bucket width; index < span < 1<<20, so the
		// narrowing conversion to int cannot overflow in practice.
		index := int(uint64(v)-uint64(min)) / bucketSize // #nosec G115
		buckets[index] = append(buckets[index], v)       // add to the corresponding bucket
	}

	tmpPos := 0 // tracks position in the output array
	for i := 0; i < nBuckets; i++ {
		bucketLen := len(buckets[i])
		if bucketLen > 0 {
			QuickSort(buckets[i])
			copy(arr[tmpPos:], buckets[i])
			tmpPos += bucketLen
		}
	}
}

// Simple implementation of bucket sort
// func BucketSortSimple(source []int) {
// 	if len(source) <= 1 {
// 		return
// 	}
// 	array := make([]int, getMax(source)+1)
// 	for i := 0; i < len(source); i++ {
// 		array[source[i]]++
// 	}
// 	fmt.Println(array)
// 	c := make([]int, 0)
// 	for i := 0; i < len(array); i++ {
// 		for array[i] != 0 {
// 			c = append(c, i)
// 			array[i]--
// 		}
// 	}
// 	copy(source, c)

// }
