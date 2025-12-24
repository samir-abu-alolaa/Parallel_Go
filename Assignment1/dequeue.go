package main

import (
	"fmt"
	"sync"
)

type MaxHeap struct {
	h  []int
	sz int
	mu sync.Mutex
}

func NewMaxHeap(cap int) MaxHeap {
	return &MaxHeap{
		h:  make([]int, cap+1),
		sz: 0,
	}
}

func (mMaxHeap) Insert(key int) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.sz++
	m.h[m.sz] = key
	m.swim(m.sz)
}

func (m MaxHeap) swim(k int) {
	for k > 1 && m.h[k/2] < m.h[k] {
		m.h[k], m.h[k/2] = m.h[k/2], m.h[k]
		k = k / 2
	}
}

func (mMaxHeap) DelMax() int {
	m.mu.Lock()
	defer m.mu.Unlock()

	max := m.h[1]
	m.h[1], m.h[m.sz] = m.h[m.sz], m.h[1]
	m.sz--
	m.sink(1)
	return max
}

func (m MaxHeap) sink(k int) {
	for 2*k <= m.sz {
		j := 2 * k
		if j < m.sz && m.h[j] < m.h[j+1] {
			j++
		}
		if !(m.h[k] < m.h[j]) {
			break
		}
		m.h[k], m.h[j] = m.h[j], m.h[k]
		k = j
	}
}

func (m *MaxHeap) PrintHeap() {
	m.mu.Lock()
	defer m.mu.Unlock()

	for i := 1; i <= m.sz; i++ {
		fmt.Printf("%d ", m.h[i])
	}
	fmt.Println()
}

func main() {
	heap := NewMaxHeap(10)
	go heap.Insert(5)
	go heap.Insert(3)
	go heap.Insert(8)
	go heap.Insert(1)
	go heap.Insert(6)

	fmt.Println("Heap efter insättning:")
	heap.PrintHeap()

	fmt.Println("Max värde:", heap.DelMax())

	fmt.Println("Heap efter att ha tagit bort max:")
	heap.PrintHeap()
}
