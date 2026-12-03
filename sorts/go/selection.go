package sorts

import "golang.org/x/exp/constraints"

/*
Selection sort
@param arr the array to sort
*/
func SelectionSort[T constraints.Ordered](arr []T) {
	n := len(arr)
	if n <= 1 {
		return
	}
	for i := 0; i < n; i++ {
		minIndex := i
		for j := i + 1; j < n; j++ {
			if arr[j] < arr[minIndex] {
				minIndex = j
			}
		}
		// swap
		arr[i], arr[minIndex] = arr[minIndex], arr[i]
	}
}
