# Q37. 1035. Uncrossed Lines — simple progression

[Question](../README.md) · [All solutions](../../SOLUTIONS.md) · [Step-by-step trace](TRACE.md) · [Tests](main_test.go)

Match equal values across two arrays without crossing lines; maximize matches.

Read and write one version at a time: **recursion → memoization → tabulation → optimization**. The numbered files are separate implementations. `main.go` only runs the same example through them.

## Understand the state first

| State | Meaning |
| --- | --- |
| What to remember | matches(i,j): maximum noncrossing matches in two suffixes |
| Choice / recurrence | Equal values: 1+diagonal; otherwise max(skip first,skip second) |
| Base case | An empty side gives 0 |

## Small example

```go
solveRecursive([]int{1,3,2},[]int{1,2,3}) // 2
```

| Matching choice for [1,3,2] and [1,2,3] | Result |
| --- | --- |
| Match 1 | One line |
| Then match either 3 or 2 | Two lines |
| Match both 3 and 2 | Lines cross; invalid |

Use the [execution trace](TRACE.md) to follow this module’s actual demo input through each version. The table above explains the central recurrence.

## 1. Simple recursion

Start with the base case, then write the choices from the state table. Do not add a cache yet. Follow a single branch to its base case before tracing the other branches.

[Open 01-recursion.go](01-recursion.go) · [Trace this version](TRACE.md#recursive)

```go
package main

func solveRecursive(a, b []int) int {
	return recurse(a, b, 0, 0)
}

func recurse(a, b []int, firstIndex, secondIndex int) int {
	if firstIndex == len(a) || secondIndex == len(b) {
		return 0
	}
	answer := 0
	if a[firstIndex] == b[secondIndex] {
		answer = 1 + recurse(a, b, firstIndex+1, secondIndex+1)
	} else {
		answer = maxInt(recurse(a, b, firstIndex+1, secondIndex), recurse(a, b, firstIndex, secondIndex+1))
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

func solveMemo(a, b []int) int {
	memo := make([][]int, len(a)+1)
	for row := range memo {
		memo[row] = make([]int, len(b)+1)
		for col := range memo[row] {
			memo[row][col] = -1
		}
	}
	return memoHelper(a, b, 0, 0, memo)
}

func memoHelper(a, b []int, firstIndex, secondIndex int, memo [][]int) int {
	if firstIndex == len(a) || secondIndex == len(b) {
		return 0
	}
	if memo[firstIndex][secondIndex] != -1 {
		return memo[firstIndex][secondIndex]
	}
	answer := 0
	if a[firstIndex] == b[secondIndex] {
		answer = 1 + memoHelper(a, b, firstIndex+1, secondIndex+1, memo)
	} else {
		answer = maxInt(memoHelper(a, b, firstIndex+1, secondIndex, memo), memoHelper(a, b, firstIndex, secondIndex+1, memo))
	}
	memo[firstIndex][secondIndex] = answer
	return answer
}
```

**Time:** O(m*n). **Space:** O(m*n+m+n).

## 3. Build a table

This is LCS over integer arrays. Prefix rows preserve order in both arrays. Replace recursive calls with already-filled entries.

[Open 03-tabulation.go](03-tabulation.go) · [Trace this version](TRACE.md#tabulated)

```go
package main

func solveTabulated(a, b []int) int {
	dp := make([][]int, len(a)+1)
	for firstIndex := range dp {
		dp[firstIndex] = make([]int, len(b)+1)
	}
	for firstIndex := 1; firstIndex <= len(a); firstIndex++ {
		for secondIndex := 1; secondIndex <= len(b); secondIndex++ {
			if a[firstIndex-1] == b[secondIndex-1] {
				dp[firstIndex][secondIndex] = 1 + dp[firstIndex-1][secondIndex-1]
			} else {
				dp[firstIndex][secondIndex] = maxInt(dp[firstIndex-1][secondIndex], dp[firstIndex][secondIndex-1])
			}
		}
	}
	return dp[len(a)][len(b)]
}
```

**Time:** O(m*n). **Space:** O(m*n).

## 4. Reduce space or use a simpler alternative

Use the shorter input as the column axis. Save dp[j] before overwriting it so the next iteration receives the old diagonal. Length-only compression does not retain enough information for straightforward reconstruction.

[Open 04-optimized.go](04-optimized.go) · [Trace this version](TRACE.md#optimized)

```go
package main

func solveOptimized(a, b []int) int {
	if len(a) < len(b) {
		a, b = b, a
	}
	dp := make([]int, len(b)+1)
	for firstIndex := 1; firstIndex <= len(a); firstIndex++ {
		diagonal := 0
		for secondIndex := 1; secondIndex <= len(b); secondIndex++ {
			old := dp[secondIndex]
			if a[firstIndex-1] == b[secondIndex-1] {
				dp[secondIndex] = diagonal + 1
			} else {
				dp[secondIndex] = maxInt(dp[secondIndex], dp[secondIndex-1])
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

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
```

## Why the recurrence works

A state compares two suffixes in recursion or two prefixes in tabulation. Equal boundary values can be matched, adding one to the diagonal subproblem; an optimal match can be chosen to use those equal boundaries. On mismatch, at least one boundary must be skipped, so take the better of skipping either side. An empty sequence has zero common matches. Noncrossing lines preserve index order in both arrays, exactly the definition of a common subsequence. Crossing would violate that shared order.

## Compare the versions

| Version | Time | Space, including recursion |
| --- | --- | --- |
| Recursive | O(2^(m+n)) | O(m+n) stack |
| Memo | O(m*n) | O(m*n+m+n) |
| Tabulated | O(m*n) | O(m*n) |
| Optimized | O(m*n) | O(min(m,n)) |

Unless stated otherwise, n is input length; m/n are the two string or grid dimensions. Other symbols are defined in the problem-specific notes below. Space excludes input; output is called out when it dominates. Big-integer bounds count arithmetic operations/cells; their bit length adds cost.

## Edge cases and implementation notes

Use the shorter input as the column axis. Save dp[j] before overwriting it so the next iteration receives the old diagonal. Length-only compression does not retain enough information for straightforward reconstruction.

Use inputs within the [official statement](https://leetcode.com/problems/uncrossed-lines/) unless an extension is described here. All versions preserve input. String indexing uses bytes for the stated ASCII constraints. The small recursive demo is for learning; check its complexity before trying large inputs.

## Run, trace, then rewrite

From this `solution/` directory:

```sh
go run .
go test ./...
go vet ./...
```

Use `go run .` to include the numbered source files and helpers. Read the [trace](TRACE.md), cover the code, and rebuild each version yourself. When adapting to LeetCode, rename the chosen `solve...` entry point to the required signature and include its helper functions/imports. Do not paste multiple `package main` lines into one file.

The [tests](main_test.go) compare every version with expected answers and check input preservation. `bash verify.sh` from the [DP directory](../../README.md) verifies all 56 modules. Go 1.20 or later is supported; only standard-library packages are used.

**Explain aloud:** How does preserving order make this an LCS problem? Then state the base case, dependency order, and time/space cost. Record your own attempt in [NOTES.md](../../NOTES.md).
