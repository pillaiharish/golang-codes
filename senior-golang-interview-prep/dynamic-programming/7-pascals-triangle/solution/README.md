# Q7. 118. Pascal’s Triangle — simple progression

[Question](../README.md) · [All solutions](../../SOLUTIONS.md) · [Step-by-step trace](TRACE.md) · [Tests](main_test.go)

Construct the requested number of rows of Pascal’s triangle.

Read and write one version at a time: **recursion → memoization → tabulation → optimization**. The numbered files are separate implementations. `main.go` only runs the same example through them.

## Understand the state first

| State | Meaning |
| --- | --- |
| What to remember | value(row,col): the number at one triangle position |
| Choice / recurrence | value(row-1,col-1) + value(row-1,col) |
| Base case | Both edges of every row are 1 |

## Small example

```go
solveRecursive(4) // [[1] [1 1] [1 2 1] [1 3 3 1]]
```

| Row | Construction |
| --- | --- |
| 0 | [1] |
| 1 | [1,1] |
| 2 | [1,1+1,1] = [1,2,1] |
| 3 | [1,1+2,2+1,1] = [1,3,3,1] |

Use the [execution trace](TRACE.md) to follow this module’s actual demo input through each version. The table above explains the central recurrence.

## 1. Simple recursion

Start with the base case, then write the choices from the state table. Do not add a cache yet. Follow a single branch to its base case before tracing the other branches.

[Open 01-recursion.go](01-recursion.go) · [Trace this version](TRACE.md#recursive)

```go
package main

func solveRecursive(rows int) [][]int {
	result := make([][]int, rows)
	for row := range result {
		result[row] = make([]int, row+1)
		for col := range result[row] {
			result[row][col] = recurse(row, col)
		}
	}
	return result
}

func recurse(row, col int) int {
	if col == 0 || col == row {
		return 1
	}
	answer := recurse(row-1, col-1) + recurse(row-1, col)
	return answer
}
```

**Time:** O(r^2*2^r) upper bound. **Space:** O(r) stack + O(r^2) output.

## 2. Add memoization

Keep the same recursive choices. Before solving a state, check its saved answer; after solving it, store the result. The memo starts at `-1`; valid stored answers here are nonnegative, so zero remains a valid cached answer.

[Open 02-memoization.go](02-memoization.go) · [Trace this version](TRACE.md#memo)

```go
package main

func solveMemo(rows int) [][]int {
	memo := make([][]int, rows)
	for row := range memo {
		memo[row] = make([]int, rows)
		for col := range memo[row] {
			memo[row][col] = -1
		}
	}
	result := make([][]int, rows)
	for row := range result {
		result[row] = make([]int, row+1)
		for col := range result[row] {
			result[row][col] = memoHelper(row, col, memo)
		}
	}
	return result
}

func memoHelper(row, col int, memo [][]int) int {
	if col == 0 || col == row {
		return 1
	}
	if memo[row][col] != -1 {
		return memo[row][col]
	}
	answer := memoHelper(row-1, col-1, memo) + memoHelper(row-1, col, memo)
	memo[row][col] = answer
	return answer
}
```

**Time:** O(r^2). **Space:** O(r^2) cache/output + O(r) stack.

## 3. Build a table

Build rows from top to bottom; the output itself stores the previous rows. Replace recursive calls with already-filled entries.

[Open 03-tabulation.go](03-tabulation.go) · [Trace this version](TRACE.md#tabulated)

```go
package main

func solveTabulated(rows int) [][]int {
	result := make([][]int, rows)
	for row := range result {
		result[row] = make([]int, row+1)
		result[row][0], result[row][row] = 1, 1
		for col := 1; col < row; col++ {
			result[row][col] = result[row-1][col-1] + result[row-1][col]
		}
	}
	return result
}
```

**Time:** O(r^2). **Space:** O(r^2) output; O(1) extra.

## 4. Check whether space can be reduced

No separate optimized function is useful when every row must be returned: the output alone requires quadratic space. A rolling row would discard required output. Zero rows is an explicitly supported extension.

## Why the recurrence works

A cell in row r and column c receives contributions from the two cells directly above it. Edges have only one route and equal 1. Recursion defines each requested cell independently; memoization shares repeated cells across the output. Tabulation builds previous rows first and uses the returned triangle itself as its storage.

## Compare the versions

| Version | Time | Space, including recursion |
| --- | --- | --- |
| Recursive | O(r^2*2^r) upper bound | O(r) stack + O(r^2) output |
| Memo | O(r^2) | O(r^2) cache/output + O(r) stack |
| Tabulated | O(r^2) | O(r^2) output; O(1) extra |

Unless stated otherwise, n is input length; m/n are the two string or grid dimensions. Other symbols are defined in the problem-specific notes below. Space excludes input; output is called out when it dominates. Big-integer bounds count arithmetic operations/cells; their bit length adds cost.

## Input and numeric assumptions

Use inputs within the [official statement](https://leetcode.com/problems/pascals-triangle/) unless an extension is described here. All versions preserve input. String indexing uses bytes for the stated ASCII constraints. The small recursive demo is for learning; check its complexity before trying large inputs.

## Run, trace, then rewrite

From this `solution/` directory:

```sh
go run .
go test ./...
go vet ./...
```

Use `go run .` to include the numbered source files and helpers. Read the [trace](TRACE.md), cover the code, and rebuild each version yourself. When adapting to LeetCode, rename the chosen `solve...` entry point to the required signature and include its helper functions/imports. Do not paste multiple `package main` lines into one file.

The [tests](main_test.go) compare every version with expected answers and check input preservation. `bash verify.sh` from the [DP directory](../../README.md) verifies all 56 modules. Go 1.20 or later is supported; only standard-library packages are used.

**Explain aloud:** Which space is output space and which is auxiliary space? Then state the base case, dependency order, and time/space cost. Record your own attempt in [NOTES.md](../../NOTES.md).
