# Q14. 152. Maximum Product Subarray — simple progression

[Question](../README.md) · [All solutions](../../SOLUTIONS.md) · [Step-by-step trace](TRACE.md) · [Tests](main_test.go)

Find the maximum product of a nonempty contiguous subarray.

Read and write one version at a time: **recursion → memoization → tabulation → optimization**. The numbered files are separate implementations. `main.go` only runs the same example through them.

## Understand the state first

| State | Meaning |
| --- | --- |
| What to remember | smallest/largest ending at index |
| Choice / recurrence | Try the current number alone, times previous smallest, and times previous largest |
| Base case | At index 0, both products equal nums[0] |

## Small example

```go
solveRecursive([]int{-2,3,-4}) // 24
```

| Value | Minimum ending | Maximum ending | Global maximum |
| --- | --- | --- | --- |
| -2 | -2 | -2 | -2 |
| 3 | -6 | 3 | 3 |
| -4 | -12 | 24 | 24 |

Use the [execution trace](TRACE.md) to follow this module’s actual demo input through each version. The table above explains the central recurrence.

## 1. Simple recursion

Start with the base case, then write the choices from the state table. Do not add a cache yet. Follow a single branch to its base case before tracing the other branches.

[Open 01-recursion.go](01-recursion.go) · [Trace this version](TRACE.md#recursive)

```go
package main

func solveRecursive(nums []int) int {

	answer := nums[0]
	for index := range nums {
		_, largest := productsRecursive(nums, index)
		answer = maxInt(answer, largest)
	}
	return answer
}
func productsRecursive(nums []int, index int) (int, int) {
	if index == 0 {
		return nums[0], nums[0]
	}

	previousSmallest, previousLargest := productsRecursive(nums, index-1)
	value := nums[index]
	extendSmallest := value * previousSmallest
	extendLargest := value * previousLargest
	smallest := minInt(value, minInt(extendSmallest, extendLargest))
	largest := maxInt(value, maxInt(extendSmallest, extendLargest))

	return smallest, largest
}
```

**Time:** O(n^2). **Space:** O(n) stack.

## 2. Add memoization

Keep the same recursive choices. Before solving a state, check its saved answer; after solving it, store the result. A separate `computed` flag distinguishes an answer from an uncomputed state, including zero or negative answers.

[Open 02-memoization.go](02-memoization.go) · [Trace this version](TRACE.md#memo)

```go
package main

func solveMemo(nums []int) int {
	smallestMemo := make([]int, len(nums))
	largestMemo := make([]int, len(nums))
	computed := make([]bool, len(nums))
	answer := nums[0]
	for index := range nums {
		_, largest := productsMemo(nums, index, smallestMemo, largestMemo, computed)
		answer = maxInt(answer, largest)
	}
	return answer
}
func productsMemo(nums []int, index int, smallestMemo, largestMemo []int, computed []bool) (int, int) {
	if index == 0 {
		return nums[0], nums[0]
	}
	if computed[index] {
		return smallestMemo[index], largestMemo[index]
	}
	previousSmallest, previousLargest := productsMemo(nums, index-1, smallestMemo, largestMemo, computed)
	value := nums[index]
	extendSmallest := value * previousSmallest
	extendLargest := value * previousLargest
	smallest := minInt(value, minInt(extendSmallest, extendLargest))
	largest := maxInt(value, maxInt(extendSmallest, extendLargest))
	smallestMemo[index], largestMemo[index] = smallest, largest
	computed[index] = true
	return smallest, largest
}
```

**Time:** O(n). **Space:** O(n).

## 3. Build a table

Keep two arrays. A negative value can turn yesterday’s smallest product into today’s largest. Replace recursive calls with already-filled entries.

[Open 03-tabulation.go](03-tabulation.go) · [Trace this version](TRACE.md#tabulated)

```go
package main

func solveTabulated(nums []int) int {
	smallest := make([]int, len(nums))
	largest := make([]int, len(nums))
	smallest[0], largest[0] = nums[0], nums[0]
	answer := nums[0]
	for index := 1; index < len(nums); index++ {
		value := nums[index]
		extendSmallest := value * smallest[index-1]
		extendLargest := value * largest[index-1]
		smallest[index] = minInt(value, minInt(extendSmallest, extendLargest))
		largest[index] = maxInt(value, maxInt(extendSmallest, extendLargest))
		answer = maxInt(answer, largest[index])
	}
	return answer
}
```

**Time:** O(n). **Space:** O(n).

## 4. Reduce space or use a simpler alternative

This follows the official nonempty-array and product-range constraints. Zero naturally restarts both extremes; retaining only the maximum would lose the path to 24.

[Open 04-optimized.go](04-optimized.go) · [Trace this version](TRACE.md#optimized)

```go
package main

func solveOptimized(nums []int) int {
	previousSmallest, previousLargest := nums[0], nums[0]
	answer := nums[0]
	for _, value := range nums[1:] {
		extendSmallest := value * previousSmallest
		extendLargest := value * previousLargest
		currentSmallest := minInt(value, minInt(extendSmallest, extendLargest))
		currentLargest := maxInt(value, maxInt(extendSmallest, extendLargest))
		answer = maxInt(answer, currentLargest)
		previousSmallest = currentSmallest
		previousLargest = currentLargest
	}
	return answer
}
```

**Time:** O(n). **Space:** O(1).

## Small helpers used above

These are plain helpers for comparison or problem-specific preparation. Recursive and memoized versions have their own recurrence functions.

[helpers.go](helpers.go)

```go
package main

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}
func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
```

## Why the recurrence works

A product ending here either starts here or extends the previous smallest or largest product. Both extremes matter because multiplying by a negative number reverses their order. The recursive helper returns two ordinary integers. Memoization stores two slices and a computed flag; tabulation uses two arrays; the final version keeps only the previous pair.

## Compare the versions

| Version | Time | Space, including recursion |
| --- | --- | --- |
| Recursive | O(n^2) | O(n) stack |
| Memo | O(n) | O(n) |
| Tabulated | O(n) | O(n) |
| Optimized | O(n) | O(1) |

Unless stated otherwise, n is input length; m/n are the two string or grid dimensions. Other symbols are defined in the problem-specific notes below. Space excludes input; output is called out when it dominates. Big-integer bounds count arithmetic operations/cells; their bit length adds cost.

## Edge cases and implementation notes

This follows the official nonempty-array and product-range constraints. Zero naturally restarts both extremes; retaining only the maximum would lose the path to 24.

Use inputs within the [official statement](https://leetcode.com/problems/maximum-product-subarray/) unless an extension is described here. All versions preserve input. String indexing uses bytes for the stated ASCII constraints. The small recursive demo is for learning; check its complexity before trying large inputs.

## Run, trace, then rewrite

From this `solution/` directory:

```sh
go run .
go test ./...
go vet ./...
```

Use `go run .` to include the numbered source files and helpers. Read the [trace](TRACE.md), cover the code, and rebuild each version yourself. When adapting to LeetCode, rename the chosen `solve...` entry point to the required signature and include its helper functions/imports. Do not paste multiple `package main` lines into one file.

The [tests](main_test.go) compare every version with expected answers and check input preservation. `bash verify.sh` from the [DP directory](../../README.md) verifies all 56 modules. Go 1.20 or later is supported; only standard-library packages are used.

**Explain aloud:** Why can the smallest previous product produce the largest next product? Then state the base case, dependency order, and time/space cost. Record your own attempt in [NOTES.md](../../NOTES.md).
