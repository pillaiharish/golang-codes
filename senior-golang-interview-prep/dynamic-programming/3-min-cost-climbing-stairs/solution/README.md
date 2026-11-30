# Q3. 746. Min Cost Climbing Stairs — simple progression

[Question](../README.md) · [All solutions](../../SOLUTIONS.md) · [Step-by-step trace](TRACE.md) · [Tests](main_test.go)

Find the minimum cost to reach the position after the last stair; you may start at index zero or one.

Read and write one version at a time: **recursion → memoization → tabulation → optimization**. The numbered files are separate implementations. `main.go` only runs the same example through them.

## Understand the state first

| State | Meaning |
| --- | --- |
| What to remember | best(step): minimum cost to arrive at step |
| Choice / recurrence | min(best(step-1)+cost[step-1], best(step-2)+cost[step-2]) |
| Base case | best(0)=best(1)=0: either starting position is free |

## Small example

```go
solveRecursive([]int{4,7,2}) // 6
```

| Position | Candidate costs | Best |
| --- | --- | --- |
| 0, 1 | Starting positions | 0 |
| 2 | 0+7, 0+4 | 4 |
| 3 | 4+2, 0+7 | 6 |

Use the [execution trace](TRACE.md) to follow this module’s actual demo input through each version. The table above explains the central recurrence.

## 1. Simple recursion

Start with the base case, then write the choices from the state table. Do not add a cache yet. Follow a single branch to its base case before tracing the other branches.

[Open 01-recursion.go](01-recursion.go) · [Trace this version](TRACE.md#recursive)

```go
package main

func solveRecursive(cost []int) int {
	return climbRecursive(cost, len(cost))
}

func climbRecursive(cost []int, step int) int {
	if step <= 1 {
		return 0
	}
	fromPrevious := climbRecursive(cost, step-1) + cost[step-1]
	fromTwoBack := climbRecursive(cost, step-2) + cost[step-2]
	return minInt(fromPrevious, fromTwoBack)
}
```

**Time:** O(2^n). **Space:** O(n) stack.

## 2. Add memoization

Keep the same recursive choices. Before solving a state, check its saved answer; after solving it, store the result. The memo starts at `-1`; valid stored answers here are nonnegative, so zero remains a valid cached answer.

[Open 02-memoization.go](02-memoization.go) · [Trace this version](TRACE.md#memo)

```go
package main

func solveMemo(cost []int) int {
	memo := make([]int, len(cost)+1)
	for index := range memo {
		memo[index] = -1
	}
	return climbMemoHelper(cost, len(cost), memo)
}

func climbMemoHelper(cost []int, step int, memo []int) int {
	if step <= 1 {
		return 0
	}
	if memo[step] != -1 {
		return memo[step]
	}
	fromPrevious := climbMemoHelper(cost, step-1, memo) + cost[step-1]
	fromTwoBack := climbMemoHelper(cost, step-2, memo) + cost[step-2]
	memo[step] = minInt(fromPrevious, fromTwoBack)
	return memo[step]
}
```

**Time:** O(n). **Space:** O(n).

## 3. Build a table

Fill step 2 through len(cost); the final position is above the last paid step. Replace recursive calls with already-filled entries.

[Open 03-tabulation.go](03-tabulation.go) · [Trace this version](TRACE.md#tabulated)

```go
package main

func solveTabulated(cost []int) int {
	dp := make([]int, len(cost)+1)
	// Reaching either starting position is free.
	dp[0], dp[1] = 0, 0
	for step := 2; step <= len(cost); step++ {
		fromPrevious := dp[step-1] + cost[step-1]
		fromTwoBack := dp[step-2] + cost[step-2]
		dp[step] = minInt(fromPrevious, fromTwoBack)
	}
	return dp[len(cost)]
}
```

**Time:** O(n). **Space:** O(n).

## 4. Reduce space or use a simpler alternative

Keep the best costs for the previous two positions. Compute the current minimum before moving prev2 and prev1 forward; the input is unchanged.

[Open 04-optimized.go](04-optimized.go) · [Trace this version](TRACE.md#optimized)

```go
package main

func solveOptimized(cost []int) int {
	prev2, prev1 := 0, 0
	for step := 2; step <= len(cost); step++ {
		fromPrevious := prev1 + cost[step-1]
		fromTwoBack := prev2 + cost[step-2]
		current := minInt(fromPrevious, fromTwoBack)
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

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}
```

## Why the recurrence works

State i is the cheapest cost to arrive at position i, before paying any cost there. You can start at positions 0 or 1 for free. To reach i, pay either the preceding step’s cost after reaching i-1 or the cost two steps back after reaching i-2. These are the only legal final moves. The answer is position len(cost), above the last paid step.

## Compare the versions

| Version | Time | Space, including recursion |
| --- | --- | --- |
| Recursive | O(2^n) | O(n) stack |
| Memo | O(n) | O(n) |
| Tabulated | O(n) | O(n) |
| Optimized | O(n) | O(1) |

Unless stated otherwise, n is input length; m/n are the two string or grid dimensions. Other symbols are defined in the problem-specific notes below. Space excludes input; output is called out when it dominates. Big-integer bounds count arithmetic operations/cells; their bit length adds cost.

## Edge cases and implementation notes

Keep the best costs for the previous two positions. Compute the current minimum before moving prev2 and prev1 forward; the input is unchanged.

Use inputs within the [official statement](https://leetcode.com/problems/min-cost-climbing-stairs/) unless an extension is described here. All versions preserve input. String indexing uses bytes for the stated ASCII constraints. The small recursive demo is for learning; check its complexity before trying large inputs.

## Run, trace, then rewrite

From this `solution/` directory:

```sh
go run .
go test ./...
go vet ./...
```

Use `go run .` to include the numbered source files and helpers. Read the [trace](TRACE.md), cover the code, and rebuild each version yourself. When adapting to LeetCode, rename the chosen `solve...` entry point to the required signature and include its helper functions/imports. Do not paste multiple `package main` lines into one file.

The [tests](main_test.go) compare every version with expected answers and check input preservation. `bash verify.sh` from the [DP directory](../../README.md) verifies all 56 modules. Go 1.20 or later is supported; only standard-library packages are used.

**Explain aloud:** Does the state mean landing on a step or arriving above it? Then state the base case, dependency order, and time/space cost. Record your own attempt in [NOTES.md](../../NOTES.md).
