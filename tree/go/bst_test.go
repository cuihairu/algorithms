package tree

import "testing"

func TestBSTEmpty(t *testing.T) {
	b := NewBST[int]()
	if !b.IsEmpty() {
		t.Fatal("new tree should be empty")
	}
	if b.Size() != 0 {
		t.Fatalf("size = %d, want 0", b.Size())
	}
	if b.Search(1) {
		t.Fatal("search on empty tree should be false")
	}
	if b.Remove(1) {
		t.Fatal("remove on empty tree should be false")
	}
	if _, ok := b.Min(); ok {
		t.Fatal("min on empty tree should not exist")
	}
	if _, ok := b.Max(); ok {
		t.Fatal("max on empty tree should not exist")
	}
	if len(b.InOrder()) != 0 {
		t.Fatal("inorder on empty tree should be empty")
	}
}

func TestBSTInsertSearch(t *testing.T) {
	b := NewBST[int]()
	for _, v := range []int{5, 3, 8, 1, 4, 7, 9} {
		if !b.Insert(v) {
			t.Fatalf("insert %d should succeed", v)
		}
	}
	if b.Size() != 7 {
		t.Fatalf("size = %d, want 7", b.Size())
	}
	for _, v := range []int{5, 3, 8, 1, 4, 7, 9} {
		if !b.Search(v) {
			t.Fatalf("search %d should be true", v)
		}
	}
	for _, v := range []int{0, 2, 6, 10} {
		if b.Search(v) {
			t.Fatalf("search %d should be false", v)
		}
	}
	// Duplicate insert
	if b.Insert(5) {
		t.Fatal("duplicate insert should return false")
	}
	if b.Size() != 7 {
		t.Fatalf("size after duplicate insert = %d, want 7", b.Size())
	}
}

func TestBSTMinMaxInOrder(t *testing.T) {
	b := NewBST[int]()
	for _, v := range []int{5, 3, 8, 1, 4, 7, 9} {
		b.Insert(v)
	}
	if v, ok := b.Min(); !ok || v != 1 {
		t.Fatalf("min = %v,%v want 1,true", v, ok)
	}
	if v, ok := b.Max(); !ok || v != 9 {
		t.Fatalf("max = %v,%v want 9,true", v, ok)
	}
	got := b.InOrder()
	want := []int{1, 3, 4, 5, 7, 8, 9}
	if len(got) != len(want) {
		t.Fatalf("inorder len = %d, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("inorder = %v, want %v", got, want)
		}
	}
}

func TestBSTRemove(t *testing.T) {
	b := NewBST[int]()
	for _, v := range []int{5, 3, 8, 1, 4, 7, 9} {
		b.Insert(v)
	}

	if b.Remove(10) {
		t.Fatal("remove absent element should return false")
	}
	if b.Size() != 7 {
		t.Fatalf("size = %d, want 7", b.Size())
	}

	// Delete leaf node 1
	if !b.Remove(1) {
		t.Fatal("remove leaf should return true")
	}
	if b.Search(1) {
		t.Fatal("1 should be gone")
	}

	// Single-child case: insert 0 so it becomes a leaf (near where 1 used to be), then remove 4 (leaf) to set up a single-child node: after removing 3, 4 is already present — build it directly: in 5,3,8, before removing 3, node 3 has child 4
	// 4 is a leaf; give 3 a single child: after inserting 2, 3's left child is 2, then remove 3 (single child: 2)
	if !b.Insert(2) {
		t.Fatal("insert 2 should succeed")
	}
	if !b.Remove(3) {
		t.Fatal("remove 3 should return true")
	}
	if b.Search(3) {
		t.Fatal("3 should be gone")
	}

	// Delete a node with two children: root 5 (left subtree holds 2, 4; right subtree holds 7, 8, 9)
	if !b.Remove(5) {
		t.Fatal("remove root(two children) should return true")
	}
	if b.Search(5) {
		t.Fatal("5 should be gone")
	}

	if b.Size() != 5 {
		t.Fatalf("size = %d, want 5", b.Size())
	}

	// Remove everything
	for _, v := range []int{2, 4, 7, 8, 9} {
		if !b.Remove(v) {
			t.Fatalf("remove %d should return true", v)
		}
	}
	if !b.IsEmpty() {
		t.Fatal("tree should be empty after removing all")
	}
	if got := b.InOrder(); len(got) != 0 {
		t.Fatalf("inorder after emptying = %v, want empty", got)
	}
}

