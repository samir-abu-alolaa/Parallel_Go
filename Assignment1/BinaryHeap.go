package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

type MaxHeap struct {
	heap []int
	mu   sync.Mutex
}

// Add element and maintain heap property
func (maxheap *MaxHeap) addElement(element int) {
	maxheap.mu.Lock()
	defer maxheap.mu.Unlock() // Ensure unlocking

	if len(maxheap.heap) == 0 {
		maxheap.heap = append(maxheap.heap, element)
	} else {
		maxheap.heap = append(maxheap.heap, element)
		index := len(maxheap.heap) - 1 // Get last inserted index

		// Heapify up if the parent is smaller
		maxheap.heapify(index)
	}
}

// Heapify-up function to maintain max-heap
func (maxheap *MaxHeap) heapify(index int) {
	for index != 0 {
		parentIndex := (index - 1) / 2
		if maxheap.heap[parentIndex] < maxheap.heap[index] {
			// Swap parent and child
			maxheap.heap[parentIndex], maxheap.heap[index] = maxheap.heap[index], maxheap.heap[parentIndex]
			index = parentIndex // Move index up the heap
		} else {
			break
		}
	}
}

// Add multiple elements (runs in goroutine)
func (maxheap *MaxHeap) add(elemntAmount int) {
	rand.Seed(time.Now().UnixNano())
	min, max := 10, 100
	for elemntAmount != 0 {
		randomNum := rand.Intn(max-min+1) + min // Random between [min, max]
		maxheap.addElement(randomNum)
		elemntAmount--
	}
}

func main() {
	maxHeap := &MaxHeap{} // Create an instance

	go maxHeap.add(4)
	go maxHeap.add(4)
	go maxHeap.add(4)
	go maxHeap.add(4)

	time.Sleep(2 * time.Second) // Allow goroutine to execute

	fmt.Println(maxHeap.heap) // Expected output: [20 10 15] (order may vary)
}
