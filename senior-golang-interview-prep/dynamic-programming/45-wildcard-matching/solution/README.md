# Q45. 44. Wildcard Matching — simple progression

[Question](../README.md) · [All solutions](../../SOLUTIONS.md) · [Step-by-step trace](TRACE.md) · [Tests](main_test.go)

Match the entire text with '?' for one arbitrary character and '*' for any sequence, including empty.

Read and write one version at a time: **recursion → memoization → tabulation → optimization**. The numbered files are separate implementations. `main.go` only runs the same example through them.

## Understand the state first

| State | Meaning |
| --- | --- |
| What to remember | match(i,j): do the entire text/pattern suffixes match? |
| Choice / recurrence | For *: skip it or consume one text character and keep it |
| Base case | Exhausted pattern succeeds only for exhausted text |

## Small example

```go
solveRecursive("abc","a?*") // true
```

| Text / pattern suffix | Choice |
| --- | --- |
| "abc" / "a?*" | Literal a matches |
| "bc" / "?*" | ? consumes b |
| "c" / "*" | * consumes c |
| Empty / "*" | Skip * |
| Empty / empty | true |

Use the [execution trace](TRACE.md) to follow this module’s actual demo input through each version. The table above explains the central recurrence.

## 1. Simple recursion

Start with the base case, then write the choices from the state table. Do not add a cache yet. Follow a single branch to its base case before tracing the other branches.

