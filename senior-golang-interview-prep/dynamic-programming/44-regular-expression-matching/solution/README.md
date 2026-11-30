# Q44. 10. Regular Expression Matching — simple progression

[Question](../README.md) · [All solutions](../../SOLUTIONS.md) · [Step-by-step trace](TRACE.md) · [Tests](main_test.go)

Match the entire text against a valid pattern where '.' matches one character and '*' repeats the preceding element zero or more times.

Read and write one version at a time: **recursion → memoization → tabulation → optimization**. The numbered files are separate implementations. `main.go` only runs the same example through them.

## Understand the state first

| State | Meaning |
| --- | --- |
| What to remember | match(i,j): do the entire text/pattern suffixes match? |
| Choice / recurrence | For x*: skip the pair or consume a matching character and keep the pair |
| Base case | Exhausted pattern succeeds only when text is exhausted |

## Small example

```go
solveRecursive("aaa","a*") // true
```

| Text / pattern suffix | Choice |
| --- | --- |
| "aab" / "c*a*b" | Skip c* |
| "aab" / "a*b" | Consume one a, retain a* |
| "ab" / "a*b" | Consume another a |
| "b" / "a*b" | Skip a*, then match b |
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
	matched := firstIndex < len(s) && (p[secondIndex] == '.' || p[secondIndex] == s[firstIndex])
	answer := false
	if secondIndex+1 < len(p) && p[secondIndex+1] == '*' {
		answer = recurse(s, p, firstIndex, secondIndex+2) || (matched && recurse(s, p, firstIndex+1, secondIndex))
	} else {
		answer = matched && recurse(s, p, firstIndex+1, secondIndex+1)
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
	matched := firstIndex < len(s) && (p[secondIndex] == '.' || p[secondIndex] == s[firstIndex])
	answer := false
	if secondIndex+1 < len(p) && p[secondIndex+1] == '*' {
		answer = memoHelper(s, p, firstIndex, secondIndex+2, memo) || (matched && memoHelper(s, p, firstIndex+1, secondIndex, memo))
	} else {
		answer = matched && memoHelper(s, p, firstIndex+1, secondIndex+1, memo)
	}
	memo[key] = answer
	return answer
}
```

**Time:** O((m+1)*(n+1)). **Space:** O((m+1)*(n+1)).

## 3. Build a table

Work backward over text and pattern. Ordinary literal/dot consumes both; star needs current-row j+2 or next-row j. Replace recursive calls with already-filled entries.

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
			matched := firstIndex < m && (p[secondIndex] == '.' || p[secondIndex] == s[firstIndex])
			if secondIndex+1 < n && p[secondIndex+1] == '*' {
				dp[firstIndex][secondIndex] = dp[firstIndex][secondIndex+2] || (matched && dp[firstIndex+1][secondIndex])
			} else {
				dp[firstIndex][secondIndex] = matched && dp[firstIndex+1][secondIndex+1]
			}
		}
	}
	return dp[0][0]
}
```

**Time:** O((m+1)*(n+1)). **Space:** O((m+1)*(n+1)).

## 4. Reduce space or use a simpler alternative

The official pattern is valid: star repeats a preceding element, never an arbitrary substring by itself. This is not a general Go regexp parser. Rows move backward and pattern positions move backward; the current row supplies j+2 and the next row supplies consumed-text states.

[Open 04-optimized.go](04-optimized.go) · [Trace this version](TRACE.md#optimized)

```go
package main

func solveOptimized(s, p string) bool {
	m, n := len(s), len(p)
	next, current := make([]bool, n+1), make([]bool, n+1)
	for firstIndex := m; firstIndex >= 0; firstIndex-- {
		current[n] = firstIndex == m
		for secondIndex := n - 1; secondIndex >= 0; secondIndex-- {
			matched := firstIndex < m && (p[secondIndex] == '.' || p[secondIndex] == s[firstIndex])
			if secondIndex+1 < n && p[secondIndex+1] == '*' {
				current[secondIndex] = current[secondIndex+2] || (matched && next[secondIndex])
			} else {
				current[secondIndex] = matched && next[secondIndex+1]
			}
		}
		next, current = current, next
	}
	return next[0]
}
```

**Time:** O((m+1)*(n+1)). **Space:** O(n+1).

## Why the recurrence works

match(i,j) asks whether the entire text suffix matches the entire pattern suffix. A literal or dot consumes one character. When the next pattern character is star, either skip the element/star pair (zero repetitions) or consume one matching text character while retaining the pair (more repetitions). Exhausting the pattern succeeds only if the text is also exhausted. Empty text can match a sequence of zero-repeat pairs; the table computes these states instead of assuming every empty row is false.

## Compare the versions

| Version | Time | Space, including recursion |
| --- | --- | --- |
| Recursive | O(2^(m+n)) upper bound | O(m+n) stack |
| Memo | O((m+1)*(n+1)) | O((m+1)*(n+1)) |
| Tabulated | O((m+1)*(n+1)) | O((m+1)*(n+1)) |
| Optimized | O((m+1)*(n+1)) | O(n+1) |

Unless stated otherwise, n is input length; m/n are the two string or grid dimensions. Other symbols are defined in the problem-specific notes below. Space excludes input; output is called out when it dominates. Big-integer bounds count arithmetic operations/cells; their bit length adds cost.

## Edge cases and implementation notes

The official pattern is valid: star repeats a preceding element, never an arbitrary substring by itself. This is not a general Go regexp parser. Rows move backward and pattern positions move backward; the current row supplies j+2 and the next row supplies consumed-text states.

Use inputs within the [official statement](https://leetcode.com/problems/regular-expression-matching/) unless an extension is described here. All versions preserve input. String indexing uses bytes for the stated ASCII constraints. The small recursive demo is for learning; check its complexity before trying large inputs.

## Run, trace, then rewrite

From this `solution/` directory:

```sh
go run .
go test ./...
go vet ./...
```

Use `go run .` to include the numbered source files and helpers. Read the [trace](TRACE.md), cover the code, and rebuild each version yourself. When adapting to LeetCode, rename the chosen `solve...` entry point to the required signature and include its helper functions/imports. Do not paste multiple `package main` lines into one file.

The [tests](main_test.go) compare every version with expected answers and check input preservation. `bash verify.sh` from the [DP directory](../../README.md) verifies all 56 modules. Go 1.20 or later is supported; only standard-library packages are used.

**Explain aloud:** Why does skipping an x* pair move two pattern positions? Then state the base case, dependency order, and time/space cost. Record your own attempt in [NOTES.md](../../NOTES.md).
