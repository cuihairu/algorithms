// Package stack provides stack data structures.
//
// Not thread-safe: ArrayStack/LinkedListStack contain no synchronization; concurrent
// access requires the caller to add its own locking.
package stack

import (
	"fmt"
	"strings"
)

type ArrayStack struct {
	data []any
	top  int
}

func NewArrayStack() *ArrayStack {
	return &ArrayStack{
		data: make([]any, 0, 32),
		top:  -1,
	}
}

func (this *ArrayStack) IsEmpty() bool {
	if this.top < 0 {
		return true
	}
	return false
}

func (this *ArrayStack) Size() int {
	return this.top + 1
}

func (this *ArrayStack) Push(v any) {
	if this.top < 0 {
		this.top = 0
	} else {
		this.top += 1
	}
	if this.top > len(this.data)-1 {
		this.data = append(this.data, v)
	} else {
		this.data[this.top] = v
	}
}

func (this *ArrayStack) Pop() any {
	if this.IsEmpty() {
		return nil
	}
	v := this.data[this.top]
	// drop the vacated slot so the underlying slice stops holding a
	// reference to the popped element
	this.data[this.top] = nil
	this.top--
	return v
}

func (this *ArrayStack) Top() any {
	if this.IsEmpty() {
		return nil
	}
	return this.data[this.top]
}

func (this *ArrayStack) Flush() {
	this.top = -1
}

func (this *ArrayStack) String() string {
	if this.IsEmpty() {
		return "[]"
	}
	ss := make([]string, 0, this.top+1)
	for i := 0; i <= this.top; i++ {
		ss = append(ss, fmt.Sprintf("%v", this.data[i]))
	}
	return fmt.Sprintf("[%s]", strings.Join(ss, "<"))
}

// Compile-time assertion: ArrayStack implements the Stack interface.
var _ Stack = (*ArrayStack)(nil)
