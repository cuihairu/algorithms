package linkedlist

import "testing"

func newList(vals ...any) *LinkedList {
	l := NewLinkedList()
	for _, v := range vals {
		l.AddLast(v)
	}
	return l
}

// elements returns all elements of the list in order (internal tests can access the nodes directly)
func elements(l *LinkedList) []any {
	var out []any
	for n := l.head.next; n != nil; n = n.next {
		out = append(out, n.element)
	}
	return out
}

func sameSeq(a []any, vals ...any) bool {
	if len(a) != len(vals) {
		return false
	}
	for i := range a {
		if a[i] != vals[i] {
			return false
		}
	}
	return true
}

func TestLinkedListEmpty(t *testing.T) {
	l := NewLinkedList()
	if !l.IsEmpty() {
		t.Fatal("new list should be empty")
	}
	if l.Size() != 0 {
		t.Fatalf("size = %d, want 0", l.Size())
	}
	if l.GetFirst() != nil {
		t.Fatal("GetFirst on empty should return nil")
	}
	if l.GetLast() != nil {
		t.Fatal("GetLast on empty should return nil")
	}
	if l.RemoveFirst() != nil {
		t.Fatal("RemoveFirst on empty should return nil")
	}
	if l.RemoveLast() != nil {
		t.Fatal("RemoveLast on empty should return nil")
	}
	if l.FindMiddleNode() != nil {
		t.Fatal("FindMiddleNode on empty should return nil")
	}
	if l.HasCycle() {
		t.Fatal("empty list should have no cycle")
	}
}

func TestLinkedListAddFirstLast(t *testing.T) {
	l := NewLinkedList()
	l.AddFirst(2) // [2]
	l.AddFirst(1) // [1,2]
	l.AddLast(3)  // [1,2,3]

	if l.Size() != 3 {
		t.Fatalf("size = %d, want 3", l.Size())
	}
	if l.GetFirst() != 1 {
		t.Fatalf("GetFirst = %v, want 1", l.GetFirst())
	}
	if l.GetLast() != 3 {
		t.Fatalf("GetLast = %v, want 3", l.GetLast())
	}
	if !sameSeq(elements(l), 1, 2, 3) {
		t.Fatalf("elements = %v, want [1 2 3]", elements(l))
	}
}

func TestLinkedListRemoveFirstLast(t *testing.T) {
	l := newList(1, 2, 3)
	if v := l.RemoveFirst(); v != 1 {
		t.Fatalf("RemoveFirst = %v, want 1", v)
	}
	if l.Size() != 2 {
		t.Fatalf("size = %d, want 2", l.Size())
	}
	if v := l.RemoveLast(); v != 3 {
		t.Fatalf("RemoveLast = %v, want 3", v)
	}
	if v := l.RemoveLast(); v != 2 {
		t.Fatalf("RemoveLast = %v, want 2", v)
	}
	if !l.IsEmpty() {
		t.Fatal("list should be empty after removing all")
	}
	if l.RemoveLast() != nil {
		t.Fatal("RemoveLast on empty should return nil")
	}
}

func TestLinkedListContains(t *testing.T) {
	l := newList(1, 2, 3)
	if !l.Contains(1) {
		t.Fatal("Contains should find head element")
	}
	if !l.Contains(2) {
		t.Fatal("Contains should find middle element")
	}
	if !l.Contains(3) {
		t.Fatal("Contains should find tail element")
	}
	if l.Contains(4) {
		t.Fatal("Contains should not find absent element")
	}
	if NewLinkedList().Contains(1) {
		t.Fatal("empty list contains nothing")
	}
}

func TestLinkedListContainsUncomparable(t *testing.T) {
	// a slice has no comparable dynamic type; == on any would panic
	l := newList(1, []int{1}, 2, 3)
	if l.Contains([]int{1}) {
		t.Fatal("Contains must not match uncomparable dynamic types")
	}
	if !l.Contains(2) {
		t.Fatal("Contains should still match comparable elements")
	}
	// nil is an invalid reflect value; it must not panic either
	l2 := newList(1, nil, 2)
	if !l2.Contains(nil) {
		t.Fatal("Contains(nil) should match a stored nil")
	}
	if l2.Contains([]int{1}) {
		t.Fatal("Contains must not match uncomparable dynamic types")
	}
}

