# Q18. 62. Unique Paths — simple progression

[Question](../README.md) · [All solutions](../../SOLUTIONS.md) · [Step-by-step trace](TRACE.md) · [Tests](main_test.go)

Count paths from the top-left to bottom-right using only right and down moves.

Read and write one version at a time: **recursion → memoization → tabulation → optimization**. The numbered files are separate implementations. `main.go` only runs the same example through them.

## Understand the state first

| State | Meaning |
| --- | --- |
| What to remember | paths(row,col): paths from this cell to the destination |
| Choice / recurrence | paths(down) + paths(right) |
| Base case | Destination gives 1; outside the grid gives 0 |

## Small example

```go
solveRecursive(2,4) // 4
```

| Row of a 2×4 table | Values |
| --- | --- |
| First | 1,1,1,1 |
| Second | 1,2,3,4 |

Use the [execution trace](TRACE.md) to follow this module’s actual demo input through each version. The table above explains the central recurrence.

## 1. Simple recursion

Start with the base case, then write the choices from the state table. Do not add a cache yet. Follow a single branch to its base case before tracing the other branches.

[Open 01-recursion.go](01-recursion.go) · [Trace this version](TRACE.md#recursive)

```go
package main

func solveRecursive(rows, cols int) int {
	return recurse(rows, cols, 0, 0)
}

func recurse(rows, cols int, row, col int) int {
	if row >= rows || col >= cols {
		return 0
	}
	if row == rows-1 && col == cols-1 {
		return 1
	}
	answer := recurse(rows, cols, row+1, col) + recurse(rows, cols, row, col+1)
	return answer
}
```

**Time:** O(2^(m+n)). **Space:** O(m+n) stack.

## 2. Add memoization

Keep the same recursive choices. Before solving a state, check its saved answer; after solving it, store the result. The memo starts at `-1`; valid stored answers here are nonnegative, so zero remains a valid cached answer.

[Open 02-memoization.go](02-memoization.go) · [Trace this version](TRACE.md#memo)

```go
package main

func solveMemo(rows, cols int) int {
	memo := make([][]int, rows)
	for row := range memo {
		memo[row] = make([]int, cols)
		for col := range memo[row] {
			memo[row][col] = -1
		}
	}
	return memoHelper(rows, cols, 0, 0, memo)
}

func memoHelper(rows, cols int, row, col int, memo [][]int) int {
	if row >= rows || col >= cols {
		return 0
	}
	if row == rows-1 && col == cols-1 {
		return 1
	}
	if memo[row][col] != -1 {
		return memo[row][col]
	}
	answer := memoHelper(rows, cols, row+1, col, memo) + memoHelper(rows, cols, row, col+1, memo)
	memo[row][col] = answer
	return answer
}
```

**Time:** O(m*n). **Space:** O(m*n+m+n).

## 3. Build a table

The table counts paths into each cell instead: add above and left. Boundary cells have one path. Replace recursive calls with already-filled entries.

[Open 03-tabulation.go](03-tabulation.go) · [Trace this version](TRACE.md#tabulated)

```go
package main

func solveTabulated(rows, cols int) int {
	dp := make([][]int, rows)
	for row := range dp {
		dp[row] = make([]int, cols)
		for col := range dp[row] {
			if row == 0 || col == 0 {
				dp[row][col] = 1
			} else {
				dp[row][col] = dp[row-1][col] + dp[row][col-1]
			}
		}
	}
	return dp[rows-1][cols-1]
}
```

**Time:** O(m*n). **Space:** O(m*n).

## 4. Reduce space or use a simpler alternative

In a left-to-right rolling row, dp[c] is still above while dp[c-1] is already the current left neighbor. Positive dimensions and the official answer bounds are assumed.

[Open 04-optimized.go](04-optimized.go) · [Trace this version](TRACE.md#optimized)

```go
package main

func solveOptimized(rows, cols int) int {
	dp := make([]int, cols)
	dp[0] = 1
	for row := 0; row < rows; row++ {
		for col := 1; col < cols; col++ {
			dp[col] += dp[col-1]
		}
	}
	return dp[cols-1]
}
```

**Time:** O(m*n). **Space:** O(n).

## Why the recurrence works

From a cell, every path starts by moving down or right, so suffix counts add. Leaving the grid contributes zero; reaching the destination contributes one complete path. The table counts paths into each cell instead: first-row and first-column cells have exactly one route, and interiors add top and left. The final value is the same in either orientation.

## Compare the versions

| Version | Time | Space, including recursion |
| --- | --- | --- |
| Recursive | O(2^(m+n)) | O(m+n) stack |
| Memo | O(m*n) | O(m*n+m+n) |
| Tabulated | O(m*n) | O(m*n) |
| Optimized | O(m*n) | O(n) |

Unless stated otherwise, n is input length; m/n are the two string or grid dimensions. Other symbols are defined in the problem-specific notes below. Space excludes input; output is called out when it dominates. Big-integer bounds count arithmetic operations/cells; their bit length adds cost.

## Edge cases and implementation notes

In a left-to-right rolling row, dp[c] is still above while dp[c-1] is already the current left neighbor. Positive dimensions and the official answer bounds are assumed.

Use inputs within the [official statement](https://leetcode.com/problems/unique-paths/) unless an extension is described here. All versions preserve input. String indexing uses bytes for the stated ASCII constraints. The small recursive demo is for learning; check its complexity before trying large inputs.

## Run, trace, then rewrite

From this `solution/` directory:

```sh
go run .
go test ./...
go vet ./...
```

Use `go run .` to include the numbered source files and helpers. Read the [trace](TRACE.md), cover the code, and rebuild each version yourself. When adapting to LeetCode, rename the chosen `solve...` entry point to the required signature and include its helper functions/imports. Do not paste multiple `package main` lines into one file.

The [tests](main_test.go) compare every version with expected answers and check input preservation. `bash verify.sh` from the [DP directory](../../README.md) verifies all 56 modules. Go 1.20 or later is supported; only standard-library packages are used.

**Explain aloud:** Why is one path along each unobstructed boundary? Then state the base case, dependency order, and time/space cost. Record your own attempt in [NOTES.md](../../NOTES.md).
