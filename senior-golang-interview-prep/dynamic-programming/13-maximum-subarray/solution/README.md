# Q13. 53. Maximum Subarray — simple progression

[Question](../README.md) · [All solutions](../../SOLUTIONS.md) · [Step-by-step trace](TRACE.md) · [Tests](main_test.go)

Find the maximum sum of a nonempty contiguous subarray.

Read and write one version at a time: **recursion → memoization → tabulation → optimization**. The numbered files are separate implementations. `main.go` only runs the same example through them.

## Understand the state first

| State | Meaning |
| --- | --- |
| What to remember | ending(index): best nonempty subarray ending exactly here |
| Choice / recurrence | max(nums[index], nums[index]+ending(index-1)) |
| Base case | ending(0)=nums[0] |

## Small example

```go
solveRecursive([]int{-4,-2,-7}) // -2
```

| Value | Best ending here | Best anywhere |
| --- | --- | --- |
| -4 | -4 | -4 |
| -2 | max(-2,-6)=-2 | -2 |
| -7 | max(-7,-9)=-7 | -2 |

Use the [execution trace](TRACE.md) to follow this module’s actual demo input through each version. The table above explains the central recurrence.

## 1. Simple recursion

Start with the base case, then write the choices from the state table. Do not add a cache yet. Follow a single branch to its base case before tracing the other branches.

[Open 01-recursion.go](01-recursion.go) · [Trace this version](TRACE.md#recursive)

```go
package main

func solveRecursive(nums []int) int {
	best := nums[0]
	for index := range nums {
		best = maxInt(best, recurse(nums, index))
	}
	return best
}

func recurse(nums []int, index int) int {
	if index == 0 {
		return nums[0]
	}
	answer := maxInt(nums[index], recurse(nums, index-1)+nums[index])
	return answer
}
```

**Time:** O(n^2). **Space:** O(n) stack.

## 2. Add memoization

Keep the same recursive choices. Before solving a state, check its saved answer; after solving it, store the result. The map’s comma-ok lookup checks whether a state was stored, so cached zero or false answers are reused too.

[Open 02-memoization.go](02-memoization.go) · [Trace this version](TRACE.md#memo)

```go
package main

func solveMemo(nums []int) int {
	memo := make(map[int]int)
	best := nums[0]
	for index := range nums {
		best = maxInt(best, memoHelper(nums, index, memo))
	}
	return best
}

func memoHelper(nums []int, index int, memo map[int]int) int {
	if index == 0 {
		return nums[0]
	}
	if answer, ok := memo[index]; ok {
		return answer
	}
	answer := maxInt(nums[index], memoHelper(nums, index-1, memo)+nums[index])
	memo[index] = answer
	return answer
}
```

**Time:** O(n). **Space:** O(n).

## 3. Build a table

Fill endpoints from left to right, keeping a separate maximum across endpoints. Replace recursive calls with already-filled entries.

[Open 03-tabulation.go](03-tabulation.go) · [Trace this version](TRACE.md#tabulated)

```go
package main

func solveTabulated(nums []int) int {
	dp := make([]int, len(nums))
	dp[0] = nums[0]
	best := dp[0]
	for index := 1; index < len(nums); index++ {
		dp[index] = maxInt(nums[index], dp[index-1]+nums[index])
		best = maxInt(best, dp[index])
	}
	return best
}
```

**Time:** O(n). **Space:** O(n).

## 4. Reduce space or use a simpler alternative

Kadane’s algorithm is the rolling-state form. The input must be nonempty, as required by the problem.

[Open 04-optimized.go](04-optimized.go) · [Trace this version](TRACE.md#optimized)

```go
package main

func solveOptimized(nums []int) int {
	ending, best := nums[0], nums[0]
	for _, value := range nums[1:] {
		ending = maxInt(value, ending+value)
		best = maxInt(best, ending)
	}
	return best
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

ending(i) is the best nonempty subarray that ends exactly at i. Such a subarray either starts at i or extends one ending at i-1. A separate maximum across endpoints is the answer. The uncached recursive version recomputes prefixes while querying each endpoint, giving quadratic rather than exponential work. Initialize from the first element because an empty zero-sum subarray is not allowed.

## Compare the versions

| Version | Time | Space, including recursion |
| --- | --- | --- |
| Recursive | O(n^2) | O(n) stack |
| Memo | O(n) | O(n) |
| Tabulated | O(n) | O(n) |
| Optimized | O(n) | O(1) |

Unless stated otherwise, n is input length; m/n are the two string or grid dimensions. Other symbols are defined in the problem-specific notes below. Space excludes input; output is called out when it dominates. Big-integer bounds count arithmetic operations/cells; their bit length adds cost.

## Edge cases and implementation notes

Kadane’s algorithm is the rolling-state form. The input must be nonempty, as required by the problem.

Use inputs within the [official statement](https://leetcode.com/problems/maximum-subarray/) unless an extension is described here. All versions preserve input. String indexing uses bytes for the stated ASCII constraints. The small recursive demo is for learning; check its complexity before trying large inputs.

## Run, trace, then rewrite

From this `solution/` directory:

```sh
go run .
go test ./...
go vet ./...
```

Use `go run .` to include the numbered source files and helpers. Read the [trace](TRACE.md), cover the code, and rebuild each version yourself. When adapting to LeetCode, rename the chosen `solve...` entry point to the required signature and include its helper functions/imports. Do not paste multiple `package main` lines into one file.

The [tests](main_test.go) compare every version with expected answers and check input preservation. `bash verify.sh` from the [DP directory](../../README.md) verifies all 56 modules. Go 1.20 or later is supported; only standard-library packages are used.

**Explain aloud:** Why does initializing the best answer to zero fail here? Then state the base case, dependency order, and time/space cost. Record your own attempt in [NOTES.md](../../NOTES.md).
