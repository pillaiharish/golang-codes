# Q42. 115. Distinct Subsequences — simple progression

[Question](../README.md) · [All solutions](../../SOLUTIONS.md) · [Step-by-step trace](TRACE.md) · [Tests](main_test.go)

Count index selections from source s that spell target t.

Read and write one version at a time: **recursion → memoization → tabulation → optimization**. The numbered files are separate implementations. `main.go` only runs the same example through them.

## Understand the state first

| State | Meaning |
| --- | --- |
| What to remember | ways(i,j): ways source suffix s[i:] can form target suffix t[j:] |
| Choice / recurrence | Skip source character; when equal, also consume both |
| Base case | Exhausted target gives 1; too few remaining source characters gives 0 |

## Small example

```go
solveRecursive("aaaa","aa") // 6
```

| Source prefix | Ways to empty target | Ways to "a" | Ways to "aa" |
| --- | --- | --- | --- |
| Empty | 1 | 0 | 0 |
| a | 1 | 1 | 0 |
| aa | 1 | 2 | 1 |
| aaa | 1 | 3 | 3 |
| aaaa | 1 | 4 | 6 |

Use the [execution trace](TRACE.md) to follow this module’s actual demo input through each version. The table above explains the central recurrence.

## 1. Simple recursion

Start with the base case, then write the choices from the state table. Do not add a cache yet. Follow a single branch to its base case before tracing the other branches.

[Open 01-recursion.go](01-recursion.go) · [Trace this version](TRACE.md#recursive)

```go
package main

func solveRecursive(s, t string) int {
	return recurse(s, t, 0, 0)
}

func recurse(s, t string, firstIndex, secondIndex int) int {
	if secondIndex == len(t) {
		return 1
	}
	if len(s)-firstIndex < len(t)-secondIndex {
		return 0
	}
	answer := recurse(s, t, firstIndex+1, secondIndex)
	if s[firstIndex] == t[secondIndex] {
		answer += recurse(s, t, firstIndex+1, secondIndex+1)
	}
	return answer
}
```

**Time:** O(2^m). **Space:** O(m) stack.

## 2. Add memoization

Keep the same recursive choices. Before solving a state, check its saved answer; after solving it, store the result. The memo starts at `-1`; valid stored answers here are nonnegative, so zero remains a valid cached answer.

[Open 02-memoization.go](02-memoization.go) · [Trace this version](TRACE.md#memo)

```go
package main

func solveMemo(s, t string) int {
	memo := make([][]int, len(s)+1)
	for row := range memo {
		memo[row] = make([]int, len(t)+1)
		for col := range memo[row] {
			memo[row][col] = -1
		}
	}
	return memoHelper(s, t, 0, 0, memo)
}

func memoHelper(s, t string, firstIndex, secondIndex int, memo [][]int) int {
	if secondIndex == len(t) {
		return 1
	}
	if len(s)-firstIndex < len(t)-secondIndex {
		return 0
	}
	if memo[firstIndex][secondIndex] != -1 {
		return memo[firstIndex][secondIndex]
	}
	answer := memoHelper(s, t, firstIndex+1, secondIndex, memo)
	if s[firstIndex] == t[secondIndex] {
		answer += memoHelper(s, t, firstIndex+1, secondIndex+1, memo)
	}
	memo[firstIndex][secondIndex] = answer
	return answer
}
```

**Time:** O(m*n). **Space:** O(m*n+m).

## 3. Build a table

The table counts prefix matches and initializes the empty-target column to 1. In 1D, update target positions backward. Replace recursive calls with already-filled entries.

[Open 03-tabulation.go](03-tabulation.go) · [Trace this version](TRACE.md#tabulated)

```go
package main

import "math/big"

func solveTabulated(s, t string) int {
	dp := make([][]big.Int, len(s)+1)
	for firstIndex := range dp {
		dp[firstIndex] = make([]big.Int, len(t)+1)
		dp[firstIndex][0].SetInt64(1)
	}
	for firstIndex := 1; firstIndex <= len(s); firstIndex++ {
		for secondIndex := 1; secondIndex <= len(t); secondIndex++ {
			dp[firstIndex][secondIndex].Set(&dp[firstIndex-1][secondIndex])
			if s[firstIndex-1] == t[secondIndex-1] {
				dp[firstIndex][secondIndex].Add(&dp[firstIndex][secondIndex], &dp[firstIndex-1][secondIndex-1])
			}
		}
	}
	return int(dp[len(s)][len(t)].Int64())
}
```

**Time:** O(m*n) big-integer additions. **Space:** O(m*n) big-integer cells.

## 4. Reduce space or use a simpler alternative

Here m=len(s), n=len(t). Update target indices downward so one source character cannot be reused in the same iteration. big.Int digit sizes affect the listed arithmetic/storage bounds; convert only the final 32-bit-bounded answer.

[Open 04-optimized.go](04-optimized.go) · [Trace this version](TRACE.md#optimized)

```go
package main

import "math/big"

func solveOptimized(s, t string) int {
	dp := make([]big.Int, len(t)+1)
	dp[0].SetInt64(1)
	for firstIndex := 0; firstIndex < len(s); firstIndex++ {
		for secondIndex := len(t); secondIndex >= 1; secondIndex-- {
			if s[firstIndex] == t[secondIndex-1] {
				dp[secondIndex].Add(&dp[secondIndex], &dp[secondIndex-1])
			}
		}
	}
	return int(dp[len(t)].Int64())
}
```

**Time:** O(m*n) big-integer additions. **Space:** O(n) big-integer cells.

## Why the recurrence works

A source position may be skipped, or used when it matches the next required target character. These choices use different index sets, so their counts add even when the characters are identical. An exhausted target has one successful empty continuation; too few remaining source characters has none. The prefix table starts ways[i][0]=1. Its intermediate counts for a short target prefix may be huge even when no complete target matches, so the tabulated and rolling versions use big.Int. Reachable top-down suffix counts are bounded by the official final answer because each can be attached to at least one valid matched prefix.

## Compare the versions

| Version | Time | Space, including recursion |
| --- | --- | --- |
| Recursive | O(2^m) | O(m) stack |
| Memo | O(m*n) | O(m*n+m) |
| Tabulated | O(m*n) big-integer additions | O(m*n) big-integer cells |
| Optimized | O(m*n) big-integer additions | O(n) big-integer cells |

Unless stated otherwise, n is input length; m/n are the two string or grid dimensions. Other symbols are defined in the problem-specific notes below. Space excludes input; output is called out when it dominates. Big-integer bounds count arithmetic operations/cells; their bit length adds cost.

## Edge cases and implementation notes

Here m=len(s), n=len(t). Update target indices downward so one source character cannot be reused in the same iteration. big.Int digit sizes affect the listed arithmetic/storage bounds; convert only the final 32-bit-bounded answer.

Use inputs within the [official statement](https://leetcode.com/problems/distinct-subsequences/) unless an extension is described here. All versions preserve input. String indexing uses bytes for the stated ASCII constraints. The small recursive demo is for learning; check its complexity before trying large inputs.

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

**Explain aloud:** Why must matching characters allow both use and skip branches? Then state the base case, dependency order, and time/space cost. Record your own attempt in [NOTES.md](../../NOTES.md).
