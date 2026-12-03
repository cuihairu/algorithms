---
title: 排序算法
icon: order
---

# 排序算法

> [English](/notes/sorts) | **中文**

`sorts/go` 模块实现 7 种排序，全部为泛型（`golang.org/x/exp/constraints`）。

## 实现位置

- 源码：`sorts/go/*.go`
- 测试：`sorts/go/*_test.go`

## 一览

| 算法 | 函数 | 平均复杂度 | 稳定性 | 备注 |
| --- | --- | --- | --- | --- |
| 冒泡 | `BubbleSort[T]` | O(n²) | 稳定 | |
| 插入 | `InsertionSort[T]` | O(n²) | 稳定 | |
| 选择 | `SelectionSort[T]` | O(n²) | 不稳定 | |
| 归并 | `MergeSort[T]` | O(n log n) | 稳定 | |
| 快排 | `QuickSort[T]` | O(n log n) | 不稳定 | 桶排序内部复用 |
| 计数 | `CountingSort[T]` | O(n+k) | 稳定 | 支持负数（按 min 偏移） |
| 桶 | `BucketSort[T]` | O(n+k) | 不稳定 | 桶内快排 |

上表两点说明：

- **稳定性在此是理论性质。** 本模块所有排序都接收整数 / `constraints.Ordered` 元素，相等元素不可区分，因此无法从排序结果观测稳定性；该列记录的是各算法的通常保证。
- **快排最坏情形。** `partition` 固定取**末元素**为基准（Lomuto），无随机化、无三取样，因此已排序或全等输入退化为 O(n²) 时间与 O(n) 递归深度。

## 历史坑位（已修复，回归用例在测试里）

- **桶排序**：桶序号要用「桶宽」整除而不是「桶数」，否则全负输入（如 `[-10..0]`）时下标越界 panic；末尾回拷必须扫满 `nBuckets` 个桶（`[0,100]` 这类稀疏输入会丢元素）。
- **桶排序（全值域）**：输入覆盖类型全值域时 `max-min` 在 T 上回绕为负（如 `int64{MaxInt64,0,MinInt64}`、`int8{127,0,-128}`），`bucketSize` 归 0 触发整除零 panic；跨度达到 `maxBucketRange` 及以上还会分配无界桶数组。已用 `uint64` 跨度守卫修复，超阈值退化为稳定比较排序（回归用例 `TestBucketSortFullRange` / `TestBucketSortLargeSpan` / `TestBucketSortRangeThresholds`）。
- **计数排序**：计数数组必须按 `min` 偏移下标，否则负数直接越界（此 bug 曾被桶排序的 panic 掩盖）。

## 测试状态

```bash
cd sorts/go && go test ./...
```

当前 20 个测试全部通过（含全负输入、稀疏输入、全值域与阈值边界用例）。
