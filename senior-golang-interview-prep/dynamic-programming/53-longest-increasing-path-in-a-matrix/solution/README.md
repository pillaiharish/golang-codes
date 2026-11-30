# Q53. 329. Longest Increasing Path in a Matrix — simple progression

[Question](../README.md) · [All solutions](../../SOLUTIONS.md) · [Step-by-step trace](TRACE.md) · [Tests](main_test.go)

Find the longest strictly increasing path using four-neighbor moves; measure length in cells.

Read and write one version at a time: **recursion → memoization → tabulation → optimization**. The numbered files are separate implementations. `main.go` only runs the same example through them.

## Understand the state first

| State | Meaning |
| --- | --- |
| What to remember | best(row,col): increasing path length starting here |
| Choice / recurrence | 1+max(path from a strictly larger neighbor) |
| Base case | A cell with no larger neighbor has length 1 |

## Small example

```go
solveRecursive([][]int{{1,2},{4,3}}) // 4
```

| Matrix [[1,2],[4,3]] value | Larger neighbor used | Path length |
| --- | --- | --- |
| 4 | None | 1 |
| 3 | 4 | 2 |
| 2 | 3 | 3 |
| 1 | 2 | 4 |

Use the [execution trace](TRACE.md) to follow this module’s actual demo input through each version. The table above explains the central recurrence.

## 1. Simple recursion

Start with the base case, then write the choices from the state table. Do not add a cache yet. Follow a single branch to its base case before tracing the other branches.

