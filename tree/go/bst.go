// Package tree provides binary search tree data structures.
//
// Not thread-safe: BST has no synchronization; concurrent use requires the caller to add its own locking.
package tree

import (
	"golang.org/x/exp/constraints"
)

// BST is a binary search tree without duplicate elements.
type BST[T constraints.Ordered] struct {
	root *bstNode[T]
	size int
}

type bstNode[T constraints.Ordered] struct {
	left  *bstNode[T]
	right *bstNode[T]
	val   T
}

func NewBST[T constraints.Ordered]() *BST[T] {
	return &BST[T]{}
}

func (this *BST[T]) Size() int {
	return this.size
}

func (this *BST[T]) IsEmpty() bool {
	return this.size == 0
}

// Insert inserts an element; a duplicate is a no-op and returns false.
func (this *BST[T]) Insert(v T) bool {
	var inserted bool
	this.root, inserted = insertNode(this.root, v)
	if inserted {
		this.size++
	}
	return inserted
}

func insertNode[T constraints.Ordered](node *bstNode[T], v T) (*bstNode[T], bool) {
	if node == nil {
		return &bstNode[T]{val: v}, true
	}
	if v < node.val {
		var inserted bool
		node.left, inserted = insertNode(node.left, v)
		return node, inserted
	}
	if v > node.val {
		var inserted bool
		node.right, inserted = insertNode(node.right, v)
		return node, inserted
	}
	return node, false // already exists
}

// Search reports whether an element exists.
func (this *BST[T]) Search(v T) bool {
	cur := this.root
	for cur != nil {
		if v < cur.val {
			cur = cur.left
		} else if v > cur.val {
			cur = cur.right
		} else {
			return true
		}
	}
	return false
}

// Remove removes an element; it returns false when the element is absent.
func (this *BST[T]) Remove(v T) bool {
	var removed bool
	this.root, removed = removeNode(this.root, v)
	if removed {
		this.size--
	}
	return removed
}

func removeNode[T constraints.Ordered](node *bstNode[T], v T) (*bstNode[T], bool) {
	if node == nil {
		return nil, false
	}
	if v < node.val {
		var removed bool
		node.left, removed = removeNode(node.left, v)
		return node, removed
	}
	if v > node.val {
		var removed bool
		node.right, removed = removeNode(node.right, v)
		return node, removed
	}
	// Match found: three cases by the number of children.
	if node.left == nil {
		return node.right, true
	}
	if node.right == nil {
		return node.left, true
	}
	// Two children: replace with the minimum node of the right subtree.
	succ := node.right
	for succ.left != nil {
		succ = succ.left
	}
	node.val = succ.val
	node.right, _ = removeNode(node.right, succ.val)
	return node, true
}

// Min returns the minimum value; an empty tree returns false.
func (this *BST[T]) Min() (T, bool) {
	if this.root == nil {
		var zero T
		return zero, false
	}
	cur := this.root
	for cur.left != nil {
		cur = cur.left
	}
	return cur.val, true
}

// Max returns the maximum value; an empty tree returns false.
func (this *BST[T]) Max() (T, bool) {
	if this.root == nil {
		var zero T
		return zero, false
	}
	cur := this.root
	for cur.right != nil {
		cur = cur.right
	}
	return cur.val, true
}

// InOrder performs an in-order traversal and returns an ascending slice.
func (this *BST[T]) InOrder() []T {
	out := make([]T, 0, this.size)
	var walk func(node *bstNode[T])
	walk = func(node *bstNode[T]) {
		if node == nil {
			return
		}
		walk(node.left)
		out = append(out, node.val)
		walk(node.right)
	}
	walk(this.root)
	return out
}

// Height returns the tree height in node count; 0 for an empty tree.
func (this *BST[T]) Height() int {
	h, _ := checkBalance(this.root)
	return h
}

// IsBalanced reports whether the tree is balanced (the height difference between the left and right subtrees of every node is at most 1).
func (this *BST[T]) IsBalanced() bool {
	_, ok := checkBalance(this.root)
	return ok
}

// checkBalance returns the subtree height and whether it is balanced in a single traversal, so Height is not recomputed repeatedly.
func checkBalance[T constraints.Ordered](node *bstNode[T]) (height int, balanced bool) {
	if node == nil {
		return 0, true
	}
	lh, lok := checkBalance(node.left)
	rh, rok := checkBalance(node.right)
	diff := lh - rh
	if diff < 0 {
		diff = -diff
	}
	if lh >= rh {
		return lh + 1, lok && rok && diff <= 1
	}
	return rh + 1, lok && rok && diff <= 1
}
