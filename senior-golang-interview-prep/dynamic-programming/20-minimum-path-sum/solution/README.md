# Q20. 64. Minimum Path Sum — simple progression

[Question](../README.md) · [All solutions](../../SOLUTIONS.md) · [Step-by-step trace](TRACE.md) · [Tests](main_test.go)

Find the minimum sum along a top-left to bottom-right path moving right or down.

Read and write one version at a time: **recursion → memoization → tabulation → optimization**. The numbered files are separate implementations. `main.go` only runs the same example through them.

## Understand the state first

| State | Meaning |
| --- | --- |
| What to remember | best(row,col): cheapest path from here, including this cell |
| Choice / recurrence | grid[row][col] + min(valid successor costs) |
| Base case | Destination returns its own value |

## Small example

```go
solveRecursive([][]int{{1,2},{3,4}}) // 7
```

| Cell in [[1,2],[3,4]] | Best prefix cost |
| --- | --- |
| (0,0) | 1 |
| (0,1) | 1+2=3 |
| (1,0) | 1+3=4 |
| (1,1) | min(3,4)+4=7 |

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
		return grid[row][col]
	}
	best := int(^uint(0) >> 1)
	if row+1 < rows {
		best = minInt(best, recurse(grid, rows, cols, row+1, col))
	}
	if col+1 < cols {
		best = minInt(best, recurse(grid, rows, cols, row, col+1))
	}
	answer := grid[row][col] + best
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
		return grid[row][col]
	}
	if memo[row][col] != -1 {
		return memo[row][col]
	}
	best := int(^uint(0) >> 1)
	if row+1 < rows {
		best = minInt(best, memoHelper(grid, rows, cols, row+1, col, memo))
	}
	if col+1 < cols {
		best = minInt(best, memoHelper(grid, rows, cols, row, col+1, memo))
	}
	answer := grid[row][col] + best
	memo[row][col] = answer
	return answer
}
```

**Time:** O(m*n). **Space:** O(m*n+m+n).

## 3. Build a table

The table counts cost from the start: add this cell to the cheaper valid top/left predecessor. Replace recursive calls with already-filled entries.

[Open 03-tabulation.go](03-tabulation.go) · [Trace this version](TRACE.md#tabulated)

```go
package main

func solveTabulated(grid [][]int) int {
	rows, cols := len(grid), len(grid[0])
	dp := make([][]int, rows)
	for row := range dp {
		dp[row] = make([]int, cols)
		for col := 0; col < cols; col++ {
			switch {
			case row == 0 && col == 0:
				dp[row][col] = grid[row][col]
			case row == 0:
				dp[row][col] = dp[row][col-1] + grid[row][col]
			case col == 0:
				dp[row][col] = dp[row-1][col] + grid[row][col]
			default:
				dp[row][col] = minInt(dp[row-1][col], dp[row][col-1]) + grid[row][col]
			}
		}
	}
	return dp[rows-1][cols-1]
}
```

**Time:** O(m*n). **Space:** O(m*n).

## 4. Reduce space or use a simpler alternative

Inputs are nonempty rectangular grids. Rolling storage preserves top and left and does not mutate the supplied grid.

[Open 04-optimized.go](04-optimized.go) · [Trace this version](TRACE.md#optimized)

```go
package main

func solveOptimized(grid [][]int) int {
	dp := make([]int, len(grid[0]))
	for rowIndex, row := range grid {
		for col, value := range row {
			switch {
			case rowIndex == 0 && col == 0:
				dp[col] = value
			case rowIndex == 0:
				dp[col] = dp[col-1] + value
			case col == 0:
				dp[col] += value
			default:
				dp[col] = minInt(dp[col], dp[col-1]) + value
			}
		}
	}
	return dp[len(dp)-1]
}
```

**Time:** O(m*n). **Space:** O(n).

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

The state stores minimum path cost including the current cell. A route chooses one valid neighbor; pay the current value and take the cheaper suffix. At the destination, the suffix cost is its own value. The table uses top-left prefixes instead and handles boundaries explicitly, preventing an out-of-grid zero from appearing to be a free route. The recursive sentinel is always replaced by a valid successor before addition.

## Compare the versions

| Version | Time | Space, including recursion |
| --- | --- | --- |
| Recursive | O(2^(m+n)) | O(m+n) stack |
| Memo | O(m*n) | O(m*n+m+n) |
| Tabulated | O(m*n) | O(m*n) |
| Optimized | O(m*n) | O(n) |

Unless stated otherwise, n is input length; m/n are the two string or grid dimensions. Other symbols are defined in the problem-specific notes below. Space excludes input; output is called out when it dominates. Big-integer bounds count arithmetic operations/cells; their bit length adds cost.

## Edge cases and implementation notes

Inputs are nonempty rectangular grids. Rolling storage preserves top and left and does not mutate the supplied grid.

Use inputs within the [official statement](https://leetcode.com/problems/minimum-path-sum/) unless an extension is described here. All versions preserve input. String indexing uses bytes for the stated ASCII constraints. The small recursive demo is for learning; check its complexity before trying large inputs.

## Run, trace, then rewrite

From this `solution/` directory:

```sh
go run .
go test ./...
go vet ./...
```

Use `go run .` to include the numbered source files and helpers. Read the [trace](TRACE.md), cover the code, and rebuild each version yourself. When adapting to LeetCode, rename the chosen `solve...` entry point to the required signature and include its helper functions/imports. Do not paste multiple `package main` lines into one file.

The [tests](main_test.go) compare every version with expected answers and check input preservation. `bash verify.sh` from the [DP directory](../../README.md) verifies all 56 modules. Go 1.20 or later is supported; only standard-library packages are used.

**Explain aloud:** Why is an out-of-bounds predecessor not a zero-cost route? Then state the base case, dependency order, and time/space cost. Record your own attempt in [NOTES.md](../../NOTES.md).
