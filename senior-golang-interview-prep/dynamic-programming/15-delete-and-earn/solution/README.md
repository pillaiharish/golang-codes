# Q15. 740. Delete and Earn — simple progression

[Question](../README.md) · [All solutions](../../SOLUTIONS.md) · [Step-by-step trace](TRACE.md) · [Tests](main_test.go)

Taking value v earns v but removes all occurrences of v-1 and v+1; maximize total points.

Read and write one version at a time: **recursion → memoization → tabulation → optimization**. The numbered files are separate implementations. `main.go` only runs the same example through them.

## Understand the state first

| State | Meaning |
| --- | --- |
| What to remember | best(value): maximum points from the remaining value axis |
| Choice / recurrence | Skip value, or take all its points and skip the neighboring value |
| Base case | Past the points array gives 0 |

## Small example

```go
solveRecursive([]int{2,2,3,3,3,4}) // 9
```

| Value | Total points | Best through this value |
| --- | --- | --- |
| 1 | 0 | 0 |
| 2 | 4 | 4 |
| 3 | 9 | 9 |
| 4 | 4 | max(9,4+4)=9 |

Use the [execution trace](TRACE.md) to follow this module’s actual demo input through each version. The table above explains the central recurrence.

## 1. Simple recursion

Start with the base case, then write the choices from the state table. Do not add a cache yet. Follow a single branch to its base case before tracing the other branches.

[Open 01-recursion.go](01-recursion.go) · [Trace this version](TRACE.md#recursive)

```go
package main

func solveRecursive(nums []int) int {
	earnedPoints := points(nums)
	return recurse(earnedPoints, 0)
}

func recurse(earnedPoints []int, value int) int {
	if value >= len(earnedPoints) {
		return 0
	}
	a := maxInt(recurse(earnedPoints, value+1), earnedPoints[value]+recurse(earnedPoints, value+2))
	return a
}
```

**Time:** O(n+2^U). **Space:** O(U) points + stack.

## 2. Add memoization

Keep the same recursive choices. Before solving a state, check its saved answer; after solving it, store the result. The memo starts at `-1`; valid stored answers here are nonnegative, so zero remains a valid cached answer.

[Open 02-memoization.go](02-memoization.go) · [Trace this version](TRACE.md#memo)

```go
package main

func solveMemo(nums []int) int {
	earnedPoints := points(nums)
	memo := make([]int, len(earnedPoints))
	for position := range memo {
		memo[position] = -1
	}
	return memoHelper(earnedPoints, 0, memo)
}

func memoHelper(earnedPoints []int, value int, memo []int) int {
	if value >= len(earnedPoints) {
		return 0
	}
	if memo[value] != -1 {
		return memo[value]
	}
	a := maxInt(memoHelper(earnedPoints, value+1, memo), earnedPoints[value]+memoHelper(earnedPoints, value+2, memo))
	memo[value] = a
	return a
}
```

**Time:** O(n+U). **Space:** O(U).

## 3. Build a table

First add equal values into points[value]. Then apply House Robber to this value axis. Replace recursive calls with already-filled entries.

[Open 03-tabulation.go](03-tabulation.go) · [Trace this version](TRACE.md#tabulated)

```go
package main

func solveTabulated(nums []int) int {
	earnedPoints := points(nums)
	dp := make([]int, len(earnedPoints)+2)
	for value := len(earnedPoints) - 1; value >= 0; value-- {
		dp[value] = maxInt(dp[value+1], earnedPoints[value]+dp[value+2])
	}
	return dp[0]
}
```

**Time:** O(n+U). **Space:** O(U).

## 4. Reduce space or use a simpler alternative

U is the maximum input value. Rolling DP removes the second array but the points array remains O(U); do not claim constant total space. Run uncached recursion only for tiny U.

[Open 04-optimized.go](04-optimized.go) · [Trace this version](TRACE.md#optimized)

```go
package main

func solveOptimized(nums []int) int {
	earnedPoints := points(nums)
	a, b := 0, 0
	for _, value := range earnedPoints {
		a, b = b, maxInt(b, a+value)
	}
	return b
}
```

**Time:** O(n+U). **Space:** O(U) total; O(1) DP state.

## Small helpers used above

These are plain helpers for comparison or problem-specific preparation. Recursive and memoized versions have their own recurrence functions.

[helpers.go](helpers.go)

```go
package main

func points(nums []int) []int {
	largest := 0
	for _, number := range nums {
		largest = maxInt(largest, number)
	}
	out := make([]int, largest+1)
	for _, number := range nums {
		out[number] += number
	}
	return out
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
```

## Why the recurrence works

Choosing value v removes only neighboring values, not other copies of v. Since values are positive, after choosing v it is always beneficial to take every copy, earning v*frequency(v). Aggregate onto a dense value axis and apply House Robber: taking value v excludes v+1. Missing values have zero points and preserve the distance between sparse values.

## Compare the versions

| Version | Time | Space, including recursion |
| --- | --- | --- |
| Recursive | O(n+2^U) | O(U) points + stack |
| Memo | O(n+U) | O(U) |
| Tabulated | O(n+U) | O(U) |
| Optimized | O(n+U) | O(U) total; O(1) DP state |

Unless stated otherwise, n is input length; m/n are the two string or grid dimensions. Other symbols are defined in the problem-specific notes below. Space excludes input; output is called out when it dominates. Big-integer bounds count arithmetic operations/cells; their bit length adds cost.

## Edge cases and implementation notes

U is the maximum input value. Rolling DP removes the second array but the points array remains O(U); do not claim constant total space. Run uncached recursion only for tiny U.

Use inputs within the [official statement](https://leetcode.com/problems/delete-and-earn/) unless an extension is described here. All versions preserve input. String indexing uses bytes for the stated ASCII constraints. The small recursive demo is for learning; check its complexity before trying large inputs.

## Run, trace, then rewrite

From this `solution/` directory:

```sh
go run .
go test ./...
go vet ./...
```

Use `go run .` to include the numbered source files and helpers. Read the [trace](TRACE.md), cover the code, and rebuild each version yourself. When adapting to LeetCode, rename the chosen `solve...` entry point to the required signature and include its helper functions/imports. Do not paste multiple `package main` lines into one file.

The [tests](main_test.go) compare every version with expected answers and check input preservation. `bash verify.sh` from the [DP directory](../../README.md) verifies all 56 modules. Go 1.20 or later is supported; only standard-library packages are used.

**Explain aloud:** Why should choices be grouped by value instead of input position? Then state the base case, dependency order, and time/space cost. Record your own attempt in [NOTES.md](../../NOTES.md).