func TestLinkedListInsert(t *testing.T) {
	l := newList(1, 3)
	if err := l.Insert(2, 2); err != nil { // [1,2,3]
		t.Fatalf("Insert(2,2) returned error: %v", err)
	}
	if !sameSeq(elements(l), 1, 2, 3) {
		t.Fatalf("elements = %v, want [1 2 3]", elements(l))
	}

	l2 := newList(1, 2)
	if err := l2.Insert(0, 9); err != ErrIndexOutOfRange {
		t.Fatalf("Insert(0,..) want ErrIndexOutOfRange, got %v", err)
	}
	if l2.Size() != 2 {
		t.Fatalf("size after Insert(0,..) = %d, want 2", l2.Size())
	}

	l3 := newList(1, 2)
	if err := l3.Insert(3, 3); err != nil { // index==size+1: append at the tail
		t.Fatalf("Insert(size+1) returned error: %v", err)
	}
	if l3.Size() != 3 || l3.GetLast() != 3 {
		t.Fatalf("Insert at len should append, got size=%d last=%v", l3.Size(), l3.GetLast())
	}

	l4 := newList(1, 2)
	if err := l4.Insert(5, 9); err != ErrIndexOutOfRange {
		t.Fatalf("out-of-range Insert want ErrIndexOutOfRange, got %v", err)
	}
	if l4.Size() != 2 || l4.GetLast() != 2 {
		t.Fatalf("out-of-range Insert should not modify list, got size=%d last=%v", l4.Size(), l4.GetLast())
	}
}

// Regression: Insert boundaries cover index==1 head insert and the legal insert on an empty list (size+1==1), and an out-of-range index must not corrupt the list.
func TestLinkedListInsertBoundaries(t *testing.T) {
	// index==1: head insert
	l := newList(2, 3)
	if err := l.Insert(1, 1); err != nil {
		t.Fatalf("Insert(1,1) returned error: %v", err)
	}
	if !sameSeq(elements(l), 1, 2, 3) {
		t.Fatalf("after head insert = %v, want [1 2 3]", elements(l))
	}

	// legal insert on an empty list: size+1==1, equivalent to head/tail insert
	empty := NewLinkedList()
	if err := empty.Insert(1, 42); err != nil {
		t.Fatalf("Insert on empty list returned error: %v", err)
	}
	if !sameSeq(elements(empty), 42) {
		t.Fatalf("empty list after insert = %v, want [42]", elements(empty))
	}

	// out of range on an empty list: both index==0 and index>1 must error without modifying
	for _, idx := range []int{0, 2} {
		e := NewLinkedList()
		if err := e.Insert(idx, 7); err != ErrIndexOutOfRange {
			t.Fatalf("Insert(%d,..) on empty want ErrIndexOutOfRange, got %v", idx, err)
		}
		if e.Size() != 0 {
			t.Fatalf("empty list Insert(%d,..) should not modify, size=%d", idx, e.Size())
		}
	}
}

func TestLinkedListReverse(t *testing.T) {
	l := newList(1, 2, 3)
	l.Reverse()
	if !sameSeq(elements(l), 3, 2, 1) {
		t.Fatalf("after reverse = %v, want [3 2 1]", elements(l))
	}

	s := newList(7)
	s.Reverse()
	if !sameSeq(elements(s), 7) {
		t.Fatalf("single reverse = %v, want [7]", elements(s))
	}

	e := NewLinkedList()
	e.Reverse()
	if !e.IsEmpty() {
		t.Fatal("empty reverse should stay empty")
	}
}

func TestLinkedListHasCycle(t *testing.T) {
	l := newList(1, 2, 3)
	if l.HasCycle() {
		t.Fatal("acyclic list reported cycle")
	}

	s := newList(1)
	if s.HasCycle() {
		t.Fatal("single node acyclic list reported cycle")
	}

	// hand-built cycle: 1->2->3->2
	c := &LinkedList{head: &ListNode{}}
	n1 := &ListNode{element: 1}
	n2 := &ListNode{element: 2}
	n3 := &ListNode{element: 3}
	n1.next, n2.next, n3.next = n2, n3, n2
	c.head.next = n1
	if !c.HasCycle() {
		t.Fatal("cycle not detected")
	}
}

