---
title: Array
icon: config
---

# Array

> **English** | [中文](/zh/notes/array)

`array/go` wraps Go's native slice in a generic array type with bounds checks.

## Location

- Source: `array/go/array.go`
- Tests: `array/go/array_test.go` (7 test functions)

## Interface

```go
type Array[T any] struct{ /* ... */ }
```

| Method | Description |
| --- | --- |
| `NewArray[T any](capacity uint) *Array[T]` | create with capacity |
| `Len() uint` | number of elements |
| `Cap() uint` | capacity |
| `Find(index uint) (T, error)` | read element at index, out of range returns error |
| `Insert(index uint, v T) error` | insert at index |
| `Append(v T) error` | append at tail |
| `Pop(index uint) (T, error)` | remove and return element at index; clears the vacated tail slot |
| `Delete(index uint) error` | remove element at index |
| `String() string` | print |

## Usage

```go
a := array.NewArray[int](10)
_ = a.Append(1)
_ = a.Append(2)
v, err := a.Pop(0) // v == 1
```

## Historical pitfalls (fixed, regression cases live in tests)

- **Pop slot hygiene**: the shift loop leaves the vacated tail slot holding the popped element, so pointer-typed elements kept being retained by the underlying slice on a long-lived array; `Pop` now writes the zero value into the vacated slot (`TestPopClearsVacatedSlot`).

## Test status

```bash
cd array/go && go test ./...
```

All 7 tests pass.