[Open 01-recursion.go](01-recursion.go) · [Trace this version](TRACE.md#recursive)

```go
package main

func solveRecursive(s, p string) bool {
	return recurse(s, p, 0, 0)
}

func recurse(s, p string, firstIndex, secondIndex int) bool {
	if secondIndex == len(p) {
		return firstIndex == len(s)
	}
	answer := false
	if p[secondIndex] == '*' {
		answer = recurse(s, p, firstIndex, secondIndex+1) || (firstIndex < len(s) && recurse(s, p, firstIndex+1, secondIndex))
	} else {
		answer = firstIndex < len(s) && (p[secondIndex] == '?' || p[secondIndex] == s[firstIndex]) && recurse(s, p, firstIndex+1, secondIndex+1)
	}
	return answer
}
```

**Time:** O(2^(m+n)) upper bound. **Space:** O(m+n) stack.

## 2. Add memoization

Keep the same recursive choices. Before solving a state, check its saved answer; after solving it, store the result. The map’s comma-ok lookup checks whether a state was stored, so cached zero or false answers are reused too.

[Open 02-memoization.go](02-memoization.go) · [Trace this version](TRACE.md#memo)

```go
package main

func solveMemo(s, p string) bool {
	memo := make(map[[2]int]bool)
	return memoHelper(s, p, 0, 0, memo)
}

func memoHelper(s, p string, firstIndex, secondIndex int, memo map[[2]int]bool) bool {
	if secondIndex == len(p) {
		return firstIndex == len(s)
	}
	key := [2]int{firstIndex, secondIndex}
	if answer, ok := memo[key]; ok {
		return answer
	}
	answer := false
	if p[secondIndex] == '*' {
		answer = memoHelper(s, p, firstIndex, secondIndex+1, memo) || (firstIndex < len(s) && memoHelper(s, p, firstIndex+1, secondIndex, memo))
	} else {
		answer = firstIndex < len(s) && (p[secondIndex] == '?' || p[secondIndex] == s[firstIndex]) && memoHelper(s, p, firstIndex+1, secondIndex+1, memo)
	}
	memo[key] = answer
	return answer
}
```

**Time:** O((m+1)*(n+1)). **Space:** O((m+1)*(n+1)).

## 3. Build a table

Fill backward. Unlike regex, * stands alone; ? consumes exactly one arbitrary character. Replace recursive calls with already-filled entries.

[Open 03-tabulation.go](03-tabulation.go) · [Trace this version](TRACE.md#tabulated)

```go
package main

func solveTabulated(s, p string) bool {
	m, n := len(s), len(p)
	dp := make([][]bool, m+1)
	for firstIndex := range dp {
		dp[firstIndex] = make([]bool, n+1)
	}
	dp[m][n] = true
	for firstIndex := m; firstIndex >= 0; firstIndex-- {
		for secondIndex := n - 1; secondIndex >= 0; secondIndex-- {
			if p[secondIndex] == '*' {
				dp[firstIndex][secondIndex] = dp[firstIndex][secondIndex+1] || (firstIndex < m && dp[firstIndex+1][secondIndex])
			} else {
				dp[firstIndex][secondIndex] = firstIndex < m && (p[secondIndex] == '?' || p[secondIndex] == s[firstIndex]) && dp[firstIndex+1][secondIndex+1]
			}
		}
	}
	return dp[0][0]
}
```

**Time:** O((m+1)*(n+1)). **Space:** O((m+1)*(n+1)).

## 4. Reduce space or use a simpler alternative

Here star stands alone for any sequence, unlike regex star. Consecutive stars are legal and handled without special preprocessing. Two rows preserve the current-row skip-star state and the next-row consume-character state.

[Open 04-optimized.go](04-optimized.go) · [Trace this version](TRACE.md#optimized)

```go
package main

func solveOptimized(s, p string) bool {
	m, n := len(s), len(p)
	next, current := make([]bool, n+1), make([]bool, n+1)
	for firstIndex := m; firstIndex >= 0; firstIndex-- {
		current[n] = firstIndex == m
		for secondIndex := n - 1; secondIndex >= 0; secondIndex-- {
			if p[secondIndex] == '*' {
				current[secondIndex] = current[secondIndex+1] || (firstIndex < m && next[secondIndex])
			} else {
				current[secondIndex] = firstIndex < m && (p[secondIndex] == '?' || p[secondIndex] == s[firstIndex]) && next[secondIndex+1]
			}
		}
		next, current = current, next
	}
	return next[0]
}
```

**Time:** O((m+1)*(n+1)). **Space:** O(n+1).

## Why the recurrence works

match(i,j) requires a whole-string match. A wildcard star either matches no character (advance only the pattern) or consumes one text character and remains available. A question mark or matching literal consumes one character from both. These two star choices cover every possible matched length. An exhausted pattern requires exhausted text; empty text matches only a suffix of stars.

## Compare the versions

| Version | Time | Space, including recursion |
| --- | --- | --- |
| Recursive | O(2^(m+n)) upper bound | O(m+n) stack |
| Memo | O((m+1)*(n+1)) | O((m+1)*(n+1)) |
| Tabulated | O((m+1)*(n+1)) | O((m+1)*(n+1)) |
| Optimized | O((m+1)*(n+1)) | O(n+1) |

Unless stated otherwise, n is input length; m/n are the two string or grid dimensions. Other symbols are defined in the problem-specific notes below. Space excludes input; output is called out when it dominates. Big-integer bounds count arithmetic operations/cells; their bit length adds cost.

## Edge cases and implementation notes

Here star stands alone for any sequence, unlike regex star. Consecutive stars are legal and handled without special preprocessing. Two rows preserve the current-row skip-star state and the next-row consume-character state.

Use inputs within the [official statement](https://leetcode.com/problems/wildcard-matching/) unless an extension is described here. All versions preserve input. String indexing uses bytes for the stated ASCII constraints. The small recursive demo is for learning; check its complexity before trying large inputs.

## Run, trace, then rewrite

From this `solution/` directory:

```sh
go run .
go test ./...
go vet ./...
```

Use `go run .` to include the numbered source files and helpers. Read the [trace](TRACE.md), cover the code, and rebuild each version yourself. When adapting to LeetCode, rename the chosen `solve...` entry point to the required signature and include its helper functions/imports. Do not paste multiple `package main` lines into one file.

The [tests](main_test.go) compare every version with expected answers and check input preservation. `bash verify.sh` from the [DP directory](../../README.md) verifies all 56 modules. Go 1.20 or later is supported; only standard-library packages are used.

**Explain aloud:** How does this star differ from a regex star? Then state the base case, dependency order, and time/space cost. Record your own attempt in [NOTES.md](../../NOTES.md).
