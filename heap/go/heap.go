// Package heap provides the min-heap data structure.
//
// Not thread-safe: Heap contains no synchronization; concurrent access requires
// the caller to add its own locking.
package heap

import (
	"golang.org/x/exp/constraints"
)

// Heap is a min-heap backed by a slice.
type Heap[T constraints.Ordered] struct {
	data []T
}

func NewHeap[T constraints.Ordered]() *Heap[T] {
	return &Heap[T]{}
}

// NewHeapFrom builds a heap from an existing slice (bottom-up heapify, O(n)).
func NewHeapFrom[T constraints.Ordered](vals []T) *Heap[T] {
	h := &Heap[T]{data: make([]T, len(vals))}
	copy(h.data, vals)
	for i := len(h.data)/2 - 1; i >= 0; i-- {
		h.siftDown(i)
	}
	return h
}

func (this *Heap[T]) Size() int {
	return len(this.data)
}

func (this *Heap[T]) IsEmpty() bool {
	return len(this.data) == 0
}

// Peek returns the heap top (the minimum value); it reports false on an empty heap.
func (this *Heap[T]) Peek() (T, bool) {
	if this.IsEmpty() {
		var zero T
		return zero, false
	}
	return this.data[0], true
}

func (this *Heap[T]) Push(v T) {
	this.data = append(this.data, v)
	this.siftUp(len(this.data) - 1)
}

// Pop removes and returns the heap top (the minimum value); it reports false on an empty heap.
func (this *Heap[T]) Pop() (T, bool) {
	if this.IsEmpty() {
		var zero T
		return zero, false
	}
	top := this.data[0]
	last := len(this.data) - 1
	this.data[0] = this.data[last]
	this.data = this.data[:last]
	if last > 0 {
		this.siftDown(0)
	}
	return top, true
}

func (this *Heap[T]) siftUp(i int) {
	for i > 0 {
		parent := (i - 1) / 2
		if this.data[i] >= this.data[parent] {
			break
		}
		this.data[i], this.data[parent] = this.data[parent], this.data[i]
		i = parent
	}
}

func (this *Heap[T]) siftDown(i int) {
	n := len(this.data)
	for {
		left, right := 2*i+1, 2*i+2
		smallest := i
		if left < n && this.data[left] < this.data[smallest] {
			smallest = left
		}
		if right < n && this.data[right] < this.data[smallest] {
			smallest = right
		}
		if smallest == i {
			return
		}
		this.data[i], this.data[smallest] = this.data[smallest], this.data[i]
		i = smallest
	}
}
