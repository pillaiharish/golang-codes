# Q43. 97. Interleaving String — simple progression

[Question](../README.md) · [All solutions](../../SOLUTIONS.md) · [Step-by-step trace](TRACE.md) · [Tests](main_test.go)

Decide whether s3 can be formed by merging s1 and s2 while preserving each source’s order.

Read and write one version at a time: **recursion → memoization → tabulation → optimization**. The numbered files are separate implementations. `main.go` only runs the same example through them.

## Understand the state first

| State | Meaning |
| --- | --- |
| What to remember | possible(i,j): can a[i:] and b[j:] form merged[i+j:]? |
| Choice / recurrence | Take a matching next character from either source |
| Base case | Both sources exhausted succeeds; reject unequal total length first |

## Small example

```go
solveRecursive("ab","cd","acbd") // true
```

| Target "acbd" prefix | Consumed from ab | Consumed from cd |
| --- | --- | --- |
| Empty | 0 | 0 |
| a | 1 | 0 |
| ac | 1 | 1 |
| acb | 2 | 1 |
| acbd | 2 | 2 |

Use the [execution trace](TRACE.md) to follow this module’s actual demo input through each version. The table above explains the central recurrence.

## 1. Simple recursion

Start with the base case, then write the choices from the state table. Do not add a cache yet. Follow a single branch to its base case before tracing the other branches.

