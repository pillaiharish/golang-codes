# Q10. 198. House Robber — simple progression

[Question](../README.md) · [All solutions](../../SOLUTIONS.md) · [Step-by-step trace](TRACE.md) · [Tests](main_test.go)

Maximize the sum of nonadjacent house values on a line.

Read and write one version at a time: **recursion → memoization → tabulation → optimization**. The numbered files are separate implementations. `main.go` only runs the same example through them.

## Understand the state first

| State | Meaning |
| --- | --- |
| What to remember | best(count): maximum money from the first count houses |
| Choice / recurrence | max(best(count-1), nums[count-1]+best(count-2)) |
| Base case | No houses gives 0; one house gives nums[0] |

## Small example

```go
solveRecursive([]int{3,2,5,10,7}) // 15
```

| Processed value | Skip | Take | Prefix best |
| --- | --- | --- | --- |
| 3 | 0 | 3 | 3 |
| 2 | 3 | 2 | 3 |
| 5 | 3 | 3+5 | 8 |
| 10 | 8 | 3+10 | 13 |
| 7 | 13 | 8+7 | 15 |

Use the [execution trace](TRACE.md) to follow this module’s actual demo input through each version. The table above explains the central recurrence.

## 1. Simple recursion

Start with the base case, then write the choices from the state table. Do not add a cache yet. Follow a single branch to its base case before tracing the other branches.

[Open 01-recursion.go](01-recursion.go) · [Trace this version](TRACE.md#recursive)

```go
package main

func solveRecursive(nums []int) int { return robRecursive(nums, len(nums)) }

func robRecursive(nums []int, count int) int {
	if count == 0 {
		return 0
	}
	if count == 1 {
		return nums[0]
	}
	skip := robRecursive(nums, count-1)
	take := nums[count-1] + robRecursive(nums, count-2)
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
	memo := make([]int, len(nums)+1)
	for index := range memo {
		memo[index] = -1
	}
	return robMemoHelper(nums, len(nums), memo)
}

func robMemoHelper(nums []int, count int, memo []int) int {
	if count == 0 {
		return 0
	}
	if count == 1 {
		return nums[0]
	}
	if memo[count] != -1 {
		return memo[count]
	}
	skip := robMemoHelper(nums, count-1, memo)
	take := nums[count-1] + robMemoHelper(nums, count-2, memo)
	memo[count] = maxInt(skip, take)
	return memo[count]
}
```

**Time:** O(n). **Space:** O(n).

## 3. Build a table

Use prefix counts throughout: skip the last house, or take it and use the prefix two houses back. Replace recursive calls with already-filled entries.

[Open 03-tabulation.go](03-tabulation.go) · [Trace this version](TRACE.md#tabulated)

```go
package main

func solveTabulated(nums []int) int {
	if len(nums) == 0 {
		return 0
	}
	dp := make([]int, len(nums)+1)
	dp[0], dp[1] = 0, nums[0]
	for count := 2; count <= len(nums); count++ {
		skip := dp[count-1]
		take := nums[count-1] + dp[count-2]
		dp[count] = maxInt(skip, take)
	}
	return dp[len(nums)]
}
```

**Time:** O(n). **Space:** O(n).

## 4. Reduce space or use a simpler alternative

Keep the best answers for the previous two prefixes. An empty input returns zero as a convenient extension; house values are nonnegative.

[Open 04-optimized.go](04-optimized.go) · [Trace this version](TRACE.md#optimized)

```go
package main

func solveOptimized(nums []int) int {
	prev2, prev1 := 0, 0
	for _, money := range nums {
		skip := prev1
		take := money + prev2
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

Use count as a prefix length. Skipping the last house leaves count-1 houses. Taking it earns nums[count-1] and leaves count-2 houses. These are the only choices, and they never select adjacent houses. Every version now uses this prefix recurrence.

## Compare the versions

| Version | Time | Space, including recursion |
| --- | --- | --- |
| Recursive | O(2^n) | O(n) stack |
| Memo | O(n) | O(n) |
| Tabulated | O(n) | O(n) |
| Optimized | O(n) | O(1) |

Unless stated otherwise, n is input length; m/n are the two string or grid dimensions. Other symbols are defined in the problem-specific notes below. Space excludes input; output is called out when it dominates. Big-integer bounds count arithmetic operations/cells; their bit length adds cost.

## Edge cases and implementation notes

Keep the best answers for the previous two prefixes. An empty input returns zero as a convenient extension; house values are nonnegative.

Use inputs within the [official statement](https://leetcode.com/problems/house-robber/) unless an extension is described here. All versions preserve input. String indexing uses bytes for the stated ASCII constraints. The small recursive demo is for learning; check its complexity before trying large inputs.

## Run, trace, then rewrite

From this `solution/` directory:

```sh
go run .
go test ./...
go vet ./...
```

Use `go run .` to include the numbered source files and helpers. Read the [trace](TRACE.md), cover the code, and rebuild each version yourself. When adapting to LeetCode, rename the chosen `solve...` entry point to the required signature and include its helper functions/imports. Do not paste multiple `package main` lines into one file.

The [tests](main_test.go) compare every version with expected answers and check input preservation. `bash verify.sh` from the [DP directory](../../README.md) verifies all 56 modules. Go 1.20 or later is supported; only standard-library packages are used.

**Explain aloud:** What does choosing the current house forbid? Then state the base case, dependency order, and time/space cost. Record your own attempt in [NOTES.md](../../NOTES.md).
