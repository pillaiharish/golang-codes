# Q22. 221. Maximal Square — simple progression

[Question](../README.md) · [All solutions](../../SOLUTIONS.md) · [Step-by-step trace](TRACE.md) · [Tests](main_test.go)

Find the area of the largest square containing only '1' cells in a binary character matrix.

Read and write one version at a time: **recursion → memoization → tabulation → optimization**. The numbered files are separate implementations. `main.go` only runs the same example through them.

## Understand the state first

| State | Meaning |
| --- | --- |
| What to remember | side(row,col): largest square with this top-left corner |
| Choice / recurrence | For a 1: 1 + min(down,right,diagonal) |
| Base case | A 0 or outside cell gives side 0 |

## Small example

```go
solveRecursive([]string{"11","11"}) // 4
```

| Cell in a 2×2 all-ones matrix | Side length |
| --- | --- |
| (1,1) | 1 |
| (1,0), (0,1) | 1 |
| (0,0) | 1+min(1,1,1)=2 |
| Answer | 2²=4 |

Use the [execution trace](TRACE.md) to follow this module’s actual demo input through each version. The table above explains the central recurrence.

## 1. Simple recursion

Start with the base case, then write the choices from the state table. Do not add a cache yet. Follow a single branch to its base case before tracing the other branches.

[Open 01-recursion.go](01-recursion.go) · [Trace this version](TRACE.md#recursive)

```go
package main

func solveRecursive(matrix []string) int {
	rows, cols := len(matrix), len(matrix[0])
	best := 0
	for row := 0; row < rows; row++ {
		for col := 0; col < cols; col++ {
			best = maxInt(best, recurse(matrix, rows, cols, row, col))
		}
	}
	return best * best
}

func recurse(matrix []string, rows, cols int, row, col int) int {
	if row >= rows || col >= cols || matrix[row][col] == '0' {
		return 0
	}
	answer := 1 + minInt(recurse(matrix, rows, cols, row+1, col), minInt(recurse(matrix, rows, cols, row, col+1), recurse(matrix, rows, cols, row+1, col+1)))
	return answer
}
```

**Time:** O(m*n*3^(m+n)) upper bound. **Space:** O(m+n) stack.

## 2. Add memoization

Keep the same recursive choices. Before solving a state, check its saved answer; after solving it, store the result. The memo starts at `-1`; valid stored answers here are nonnegative, so zero remains a valid cached answer.

[Open 02-memoization.go](02-memoization.go) · [Trace this version](TRACE.md#memo)

```go
package main

func solveMemo(matrix []string) int {
	rows, cols := len(matrix), len(matrix[0])
	memo := make([][]int, rows)
	for row := range memo {
		memo[row] = make([]int, cols)
		for col := range memo[row] {
			memo[row][col] = -1
		}
	}
	best := 0
	for row := 0; row < rows; row++ {
		for col := 0; col < cols; col++ {
			best = maxInt(best, memoHelper(matrix, rows, cols, row, col, memo))
		}
	}
	return best * best
}

func memoHelper(matrix []string, rows, cols int, row, col int, memo [][]int) int {
	if row >= rows || col >= cols || matrix[row][col] == '0' {
		return 0
	}
	if memo[row][col] != -1 {
		return memo[row][col]
	}
	answer := 1 + minInt(memoHelper(matrix, rows, cols, row+1, col, memo), minInt(memoHelper(matrix, rows, cols, row, col+1, memo), memoHelper(matrix, rows, cols, row+1, col+1, memo)))
	memo[row][col] = answer
	return answer
}
```

**Time:** O(m*n). **Space:** O(m*n+m+n).

## 3. Build a table

Work from bottom-right to top-left. Track the maximum side and return its square as area. Replace recursive calls with already-filled entries.

[Open 03-tabulation.go](03-tabulation.go) · [Trace this version](TRACE.md#tabulated)

```go
package main

func solveTabulated(matrix []string) int {
	rows, cols := len(matrix), len(matrix[0])
	dp := make([][]int, rows+1)
	for row := range dp {
		dp[row] = make([]int, cols+1)
	}
	best := 0
	for row := rows - 1; row >= 0; row-- {
		for col := cols - 1; col >= 0; col-- {
			if matrix[row][col] == '1' {
				dp[row][col] = 1 + minInt(dp[row+1][col], minInt(dp[row][col+1], dp[row+1][col+1]))
				best = maxInt(best, dp[row][col])
			}
		}
	}
	return best * best
}
```

**Time:** O(m*n). **Space:** O(m*n).

## 4. Reduce space or use a simpler alternative

The runnable API accepts []string for readable ASCII matrix literals; LeetCode’s [][]byte can use the same indexing recurrence. Save the old below value before overwriting it so it becomes the next diagonal.

[Open 04-optimized.go](04-optimized.go) · [Trace this version](TRACE.md#optimized)

```go
package main

func solveOptimized(matrix []string) int {
	cols := len(matrix[0])
	dp := make([]int, cols+1)
	best := 0
	for row := len(matrix) - 1; row >= 0; row-- {
		diagonal := 0
		for col := cols - 1; col >= 0; col-- {
			below := dp[col]
			if matrix[row][col] == '1' {
				dp[col] = 1 + minInt(dp[col], minInt(dp[col+1], diagonal))
				best = maxInt(best, dp[col])
			} else {
				dp[col] = 0
			}
			diagonal = below
		}
	}
	return best * best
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

Here side(r,c) means the largest all-ones square whose top-left corner is (r,c). A zero cell supports no square. A one cell extends a square only as far as all three neighboring squares—down, right and diagonal—permit. Taking their minimum enforces both edges and the interior. This is the reversed orientation of the common bottom-right-ending state. Track the largest side, then square it to return area.

## Compare the versions

| Version | Time | Space, including recursion |
| --- | --- | --- |
| Recursive | O(m*n*3^(m+n)) upper bound | O(m+n) stack |
| Memo | O(m*n) | O(m*n+m+n) |
| Tabulated | O(m*n) | O(m*n) |
| Optimized | O(m*n) | O(n) |

Unless stated otherwise, n is input length; m/n are the two string or grid dimensions. Other symbols are defined in the problem-specific notes below. Space excludes input; output is called out when it dominates. Big-integer bounds count arithmetic operations/cells; their bit length adds cost.

## Edge cases and implementation notes

The runnable API accepts []string for readable ASCII matrix literals; LeetCode’s [][]byte can use the same indexing recurrence. Save the old below value before overwriting it so it becomes the next diagonal.

Use inputs within the [official statement](https://leetcode.com/problems/maximal-square/) unless an extension is described here. All versions preserve input. String indexing uses bytes for the stated ASCII constraints. The small recursive demo is for learning; check its complexity before trying large inputs.

## Run, trace, then rewrite

From this `solution/` directory:

```sh
go run .
go test ./...
go vet ./...
```

Use `go run .` to include the numbered source files and helpers. Read the [trace](TRACE.md), cover the code, and rebuild each version yourself. When adapting to LeetCode, rename the chosen `solve...` entry point to the required signature and include its helper functions/imports. Do not paste multiple `package main` lines into one file.

The [tests](main_test.go) compare every version with expected answers and check input preservation. `bash verify.sh` from the [DP directory](../../README.md) verifies all 56 modules. Go 1.20 or later is supported; only standard-library packages are used.

**Explain aloud:** Why do top and left alone fail without the diagonal? Then state the base case, dependency order, and time/space cost. Record your own attempt in [NOTES.md](../../NOTES.md).