[Open 01-recursion.go](01-recursion.go) · [Trace this version](TRACE.md#recursive)

```go
package main

func solveRecursive(a, b, s string) bool {
	if len(a)+len(b) != len(s) {
		return false
	}
	return recurse(a, b, s, 0, 0)
}

func recurse(a, b, s string, firstIndex, secondIndex int) bool {
	if firstIndex+secondIndex == len(s) {
		return true
	}
	answer := (firstIndex < len(a) && a[firstIndex] == s[firstIndex+secondIndex] && recurse(a, b, s, firstIndex+1, secondIndex)) || (secondIndex < len(b) && b[secondIndex] == s[firstIndex+secondIndex] && recurse(a, b, s, firstIndex, secondIndex+1))
	return answer
}
```

**Time:** O(2^(m+n)). **Space:** O(m+n) stack.

## 2. Add memoization

Keep the same recursive choices. Before solving a state, check its saved answer; after solving it, store the result. The map’s comma-ok lookup checks whether a state was stored, so cached zero or false answers are reused too.

[Open 02-memoization.go](02-memoization.go) · [Trace this version](TRACE.md#memo)

```go
package main

func solveMemo(a, b, s string) bool {
	if len(a)+len(b) != len(s) {
		return false
	}
	memo := make(map[[2]int]bool)
	return memoHelper(a, b, s, 0, 0, memo)
}

func memoHelper(a, b, s string, firstIndex, secondIndex int, memo map[[2]int]bool) bool {
	if firstIndex+secondIndex == len(s) {
		return true
	}
	key := [2]int{firstIndex, secondIndex}
	if answer, ok := memo[key]; ok {
		return answer
	}
	answer := (firstIndex < len(a) && a[firstIndex] == s[firstIndex+secondIndex] && memoHelper(a, b, s, firstIndex+1, secondIndex, memo)) || (secondIndex < len(b) && b[secondIndex] == s[firstIndex+secondIndex] && memoHelper(a, b, s, firstIndex, secondIndex+1, memo))
	memo[key] = answer
	return answer
}
```

**Time:** O((m+1)*(n+1)). **Space:** O((m+1)*(n+1)).

## 3. Build a table

The table marks reachable prefix pairs. Character position in merged is always i+j. Replace recursive calls with already-filled entries.

[Open 03-tabulation.go](03-tabulation.go) · [Trace this version](TRACE.md#tabulated)

```go
package main

func solveTabulated(a, b, s string) bool {
	if len(a)+len(b) != len(s) {
		return false
	}
	dp := make([][]bool, len(a)+1)
	for firstIndex := range dp {
		dp[firstIndex] = make([]bool, len(b)+1)
	}
	dp[0][0] = true
	for firstIndex := 0; firstIndex <= len(a); firstIndex++ {
		for secondIndex := 0; secondIndex <= len(b); secondIndex++ {
			if firstIndex > 0 && a[firstIndex-1] == s[firstIndex+secondIndex-1] {
				dp[firstIndex][secondIndex] = dp[firstIndex][secondIndex] || dp[firstIndex-1][secondIndex]
			}
			if secondIndex > 0 && b[secondIndex-1] == s[firstIndex+secondIndex-1] {
				dp[firstIndex][secondIndex] = dp[firstIndex][secondIndex] || dp[firstIndex][secondIndex-1]
			}
		}
	}
	return dp[len(a)][len(b)]
}
```

**Time:** O((m+1)*(n+1)). **Space:** O((m+1)*(n+1)).

## 4. Reduce space or use a simpler alternative

The source strings can be swapped because interleaving is symmetric between them. Rolling dp[j] comes from the old row (consume a), and dp[j-1] comes from the current row (consume b).

[Open 04-optimized.go](04-optimized.go) · [Trace this version](TRACE.md#optimized)

```go
package main

func solveOptimized(a, b, s string) bool {
	if len(a)+len(b) != len(s) {
		return false
	}
	if len(a) < len(b) {
		a, b = b, a
	}
	dp := make([]bool, len(b)+1)
	dp[0] = true
	for secondIndex := 1; secondIndex <= len(b); secondIndex++ {
		dp[secondIndex] = dp[secondIndex-1] && b[secondIndex-1] == s[secondIndex-1]
	}
	for firstIndex := 1; firstIndex <= len(a); firstIndex++ {
		dp[0] = dp[0] && a[firstIndex-1] == s[firstIndex-1]
		for secondIndex := 1; secondIndex <= len(b); secondIndex++ {
			dp[secondIndex] = (dp[secondIndex] && a[firstIndex-1] == s[firstIndex+secondIndex-1]) || (dp[secondIndex-1] && b[secondIndex-1] == s[firstIndex+secondIndex-1])
		}
	}
	return dp[len(b)]
}
```

**Time:** O((m+1)*(n+1)). **Space:** O(min(m,n)+1).

## Why the recurrence works

After consuming i characters from a and j from b, exactly i+j characters of the merged string have been consumed, so no third index is necessary. A legal next character comes from either source whose next character matches. Both options must be considered when both match; greedy first-match selection can get stuck. Total length must match before indexing. The table stores reachability of consumed-prefix pairs and initializes the all-empty state true.

## Compare the versions

| Version | Time | Space, including recursion |
| --- | --- | --- |
| Recursive | O(2^(m+n)) | O(m+n) stack |
| Memo | O((m+1)*(n+1)) | O((m+1)*(n+1)) |
| Tabulated | O((m+1)*(n+1)) | O((m+1)*(n+1)) |
| Optimized | O((m+1)*(n+1)) | O(min(m,n)+1) |

Unless stated otherwise, n is input length; m/n are the two string or grid dimensions. Other symbols are defined in the problem-specific notes below. Space excludes input; output is called out when it dominates. Big-integer bounds count arithmetic operations/cells; their bit length adds cost.

## Edge cases and implementation notes

The source strings can be swapped because interleaving is symmetric between them. Rolling dp[j] comes from the old row (consume a), and dp[j-1] comes from the current row (consume b).

Use inputs within the [official statement](https://leetcode.com/problems/interleaving-string/) unless an extension is described here. All versions preserve input. String indexing uses bytes for the stated ASCII constraints. The small recursive demo is for learning; check its complexity before trying large inputs.

## Run, trace, then rewrite

From this `solution/` directory:

```sh
go run .
go test ./...
go vet ./...
```

Use `go run .` to include the numbered source files and helpers. Read the [trace](TRACE.md), cover the code, and rebuild each version yourself. When adapting to LeetCode, rename the chosen `solve...` entry point to the required signature and include its helper functions/imports. Do not paste multiple `package main` lines into one file.

The [tests](main_test.go) compare every version with expected answers and check input preservation. `bash verify.sh` from the [DP directory](../../README.md) verifies all 56 modules. Go 1.20 or later is supported; only standard-library packages are used.

**Explain aloud:** Why is the position in s3 determined by the other two indices? Then state the base case, dependency order, and time/space cost. Record your own attempt in [NOTES.md](../../NOTES.md).
