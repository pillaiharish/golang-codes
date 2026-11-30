# Q11. 213. House Robber II — simple progression

[Question](../README.md) · [All solutions](../../SOLUTIONS.md) · [Step-by-step trace](TRACE.md) · [Tests](main_test.go)

Maximize nonadjacent house values when the first and last houses are also neighbors.

Read and write one version at a time: **recursion → memoization → tabulation → optimization**. The numbered files are separate implementations. `main.go` only runs the same example through them.

## Understand the state first

| State | Meaning |
| --- | --- |
| What to remember | best(index,end): maximum money in the remaining linear range |
| Choice / recurrence | max(skip current house, take it and skip its neighbor) |
| Base case | Past the range gives 0; handle a single circular house separately |

## Small example

```go
solveRecursive([]int{4,1,2,7}) // 8
```

| Input [4,1,2,7] | Linear slice | Best |
| --- | --- | --- |
| Exclude last | [4,1,2] | 6 |
| Exclude first | [1,2,7] | 8 |
| Circular answer | max(6,8) | 8 |

Use the [execution trace](TRACE.md) to follow this module’s actual demo input through each version. The table above explains the central recurrence.

## 1. Simple recursion

Start with the base case, then write the choices from the state table. Do not add a cache yet. Follow a single branch to its base case before tracing the other branches.

[Open 01-recursion.go](01-recursion.go) · [Trace this version](TRACE.md#recursive)

```go
package main

func solveRecursive(nums []int) int {
	n := len(nums)
	if n == 0 {
		return 0
	}
	if n == 1 {
		return nums[0]
	}
	withoutLast := robRangeRecursive(nums, 0, n-1)
	withoutFirst := robRangeRecursive(nums, 1, n)
	return maxInt(withoutLast, withoutFirst)
}

func robRangeRecursive(nums []int, index, end int) int {
	if index >= end {
		return 0
	}
	skip := robRangeRecursive(nums, index+1, end)
	take := nums[index] + robRangeRecursive(nums, index+2, end)
	return maxInt(skip, take)
}
```

**Time:** O(2^n). **Space:** O(n) stack.

## 2. Add memoization

Keep the same recursive choices. Before solving a state, check its saved answer; after solving it, store the result. The memo starts at `-1`; valid stored answers here are nonnegative, so zero remains a valid cached answer.

[Open 02-memoization.go](02-memoization.go) · [Trace this version](TRACE.md#memo)

```go
package main

func solveMemo(nums []int) int {
	n := len(nums)
	if n == 0 {
		return 0
	}
	if n == 1 {
		return nums[0]
	}
	withoutLast := robRangeMemo(nums, 0, n-1)
	withoutFirst := robRangeMemo(nums, 1, n)
	return maxInt(withoutLast, withoutFirst)
}

func robRangeMemo(nums []int, start, end int) int {
	memo := make([]int, len(nums))
	for index := range memo {
		memo[index] = -1
	}
	return robRangeMemoHelper(nums, start, end, memo)
}

func robRangeMemoHelper(nums []int, index, end int, memo []int) int {
	if index >= end {
		return 0
	}
	if memo[index] != -1 {
		return memo[index]
	}
	skip := robRangeMemoHelper(nums, index+1, end, memo)
	take := nums[index] + robRangeMemoHelper(nums, index+2, end, memo)
	memo[index] = maxInt(skip, take)
	return memo[index]
}
```

**Time:** O(n). **Space:** O(n).

## 3. Build a table

Solve two ranges: exclude the last house, then exclude the first. Take the larger result. Replace recursive calls with already-filled entries.

[Open 03-tabulation.go](03-tabulation.go) · [Trace this version](TRACE.md#tabulated)

```go
package main

func solveTabulated(nums []int) int {
	n := len(nums)
	if n == 0 {
		return 0
	}
	if n == 1 {
		return nums[0]
	}
	withoutLast := robRangeTabulated(nums, 0, n-1)
	withoutFirst := robRangeTabulated(nums, 1, n)
	return maxInt(withoutLast, withoutFirst)
}

func robRangeTabulated(nums []int, start, end int) int {
	count := end - start
	dp := make([]int, count+1)
	if count == 0 {
		return 0
	}
	dp[1] = nums[start]
	for used := 2; used <= count; used++ {
		skip := dp[used-1]
		take := nums[start+used-1] + dp[used-2]
		dp[used] = maxInt(skip, take)
	}
	return dp[count]
}
```

**Time:** O(n). **Space:** O(n).

## 4. Reduce space or use a simpler alternative

Only the previous two range-prefix answers are needed. The input slice is read without copying or mutation; index/end define each range explicitly.

[Open 04-optimized.go](04-optimized.go) · [Trace this version](TRACE.md#optimized)

```go
package main

func solveOptimized(nums []int) int {
	n := len(nums)
	if n == 0 {
		return 0
	}
	if n == 1 {
		return nums[0]
	}
	withoutLast := robRangeOptimized(nums, 0, n-1)
	withoutFirst := robRangeOptimized(nums, 1, n)
	return maxInt(withoutLast, withoutFirst)
}

func robRangeOptimized(nums []int, start, end int) int {
	prev2, prev1 := 0, 0
	for index := start; index < end; index++ {
		skip := prev1
		take := nums[index] + prev2
		current := maxInt(skip, take)
		prev2 = prev1
		prev1 = current
	}
	return prev1
}
```

**Time:** O(n). **Space:** O(1).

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

A circular selection cannot contain both endpoints. Solve the linear range [0,n-1), then [1,n), and take the larger answer. The single-house case must be handled first. Each range has its own memo or table; there is no function-parameter dispatcher.

## Compare the versions

| Version | Time | Space, including recursion |
| --- | --- | --- |
| Recursive | O(2^n) | O(n) stack |
| Memo | O(n) | O(n) |
| Tabulated | O(n) | O(n) |
| Optimized | O(n) | O(1) |

Unless stated otherwise, n is input length; m/n are the two string or grid dimensions. Other symbols are defined in the problem-specific notes below. Space excludes input; output is called out when it dominates. Big-integer bounds count arithmetic operations/cells; their bit length adds cost.

## Edge cases and implementation notes

Only the previous two range-prefix answers are needed. The input slice is read without copying or mutation; index/end define each range explicitly.

Use inputs within the [official statement](https://leetcode.com/problems/house-robber-ii/) unless an extension is described here. All versions preserve input. String indexing uses bytes for the stated ASCII constraints. The small recursive demo is for learning; check its complexity before trying large inputs.

## Run, trace, then rewrite

From this `solution/` directory:

```sh
go run .
go test ./...
go vet ./...
```

Use `go run .` to include the numbered source files and helpers. Read the [trace](TRACE.md), cover the code, and rebuild each version yourself. When adapting to LeetCode, rename the chosen `solve...` entry point to the required signature and include its helper functions/imports. Do not paste multiple `package main` lines into one file.

The [tests](main_test.go) compare every version with expected answers and check input preservation. `bash verify.sh` from the [DP directory](../../README.md) verifies all 56 modules. Go 1.20 or later is supported; only standard-library packages are used.

**Explain aloud:** Why must the one-house case be handled before slicing? Then state the base case, dependency order, and time/space cost. Record your own attempt in [NOTES.md](../../NOTES.md).
