# Q41. 72. Edit Distance — simple progression

[Question](../README.md) · [All solutions](../../SOLUTIONS.md) · [Step-by-step trace](TRACE.md) · [Tests](main_test.go)

Find the minimum insertions, deletions and replacements to transform one string into another.

Read and write one version at a time: **recursion → memoization → tabulation → optimization**. The numbered files are separate implementations. `main.go` only runs the same example through them.

## Understand the state first

| State | Meaning |
| --- | --- |
| What to remember | cost(i,j): edits to turn source suffix a[i:] into target suffix b[j:] |
| Choice / recurrence | Equal: diagonal; otherwise 1+min(delete,insert,replace) |
| Base case | An empty side needs all remaining insertions or deletions |

## Small example

```go
solveRecursive("cat","cut") // 1
```

| Prefix of cat / cut | Empty | c | cu | cut |
| --- | --- | --- | --- | --- |
| Empty | 0 | 1 | 2 | 3 |
| c | 1 | 0 | 1 | 2 |
| ca | 2 | 1 | 1 | 2 |
| cat | 3 | 2 | 2 | 1 |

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
		deleteCost := recurse(a, b, firstIndex+1, secondIndex)
		insertCost := recurse(a, b, firstIndex, secondIndex+1)
		replaceCost := recurse(a, b, firstIndex+1, secondIndex+1)
		answer = 1 + minInt(deleteCost, minInt(insertCost, replaceCost))
	}
	return answer
}
```

**Time:** O(3^(m+n)) upper bound. **Space:** O(m+n) stack.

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
		deleteCost := memoHelper(a, b, firstIndex+1, secondIndex, memo)
		insertCost := memoHelper(a, b, firstIndex, secondIndex+1, memo)
		replaceCost := memoHelper(a, b, firstIndex+1, secondIndex+1, memo)
		answer = 1 + minInt(deleteCost, minInt(insertCost, replaceCost))
	}
	memo[firstIndex][secondIndex] = answer
	return answer
}
```

**Time:** O(m*n+m+n). **Space:** O((m+1)*(n+1)).

## 3. Build a table

The table uses prefixes: first row/column are edit counts from/to an empty string. Replace recursive calls with already-filled entries.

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
				dp[firstIndex][secondIndex] = 1 + minInt(dp[firstIndex-1][secondIndex], minInt(dp[firstIndex][secondIndex-1], dp[firstIndex-1][secondIndex-1]))
			}
		}
	}
	return dp[len(a)][len(b)]
}
```

**Time:** O(m*n+m+n). **Space:** O((m+1)*(n+1)).

## 4. Reduce space or use a simpler alternative

The cost is symmetric, so the shorter string can be the column axis. Save the old diagonal before overwriting dp[j]. Reconstructing the edit sequence requires retaining parents or a reconstruction algorithm, beyond this distance-only API.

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
				dp[secondIndex] = 1 + minInt(dp[secondIndex], minInt(dp[secondIndex-1], diagonal))
			}
			diagonal = old
		}
	}
	return dp[len(b)]
}
```

**Time:** O(m*n+m+n). **Space:** O(min(m,n)+1).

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

State (i,j) is the minimum edits to transform source suffix a[i:] into target suffix b[j:]. Matching characters require no operation. On mismatch, deleting consumes only a character, inserting consumes only a target character, and replacing consumes both. Each costs one. Empty-side cases require all remaining insertions or deletions. The table uses prefix lengths with the same operation meanings; initialize its first column to i and first row to j.

## Compare the versions

| Version | Time | Space, including recursion |
| --- | --- | --- |
| Recursive | O(3^(m+n)) upper bound | O(m+n) stack |
| Memo | O(m*n+m+n) | O((m+1)*(n+1)) |
| Tabulated | O(m*n+m+n) | O((m+1)*(n+1)) |
| Optimized | O(m*n+m+n) | O(min(m,n)+1) |

Unless stated otherwise, n is input length; m/n are the two string or grid dimensions. Other symbols are defined in the problem-specific notes below. Space excludes input; output is called out when it dominates. Big-integer bounds count arithmetic operations/cells; their bit length adds cost.

## Edge cases and implementation notes

The cost is symmetric, so the shorter string can be the column axis. Save the old diagonal before overwriting dp[j]. Reconstructing the edit sequence requires retaining parents or a reconstruction algorithm, beyond this distance-only API.

Use inputs within the [official statement](https://leetcode.com/problems/edit-distance/) unless an extension is described here. All versions preserve input. String indexing uses bytes for the stated ASCII constraints. The small recursive demo is for learning; check its complexity before trying large inputs.

## Run, trace, then rewrite

From this `solution/` directory:

```sh
go run .
go test ./...
go vet ./...
```

Use `go run .` to include the numbered source files and helpers. Read the [trace](TRACE.md), cover the code, and rebuild each version yourself. When adapting to LeetCode, rename the chosen `solve...` entry point to the required signature and include its helper functions/imports. Do not paste multiple `package main` lines into one file.

The [tests](main_test.go) compare every version with expected answers and check input preservation. `bash verify.sh` from the [DP directory](../../README.md) verifies all 56 modules. Go 1.20 or later is supported; only standard-library packages are used.

**Explain aloud:** Which prefix moves correspond to each allowed edit? Then state the base case, dependency order, and time/space cost. Record your own attempt in [NOTES.md](../../NOTES.md).
