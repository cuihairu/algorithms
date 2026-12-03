package array

import (
	"testing"
)

func TestCapAndLen(t *testing.T) {
	a := NewArray[int](0)
	if a.Cap() != 0 {
		t.FailNow()
	}
	t.Logf("a: %s  len:%d", a, a.Len())
	b := NewArray[string](10)

	b.Append("1")
	t.Logf("b:%s len:%d", b, b.Len())
	b.Append("2")
	t.Logf("b:%s len:%d", b, b.Len())
	if b.Cap() != 10 {
		t.FailNow()
	}
}

func TestInsert(t *testing.T) {
	a := NewArray[int](10)
	for i := 0; i < int(a.Cap())-1; i++ {
		err := a.Append(i)
		if err != nil {
			t.Error(err)
		}
	}
	t.Logf("%s", a)
	err := a.Insert(1, 100)
	if err != nil {
		t.Error(err)
	}
	t.Logf("%s", a)
}

func TestFind(t *testing.T) {
	a := NewArray[int](10)
	for i := 0; i < 10; i++ {
		a.Insert(uint(i), i)
	}
	v, err := a.Find(uint(6))
	if err != nil {
		t.Error(err)
	}
	if v != 6 {
		t.FailNow()
	}
}

func TestPop(t *testing.T) {
	a := NewArray[int](10)
	a.Append(1)
	v, err := a.Pop(0)
	if err != nil {
		t.FailNow()
	}
	t.Logf("%v", v)
}

// Regression: bounds must be judged against len, not cap (otherwise unoccupied
// slots read back as zero values / writes would punch holes in the tail region).
func TestOutOfRangeOnLogicalLength(t *testing.T) {
	a := NewArray[int](10)
	a.Append(1)
	a.Append(2) // len=2, cap=10

	if _, err := a.Find(2); err != OutOfRange {
		t.Fatalf("Find(len) want OutOfRange, got %v", err)
	}
	if _, err := a.Find(5); err != OutOfRange {
		t.Fatalf("Find(5) want OutOfRange, got %v", err)
	}
	if err := a.Insert(3, 99); err != OutOfRange {
		t.Fatalf("Insert(3) want OutOfRange, got %v", err)
	}
	if _, err := a.Pop(2); err != OutOfRange {
		t.Fatalf("Pop(2) want OutOfRange, got %v", err)
	}

	empty := NewArray[int](10)
	if _, err := empty.Pop(0); err != OutOfRange {
		t.Fatalf("Pop on empty want OutOfRange, got %v", err)
	}
	if _, err := empty.Find(0); err != OutOfRange {
		t.Fatalf("Find on empty want OutOfRange, got %v", err)
	}

	// After a legal insert, contents and length must stay intact
	if err := a.Insert(2, 99); err != nil {
		t.Fatalf("Insert(len) want ok, got %v", err)
	}
	if a.Len() != 3 || a.String() != "[1,2,99]" {
		t.Fatalf("after tail insert want [1,2,99] len 3, got %s len %d", a.String(), a.Len())
	}
}

// Regression: an out-of-range insert on a full array must return OutOfRange, not FullArray
func TestFullArrayOutOfRangeInsert(t *testing.T) {
	a := NewArray[int](2)
	a.Append(1)
	a.Append(2) // full

	if err := a.Insert(5, 9); err != OutOfRange {
		t.Fatalf("full array out-of-range insert want OutOfRange, got %v", err)
	}
	if err := a.Append(3); err != FullArray {
		t.Fatalf("full array in-range insert want FullArray, got %v", err)
	}
}

// Regression: Pop must clear the vacated tail slot so the underlying slice
// stops holding a reference to pointer-typed elements.
func TestPopClearsVacatedSlot(t *testing.T) {
	a := NewArray[*int](4)
	x, y := 1, 2
	if err := a.Append(&x); err != nil {
		t.Fatalf("Append(&x) returned error: %v", err)
	}
	if err := a.Append(&y); err != nil {
		t.Fatalf("Append(&y) returned error: %v", err)
	}
	if _, err := a.Pop(0); err != nil {
		t.Fatalf("Pop(0) returned error: %v", err)
	}
	if a.Len() != 1 {
		t.Fatalf("len = %d, want 1", a.Len())
	}
	if v := a.data[0]; v != &y {
		t.Fatalf("data[0] = %v, want &y (shifted left)", v)
	}
	if got := a.data[1]; got != nil {
		t.Fatalf("vacated tail slot holds %v, want nil", got)
	}
}