func TestLinkedListDeleteByIndex(t *testing.T) {
	l := newList(1, 2, 3)
	if err := l.DeleteByIndex(2); err != nil { // [1,3]
		t.Fatalf("DeleteByIndex(2) returned error: %v", err)
	}
	if !sameSeq(elements(l), 1, 3) {
		t.Fatalf("elements = %v, want [1 3]", elements(l))
	}
	if err := l.DeleteByIndex(0); err != ErrIndexOutOfRange { // index<=0
		t.Fatalf("DeleteByIndex(0) err = %v, want ErrIndexOutOfRange", err)
	}
	if l.Size() != 2 {
		t.Fatalf("size after DeleteByIndex(0) = %d, want 2", l.Size())
	}
	if err := l.DeleteByIndex(9); err != ErrIndexOutOfRange { // out of range
		t.Fatalf("DeleteByIndex(9) err = %v, want ErrIndexOutOfRange", err)
	}
	if l.Size() != 2 {
		t.Fatalf("size after out-of-range delete = %d, want 2", l.Size())
	}
	if err := l.DeleteByIndex(1); err != nil { // [3]
		t.Fatalf("DeleteByIndex(1) returned error: %v", err)
	}
	if !sameSeq(elements(l), 3) {
		t.Fatalf("elements = %v, want [3]", elements(l))
	}
	if err := l.DeleteByIndex(1); err != nil { // []
		t.Fatalf("DeleteByIndex(1) returned error: %v", err)
	}
	if !l.IsEmpty() {
		t.Fatal("list should be empty")
	}
}

func TestLinkedListDeleteByBottomIndex(t *testing.T) {
	l := newList(1, 2, 3)
	if err := l.DeleteByBottomIndex(1); err != nil { // delete the 1st from the end (3) -> [1,2]
		t.Fatalf("DeleteByBottomIndex(1) returned error: %v", err)
	}
	if !sameSeq(elements(l), 1, 2) {
		t.Fatalf("elements = %v, want [1 2]", elements(l))
	}
	if err := l.DeleteByBottomIndex(2); err != nil { // delete the 2nd from the end (1) -> [2]
		t.Fatalf("DeleteByBottomIndex(2) returned error: %v", err)
	}
	if !sameSeq(elements(l), 2) {
		t.Fatalf("elements = %v, want [2]", elements(l))
	}
	if err := l.DeleteByBottomIndex(5); err != ErrIndexOutOfRange { // out of range
		t.Fatalf("DeleteByBottomIndex(5) err = %v, want ErrIndexOutOfRange", err)
	}
	if l.Size() != 1 {
		t.Fatalf("size after out-of-range delete = %d, want 1", l.Size())
	}
}

func TestLinkedListDeleteErrors(t *testing.T) {
	// the delete contract mirrors Insert: every out-of-range index reports ErrIndexOutOfRange
	if err := NewLinkedList().DeleteByIndex(1); err != ErrIndexOutOfRange {
		t.Fatalf("DeleteByIndex on empty err = %v, want ErrIndexOutOfRange", err)
	}
	if err := NewLinkedList().DeleteByBottomIndex(1); err != ErrIndexOutOfRange {
		t.Fatalf("DeleteByBottomIndex on empty err = %v, want ErrIndexOutOfRange", err)
	}
	l := newList(1, 2)
	if err := l.DeleteByIndex(-1); err != ErrIndexOutOfRange {
		t.Fatalf("negative index err = %v, want ErrIndexOutOfRange", err)
	}
	if err := l.DeleteByBottomIndex(0); err != ErrIndexOutOfRange {
		t.Fatalf("index 0 err = %v, want ErrIndexOutOfRange", err)
	}
	if l.Size() != 2 {
		t.Fatalf("size = %d, want 2", l.Size())
	}
}

func TestLinkedListFindMiddleNode(t *testing.T) {
	if m := newList(1, 2, 3).FindMiddleNode(); m == nil || m.element != 2 {
		t.Fatalf("middle of [1,2,3] = %v, want 2", m)
	}
	// even length returns the first of the two middle nodes
	if m := newList(1, 2, 3, 4).FindMiddleNode(); m == nil || m.element != 2 {
		t.Fatalf("middle of [1,2,3,4] = %v, want 2", m)
	}
	if m := newList(7).FindMiddleNode(); m == nil || m.element != 7 {
		t.Fatalf("middle of [7] = %v, want 7", m)
	}
}

func TestLinkedListString(t *testing.T) {
	l := newList(1, 2, 3)
	if got := l.String(); got != "[ 1->2->3 ]" {
		t.Fatalf("String = %q, want \"[ 1->2->3 ]\"", got)
	}
	if got := NewLinkedList().String(); got != "[  ]" {
		t.Fatalf("empty String = %q, want \"[  ]\"", got)
	}
}
