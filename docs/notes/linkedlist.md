---
title: Linked List
icon: link
---

# Linked List

> **English** | [中文](/zh/notes/linkedlist)

`linkedlist/go` implements a singly linked list with a head sentinel node, guarded by a read-write lock.

## Location

- Source: `linkedlist/go/linkedlist.go`
- Tests: `linkedlist/go/linkedlist_test.go` (14 test functions)

## Interface

Constructor: `NewLinkedList()` (a list with a head sentinel node).

| Method | Description |
| --- | --- |
| `AddFirst / AddLast` | head insert / tail insert |
| `GetFirst / GetLast` | read head / read tail |
| `RemoveFirst / RemoveLast` | remove head / remove tail, empty list returns nil |
| `Insert(index, element)` | 1-based index insert; valid range is `[1, size+1]` (`1` is head insert, `size+1` is tail insert); returns `error` and returns `ErrIndexOutOfRange` when out of range |
| `DeleteByIndex(index)` | delete by index; valid range `[1, size]`; returns `error`, out of range returns `ErrIndexOutOfRange` |
| `DeleteByBottomIndex(index)` | delete the Nth from the end (fast/slow pointers); valid range `[1, size]`; out of range returns `ErrIndexOutOfRange` |
| `Contains(element)` | whether it contains the element; uncomparable dynamic types (slices, maps, functions) never match instead of panicking |
| `Reverse()` | in-place reversal |
| `HasCycle()` | fast/slow pointer cycle detection |
| `FindMiddleNode()` | fast/slow pointers for the middle; for even length returns the earlier middle |
| `Size / IsEmpty / String` | routine |

## Historical pitfalls (fixed, regression cases live in tests)

- **String**: traversal forgot `cur = cur.next`, infinite loop.
- **Contains**: the loop condition `next.next != nil` missed the tail node.
- **Contains**: plain `==` on `any` panics when the stored element has an uncomparable dynamic type (e.g. a slice); comparison now goes through a safe match that reports a miss instead (`TestLinkedListContainsUncomparable`).
- **HasCycle**: the condition lacked `fast != nil`, so a single-node list panicked on `nil.next`.
- **FindMiddleNode**: `fast.next.next` was not nil-checked, panicking on even length.
- **Insert**: held `RLock` while writing the list (data race), now `Lock`; verified with `-race`.
- **Error contract**: `Insert` reported `ErrIndexOutOfRange` while `DeleteByIndex` / `DeleteByBottomIndex` silently no-opped on out-of-range input — two out-of-range semantics on one structure. Both deletes now return `error` and report `ErrIndexOutOfRange` (`TestLinkedListDeleteErrors`).

## Test status

```bash
cd linkedlist/go && go test -race ./...
```

All 14 tests pass (including a hand-built cyclic list and even-length middle lookup).
