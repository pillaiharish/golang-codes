# Q23. 174. Dungeon Game — simple progression

[Question](../README.md) · [All solutions](../../SOLUTIONS.md) · [Step-by-step trace](TRACE.md) · [Tests](main_test.go)

Find the smallest starting health that stays at least one along some right/down route to the exit.

Read and write one version at a time: **recursion → memoization → tabulation → optimization**. The numbered files are separate implementations. `main.go` only runs the same example through them.

## Understand the state first

| State | Meaning |
| --- | --- |
| What to remember | need(row,col): health required before entering this cell |
| Choice / recurrence | max(1, min(valid next requirements)-dungeon[row][col]) |
| Base case | At the exit, max(1,1-exitValue) |

## Small example

```go
solveRecursive([][]int{{-3,5},{-1,-2}}) // 4
```

| Cell in [[-3,5],[-1,-2]] | Required entry health |
| --- | --- |
| Exit -2 | max(1,1-(-2))=3 |
| Top-right 5 | max(1,3-5)=1 |
| Bottom-left -1 | max(1,3+1)=4 |
| Start -3 | max(1,min(1,4)+3)=4 |

Use the [execution trace](TRACE.md) to follow this module’s actual demo input through each version. The table above explains the central recurrence.

## 1. Simple recursion

Start with the base case, then write the choices from the state table. Do not add a cache yet. Follow a single branch to its base case before tracing the other branches.

[Open 01-recursion.go](01-recursion.go) · [Trace this version](TRACE.md#recursive)

```go
package main

func solveRecursive(grid [][]int) int {
	rows, cols := len(grid), len(grid[0])
	return recurse(grid, rows, cols, 0, 0)
}

func recurse(grid [][]int, rows, cols int, row, col int) int {
	if row == rows-1 && col == cols-1 {
		return maxInt(1, 1-grid[row][col])
	}
	next := int(^uint(0) >> 1)
	if row+1 < rows {
		next = minInt(next, recurse(grid, rows, cols, row+1, col))
	}
	if col+1 < cols {
		next = minInt(next, recurse(grid, rows, cols, row, col+1))
	}
	answer := maxInt(1, next-grid[row][col])
	return answer
}
```

**Time:** O(2^(m+n)). **Space:** O(m+n) stack.

## 2. Add memoization

Keep the same recursive choices. Before solving a state, check its saved answer; after solving it, store the result. The memo starts at `-1`; valid stored answers here are nonnegative, so zero remains a valid cached answer.

[Open 02-memoization.go](02-memoization.go) · [Trace this version](TRACE.md#memo)

```go
package main

func solveMemo(grid [][]int) int {
	rows, cols := len(grid), len(grid[0])
	memo := make([][]int, rows)
	for row := range memo {
		memo[row] = make([]int, cols)
		for col := range memo[row] {
			memo[row][col] = -1
		}
	}
	return memoHelper(grid, rows, cols, 0, 0, memo)
}

func memoHelper(grid [][]int, rows, cols int, row, col int, memo [][]int) int {
	if row == rows-1 && col == cols-1 {
		return maxInt(1, 1-grid[row][col])
	}
	if memo[row][col] != -1 {
		return memo[row][col]
	}
	next := int(^uint(0) >> 1)
	if row+1 < rows {
		next = minInt(next, memoHelper(grid, rows, cols, row+1, col, memo))
	}
	if col+1 < cols {
		next = minInt(next, memoHelper(grid, rows, cols, row, col+1, memo))
	}
	answer := maxInt(1, next-grid[row][col])
	memo[row][col] = answer
	return answer
}
```

**Time:** O(m*n). **Space:** O(m*n+m+n).

## 3. Build a table

Fill backward from the exit. You need at least one health after every move. Replace recursive calls with already-filled entries.

[Open 03-tabulation.go](03-tabulation.go) · [Trace this version](TRACE.md#tabulated)

```go
package main

func solveTabulated(grid [][]int) int {
	rows, cols := len(grid), len(grid[0])
	inf := int(^uint(0) >> 1)
	dp := make([][]int, rows+1)
	for row := range dp {
		dp[row] = make([]int, cols+1)
		for col := range dp[row] {
			dp[row][col] = inf
		}
	}
	dp[rows][cols-1], dp[rows-1][cols] = 1, 1
	for row := rows - 1; row >= 0; row-- {
		for col := cols - 1; col >= 0; col-- {
			dp[row][col] = maxInt(1, minInt(dp[row+1][col], dp[row][col+1])-grid[row][col])
		}
	}
	return dp[0][0]
}
```

**Time:** O(m*n). **Space:** O(m*n).

## 4. Reduce space or use a simpler alternative

The padded unreachable borders are never used in subtraction: every real cell has a finite next requirement, seeded at the exit. Reverse traversal keeps the required below/right values alive.

[Open 04-optimized.go](04-optimized.go) · [Trace this version](TRACE.md#optimized)

```go
package main

func solveOptimized(grid [][]int) int {
	cols := len(grid[0])
	dp := make([]int, cols+1)
	for col := range dp {
		dp[col] = int(^uint(0) >> 1)
	}
	dp[cols-1] = 1
	for row := len(grid) - 1; row >= 0; row-- {
		for col := cols - 1; col >= 0; col-- {
			dp[col] = maxInt(1, minInt(dp[col], dp[col+1])-grid[row][col])
		}
	}
	return dp[0]
}
```

**Time:** O(m*n). **Space:** O(n).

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

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}
```

## Why the recurrence works

need(r,c) is the minimum health required before entering this cell so a surviving path to the exit exists. Choose the cheaper valid successor requirement, subtract this cell’s gain/loss, and clamp to at least 1 because health must remain positive. At the destination, require one health after its effect. Backward reasoning tracks the survival invariant that a minimum-total-cost forward state misses.

## Compare the versions

| Version | Time | Space, including recursion |
| --- | --- | --- |
| Recursive | O(2^(m+n)) | O(m+n) stack |
| Memo | O(m*n) | O(m*n+m+n) |
| Tabulated | O(m*n) | O(m*n) |
| Optimized | O(m*n) | O(n) |

Unless stated otherwise, n is input length; m/n are the two string or grid dimensions. Other symbols are defined in the problem-specific notes below. Space excludes input; output is called out when it dominates. Big-integer bounds count arithmetic operations/cells; their bit length adds cost.

## Edge cases and implementation notes

The padded unreachable borders are never used in subtraction: every real cell has a finite next requirement, seeded at the exit. Reverse traversal keeps the required below/right values alive.

Use inputs within the [official statement](https://leetcode.com/problems/dungeon-game/) unless an extension is described here. All versions preserve input. String indexing uses bytes for the stated ASCII constraints. The small recursive demo is for learning; check its complexity before trying large inputs.

## Run, trace, then rewrite

From this `solution/` directory:

```sh
go run .
go test ./...
go vet ./...
```

Use `go run .` to include the numbered source files and helpers. Read the [trace](TRACE.md), cover the code, and rebuild each version yourself. When adapting to LeetCode, rename the chosen `solve...` entry point to the required signature and include its helper functions/imports. Do not paste multiple `package main` lines into one file.

The [tests](main_test.go) compare every version with expected answers and check input preservation. `bash verify.sh` from the [DP directory](../../README.md) verifies all 56 modules. Go 1.20 or later is supported; only standard-library packages are used.

**Explain aloud:** Why does minimum path sum not determine survival? Then state the base case, dependency order, and time/space cost. Record your own attempt in [NOTES.md](../../NOTES.md).
