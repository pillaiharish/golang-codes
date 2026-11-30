# Q16. 343. Integer Break — simple progression

[Question](../README.md) · [All solutions](../../SOLUTIONS.md) · [Step-by-step trace](TRACE.md) · [Tests](main_test.go)

Split n into at least two positive integers and maximize their product.

Read and write one version at a time: **recursion → memoization → tabulation → optimization**. The numbered files are separate implementations. `main.go` only runs the same example through them.

## Understand the state first

| State | Meaning |
| --- | --- |
| What to remember | best(n): largest product after at least one split |
| Choice / recurrence | Try first part j; j * max(n-j, best(n-j)) |
| Base case | Values below 2 cannot form a positive split product |

## Small example

```go
solveRecursive(2) // 1
```

| Remaining total | Action | Accumulated product |
| --- | --- | --- |
| 8 | Take 3 | 3 |
| 5 | Take 3 | 9 |
| 2 | Keep remainder 2 | 18 |

Use the [execution trace](TRACE.md) to follow this module’s actual demo input through each version. The table above explains the central recurrence.

## 1. Simple recursion

Start with the base case, then write the choices from the state table. Do not add a cache yet. Follow a single branch to its base case before tracing the other branches.

[Open 01-recursion.go](01-recursion.go) · [Trace this version](TRACE.md#recursive)

```go
package main

func solveRecursive(n int) int {
	return recurse(n)
}

func recurse(k int) int {
	if k < 2 {
		return 0
	}
	best := 0
	for otherIndex := 1; otherIndex < k; otherIndex++ {
		best = maxInt(best, otherIndex*maxInt(k-otherIndex, recurse(k-otherIndex)))
	}
	return best
}
```

**Time:** O(n*2^n) upper bound. **Space:** O(n) stack.

## 2. Add memoization

Keep the same recursive choices. Before solving a state, check its saved answer; after solving it, store the result. The memo starts at `-1`; valid stored answers here are nonnegative, so zero remains a valid cached answer.

[Open 02-memoization.go](02-memoization.go) · [Trace this version](TRACE.md#memo)

```go
package main

func solveMemo(n int) int {
	memo := make([]int, n+1)
	for position := range memo {
		memo[position] = -1
	}
	return memoHelper(n, memo)
}

func memoHelper(k int, memo []int) int {
	if k < 2 {
		return 0
	}
	if memo[k] != -1 {
		return memo[k]
	}
	best := 0
	for otherIndex := 1; otherIndex < k; otherIndex++ {
		best = maxInt(best, otherIndex*maxInt(k-otherIndex, memoHelper(k-otherIndex, memo)))
	}
	memo[k] = best
	return best
}
```

**Time:** O(n^2). **Space:** O(n).

## 3. Build a table

Fill totals from 2 upward and try each possible first part. Replace recursive calls with already-filled entries.

[Open 03-tabulation.go](03-tabulation.go) · [Trace this version](TRACE.md#tabulated)

```go
package main

func solveTabulated(n int) int {
	dp := make([]int, n+1)
	for k := 2; k <= n; k++ {
		for otherIndex := 1; otherIndex < k; otherIndex++ {
			dp[k] = maxInt(dp[k], otherIndex*maxInt(k-otherIndex, dp[k-otherIndex]))
		}
	}
	return dp[n]
}
```

**Time:** O(n^2). **Space:** O(n).

## 4. Reduce space or use a simpler alternative

The fourth method uses a proven factorization property, not rolling DP. The DP needs many earlier partitions and does not have a fixed-size dependency window.

[Open 04-optimized.go](04-optimized.go) · [Trace this version](TRACE.md#optimized)

```go
package main

func solveOptimized(n int) int {
	if n <= 3 {
		return n - 1
	}
	product := 1
	for n > 4 {
		product *= 3
		n -= 3
	}
	return product * n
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

best(k) requires at least one split. Choose first part j; the remainder k-j may remain whole or be split optimally, hence j*max(k-j,best(k-j)). The loop j<k guarantees two positive parts. For the mathematical optimization, a part x>=5 improves when split into 3 and x-3 because 3(x-3)>x. Avoid a leftover 1 by retaining 4 as 2+2. Values 2 and 3 need special handling because a split is mandatory.

## Compare the versions

| Version | Time | Space, including recursion |
| --- | --- | --- |
| Recursive | O(n*2^n) upper bound | O(n) stack |
| Memo | O(n^2) | O(n) |
| Tabulated | O(n^2) | O(n) |
| Optimized | O(n) | O(1) |

Unless stated otherwise, n is input length; m/n are the two string or grid dimensions. Other symbols are defined in the problem-specific notes below. Space excludes input; output is called out when it dominates. Big-integer bounds count arithmetic operations/cells; their bit length adds cost.

## Edge cases and implementation notes

The fourth method uses a proven factorization property, not rolling DP. The DP needs many earlier partitions and does not have a fixed-size dependency window.

Use inputs within the [official statement](https://leetcode.com/problems/integer-break/) unless an extension is described here. All versions preserve input. String indexing uses bytes for the stated ASCII constraints. The small recursive demo is for learning; check its complexity before trying large inputs.

## Run, trace, then rewrite

From this `solution/` directory:

```sh
go run .
go test ./...
go vet ./...
```

Use `go run .` to include the numbered source files and helpers. Read the [trace](TRACE.md), cover the code, and rebuild each version yourself. When adapting to LeetCode, rename the chosen `solve...` entry point to the required signature and include its helper functions/imports. Do not paste multiple `package main` lines into one file.

The [tests](main_test.go) compare every version with expected answers and check input preservation. `bash verify.sh` from the [DP directory](../../README.md) verifies all 56 modules. Go 1.20 or later is supported; only standard-library packages are used.

**Explain aloud:** How do you distinguish using a remainder whole from splitting it again? Then state the base case, dependency order, and time/space cost. Record your own attempt in [NOTES.md](../../NOTES.md).
