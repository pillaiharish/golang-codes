# Q5. 392. Is Subsequence — simple progression

[Question](../README.md) · [All solutions](../../SOLUTIONS.md) · [Step-by-step trace](TRACE.md) · [Tests](main_test.go)

Decide whether s occurs in t in order, allowing skipped characters.

Read and write one version at a time: **recursion → memoization → tabulation → optimization**. The numbered files are separate implementations. `main.go` only runs the same example through them.

## Understand the state first

| State | Meaning |
| --- | --- |
| What to remember | match(i,j): can s[i:] appear as a subsequence of t[j:]? |
| Choice / recurrence | Skip t[j], or match both characters if equal |
| Base case | Empty s succeeds; nonempty s with empty t fails |

## Small example

```go
solveRecursive("ace", "abcde") // true
```

| t character | Next needed before scan | Matched prefix after scan |
| --- | --- | --- |
| a | a | a |
| b | c | a |
| c | c | ac |
| d | e | ac |
| e | e | ace |

Use the [execution trace](TRACE.md) to follow this module’s actual demo input through each version. The table above explains the central recurrence.

## 1. Simple recursion

Start with the base case, then write the choices from the state table. Do not add a cache yet. Follow a single branch to its base case before tracing the other branches.

[Open 01-recursion.go](01-recursion.go) · [Trace this version](TRACE.md#recursive)

```go
package main

func solveRecursive(s, t string) bool {
	return recurse(s, t, 0, 0)
}

func recurse(s, t string, index, otherIndex int) bool {
	if index == len(s) {
		return true
	}
	if otherIndex == len(t) {
		return false
	}
	answer := recurse(s, t, index, otherIndex+1) || (s[index] == t[otherIndex] && recurse(s, t, index+1, otherIndex+1))
	return answer
}
```

**Time:** O(2^n) upper bound. **Space:** O(n) stack.

## 2. Add memoization

Keep the same recursive choices. Before solving a state, check its saved answer; after solving it, store the result. The map’s comma-ok lookup checks whether a state was stored, so cached zero or false answers are reused too.

[Open 02-memoization.go](02-memoization.go) · [Trace this version](TRACE.md#memo)

```go
package main

func solveMemo(s, t string) bool {
	memo := make(map[[2]int]bool)
	return memoHelper(s, t, 0, 0, memo)
}

func memoHelper(s, t string, index, otherIndex int, memo map[[2]int]bool) bool {
	if index == len(s) {
		return true
	}
	if otherIndex == len(t) {
		return false
	}
	key := [2]int{index, otherIndex}
	if answer, ok := memo[key]; ok {
		return answer
	}
	answer := memoHelper(s, t, index, otherIndex+1, memo) || (s[index] == t[otherIndex] && memoHelper(s, t, index+1, otherIndex+1, memo))
	memo[key] = answer
	return answer
}
```

**Time:** O(m*n). **Space:** O(m*n+n).

## 3. Build a table

The table uses prefixes: dp[i][j] matches s[:i] inside t[:j]. Initialize the empty source row to true. Replace recursive calls with already-filled entries.

[Open 03-tabulation.go](03-tabulation.go) · [Trace this version](TRACE.md#tabulated)

```go
package main

func solveTabulated(s, t string) bool {
	dp := make([][]bool, len(s)+1)
	for index := range dp {
		dp[index] = make([]bool, len(t)+1)
	}
	for otherIndex := 0; otherIndex <= len(t); otherIndex++ {
		dp[0][otherIndex] = true
	}
	for index := 1; index <= len(s); index++ {
		for otherIndex := 1; otherIndex <= len(t); otherIndex++ {
			dp[index][otherIndex] = dp[index][otherIndex-1] || (s[index-1] == t[otherIndex-1] && dp[index-1][otherIndex-1])
		}
	}
	return dp[len(s)][len(t)]
}
```

**Time:** O(m*n). **Space:** O(m*n).

## 4. Reduce space or use a simpler alternative

m=len(s), n=len(t); the optimized method is a simpler two-pointer algorithm, not a compressed DP. Strings use ASCII bytes under the statement’s constraints.

[Open 04-optimized.go](04-optimized.go) · [Trace this version](TRACE.md#optimized)

```go
package main

func solveOptimized(s, t string) bool {
	index := 0
	for otherIndex := 0; otherIndex < len(t) && index < len(s); otherIndex++ {
		if s[index] == t[otherIndex] {
			index++
		}
	}
	return index == len(s)
}
```

**Time:** O(n). **Space:** O(1).

## Why the recurrence works

The recursive state (i,j) asks whether s[i:] can be matched inside t[j:]. Skip the current t character, or consume both characters when equal. Exhausting s succeeds; exhausting only t fails. The table instead uses prefix lengths: the empty source matches every target prefix. For the final scan, taking the earliest possible matching character can never leave less room than taking a later match, which proves the two-pointer greedy choice.

## Compare the versions

| Version | Time | Space, including recursion |
| --- | --- | --- |
| Recursive | O(2^n) upper bound | O(n) stack |
| Memo | O(m*n) | O(m*n+n) |
| Tabulated | O(m*n) | O(m*n) |
| Optimized | O(n) | O(1) |

Unless stated otherwise, n is input length; m/n are the two string or grid dimensions. Other symbols are defined in the problem-specific notes below. Space excludes input; output is called out when it dominates. Big-integer bounds count arithmetic operations/cells; their bit length adds cost.

## Edge cases and implementation notes

m=len(s), n=len(t); the optimized method is a simpler two-pointer algorithm, not a compressed DP. Strings use ASCII bytes under the statement’s constraints.

Use inputs within the [official statement](https://leetcode.com/problems/is-subsequence/) unless an extension is described here. All versions preserve input. String indexing uses bytes for the stated ASCII constraints. The small recursive demo is for learning; check its complexity before trying large inputs.

## Run, trace, then rewrite

From this `solution/` directory:

```sh
go run .
go test ./...
go vet ./...
```

Use `go run .` to include the numbered source files and helpers. Read the [trace](TRACE.md), cover the code, and rebuild each version yourself. When adapting to LeetCode, rename the chosen `solve...` entry point to the required signature and include its helper functions/imports. Do not paste multiple `package main` lines into one file.

The [tests](main_test.go) compare every version with expected answers and check input preservation. `bash verify.sh` from the [DP directory](../../README.md) verifies all 56 modules. Go 1.20 or later is supported; only standard-library packages are used.

**Explain aloud:** Why can two pointers replace a DP table for this decision? Then state the base case, dependency order, and time/space cost. Record your own attempt in [NOTES.md](../../NOTES.md).