[Open 01-recursion.go](01-recursion.go) · [Trace this version](TRACE.md#recursive)

```go
package main

func solveRecursive(matrix [][]int) int {
	rows, cols := len(matrix), len(matrix[0])
	answer := 0
	for row := 0; row < rows; row++ {
		for col := 0; col < cols; col++ {
			answer = maxInt(answer, recurse(matrix, rows, cols, row, col))
		}
	}
	return answer
}

func recurse(matrix [][]int, rows, cols int, row, col int) int {
	best := 1
	for _, d := range directions {
		nr, nc := row+d[0], col+d[1]
		if inside(nr, nc, rows, cols) && matrix[nr][nc] > matrix[row][col] {
			best = maxInt(best, 1+recurse(matrix, rows, cols, nr, nc))
		}
	}
	return best
}
```

**Time:** O(V*4^V) upper bound. **Space:** O(V) stack.

## 2. Add memoization

Keep the same recursive choices. Before solving a state, check its saved answer; after solving it, store the result. The memo starts at `-1`; valid stored answers here are nonnegative, so zero remains a valid cached answer.

[Open 02-memoization.go](02-memoization.go) · [Trace this version](TRACE.md#memo)

```go
package main

func solveMemo(matrix [][]int) int {
	rows, cols := len(matrix), len(matrix[0])
	memo := make([][]int, rows)
	for row := range memo {
		memo[row] = make([]int, cols)
		for col := range memo[row] {
			memo[row][col] = -1
		}
	}
	answer := 0
	for row := 0; row < rows; row++ {
		for col := 0; col < cols; col++ {
			answer = maxInt(answer, memoHelper(matrix, rows, cols, row, col, memo))
		}
	}
	return answer
}

func memoHelper(matrix [][]int, rows, cols int, row, col int, memo [][]int) int {
	if memo[row][col] != -1 {
		return memo[row][col]
	}
	best := 1
	for _, d := range directions {
		nr, nc := row+d[0], col+d[1]
		if inside(nr, nc, rows, cols) && matrix[nr][nc] > matrix[row][col] {
			best = maxInt(best, 1+memoHelper(matrix, rows, cols, nr, nc, memo))
		}
	}
	memo[row][col] = best
	return best
}
```

**Time:** O(V). **Space:** O(V) cache + stack.

## 3. Build a table

Sort cells from larger to smaller before filling the table. Strict increase prevents cycles. Replace recursive calls with already-filled entries.

[Open 03-tabulation.go](03-tabulation.go) · [Trace this version](TRACE.md#tabulated)

```go
package main

import "sort"

func solveTabulated(matrix [][]int) int {
	rows, cols := len(matrix), len(matrix[0])
	cells := make([]cell, 0, rows*cols)
	dp := make([][]int, rows)
	for row := 0; row < rows; row++ {
		dp[row] = make([]int, cols)
		for col := 0; col < cols; col++ {
			cells = append(cells, cell{row, col})
		}
	}
	sort.Slice(cells, func(index, otherIndex int) bool {
		a, b := cells[index], cells[otherIndex]
		return matrix[a.row][a.col] > matrix[b.row][b.col]
	})
	answer := 0
	for _, value := range cells {
		dp[value.row][value.col] = 1
		for _, d := range directions {
			nr, nc := value.row+d[0], value.col+d[1]
			if inside(nr, nc, rows, cols) && matrix[nr][nc] > matrix[value.row][value.col] {
				dp[value.row][value.col] = maxInt(dp[value.row][value.col], 1+dp[nr][nc])
			}
		}
		answer = maxInt(answer, dp[value.row][value.col])
	}
	return answer
}
```

**Time:** O(V log V). **Space:** O(V).

## 4. Reduce space or use a simpler alternative

V=m*n. Topological layers remove sorting and recursion but do not reduce asymptotic memory below O(V). A cached path length can be reused by many starting cells; a global visited flag that merely skips repeated cells would lose answers.

[Open 04-optimized.go](04-optimized.go) · [Trace this version](TRACE.md#optimized)

```go
package main

func solveOptimized(matrix [][]int) int {
	rows, cols := len(matrix), len(matrix[0])
	degree := make([][]int, rows)
	queue := make([]cell, 0, rows*cols)
	for row := 0; row < rows; row++ {
		degree[row] = make([]int, cols)
		for col := 0; col < cols; col++ {
			for _, d := range directions {
				nr, nc := row+d[0], col+d[1]
				if inside(nr, nc, rows, cols) && matrix[nr][nc] > matrix[row][col] {
					degree[row][col]++
				}
			}
			if degree[row][col] == 0 {
				queue = append(queue, cell{row, col})
			}
		}
	}
	head, layers := 0, 0
	for head < len(queue) {
		end := len(queue)
		layers++
		for head < end {
			value := queue[head]
			head++
			for _, d := range directions {
				nr, nc := value.row+d[0], value.col+d[1]
				if inside(nr, nc, rows, cols) && matrix[nr][nc] < matrix[value.row][value.col] {
					degree[nr][nc]--
					if degree[nr][nc] == 0 {
						queue = append(queue, cell{nr, nc})
					}
				}
			}
		}
	}
	return layers
}
```

**Time:** O(V). **Space:** O(V) degree + queue.

## Small helpers used above

These are plain helpers for comparison or problem-specific preparation. Recursive and memoized versions have their own recurrence functions.

[helpers.go](helpers.go)

```go
package main

var directions = [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}

type cell struct{ row, col int }

func inside(row, col, rows, cols int) bool { return row >= 0 && row < rows && col >= 0 && col < cols }

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
```

## Why the recurrence works

Each cell is a vertex with edges to strictly larger four-neighbors. Strict increase makes a directed cycle impossible. best(r,c) is one plus the longest path from any larger neighbor, defaulting to one. Memoization evaluates each cell once; no path-specific visited set is needed. Tabulation sorts cells from larger to smaller so dependencies are ready. The optimized iterative alternative removes local maxima in topological layers: a smaller cell becomes ready only after every larger successor is removed, so its layer is one more than the maximum successor layer.

## Compare the versions

| Version | Time | Space, including recursion |
| --- | --- | --- |
| Recursive | O(V*4^V) upper bound | O(V) stack |
| Memo | O(V) | O(V) cache + stack |
| Tabulated | O(V log V) | O(V) |
| Optimized | O(V) | O(V) degree + queue |

Unless stated otherwise, n is input length; m/n are the two string or grid dimensions. Other symbols are defined in the problem-specific notes below. Space excludes input; output is called out when it dominates. Big-integer bounds count arithmetic operations/cells; their bit length adds cost.

## Edge cases and implementation notes

V=m*n. Topological layers remove sorting and recursion but do not reduce asymptotic memory below O(V). A cached path length can be reused by many starting cells; a global visited flag that merely skips repeated cells would lose answers.

Use inputs within the [official statement](https://leetcode.com/problems/longest-increasing-path-in-a-matrix/) unless an extension is described here. All versions preserve input. String indexing uses bytes for the stated ASCII constraints. The small recursive demo is for learning; check its complexity before trying large inputs.

## Run, trace, then rewrite

From this `solution/` directory:

```sh
go run .
go test ./...
go vet ./...
```

Use `go run .` to include the numbered source files and helpers. Read the [trace](TRACE.md), cover the code, and rebuild each version yourself. When adapting to LeetCode, rename the chosen `solve...` entry point to the required signature and include its helper functions/imports. Do not paste multiple `package main` lines into one file.

The [tests](main_test.go) compare every version with expected answers and check input preservation. `bash verify.sh` from the [DP directory](../../README.md) verifies all 56 modules. Go 1.20 or later is supported; only standard-library packages are used.

**Explain aloud:** Why can a strictly increasing path never cycle? Then state the base case, dependency order, and time/space cost. Record your own attempt in [NOTES.md](../../NOTES.md).
