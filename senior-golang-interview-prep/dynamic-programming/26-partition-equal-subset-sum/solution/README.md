# Q26. 416. Partition Equal Subset Sum — simple progression

[Question](../README.md) · [All solutions](../../SOLUTIONS.md) · [Step-by-step trace](TRACE.md) · [Tests](main_test.go)

Decide whether all positive numbers can be split into two subsets with equal sum.

Read and write one version at a time: **recursion → memoization → tabulation → optimization**. The numbered files are separate implementations. `main.go` only runs the same example through them.

## Understand the state first

| State | Meaning |
| --- | --- |
| What to remember | possible(index,left): can remaining items make left? |
| Choice / recurrence | Skip the item, or take it and advance the index |
| Base case | left=0 succeeds; exhausted items fail |

## Small example

```go
solveRecursive([]int{1,2,3}) // true
```

| Items processed for [1,2,3], target 3 | Reachable sums ≤3 |
| --- | --- |
| None | {0} |
| 1 | {0,1} |
| 2 | {0,1,2,3} |
| 3 | Target remains reachable |

Use the [execution trace](TRACE.md) to follow this module’s actual demo input through each version. The table above explains the central recurrence.

## 1. Simple recursion

Start with the base case, then write the choices from the state table. Do not add a cache yet. Follow a single branch to its base case before tracing the other branches.

[Open 01-recursion.go](01-recursion.go) · [Trace this version](TRACE.md#recursive)

```go
package main

func solveRecursive(nums []int) bool {
	target := half(nums)
	if target < 0 {
		return false
	}
	return recurse(nums, 0, target)
}

func recurse(nums []int, index, left int) bool {
	if left == 0 {
		return true
	}
	if index == len(nums) {
		return false
	}
	answer := recurse(nums, index+1, left) || (nums[index] <= left && recurse(nums, index+1, left-nums[index]))
	return answer
}
```

**Time:** O(2^n). **Space:** O(n) stack.

## 2. Add memoization

Keep the same recursive choices. Before solving a state, check its saved answer; after solving it, store the result. The map’s comma-ok lookup checks whether a state was stored, so cached zero or false answers are reused too.

[Open 02-memoization.go](02-memoization.go) · [Trace this version](TRACE.md#memo)

```go
package main

func solveMemo(nums []int) bool {
	target := half(nums)
	if target < 0 {
		return false
	}
	memo := make(map[[2]int]bool)
	return memoHelper(nums, 0, target, memo)
}

func memoHelper(nums []int, index, left int, memo map[[2]int]bool) bool {
	if left == 0 {
		return true
	}
	if index == len(nums) {
		return false
	}
	key := [2]int{index, left}
	if answer, ok := memo[key]; ok {
		return answer
	}
	answer := memoHelper(nums, index+1, left, memo) || (nums[index] <= left && memoHelper(nums, index+1, left-nums[index], memo))
	memo[key] = answer
	return answer
}
```

**Time:** O(n*T). **Space:** O(n*T+n).

## 3. Build a table

Reject odd total, then target half the sum. In the 1D version, amounts descend to prevent reusing an item. Replace recursive calls with already-filled entries.

[Open 03-tabulation.go](03-tabulation.go) · [Trace this version](TRACE.md#tabulated)

```go
package main

func solveTabulated(nums []int) bool {
	target := half(nums)
	if target < 0 {
		return false
	}
	dp := make([][]bool, len(nums)+1)
	for index := range dp {
		dp[index] = make([]bool, target+1)
		dp[index][0] = true
	}
	for index, value := range nums {
		for a := 1; a <= target; a++ {
			dp[index+1][a] = dp[index][a] || (a >= value && dp[index][a-value])
		}
	}
	return dp[len(nums)][target]
}
```

**Time:** O(n*T). **Space:** O(n*T).

## 4. Reduce space or use a simpler alternative

T is half the total. The [2,2,3,5] test exposes incorrect reuse: target 6 must not be formed by repeatedly taking a single 2 or 3. Cached false states are distinguished from missing states.

[Open 04-optimized.go](04-optimized.go) · [Trace this version](TRACE.md#optimized)

```go
package main

func solveOptimized(nums []int) bool {
	target := half(nums)
	if target < 0 {
		return false
	}
	dp := make([]bool, target+1)
	dp[0] = true
	for _, value := range nums {
		for a := target; a >= value; a-- {
			dp[a] = dp[a] || dp[a-value]
		}
	}
	return dp[target]
}
```

**Time:** O(n*T). **Space:** O(T).

## Small helpers used above

These are plain helpers for comparison or problem-specific preparation. Recursive and memoized versions have their own recurrence functions.

[helpers.go](helpers.go)

```go
package main

func half(nums []int) int {
	s := 0
	for _, value := range nums {
		s += value
	}
	if s%2 != 0 {
		return -1
	}
	return s / 2
}
```

## Why the recurrence works

A partition exists exactly when some subset totals half the overall sum; an odd sum fails immediately. State (i,left) decides whether items from i onward can form the remaining target. Both take and skip advance i because each item may be used once. In the compressed table, amounts descend so dp[a-x] still belongs to the previous item layer.

## Compare the versions

| Version | Time | Space, including recursion |
| --- | --- | --- |
| Recursive | O(2^n) | O(n) stack |
| Memo | O(n*T) | O(n*T+n) |
| Tabulated | O(n*T) | O(n*T) |
| Optimized | O(n*T) | O(T) |

Unless stated otherwise, n is input length; m/n are the two string or grid dimensions. Other symbols are defined in the problem-specific notes below. Space excludes input; output is called out when it dominates. Big-integer bounds count arithmetic operations/cells; their bit length adds cost.

## Edge cases and implementation notes

T is half the total. The [2,2,3,5] test exposes incorrect reuse: target 6 must not be formed by repeatedly taking a single 2 or 3. Cached false states are distinguished from missing states.

Use inputs within the [official statement](https://leetcode.com/problems/partition-equal-subset-sum/) unless an extension is described here. All versions preserve input. String indexing uses bytes for the stated ASCII constraints. The small recursive demo is for learning; check its complexity before trying large inputs.

## Run, trace, then rewrite

From this `solution/` directory:

```sh
go run .
go test ./...
go vet ./...
```

Use `go run .` to include the numbered source files and helpers. Read the [trace](TRACE.md), cover the code, and rebuild each version yourself. When adapting to LeetCode, rename the chosen `solve...` entry point to the required signature and include its helper functions/imports. Do not paste multiple `package main` lines into one file.

The [tests](main_test.go) compare every version with expected answers and check input preservation. `bash verify.sh` from the [DP directory](../../README.md) verifies all 56 modules. Go 1.20 or later is supported; only standard-library packages are used.

**Explain aloud:** Why does an ascending 1D loop accidentally reuse an item? Then state the base case, dependency order, and time/space cost. Record your own attempt in [NOTES.md](../../NOTES.md).
