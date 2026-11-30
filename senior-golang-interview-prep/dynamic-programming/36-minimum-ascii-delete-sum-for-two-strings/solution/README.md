# Q36. 712. Minimum ASCII Delete Sum for Two Strings — simple progression

[Question](../README.md) · [All solutions](../../SOLUTIONS.md) · [Step-by-step trace](TRACE.md) · [Tests](main_test.go)

Minimize the total ASCII value of deleted characters so both strings become equal.

Read and write one version at a time: **recursion → memoization → tabulation → optimization**. The numbered files are separate implementations. `main.go` only runs the same example through them.

## Understand the state first

| State | Meaning |
| --- | --- |
| What to remember | cost(i,j): ASCII deletion cost for the remaining suffixes |
| Choice / recurrence | Keep equal characters, or pay for deleting one side |
| Base case | An empty side costs the sum of the other suffix |

## Small example

```go
solveRecursive("ab","b") // 97
```

| Prefix pair | Minimum deletion cost |
| --- | --- |
| Empty, "b" | 98 |
| "a", empty | 97 |
| "a", "b" | 97+98=195 |
| "ab", "b" | Keep b, delete a: 97 |

Use the [execution trace](TRACE.md) to follow this module’s actual demo input through each version. The table above explains the central recurrence.

## 1. Simple recursion

Start with the base case, then write the choices from the state table. Do not add a cache yet. Follow a single branch to its base case before tracing the other branches.

