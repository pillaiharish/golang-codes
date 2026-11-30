# Q21. 120. Triangle — simple progression

[Question](../README.md) · [All solutions](../../SOLUTIONS.md) · [Step-by-step trace](TRACE.md) · [Tests](main_test.go)

Find the minimum top-to-bottom sum; from column c you may move to c or c+1 on the next row.

Read and write one version at a time: **recursion → memoization → tabulation → optimization**. The numbered files are separate implementations. `main.go` only runs the same example through them.

## Understand the state first

| State | Meaning |
| --- | --- |
| What to remember | best(row,col): cheapest suffix path including this triangle cell |
| Choice / recurrence | triangle[row][col] + min(below, below-right) |
| Base case | A last-row cell returns its own value |

## Small example

```go
solveRecursive([][]int{{1},{2,3},{4,5,6}}) // 7
```

| Row processed bottom-up | Live costs |
| --- | --- |
| [4,5,6] | [4,5,6] |
| [2,3] | [2+4,3+5] = [6,8] |
| [1] | [1+6] = [7] |

Use the [execution trace](TRACE.md) to follow this module’s actual demo input through each version. The table above explains the central recurrence.

## 1. Simple recursion

Start with the base case, then write the choices from the state table. Do not add a cache yet. Follow a single branch to its base case before tracing the other branches.

[Open 01-recursion.go](01-recursion.go) · [Trace this version](TRACE.md#recursive)

```go
package main

func solveRecursive(triangle [][]int) int {
	return recurse(triangle, 0, 0)
}

func recurse(triangle [][]int, row, col int) int {
	if row == len(triangle)-1 {
		return triangle[row][col]
	}
	answer := triangle[row][col] + minInt(recurse(triangle, row+1, col), recurse(triangle, row+1, col+1))
	return answer
}
```

**Time:** O(2^r). **Space:** O(r) stack.

## 2. Add memoization

Keep the same recursive choices. Before solving a state, check its saved answer; after solving it, store the result. A separate `computed` flag distinguishes an answer from an uncomputed state, including zero or negative answers.

[Open 02-memoization.go](02-memoization.go) · [Trace this version](TRACE.md#memo)

```go
package main

func solveMemo(triangle [][]int) int {
	memo := make([][]int, len(triangle))
	computed := make([][]bool, len(triangle))
	for row := range memo {
		memo[row] = make([]int, len(triangle[row]))
		computed[row] = make([]bool, len(triangle[row]))
	}
	return memoHelper(triangle, 0, 0, memo, computed)
}

func memoHelper(triangle [][]int, row, col int, memo [][]int, computed [][]bool) int {
	if row == len(triangle)-1 {
		return triangle[row][col]
	}
	if computed[row][col] {
		return memo[row][col]
	}
	answer := triangle[row][col] + minInt(memoHelper(triangle, row+1, col, memo, computed), memoHelper(triangle, row+1, col+1, memo, computed))
	memo[row][col] = answer
	computed[row][col] = true
	return answer
}
```

**Time:** O(r^2). **Space:** O(r^2).

## 3. Build a table

Copy the last row, then work upward so both children are ready. Replace recursive calls with already-filled entries.

[Open 03-tabulation.go](03-tabulation.go) · [Trace this version](TRACE.md#tabulated)

```go
package main

func solveTabulated(triangle [][]int) int {
	cols := len(triangle)
	dp := make([][]int, cols)
	for row := cols - 1; row >= 0; row-- {
		dp[row] = append([]int(nil), triangle[row]...)
		if row+1 < cols {
			for col := range dp[row] {
				dp[row][col] += minInt(dp[row+1][col], dp[row+1][col+1])
			}
		}
	}
	return dp[0][0]
}
```

**Time:** O(r^2). **Space:** O(r^2).

## 4. Reduce space or use a simpler alternative

Copy the last row before updating; assigning the slice directly would mutate the caller’s triangle. Negative values are valid and memoization uses presence rather than a numeric sentinel.

[Open 04-optimized.go](04-optimized.go) · [Trace this version](TRACE.md#optimized)

```go
package main

func solveOptimized(triangle [][]int) int {
	dp := append([]int(nil), triangle[len(triangle)-1]...)
	for row := len(triangle) - 2; row >= 0; row-- {
		for col := 0; col <= row; col++ {
			dp[col] = triangle[row][col] + minInt(dp[col], dp[col+1])
		}
	}
	return dp[0]
}
```

**Time:** O(r^2). **Space:** O(r).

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

best(r,c) is the minimum cost from this position to the bottom, including the position. Both legal children lie in the next row at c or c+1. The last row already contains complete suffix costs. Working upward resolves the children first. In a rolling row, scan c upward so dp[c+1] still belongs to the row below.

## Compare the versions

| Version | Time | Space, including recursion |
| --- | --- | --- |
| Recursive | O(2^r) | O(r) stack |
| Memo | O(r^2) | O(r^2) |
| Tabulated | O(r^2) | O(r^2) |
| Optimized | O(r^2) | O(r) |

Unless stated otherwise, n is input length; m/n are the two string or grid dimensions. Other symbols are defined in the problem-specific notes below. Space excludes input; output is called out when it dominates. Big-integer bounds count arithmetic operations/cells; their bit length adds cost.

## Edge cases and implementation notes

Copy the last row before updating; assigning the slice directly would mutate the caller’s triangle. Negative values are valid and memoization uses presence rather than a numeric sentinel.

Use inputs within the [official statement](https://leetcode.com/problems/triangle/) unless an extension is described here. All versions preserve input. String indexing uses bytes for the stated ASCII constraints. The small recursive demo is for learning; check its complexity before trying large inputs.

## Run, trace, then rewrite

From this `solution/` directory:

```sh
go run .
go test ./...
go vet ./...
```

Use `go run .` to include the numbered source files and helpers. Read the [trace](TRACE.md), cover the code, and rebuild each version yourself. When adapting to LeetCode, rename the chosen `solve...` entry point to the required signature and include its helper functions/imports. Do not paste multiple `package main` lines into one file.

The [tests](main_test.go) compare every version with expected answers and check input preservation. `bash verify.sh` from the [DP directory](../../README.md) verifies all 56 modules. Go 1.20 or later is supported; only standard-library packages are used.

**Explain aloud:** Which direction lets you reuse the row below? Then state the base case, dependency order, and time/space cost. Record your own attempt in [NOTES.md](../../NOTES.md).
