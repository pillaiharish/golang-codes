# Q17. 279. Perfect Squares — simple progression

[Question](../README.md) · [All solutions](../../SOLUTIONS.md) · [Step-by-step trace](TRACE.md) · [Tests](main_test.go)

Find the fewest positive perfect squares whose sum equals n.

Read and write one version at a time: **recursion → memoization → tabulation → optimization**. The numbered files are separate implementations. `main.go` only runs the same example through them.

## Understand the state first

| State | Meaning |
| --- | --- |
| What to remember | best(amount): fewest squares adding to amount |
| Choice / recurrence | 1 + min(best(amount-square)) over legal squares |
| Base case | best(0)=0 |

## Small example

```go
solveRecursive(0) // 0
```

| Amount | Useful decomposition | Fewest squares |
| --- | --- | --- |
| 4 | 4 | 1 |
| 9 | 9 | 1 |
| 12 | 4+4+4 | 3 |
| 13 | 9+4 | 2 |

Use the [execution trace](TRACE.md) to follow this module’s actual demo input through each version. The table above explains the central recurrence.

## 1. Simple recursion

Start with the base case, then write the choices from the state table. Do not add a cache yet. Follow a single branch to its base case before tracing the other branches.

[Open 01-recursion.go](01-recursion.go) · [Trace this version](TRACE.md#recursive)

```go
package main

func solveRecursive(n int) int {
	return recurse(n)
}

func recurse(a int) int {
	if a == 0 {
		return 0
	}
	best := a
	for q := 1; q*q <= a; q++ {
		best = minInt(best, 1+recurse(a-q*q))
	}
	return best
}
```

**Time:** O(n*2^n) conservative bound. **Space:** O(n) stack.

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

func memoHelper(a int, memo []int) int {
	if a == 0 {
		return 0
	}
	if memo[a] != -1 {
		return memo[a]
	}
	best := a
	for q := 1; q*q <= a; q++ {
		best = minInt(best, 1+memoHelper(a-q*q, memo))
	}
	memo[a] = best
	return best
}
```

**Time:** O(n*sqrt(n)). **Space:** O(n).

## 3. Build a table

Build amounts upward. The initial upper bound is amount copies of 1. Replace recursive calls with already-filled entries.

[Open 03-tabulation.go](03-tabulation.go) · [Trace this version](TRACE.md#tabulated)

```go
package main

func solveTabulated(n int) int {
	dp := make([]int, n+1)
	for a := 1; a <= n; a++ {
		dp[a] = a
		for q := 1; q*q <= a; q++ {
			dp[a] = minInt(dp[a], 1+dp[a-q*q])
		}
	}
	return dp[n]
}
```

**Time:** O(n*sqrt(n)). **Space:** O(n).

## 4. Check whether space can be reduced

No constant-size rolling window follows from this recurrence: arbitrary square offsets refer to older amounts. Number-theory alternatives are outside this implementation; the complete tabulation is the final DP version.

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

best(a) is the fewest squares that sum to a. Choosing any final square q*q leaves amount a-q*q, a smaller state; add one for that square. Zero needs no terms. Initializing best to a is safe because a copies of 1 always form a. Iterating amounts upward makes all candidate remainders available.

## Compare the versions

| Version | Time | Space, including recursion |
| --- | --- | --- |
| Recursive | O(n*2^n) conservative bound | O(n) stack |
| Memo | O(n*sqrt(n)) | O(n) |
| Tabulated | O(n*sqrt(n)) | O(n) |

Unless stated otherwise, n is input length; m/n are the two string or grid dimensions. Other symbols are defined in the problem-specific notes below. Space excludes input; output is called out when it dominates. Big-integer bounds count arithmetic operations/cells; their bit length adds cost.

## Input and numeric assumptions

Use inputs within the [official statement](https://leetcode.com/problems/perfect-squares/) unless an extension is described here. All versions preserve input. String indexing uses bytes for the stated ASCII constraints. The small recursive demo is for learning; check its complexity before trying large inputs.

## Run, trace, then rewrite

From this `solution/` directory:

```sh
go run .
go test ./...
go vet ./...
```

Use `go run .` to include the numbered source files and helpers. Read the [trace](TRACE.md), cover the code, and rebuild each version yourself. When adapting to LeetCode, rename the chosen `solve...` entry point to the required signature and include its helper functions/imports. Do not paste multiple `package main` lines into one file.

The [tests](main_test.go) compare every version with expected answers and check input preservation. `bash verify.sh` from the [DP directory](../../README.md) verifies all 56 modules. Go 1.20 or later is supported; only standard-library packages are used.

**Explain aloud:** Why can the same square be selected again? Then state the base case, dependency order, and time/space cost. Record your own attempt in [NOTES.md](../../NOTES.md).
