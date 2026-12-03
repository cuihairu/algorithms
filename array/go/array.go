package array

import (
	"errors"
	"fmt"
	"strings"
)

var (
	OutOfRange = errors.New("out of index range")
	FullArray  = errors.New("full array")
)

type Array[T any] struct {
	data []T
	len  uint
}

func NewArray[T any](capacity uint) *Array[T] {
	return &Array[T]{
		data: make([]T, capacity, capacity),
		len:  0,
	}
}

func (a *Array[T]) Len() uint {
	return a.len
}

// Cap returns the capacity declared for this array.
func (a *Array[T]) Cap() uint {
	return uint(cap(a.data))
}

func (a *Array[T]) isIndexOutOfRange(index uint) bool {
	// Element access is only valid over the occupied range [0, len); capacity only
	// bounds how far the array can grow.
	return index >= a.Len()
}

func (a *Array[T]) Find(index uint) (T, error) {
	if a.isIndexOutOfRange(index) {
		var v T
		return v, OutOfRange
	}
	return a.data[index], nil
}

// Insert puts v at index; the valid range is [0, len] (index == len appends at the tail).
func (a *Array[T]) Insert(index uint, v T) error {
	if index > a.Len() {
		return OutOfRange
	}
	if a.Len() == a.Cap() {
		return FullArray
	}
	for i := a.len; i > index; i-- {
		a.data[i] = a.data[i-1]
	}
	a.data[index] = v
	a.len++
	return nil
}

// Append adds v to the tail.
func (a *Array[T]) Append(v T) error {
	return a.Insert(a.len, v)
}

func (a *Array[T]) Pop(index uint) (T, error) {
	if a.isIndexOutOfRange(index) {
		var v T
		return v, OutOfRange
	}
	v := a.data[index]
	for i := index; i < a.len-1; i++ {
		a.data[i] = a.data[i+1]
	}
	a.len--
	// drop the vacated tail slot so the underlying slice stops holding a
	// reference to the popped element
	var zero T
	a.data[a.len] = zero
	return v, nil
}

// Delete removes the element at index.
func (a *Array[T]) Delete(index uint) error {
	_, err := a.Pop(index)
	return err
}

// String renders the array for printing.
func (a *Array[T]) String() string {
	l := make([]string, a.len, a.len)
	for i := uint(0); i < a.len; i++ {
		l[i] = fmt.Sprintf("%v", a.data[i])
	}
	return fmt.Sprintf("[%s]", strings.Join(l, ","))
}