[Open 01-recursion.go](01-recursion.go) · [Trace this version](TRACE.md#recursive)

```go
package main

func solveRecursive(a, b string) int {
	sa, sb := suffixSums(a), suffixSums(b)
	return recurse(a, b, sa, sb, 0, 0)
}

func recurse(a, b string, sa, sb []int, firstIndex, secondIndex int) int {
	if firstIndex == len(a) {
		return sb[secondIndex]
	}
	if secondIndex == len(b) {
		return sa[firstIndex]
	}
	answer := 0
	if a[firstIndex] == b[secondIndex] {
		answer = recurse(a, b, sa, sb, firstIndex+1, secondIndex+1)
	} else {
		answer = minInt(int(a[firstIndex])+recurse(a, b, sa, sb, firstIndex+1, secondIndex), int(b[secondIndex])+recurse(a, b, sa, sb, firstIndex, secondIndex+1))
	}
	return answer
}
```

**Time:** O(2^(m+n)+m+n). **Space:** O(m+n) sums + stack.

## 2. Add memoization

Keep the same recursive choices. Before solving a state, check its saved answer; after solving it, store the result. The memo starts at `-1`; valid stored answers here are nonnegative, so zero remains a valid cached answer.

[Open 02-memoization.go](02-memoization.go) · [Trace this version](TRACE.md#memo)

```go
package main

func solveMemo(a, b string) int {
	sa, sb := suffixSums(a), suffixSums(b)
	memo := make([][]int, len(a)+1)
	for row := range memo {
		memo[row] = make([]int, len(b)+1)
		for col := range memo[row] {
			memo[row][col] = -1
		}
	}
	return memoHelper(a, b, sa, sb, 0, 0, memo)
}

func memoHelper(a, b string, sa, sb []int, firstIndex, secondIndex int, memo [][]int) int {
	if firstIndex == len(a) {
		return sb[secondIndex]
	}
	if secondIndex == len(b) {
		return sa[firstIndex]
	}
	if memo[firstIndex][secondIndex] != -1 {
		return memo[firstIndex][secondIndex]
	}
	answer := 0
	if a[firstIndex] == b[secondIndex] {
		answer = memoHelper(a, b, sa, sb, firstIndex+1, secondIndex+1, memo)
	} else {
		answer = minInt(int(a[firstIndex])+memoHelper(a, b, sa, sb, firstIndex+1, secondIndex, memo), int(b[secondIndex])+memoHelper(a, b, sa, sb, firstIndex, secondIndex+1, memo))
	}
	memo[firstIndex][secondIndex] = answer
	return answer
}
```

**Time:** O(m*n+m+n). **Space:** O(m*n+m+n).

## 3. Build a table

Precompute suffix sums for recursive bases. The prefix table adds character weights on its empty-side borders. Replace recursive calls with already-filled entries.

[Open 03-tabulation.go](03-tabulation.go) · [Trace this version](TRACE.md#tabulated)

```go
package main

func solveTabulated(a, b string) int {
	dp := make([][]int, len(a)+1)
	for firstIndex := range dp {
		dp[firstIndex] = make([]int, len(b)+1)
		if firstIndex > 0 {
			dp[firstIndex][0] = dp[firstIndex-1][0] + int(a[firstIndex-1])
		}
	}
	for secondIndex := 1; secondIndex <= len(b); secondIndex++ {
		dp[0][secondIndex] = dp[0][secondIndex-1] + int(b[secondIndex-1])
	}
	for firstIndex := 1; firstIndex <= len(a); firstIndex++ {
		for secondIndex := 1; secondIndex <= len(b); secondIndex++ {
			if a[firstIndex-1] == b[secondIndex-1] {
				dp[firstIndex][secondIndex] = dp[firstIndex-1][secondIndex-1]
			} else {
				dp[firstIndex][secondIndex] = minInt(int(a[firstIndex-1])+dp[firstIndex-1][secondIndex], int(b[secondIndex-1])+dp[firstIndex][secondIndex-1])
			}
		}
	}
	return dp[len(a)][len(b)]
}
```

**Time:** O(m*n+m+n). **Space:** O((m+1)*(n+1)).

## 4. Reduce space or use a simpler alternative

The task is ASCII-specific; int(s[i]) is the deletion weight. A longest-by-length common subsequence need not maximize retained weight. The rolling table preserves the previous diagonal before replacing it.

[Open 04-optimized.go](04-optimized.go) · [Trace this version](TRACE.md#optimized)

```go
package main

func solveOptimized(a, b string) int {
	if len(a) < len(b) {
		a, b = b, a
	}
	dp := make([]int, len(b)+1)
	for secondIndex := 1; secondIndex <= len(b); secondIndex++ {
		dp[secondIndex] = dp[secondIndex-1] + int(b[secondIndex-1])
	}
	for firstIndex := 1; firstIndex <= len(a); firstIndex++ {
		diagonal := dp[0]
		dp[0] += int(a[firstIndex-1])
		for secondIndex := 1; secondIndex <= len(b); secondIndex++ {
			old := dp[secondIndex]
			if a[firstIndex-1] == b[secondIndex-1] {
				dp[secondIndex] = diagonal
			} else {
				dp[secondIndex] = minInt(int(a[firstIndex-1])+dp[secondIndex], int(b[secondIndex-1])+dp[secondIndex-1])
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

func suffixSums(s string) []int {
	out := make([]int, len(s)+1)
	for firstIndex := len(s) - 1; firstIndex >= 0; firstIndex-- {
		out[firstIndex] = out[firstIndex+1] + int(s[firstIndex])
	}
	return out
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}
```

## Why the recurrence works

This is deletion alignment with weighted operations. On mismatch, deleting a[i] pays its ASCII value and advances only i; deleting b[j] advances only j. Equal boundary characters can be retained for free. An empty side requires deleting the entire remaining suffix, whose cost is a sum of character weights, not its length. Precomputed suffix sums make recursive boundary evaluation constant-time.

## Compare the versions

| Version | Time | Space, including recursion |
| --- | --- | --- |
| Recursive | O(2^(m+n)+m+n) | O(m+n) sums + stack |
| Memo | O(m*n+m+n) | O(m*n+m+n) |
| Tabulated | O(m*n+m+n) | O((m+1)*(n+1)) |
| Optimized | O(m*n+m+n) | O(min(m,n)+1) |

Unless stated otherwise, n is input length; m/n are the two string or grid dimensions. Other symbols are defined in the problem-specific notes below. Space excludes input; output is called out when it dominates. Big-integer bounds count arithmetic operations/cells; their bit length adds cost.

## Edge cases and implementation notes

The task is ASCII-specific; int(s[i]) is the deletion weight. A longest-by-length common subsequence need not maximize retained weight. The rolling table preserves the previous diagonal before replacing it.

Use inputs within the [official statement](https://leetcode.com/problems/minimum-ascii-delete-sum-for-two-strings/) unless an extension is described here. All versions preserve input. String indexing uses bytes for the stated ASCII constraints. The small recursive demo is for learning; check its complexity before trying large inputs.

## Run, trace, then rewrite

From this `solution/` directory:

```sh
go run .
go test ./...
go vet ./...
```

Use `go run .` to include the numbered source files and helpers. Read the [trace](TRACE.md), cover the code, and rebuild each version yourself. When adapting to LeetCode, rename the chosen `solve...` entry point to the required signature and include its helper functions/imports. Do not paste multiple `package main` lines into one file.

The [tests](main_test.go) compare every version with expected answers and check input preservation. `bash verify.sh` from the [DP directory](../../README.md) verifies all 56 modules. Go 1.20 or later is supported; only standard-library packages are used.

**Explain aloud:** Why does maximizing the number of kept characters ignore deletion weights? Then state the base case, dependency order, and time/space cost. Record your own attempt in [NOTES.md](../../NOTES.md).
