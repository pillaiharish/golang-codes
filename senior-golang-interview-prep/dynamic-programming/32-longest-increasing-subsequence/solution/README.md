# Q32. 300. Longest Increasing Subsequence — simple progression

[Question](../README.md) · [All solutions](../../SOLUTIONS.md) · [Step-by-step trace](TRACE.md) · [Tests](main_test.go)

Return the length of a strictly increasing subsequence.

Read and write one version at a time: **recursion → memoization → tabulation → optimization**. The numbered files are separate implementations. `main.go` only runs the same example through them.

## Understand the state first

| State | Meaning |
| --- | --- |
| What to remember | ending(index): LIS length ending exactly at this element |
| Choice / recurrence | 1 + best ending(previous), over smaller previous values |
| Base case | Each element alone has length 1; empty input returns 0 |

## Small example

```go
solveRecursive([]int{3,1,2,5}) // 3
```

| Value in [3,1,2,5] | tails after update |
| --- | --- |
| 3 | [3] |
| 1 | [1] |
| 2 | [1,2] |
| 5 | [1,2,5] |

Use the [execution trace](TRACE.md) to follow this module’s actual demo input through each version. The table above explains the central recurrence.

## 1. Simple recursion

Start with the base case, then write the choices from the state table. Do not add a cache yet. Follow a single branch to its base case before tracing the other branches.

[Open 01-recursion.go](01-recursion.go) · [Trace this version](TRACE.md#recursive)

```go
package main

func solveRecursive(nums []int) int {
	answer := 0
	for index := range nums {
		answer = maxInt(answer, lisEndingRecursive(nums, index))
	}
	return answer
}

func lisEndingRecursive(nums []int, index int) int {
	longest := 1
	for previous := 0; previous < index; previous++ {
		if nums[previous] < nums[index] {
			candidate := 1 + lisEndingRecursive(nums, previous)
			longest = maxInt(longest, candidate)
		}
	}
	return longest
}
```

**Time:** O(2^n). **Space:** O(n) stack.

## 2. Add memoization

Keep the same recursive choices. Before solving a state, check its saved answer; after solving it, store the result. Zero marks an uncomputed non-base state here because every non-base answer is positive. Base cases return before the cache lookup.

[Open 02-memoization.go](02-memoization.go) · [Trace this version](TRACE.md#memo)

```go
package main

func solveMemo(nums []int) int {
	memo := make([]int, len(nums))
	answer := 0
	for index := range nums {
		answer = maxInt(answer, lisEndingMemo(nums, index, memo))
	}
	return answer
}

func lisEndingMemo(nums []int, index int, memo []int) int {
	if memo[index] != 0 {
		return memo[index]
	}
	longest := 1
	for previous := 0; previous < index; previous++ {
		if nums[previous] < nums[index] {
			candidate := 1 + lisEndingMemo(nums, previous, memo)
			longest = maxInt(longest, candidate)
		}
	}
	memo[index] = longest
	return memo[index]
}
```

**Time:** O(n^2). **Space:** O(n) memo + stack.

## 3. Build a table

Scan endpoints left to right; check all smaller earlier values. Take the maximum endpoint length. Replace recursive calls with already-filled entries.

[Open 03-tabulation.go](03-tabulation.go) · [Trace this version](TRACE.md#tabulated)

```go
package main

func solveTabulated(nums []int) int {
	dp := make([]int, len(nums))
	best := 0
	for index, value := range nums {
		dp[index] = 1
		for otherIndex := 0; otherIndex < index; otherIndex++ {
			if nums[otherIndex] < value {
				dp[index] = maxInt(dp[index], dp[otherIndex]+1)
			}
		}
		best = maxInt(best, dp[index])
	}
	return best
}
```

**Time:** O(n^2). **Space:** O(n).

## 4. Reduce space or use a simpler alternative

The tails array gives a length but is not necessarily an actual subsequence. Reconstruction needs predecessor indices. The empty array is supported as an extension.

[Open 04-optimized.go](04-optimized.go) · [Trace this version](TRACE.md#optimized)

```go
package main

import "sort"

func solveOptimized(nums []int) int {
	tails := make([]int, 0, len(nums))
	for _, value := range nums {
		index := sort.SearchInts(tails, value)
		if index == len(tails) {
			tails = append(tails, value)
		} else {
			tails[index] = value
		}
	}
	return len(tails)
}
```

**Time:** O(n log n). **Space:** O(n).

## Small helpers used above

These are plain helpers for comparison or problem-specific preparation. Recursive and memoized versions have their own recurrence functions.

[helpers.go](helpers.go)

```go
package main

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
```

## Why the recurrence works

Consider the last element of an increasing subsequence. Every earlier smaller element can precede it, so try extending the best subsequence ending there. The same endpoint state is used in recursion, memoization and quadratic tabulation. The final tails algorithm is a separate faster formulation.

## Compare the versions

| Version | Time | Space, including recursion |
| --- | --- | --- |
| Recursive | O(2^n) | O(n) stack |
| Memo | O(n^2) | O(n) memo + stack |
| Tabulated | O(n^2) | O(n) |
| Optimized | O(n log n) | O(n) |

Unless stated otherwise, n is input length; m/n are the two string or grid dimensions. Other symbols are defined in the problem-specific notes below. Space excludes input; output is called out when it dominates. Big-integer bounds count arithmetic operations/cells; their bit length adds cost.

## Edge cases and implementation notes

The tails array gives a length but is not necessarily an actual subsequence. Reconstruction needs predecessor indices. The empty array is supported as an extension.

Use inputs within the [official statement](https://leetcode.com/problems/longest-increasing-subsequence/) unless an extension is described here. All versions preserve input. String indexing uses bytes for the stated ASCII constraints. The small recursive demo is for learning; check its complexity before trying large inputs.

## Run, trace, then rewrite

From this `solution/` directory:

```sh
go run .
go test ./...
go vet ./...
```

Use `go run .` to include the numbered source files and helpers. Read the [trace](TRACE.md), cover the code, and rebuild each version yourself. When adapting to LeetCode, rename the chosen `solve...` entry point to the required signature and include its helper functions/imports. Do not paste multiple `package main` lines into one file.

The [tests](main_test.go) compare every version with expected answers and check input preservation. `bash verify.sh` from the [DP directory](../../README.md) verifies all 56 modules. Go 1.20 or later is supported; only standard-library packages are used.

**Explain aloud:** What changes if the sequence may be nondecreasing? Then state the base case, dependency order, and time/space cost. Record your own attempt in [NOTES.md](../../NOTES.md).
