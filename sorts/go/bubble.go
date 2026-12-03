package sorts

import (
	"golang.org/x/exp/constraints"
)

/*
Bubble sort
@param array the array to sort
https://visualgo.net/zh/sorting?slide=1-3
*/
func BubbleSort[T constraints.Ordered](arr []T) {
	n := len(arr)
	if n <= 1 {
		return
	}

	for i := 0; i < n; i++ {
		// early-exit flag
		swap := false
		for j := 0; j < n-i-1; j++ {
			if arr[j] > arr[j+1] {
				arr[j], arr[j+1] = arr[j+1], arr[j]
				swap = true
			}
		}
		// if no data was swapped, the array is already sorted and we can exit early
		if !swap {
			break
		}
	}

}
