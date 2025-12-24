package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

// Find pivot (median of three)
func findPivot(lst []int) int {
	size := len(lst)
	if size == 0 {
		fmt.Println("List is empty")
		return -1
	}
	if size == 1 {
		return lst[0]
	}

	first := lst[0]
	last := lst[size-1]
	middle := lst[size/2]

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

func partition(lst []int, lo, hi int) int {
	pivotValue := findPivot(lst[lo : hi+1])

	pivotIndex := lo
	for i := lo; i <= hi; i++ {
		if lst[i] == pivotValue {
			pivotIndex = i
			break
		}
	}
	lst[pivotIndex], lst[hi] = lst[hi], lst[pivotIndex]

	pivot := lst[hi]
	i := lo - 1
	for j := lo; j < hi; j++ {
		if lst[j] < pivot {
			i++
			lst[i], lst[j] = lst[j], lst[i]
		}
	}
	lst[i+1], lst[hi] = lst[hi], lst[i+1]
	return i + 1
}

// Concurrent quickSort
func concurrentQuickSort(lst []int) {
	var wg sync.WaitGroup
	ch := make(chan [2]int, len(lst))

	threadAmount := 2
	for i := 0; i < threadAmount; i++ {
		go func() {
			for task := range ch {
				lo, hi := task[0], task[1]
				if lo < hi {
					mid := partition(lst, lo, hi)
					wg.Add(2)
					ch <- [2]int{lo, mid - 1}
					ch <- [2]int{mid + 1, hi}
				}
				wg.Done()
			}
		}()
	}

	wg.Add(1)
	ch <- [2]int{0, len(lst) - 1}

	wg.Wait()
	close(ch)
}

// Serial quickSort
func serialQuickSort(lst []int, lo, hi int) {
	for lo < hi {
		mid := partition(lst, lo, hi)
		if mid-lo < hi-mid {
			serialQuickSort(lst, lo, mid-1) // Sort left half
			lo = mid + 1
		} else {
			serialQuickSort(lst, mid+1, hi) // Sort right half
			hi = mid - 1
		}
	}
}

func randomList(size int) []int {
	rand.Seed(time.Now().UnixNano())
	lst := make([]int, size)
	for i := range lst {
		lst[i] = rand.Intn(size)
	}
	return lst
}

func main() {
	lstSize := 1_000_000
	lst := randomList(lstSize)

	// Serial quicksort
	fmt.Println("Serial quicksort")
	fmt.Println("Serial quicksort size:", lstSize)
	serialLst := make([]int, len(lst))
	copy(serialLst, lst)
	startSerialTime := time.Now()
	serialQuickSort(serialLst, 0, len(serialLst)-1)
	serialTime := time.Since(startSerialTime).Seconds()
	fmt.Printf("Serial quicksort time: %f s\n", serialTime)

	fmt.Println()

	// Concurrent quicksort
	fmt.Println("Concurrent quicksort")
	fmt.Println("Concurrent quicksort size:", lstSize)
	concurrentLst := make([]int, len(lst))
	copy(concurrentLst, lst)
	startConcurrentTime := time.Now()
	concurrentQuickSort(concurrentLst)
	concurrentTime := time.Since(startConcurrentTime).Seconds()
	fmt.Printf("Concurrent quicksort time: %f s\n", concurrentTime)
}