func TestBSTRemoveRootVariants(t *testing.T) {
	// Remove the root of a single-node tree
	b := NewBST[int]()
	b.Insert(42)
	if !b.Remove(42) {
		t.Fatal("remove single root should return true")
	}
	if !b.IsEmpty() {
		t.Fatal("tree should be empty")
	}

	// A root with only a right subtree
	c := NewBST[int]()
	c.Insert(2)
	c.Insert(1)
	c.Insert(3)
	if !c.Remove(2) {
		t.Fatal("remove root should return true")
	}
	if got := c.InOrder(); len(got) != 2 || got[0] != 1 || got[1] != 3 {
		t.Fatalf("inorder = %v, want [1 3]", got)
	}
}

func TestBSTHeight(t *testing.T) {
	b := NewBST[int]()
	if b.Height() != 0 {
		t.Fatalf("height of empty tree = %d, want 0", b.Height())
	}

	b.Insert(5)
	if b.Height() != 1 {
		t.Fatalf("height of single node = %d, want 1", b.Height())
	}

	for _, v := range []int{3, 8, 1, 4, 7, 9} {
		b.Insert(v)
	}
	if b.Height() != 3 {
		t.Fatalf("height = %d, want 3", b.Height())
	}

	// Degenerates into a chain: 1-2-3-4
	c := NewBST[int]()
	for _, v := range []int{1, 2, 3, 4} {
		c.Insert(v)
	}
	if c.Height() != 4 {
		t.Fatalf("height of chain = %d, want 4", c.Height())
	}

	// Height drops back to zero after emptying
	for _, v := range []int{5, 3, 8, 1, 4, 7, 9} {
		b.Remove(v)
	}
	if b.Height() != 0 {
		t.Fatalf("height after emptying = %d, want 0", b.Height())
	}
}

func TestBSTIsBalanced(t *testing.T) {
	// Both the empty tree and a single node are balanced
	b := NewBST[int]()
	if !b.IsBalanced() {
		t.Fatal("empty tree should be balanced")
	}
	b.Insert(5)
	if !b.IsBalanced() {
		t.Fatal("single node tree should be balanced")
	}

	// Fully balanced tree
	for _, v := range []int{3, 8, 1, 4, 7, 9} {
		b.Insert(v)
	}
	if !b.IsBalanced() {
		t.Fatal("complete tree should be balanced")
	}

	// One side one level deeper is still balanced (height difference 1)
	b.Insert(0)
	if !b.IsBalanced() {
		t.Fatal("tree with height diff 1 should be balanced")
	}

	// A chain tree is never balanced
	c := NewBST[int]()
	for _, v := range []int{1, 2, 3} {
		c.Insert(v)
	}
	if c.IsBalanced() {
		t.Fatal("chain tree should not be balanced")
	}
}

func TestBSTStringValues(t *testing.T) {
	b := NewBST[string]()
	for _, v := range []string{"m", "a", "z"} {
		b.Insert(v)
	}
	if v, ok := b.Min(); !ok || v != "a" {
		t.Fatalf("min = %v,%v want a,true", v, ok)
	}
	got := b.InOrder()
	if len(got) != 3 || got[0] != "a" || got[1] != "m" || got[2] != "z" {
		t.Fatalf("inorder = %v, want [a m z]", got)
	}
}
