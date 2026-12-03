package sorts

import "golang.org/x/exp/constraints"

func partition[T constraints.Ordered](arr []T, start, end int) int {
	// use the last element as the pivot
	pivot := arr[end]

	var i = start
	for j := start; j < end; j++ {
		if arr[j] < pivot {
			if !(i == j) {
				// swap positions
				arr[i], arr[j] = arr[j], arr[i]
			}
			i++
		}
	}

	arr[i], arr[end] = arr[end], arr[i]

	return i
}

func separateSort[T constraints.Ordered](arr []T, start int, end int) {
	if start >= end {
		return
	}
	i := partition(arr, start, end)
	separateSort(arr, start, i-1)
	separateSort(arr, i+1, end)
}

func QuickSort[T constraints.Ordered](arr []T) {
	separateSort(arr, 0, len(arr)-1)
}
