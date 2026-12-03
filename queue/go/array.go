// Package queue provides queue data structures.
//
// Not thread-safe: ArrayQueue/LinkedListQueue have no synchronization; concurrent use requires the caller to add its own locking.
package queue

import (
	"fmt"
	"strings"
)

// Compile-time interface guard: ArrayQueue must implement Queue
var _ Queue = (*ArrayQueue)(nil)

type ArrayQueue struct {
	data []any
	head int // head cursor
}

func NewArrayQueue() *ArrayQueue {
	return &ArrayQueue{
		data: make([]any, 0, 32),
	}
}

func (this *ArrayQueue) IsEmpty() bool {
	return len(this.data) == this.head
}

func (this *ArrayQueue) Size() int {
	return len(this.data) - this.head
}

func (this *ArrayQueue) Enqueue(v any) {
	// without reusing the dequeued slots at the front, the underlying slice would grow without bound with the total operation count in steady state; compact forward once the front half has been consumed
	if this.head > 0 && this.head >= len(this.data)/2 {
		copy(this.data, this.data[this.head:])
		this.data = this.data[:len(this.data)-this.head]
		this.head = 0
	}
	this.data = append(this.data, v)
}

func (this *ArrayQueue) Dequeue() any {
	if this.IsEmpty() {
		return nil
	}
	v := this.data[this.head]
	this.head++
	// recycle the slice once emptied, avoiding monotonic cursor growth
	if this.IsEmpty() {
		this.data = this.data[:0]
		this.head = 0
	}
	return v
}

func (this *ArrayQueue) Front() any {
	if this.IsEmpty() {
		return nil
	}
	return this.data[this.head]
}

func (this *ArrayQueue) Flush() {
	this.data = this.data[:0]
	this.head = 0
}

func (this *ArrayQueue) String() string {
	if this.IsEmpty() {
		return "[]"
	}
	ss := make([]string, 0, this.Size())
	for i := this.head; i < len(this.data); i++ {
		ss = append(ss, fmt.Sprintf("%v", this.data[i]))
	}
	return fmt.Sprintf("[%s]", strings.Join(ss, "<"))
}
