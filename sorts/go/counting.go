package sorts

import (
	"sort"

	"golang.org/x/exp/constraints"
)

const maxCountingRange = 1 << 20

// countingRangeFits reports whether the value-range span fits the counting main path (span < maxCountingRange).
// Extracted as an independent predicate so tests can directly assert the boundary branch choice:
// the counting/fallback paths have identical output,
// and the sorted output alone cannot distinguish an off-by-one regression of span >= maxCountingRange vs >.
func countingRangeFits(span uint64) bool {
	return span < maxCountingRange
}

func CountingSort[T constraints.Integer](arr []T) {
	n := len(arr)
	if n <= 1 {
		return
	}

	max := arr[0]
	min := max
	for i := 1; i < n; i++ {
		if arr[i] > max {
			max = arr[i]
		} else if arr[i] < min {
			min = arr[i]
		}
	}

	// when the value range exceeds the threshold, fall back to a stable comparison sort, avoiding an
	// OOM/hang from make allocating a multi-terabyte count array; it also avoids the performance
	// degradation of a narrow integer's max-min+1 wrapping to 0 early.
	span := uint64(max) - uint64(min)
	if !countingRangeFits(span) {
		sort.SliceStable(arr, func(i, j int) bool { return arr[i] < arr[j] })
		return
	}

	count := make([]int, span+1)
	for i := range arr {
		count[int(uint64(arr[i])-uint64(min))]++ // #nosec G115 -- index < span < 1<<20, no real overflow
	}
	for i := 1; i <= int(span); i++ {
		count[i] += count[i-1]
	}

	tmpArr := make([]T, n)
	for i := n - 1; i >= 0; i-- {
		index := count[int(uint64(arr[i])-uint64(min))] - 1 // #nosec G115 -- index < span < 1<<20, no real overflow
		tmpArr[index] = arr[i]
		count[int(uint64(arr[i])-uint64(min))]-- // #nosec G115 -- index < span < 1<<20, no real overflow
	}

	copy(arr, tmpArr)
}
