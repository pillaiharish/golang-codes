# Q19. 63. Unique Paths II — simple progression

[Question](../README.md) · [All solutions](../../SOLUTIONS.md) · [Step-by-step trace](TRACE.md) · [Tests](main_test.go)

Count right/down paths through a grid where 1 marks a blocked cell.

Read and write one version at a time: **recursion → memoization → tabulation → optimization**. The numbered files are separate implementations. `main.go` only runs the same example through them.

## Understand the state first

| State | Meaning |
| --- | --- |
| What to remember | paths(row,col): paths from an open cell to the destination |
| Choice / recurrence | Add down and right only for open cells |
| Base case | Blocked or outside gives 0; open destination gives 1 |

## Small example

```go
solveRecursive([][]int{{0,1},{0,0}}) // 1
```

| Row for [[0,1],[0,0]] | Rolling counts |
| --- | --- |
| Initial | [1,0] |
| First row | [1,0] — obstacle clears column 1 |
| Second row | [1,1] |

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
	if row >= rows || col >= cols || grid[row][col] == 1 {
		return 0
	}
	if row == rows-1 && col == cols-1 {
		return 1
	}
	answer := recurse(grid, rows, cols, row+1, col) + recurse(grid, rows, cols, row, col+1)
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
	if row >= rows || col >= cols || grid[row][col] == 1 {
		return 0
	}
	if row == rows-1 && col == cols-1 {
		return 1
	}
	if memo[row][col] != -1 {
		return memo[row][col]
	}
	answer := memoHelper(grid, rows, cols, row+1, col, memo) + memoHelper(grid, rows, cols, row, col+1, memo)
	memo[row][col] = answer
	return answer
}
```

**Time:** O(m*n). **Space:** O(m*n+m+n).

## 3. Build a table

The table counts prefix paths. A blocked cell resets its count to zero. Replace recursive calls with already-filled entries.

[Open 03-tabulation.go](03-tabulation.go) · [Trace this version](TRACE.md#tabulated)

```go
package main

import "math/big"

func solveTabulated(grid [][]int) int {
	rows, cols := len(grid), len(grid[0])
	dp := make([][]big.Int, rows)
	for row := range dp {
		dp[row] = make([]big.Int, cols)
		for col := 0; col < cols; col++ {
			if grid[row][col] == 1 {
				continue
			}
			if row == 0 && col == 0 {
				dp[row][col].SetInt64(1)
				continue
			}
			if row > 0 {
				dp[row][col].Add(&dp[row][col], &dp[row-1][col])
			}
			if col > 0 {
				dp[row][col].Add(&dp[row][col], &dp[row][col-1])
			}
		}
	}
	return int(dp[rows-1][cols-1].Int64())
}
```

**Time:** O(m*n) big-integer additions. **Space:** O(m*n) big-integer cells.

## 4. Reduce space or use a simpler alternative

The number of bits per big.Int also affects arithmetic time and storage. An obstacle must clear an old rolling value rather than merely skipping its update.

[Open 04-optimized.go](04-optimized.go) · [Trace this version](TRACE.md#optimized)

```go
package main

import "math/big"

func solveOptimized(grid [][]int) int {
	cols := len(grid[0])
	dp := make([]big.Int, cols)
	dp[0].SetInt64(1)
	for _, row := range grid {
		for col, value := range row {
			if value == 1 {
				dp[col].SetInt64(0)
			} else if col > 0 {
				dp[col].Add(&dp[col], &dp[col-1])
			}
		}
	}
	return int(dp[cols-1].Int64())
}
```

**Time:** O(m*n) big-integer additions. **Space:** O(n) big-integer cells.

## Why the recurrence works

Use the path-count recurrence only for open cells. A blocked cell contributes zero even when it is the start or destination. Top-down suffix states are reached from the start; with the stated final-answer bound, their counts fit the returned int. Forward tables can accumulate enormous prefix counts in a region that is later blocked from the exit, so the table and rolling versions use big.Int internally. Conversion at the final cell relies on the official 32-bit answer bound.

## Compare the versions

| Version | Time | Space, including recursion |
| --- | --- | --- |
| Recursive | O(2^(m+n)) | O(m+n) stack |
| Memo | O(m*n) | O(m*n+m+n) |
| Tabulated | O(m*n) big-integer additions | O(m*n) big-integer cells |
| Optimized | O(m*n) big-integer additions | O(n) big-integer cells |

Unless stated otherwise, n is input length; m/n are the two string or grid dimensions. Other symbols are defined in the problem-specific notes below. Space excludes input; output is called out when it dominates. Big-integer bounds count arithmetic operations/cells; their bit length adds cost.

## Edge cases and implementation notes

The number of bits per big.Int also affects arithmetic time and storage. An obstacle must clear an old rolling value rather than merely skipping its update.

Use inputs within the [official statement](https://leetcode.com/problems/unique-paths-ii/) unless an extension is described here. All versions preserve input. String indexing uses bytes for the stated ASCII constraints. The small recursive demo is for learning; check its complexity before trying large inputs.

Some intermediate counts can exceed the final answer’s bound. The relevant versions use `math/big` to keep those additions exact; the final result is converted to `int` under the statement’s answer bound. This numeric detail does not change the recurrence.

## Run, trace, then rewrite

From this `solution/` directory:

```sh
go run .
go test ./...
go vet ./...
```

Use `go run .` to include the numbered source files and helpers. Read the [trace](TRACE.md), cover the code, and rebuild each version yourself. When adapting to LeetCode, rename the chosen `solve...` entry point to the required signature and include its helper functions/imports. Do not paste multiple `package main` lines into one file.

The [tests](main_test.go) compare every version with expected answers and check input preservation. `bash verify.sh` from the [DP directory](../../README.md) verifies all 56 modules. Go 1.20 or later is supported; only standard-library packages are used.

**Explain aloud:** Why must an obstacle overwrite the rolling state with zero? Then state the base case, dependency order, and time/space cost. Record your own attempt in [NOTES.md](../../NOTES.md).
