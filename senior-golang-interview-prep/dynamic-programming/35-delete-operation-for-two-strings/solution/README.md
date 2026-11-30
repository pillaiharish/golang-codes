# Q35. 583. Delete Operation for Two Strings — simple progression

[Question](../README.md) · [All solutions](../../SOLUTIONS.md) · [Step-by-step trace](TRACE.md) · [Tests](main_test.go)

Find the fewest deletions needed to make two strings equal.

Read and write one version at a time: **recursion → memoization → tabulation → optimization**. The numbered files are separate implementations. `main.go` only runs the same example through them.

## Understand the state first

| State | Meaning |
| --- | --- |
| What to remember | cost(i,j): deletions to make the remaining suffixes equal |
| Choice / recurrence | Equal characters cost 0; otherwise delete from either side and add 1 |
| Base case | An empty side requires deleting the other suffix |

## Small example

```go
solveRecursive("abc","adc") // 2
```

| Strings | Operation | Remaining strings |
| --- | --- | --- |
| abc, adc | Keep matching a | bc, dc |
| bc, dc | Delete b and d | c, c |
| c, c | Keep matching c | Empty, empty |
| Total | Two deletions | 2 |

Use the [execution trace](TRACE.md) to follow this module’s actual demo input through each version. The table above explains the central recurrence.

## 1. Simple recursion

Start with the base case, then write the choices from the state table. Do not add a cache yet. Follow a single branch to its base case before tracing the other branches.

