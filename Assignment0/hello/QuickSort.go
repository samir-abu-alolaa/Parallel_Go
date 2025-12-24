package main

import "fmt"

// Find pivot (median of three)
func findPivot(lst *[]int) int {
	arr := *lst
	size := len(arr)
	if size == 0 {
		fmt.Println("List is empty")
		return -1
	}
	if size == 1 {
		return arr[0]
	}

	first := arr[0]
	last := arr[size-1]
	middle := arr[size/2]

	// Pivot selection logic
	if first > last {
		if last >= middle {
			return middle
		}
		return last 	 			
	} else {
		if last > middle {
			return middle
		}
		return last
	}
}

// Partition function (Lomuto Partition Scheme)
func partition(arr []int, low, high int) int {
	pivot := arr[high]
	i := low - 1

	for j := low; j < high; j++ {
		if arr[j] < pivot {
			i++
			arr[i], arr[j] = arr[j], arr[i]
		}
	}

	arr[i+1], arr[high] = arr[high], arr[i+1]
	return i + 1
}

// QuickSort function (Recursive)
func quickSort(lst *[]int, low, high int) {
	if low < high {
		pi := partition(*lst, low, high)

		quickSort(lst, low, pi-1)  // Sort left half
		quickSort(lst, pi+1, high) // Sort right half
	}
}

func main() {
	arr := []int{8, 4, 6, 2, 9, 3}
	fmt.Println("Before sorting:", arr)

	quickSort(&arr, 0, len(arr)-1) // Pass slice pointer

	fmt.Println("After sorting:", arr)
}
