package linkedlist

import (
	"errors"
	"fmt"
	"reflect"
	"strings"
	"sync"
)

// ErrIndexOutOfRange indicates an out-of-range index on insert/delete
var ErrIndexOutOfRange = errors.New("index out of range")

// containsMatch reports whether a equals b. Interface == panics on uncomparable
// dynamic types (slices, maps, functions), so either side uncomparable counts as a
// miss instead of aborting the program. reflect.ValueOf panics on nil input, so
// nil operands are resolved first.
func containsMatch(a, b any) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	if !reflect.ValueOf(a).Type().Comparable() || !reflect.ValueOf(b).Type().Comparable() {
		return false
	}
	return a == b
}

type ListNode struct {
	next    *ListNode
	element any
}

type LinkedList struct {
	sync.RWMutex
	head *ListNode // sentinel
}

func NewLinkedList() *LinkedList {
	return &LinkedList{
		head: &ListNode{},
	}
}

// GetFirst returns the first element
func (this *LinkedList) GetFirst() any {
	this.RLock()
	defer this.RUnlock()
	if this.isEmpty() {
		return nil
	}
	return this.head.next.element
}

// AddFirst adds an element to the head
func (this *LinkedList) AddFirst(element any) {
	this.Lock()
	defer this.Unlock()
	if this.head == nil {
		this.head = &ListNode{}
	}
	node := &ListNode{
		next:    this.head.next,
		element: element,
	}
	this.head.next = node
}

func (this *LinkedList) GetLast() any {
	this.RLock()
	defer this.RUnlock()
	if this.isEmpty() {
		return nil
	}
	tail := this.head
	for tail.next != nil {
		tail = tail.next
	}
	return tail.element
}

func (this *LinkedList) AddLast(element any) {
	this.Lock()
	defer this.Unlock()
	if this.head == nil {
		this.head = &ListNode{}
	}
	tail := this.head
	for tail.next != nil {
		tail = tail.next
	}
	tail.next = &ListNode{
		element: element,
	}
}

// String returns a printable representation of the list
func (this *LinkedList) String() string {
	this.RLock()
	defer this.RUnlock()
	ll := make([]string, 0)
	cur := this.head.next
	for cur != nil {
		ll = append(ll, fmt.Sprintf("%+v", cur.element))
		cur = cur.next
	}
	return fmt.Sprintf("[ %s ]", strings.Join(ll, "->"))
}

// isEmpty reports whether the list is empty
func (this *LinkedList) isEmpty() bool {
	if this.head == nil || this.head.next == nil {
		return true
	}
	return false
}

// IsEmpty reports whether the list is empty
func (this *LinkedList) IsEmpty() bool {
	this.RLock()
	defer this.RUnlock()
	return this.isEmpty()
}

// Reverse reverses the list in place
func (this *LinkedList) Reverse() {
	this.Lock()
	defer this.Unlock()

	if this.isEmpty() || this.head.next.next == nil {
		return
	}
	var pre *ListNode
	cur := this.head.next
	for cur != nil {
		tmp := cur.next
		cur.next = pre
		pre = cur
		cur = tmp
	}
	this.head.next = pre
}

// RemoveFirst removes and returns the first node
func (this *LinkedList) RemoveFirst() any {
	this.Lock()
	defer this.Unlock()
	if this.isEmpty() {
		return nil
	}
	ret := this.head.next.element
	this.head.next = this.head.next.next
	return ret
}

// RemoveLast removes and returns the tail element
func (this *LinkedList) RemoveLast() any {
	this.Lock()
	defer this.Unlock()
	if this.isEmpty() {
		return nil
	}
	tmp := this.head
	for tmp.next != nil && tmp.next.next != nil {
		tmp = tmp.next
	}
	ret := tmp.next.element
	tmp.next = nil
	return ret
}

// Contains reports whether the list holds the element. Elements whose dynamic
// type is uncomparable (slices, maps, functions) never match and do not panic.
func (this *LinkedList) Contains(element any) bool {
	this.RLock()
	defer this.RUnlock()
	if this.isEmpty() {
		return false
	}
	next := this.head.next
	for next != nil {
		if containsMatch(next.element, element) {
			return true
		}
		next = next.next
	}
	return false
}

// Insert adds element at the given index; valid range is [1, size+1] (1 inserts at head, size+1 appends at tail); out-of-range returns ErrIndexOutOfRange
func (this *LinkedList) Insert(index int, element any) error {
	this.Lock()
	defer this.Unlock()
	if index <= 0 {
		return ErrIndexOutOfRange
	}
	pre := this.head
	i := 1
	for ; i < index && pre.next != nil; i++ {
		pre = pre.next
	}
	// fewer than index-1 steps advanced means index > size+1: out of range, not a silent tail-append
	if i < index {
		return ErrIndexOutOfRange
	}
	node := &ListNode{
		next:    pre.next,
		element: element,
	}
	pre.next = node
	return nil
}

// HasCycle reports whether the singly linked list has a cycle
func (this *LinkedList) HasCycle() bool {
	this.RLock()
	defer this.RUnlock()
	if this.isEmpty() {
		return false
	}
	slow := this.head
	fast := this.head
	for fast != nil && fast.next != nil {
		slow = slow.next
		fast = fast.next.next
		if slow == fast {
			return true
		}
	}
	return false
}

// Size returns the length of the list
func (this *LinkedList) Size() int {
	this.RLock()
	defer this.RUnlock()
	if this.isEmpty() {
		return 0
	}
	num := 0
	next := this.head.next
	for next != nil {
		num++
		next = next.next
	}
	return num
}

// DeleteByIndex deletes the node at the given index; valid range is [1, size];
// out of range (index <= 0 or index > size) returns ErrIndexOutOfRange
func (this *LinkedList) DeleteByIndex(index int) error {
	this.Lock()
	defer this.Unlock()
	if index <= 0 || this.isEmpty() {
		return ErrIndexOutOfRange
	}
	pre := this.head
	for i := 1; i < index && pre.next != nil; i++ {
		pre = pre.next
	}
	if pre.next == nil {
		return ErrIndexOutOfRange
	}
	pre.next = pre.next.next
	return nil
}

// DeleteByBottomIndex deletes the Nth node from the end; valid range is [1, size];
// out of range (index <= 0 or index > size) returns ErrIndexOutOfRange
func (this *LinkedList) DeleteByBottomIndex(index int) error {
	this.Lock()
	defer this.Unlock()
	if index <= 0 || this.isEmpty() {
		return ErrIndexOutOfRange
	}
	fast := this.head
	for i := 1; i <= index && fast != nil; i++ {
		fast = fast.next
	}
	if fast == nil {
		return ErrIndexOutOfRange
	}
	slow := this.head
	for fast.next != nil {
		slow = slow.next
		fast = fast.next
	}
	slow.next = slow.next.next
	return nil
}

// FindMiddleNode returns the middle node
func (this *LinkedList) FindMiddleNode() *ListNode {
	this.RLock()
	defer this.RUnlock()
	if this.isEmpty() {
		return nil
	}
	slow, fast := this.head.next, this.head.next
	for fast.next != nil && fast.next.next != nil {
		slow = slow.next
		fast = fast.next.next
	}
	return slow
}