[Open 01-recursion.go](01-recursion.go) · [Trace this version](TRACE.md#recursive)

```go
package main

func solveRecursive(a, b string) int {
	return recurse(a, b, 0, 0)
}

func recurse(a, b string, firstIndex, secondIndex int) int {
	if firstIndex == len(a) {
		return len(b) - secondIndex
	}
	if secondIndex == len(b) {
		return len(a) - firstIndex
	}
	answer := 0
	if a[firstIndex] == b[secondIndex] {
		answer = recurse(a, b, firstIndex+1, secondIndex+1)
	} else {
		answer = 1 + minInt(recurse(a, b, firstIndex+1, secondIndex), recurse(a, b, firstIndex, secondIndex+1))
	}
	return answer
}
```

**Time:** O(2^(m+n)). **Space:** O(m+n) stack.

## 2. Add memoization

Keep the same recursive choices. Before solving a state, check its saved answer; after solving it, store the result. The memo starts at `-1`; valid stored answers here are nonnegative, so zero remains a valid cached answer.

[Open 02-memoization.go](02-memoization.go) · [Trace this version](TRACE.md#memo)

```go
package main

func solveMemo(a, b string) int {
	memo := make([][]int, len(a)+1)
	for row := range memo {
		memo[row] = make([]int, len(b)+1)
		for col := range memo[row] {
			memo[row][col] = -1
		}
	}
	return memoHelper(a, b, 0, 0, memo)
}

func memoHelper(a, b string, firstIndex, secondIndex int, memo [][]int) int {
	if firstIndex == len(a) {
		return len(b) - secondIndex
	}
	if secondIndex == len(b) {
		return len(a) - firstIndex
	}
	if memo[firstIndex][secondIndex] != -1 {
		return memo[firstIndex][secondIndex]
	}
	answer := 0
	if a[firstIndex] == b[secondIndex] {
		answer = memoHelper(a, b, firstIndex+1, secondIndex+1, memo)
	} else {
		answer = 1 + minInt(memoHelper(a, b, firstIndex+1, secondIndex, memo), memoHelper(a, b, firstIndex, secondIndex+1, memo))
	}
	memo[firstIndex][secondIndex] = answer
	return answer
}
```

**Time:** O(m*n). **Space:** O(m*n+m+n).

## 3. Build a table

The table uses prefix lengths. Initialize row/column to the cost of deleting that entire prefix. Replace recursive calls with already-filled entries.

[Open 03-tabulation.go](03-tabulation.go) · [Trace this version](TRACE.md#tabulated)

```go
package main

func solveTabulated(a, b string) int {
	dp := make([][]int, len(a)+1)
	for firstIndex := range dp {
		dp[firstIndex] = make([]int, len(b)+1)
		dp[firstIndex][0] = firstIndex
	}
	for secondIndex := 0; secondIndex <= len(b); secondIndex++ {
		dp[0][secondIndex] = secondIndex
	}
	for firstIndex := 1; firstIndex <= len(a); firstIndex++ {
		for secondIndex := 1; secondIndex <= len(b); secondIndex++ {
			if a[firstIndex-1] == b[secondIndex-1] {
				dp[firstIndex][secondIndex] = dp[firstIndex-1][secondIndex-1]
			} else {
				dp[firstIndex][secondIndex] = 1 + minInt(dp[firstIndex-1][secondIndex], dp[firstIndex][secondIndex-1])
			}
		}
	}
	return dp[len(a)][len(b)]
}
```

**Time:** O(m*n). **Space:** O(m*n).

## 4. Reduce space or use a simpler alternative

Unlike Edit Distance, replacement is not available. Turning b into d costs two deletions across the two strings, not one replacement. ASCII indexing matches the stated input.

[Open 04-optimized.go](04-optimized.go) · [Trace this version](TRACE.md#optimized)

```go
package main

func solveOptimized(a, b string) int {
	if len(a) < len(b) {
		a, b = b, a
	}
	dp := make([]int, len(b)+1)
	for secondIndex := range dp {
		dp[secondIndex] = secondIndex
	}
	for firstIndex := 1; firstIndex <= len(a); firstIndex++ {
		diagonal := dp[0]
		dp[0] = firstIndex
		for secondIndex := 1; secondIndex <= len(b); secondIndex++ {
			old := dp[secondIndex]
			if a[firstIndex-1] == b[secondIndex-1] {
				dp[secondIndex] = diagonal
			} else {
				dp[secondIndex] = 1 + minInt(dp[secondIndex], dp[secondIndex-1])
			}
			diagonal = old
		}
	}
	return dp[len(b)]
}
```

**Time:** O(m*n). **Space:** O(min(m,n)).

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

The direct state is the minimum deletions needed to make two suffixes equal. Matching boundary characters may be kept; on mismatch, at least one must be deleted, costing one plus its successor state. If one side is empty, delete every remaining character on the other side. Equivalently, keep a longest common subsequence of length L and delete all other characters: m+n-2L. The source implements the direct cost recurrence so the allowed operations stay visible.

## Compare the versions

| Version | Time | Space, including recursion |
| --- | --- | --- |
| Recursive | O(2^(m+n)) | O(m+n) stack |
| Memo | O(m*n) | O(m*n+m+n) |
| Tabulated | O(m*n) | O(m*n) |
| Optimized | O(m*n) | O(min(m,n)) |

Unless stated otherwise, n is input length; m/n are the two string or grid dimensions. Other symbols are defined in the problem-specific notes below. Space excludes input; output is called out when it dominates. Big-integer bounds count arithmetic operations/cells; their bit length adds cost.

## Edge cases and implementation notes

Unlike Edit Distance, replacement is not available. Turning b into d costs two deletions across the two strings, not one replacement. ASCII indexing matches the stated input.

Use inputs within the [official statement](https://leetcode.com/problems/delete-operation-for-two-strings/) unless an extension is described here. All versions preserve input. String indexing uses bytes for the stated ASCII constraints. The small recursive demo is for learning; check its complexity before trying large inputs.

## Run, trace, then rewrite

From this `solution/` directory:

```sh
go run .
go test ./...
go vet ./...
```

Use `go run .` to include the numbered source files and helpers. Read the [trace](TRACE.md), cover the code, and rebuild each version yourself. When adapting to LeetCode, rename the chosen `solve...` entry point to the required signature and include its helper functions/imports. Do not paste multiple `package main` lines into one file.

The [tests](main_test.go) compare every version with expected answers and check input preservation. `bash verify.sh` from the [DP directory](../../README.md) verifies all 56 modules. Go 1.20 or later is supported; only standard-library packages are used.

**Explain aloud:** Why does each character outside a common subsequence require a deletion? Then state the base case, dependency order, and time/space cost. Record your own attempt in [NOTES.md](../../NOTES.md).
