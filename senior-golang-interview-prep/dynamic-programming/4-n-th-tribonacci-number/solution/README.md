# Q4. 1137. N-th Tribonacci Number — simple progression

[Question](../README.md) · [All solutions](../../SOLUTIONS.md) · [Step-by-step trace](TRACE.md) · [Tests](main_test.go)

Compute T(n) with T(0)=0, T(1)=T(2)=1 and the sum of the preceding three terms.

Read and write one version at a time: **recursion → memoization → tabulation → optimization**. The numbered files are separate implementations. `main.go` only runs the same example through them.

## Understand the state first

| State | Meaning |
| --- | --- |
| What to remember | T(n): the nth Tribonacci number |
| Choice / recurrence | T(n-1) + T(n-2) + T(n-3) |
| Base case | T(0)=0; T(1)=T(2)=1 |

## Small example

```go
solveRecursive(4) // 4
```

| k | 0 | 1 | 2 | 3 | 4 |
| --- | --- | --- | --- | --- | --- |
| T(k) | 0 | 1 | 1 | 2 | 4 |

Use the [execution trace](TRACE.md) to follow this module’s actual demo input through each version. The table above explains the central recurrence.

## 1. Simple recursion

Start with the base case, then write the choices from the state table. Do not add a cache yet. Follow a single branch to its base case before tracing the other branches.

[Open 01-recursion.go](01-recursion.go) · [Trace this version](TRACE.md#recursive)

```go
package main

func solveRecursive(n int) int {
	if n == 0 {
		return 0
	}
	if n <= 2 {
		return 1
	}
	return solveRecursive(n-1) + solveRecursive(n-2) + solveRecursive(n-3)
}
```

**Time:** O(3^n). **Space:** O(n) stack.

## 2. Add memoization

Keep the same recursive choices. Before solving a state, check its saved answer; after solving it, store the result. Zero marks an uncomputed non-base state here because every non-base answer is positive. Base cases return before the cache lookup.

[Open 02-memoization.go](02-memoization.go) · [Trace this version](TRACE.md#memo)

```go
package main

func solveMemo(n int) int {
	memo := make([]int, n+1)
	return tribonacciMemoHelper(n, memo)
}

func tribonacciMemoHelper(n int, memo []int) int {
	if n == 0 {
		return 0
	}
	if n <= 2 {
		return 1
	}
	// Every non-base answer is positive, so zero means not computed here.
	if memo[n] != 0 {
		return memo[n]
	}
	memo[n] = tribonacciMemoHelper(n-1, memo) + tribonacciMemoHelper(n-2, memo) + tribonacciMemoHelper(n-3, memo)
	return memo[n]
}
```

**Time:** O(n). **Space:** O(n) cache + stack.

## 3. Build a table

Initialize three entries, then build from 3 upward. Replace recursive calls with already-filled entries.

[Open 03-tabulation.go](03-tabulation.go) · [Trace this version](TRACE.md#tabulated)

```go
package main

func solveTabulated(n int) int {
	if n == 0 {
		return 0
	}
	if n <= 2 {
		return 1
	}
	dp := make([]int, n+1)
	dp[0] = 0
	dp[1] = 1
	dp[2] = 1
	for index := 3; index <= n; index++ {
		dp[index] = dp[index-1] + dp[index-2] + dp[index-3]
	}
	return dp[n]
}
```

**Time:** O(n). **Space:** O(n).

## 4. Reduce space or use a simpler alternative

Only the previous three values are needed. Compute current first, then shift the named variables. No slice or copying loop is needed. Inputs are nonnegative and within the statement’s numeric bounds.

[Open 04-optimized.go](04-optimized.go) · [Trace this version](TRACE.md#optimized)

```go
package main

func solveOptimized(n int) int {
	if n == 0 {
		return 0
	}
	if n <= 2 {
		return 1
	}
	prev3, prev2, prev1 := 0, 1, 1
	for index := 3; index <= n; index++ {
		current := prev1 + prev2 + prev3
		prev3 = prev2
		prev2 = prev1
		prev1 = current
	}
	return prev1
}
```

**Time:** O(n). **Space:** O(1).

## Why the recurrence works

A state is T(k). Three smaller values determine it, so initialize all three base cases before applying the recurrence. Increasing k resolves dependencies; the rolling version keeps a three-element window rather than the entire history.

## Compare the versions

| Version | Time | Space, including recursion |
| --- | --- | --- |
| Recursive | O(3^n) | O(n) stack |
| Memo | O(n) | O(n) cache + stack |
| Tabulated | O(n) | O(n) |
| Optimized | O(n) | O(1) |

Unless stated otherwise, n is input length; m/n are the two string or grid dimensions. Other symbols are defined in the problem-specific notes below. Space excludes input; output is called out when it dominates. Big-integer bounds count arithmetic operations/cells; their bit length adds cost.

## Edge cases and implementation notes

Only the previous three values are needed. Compute current first, then shift the named variables. No slice or copying loop is needed. Inputs are nonnegative and within the statement’s numeric bounds.

Use inputs within the [official statement](https://leetcode.com/problems/n-th-tribonacci-number/) unless an extension is described here. All versions preserve input. String indexing uses bytes for the stated ASCII constraints. The small recursive demo is for learning; check its complexity before trying large inputs.

## Run, trace, then rewrite

From this `solution/` directory:

```sh
go run .
go test ./...
go vet ./...
```

Use `go run .` to include the numbered source files and helpers. Read the [trace](TRACE.md), cover the code, and rebuild each version yourself. When adapting to LeetCode, rename the chosen `solve...` entry point to the required signature and include its helper functions/imports. Do not paste multiple `package main` lines into one file.

The [tests](main_test.go) compare every version with expected answers and check input preservation. `bash verify.sh` from the [DP directory](../../README.md) verifies all 56 modules. Go 1.20 or later is supported; only standard-library packages are used.

**Explain aloud:** Which three old values must survive an update? Then state the base case, dependency order, and time/space cost. Record your own attempt in [NOTES.md](../../NOTES.md).
