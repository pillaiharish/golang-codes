# Q38. 5. Longest Palindromic Substring — simple progression

[Question](../README.md) · [All solutions](../../SOLUTIONS.md) · [Step-by-step trace](TRACE.md) · [Tests](main_test.go)

Return a longest contiguous palindromic substring; any longest tie is acceptable.

Read and write one version at a time: **recursion → memoization → tabulation → optimization**. The numbered files are separate implementations. `main.go` only runs the same example through them.

## Understand the state first

| State | Meaning |
| --- | --- |
| What to remember | palindrome(left,right): is this inclusive substring a palindrome? |
| Choice / recurrence | Endpoints must match and the interior must be a palindrome |
| Base case | Empty or one-character intervals are palindromes |

## Small example

```go
solveRecursive("cbbd") // bb
```

| Center in "cbbd" | Expansion | Best |
| --- | --- | --- |
| c | "c" | "c" |
| First b | "b" | "c" (tie) |
| Gap between b,b | "bb"; next c,d mismatch | "bb" |
| d | "d" | "bb" |

Use the [execution trace](TRACE.md) to follow this module’s actual demo input through each version. The table above explains the central recurrence.

## 1. Simple recursion

Start with the base case, then write the choices from the state table. Do not add a cache yet. Follow a single branch to its base case before tracing the other branches.

[Open 01-recursion.go](01-recursion.go) · [Trace this version](TRACE.md#recursive)

```go
package main

func solveRecursive(s string) string {
	bestStart, bestLen := 0, 0
	for left := 0; left < len(s); left++ {
		for right := left; right < len(s); right++ {
			if right-left+1 > bestLen && recurse(s, left, right) {
				bestStart, bestLen = left, right-left+1
			}
		}
	}
	return s[bestStart : bestStart+bestLen]
}

func recurse(s string, left, right int) bool {
	if left >= right {
		return true
	}
	answer := s[left] == s[right] && recurse(s, left+1, right-1)
	return answer
}
```

**Time:** O(n^3). **Space:** O(n) stack.

## 2. Add memoization

Keep the same recursive choices. Before solving a state, check its saved answer; after solving it, store the result. The map’s comma-ok lookup checks whether a state was stored, so cached zero or false answers are reused too.

[Open 02-memoization.go](02-memoization.go) · [Trace this version](TRACE.md#memo)

```go
package main

func solveMemo(s string) string {
	memo := make(map[[2]int]bool)
	bestStart, bestLen := 0, 0
	for left := 0; left < len(s); left++ {
		for right := left; right < len(s); right++ {
			if right-left+1 > bestLen && memoHelper(s, left, right, memo) {
				bestStart, bestLen = left, right-left+1
			}
		}
	}
	return s[bestStart : bestStart+bestLen]
}

func memoHelper(s string, left, right int, memo map[[2]int]bool) bool {
	if left >= right {
		return true
	}
	key := [2]int{left, right}
	if answer, ok := memo[key]; ok {
		return answer
	}
	answer := s[left] == s[right] && memoHelper(s, left+1, right-1, memo)
	memo[key] = answer
	return answer
}
```

**Time:** O(n^2). **Space:** O(n^2) cache + O(n) stack.

## 3. Build a table

Fill shorter substrings first. Remember the longest valid interval. Replace recursive calls with already-filled entries.

[Open 03-tabulation.go](03-tabulation.go) · [Trace this version](TRACE.md#tabulated)

```go
package main

func solveTabulated(s string) string {
	n := len(s)
	dp := make([][]bool, n)
	for index := range dp {
		dp[index] = make([]bool, n)
	}
	start, size := 0, 0
	for length := 1; length <= n; length++ {
		for left := 0; left+length <= n; left++ {
			right := left + length - 1
			dp[left][right] = s[left] == s[right] && (length <= 2 || dp[left+1][right-1])
			if dp[left][right] && length > size {
				start, size = left, length
			}
		}
	}
	return s[start : start+size]
}
```

**Time:** O(n^2). **Space:** O(n^2).

## 4. Reduce space or use a simpler alternative

Expansion removes the DP table entirely. Both odd and even centers are required. These implementations use ASCII byte positions; convert to runes consistently for code-point semantics. The empty string is supported as an extension.

[Open 04-optimized.go](04-optimized.go) · [Trace this version](TRACE.md#optimized)

```go
package main

func solveOptimized(s string) string {
	start, size := 0, 0
	expand := func(left, right int) {
		for left >= 0 && right < len(s) && s[left] == s[right] {
			if right-left+1 > size {
				start, size = left, right-left+1
			}
			left--
			right++
		}
	}
	for c := range s {
		expand(c, c)
		expand(c, c+1)
	}
	return s[start : start+size]
}
```

**Time:** O(n^2). **Space:** O(1) auxiliary.

## Why the recurrence works

A substring s[l:r+1] is palindromic exactly when its endpoints match and its interior is palindromic. Empty or one-character interiors are base cases. The uncached version checks intervals recursively; memoization shares interior checks; tabulation fills shorter lengths first. Keep the longest valid interval. Center expansion uses the equivalent observation that every palindrome has either a character center or a gap center, so expanding all centers covers every candidate.

## Compare the versions

| Version | Time | Space, including recursion |
| --- | --- | --- |
| Recursive | O(n^3) | O(n) stack |
| Memo | O(n^2) | O(n^2) cache + O(n) stack |
| Tabulated | O(n^2) | O(n^2) |
| Optimized | O(n^2) | O(1) auxiliary |

Unless stated otherwise, n is input length; m/n are the two string or grid dimensions. Other symbols are defined in the problem-specific notes below. Space excludes input; output is called out when it dominates. Big-integer bounds count arithmetic operations/cells; their bit length adds cost.

## Edge cases and implementation notes

Expansion removes the DP table entirely. Both odd and even centers are required. These implementations use ASCII byte positions; convert to runes consistently for code-point semantics. The empty string is supported as an extension.

Use inputs within the [official statement](https://leetcode.com/problems/longest-palindromic-substring/) unless an extension is described here. All versions preserve input. String indexing uses bytes for the stated ASCII constraints. The small recursive demo is for learning; check its complexity before trying large inputs.

## Run, trace, then rewrite

From this `solution/` directory:

```sh
go run .
go test ./...
go vet ./...
```

Use `go run .` to include the numbered source files and helpers. Read the [trace](TRACE.md), cover the code, and rebuild each version yourself. When adapting to LeetCode, rename the chosen `solve...` entry point to the required signature and include its helper functions/imports. Do not paste multiple `package main` lines into one file.

The [tests](main_test.go) compare every version with expected answers and check input preservation. `bash verify.sh` from the [DP directory](../../README.md) verifies all 56 modules. Go 1.20 or later is supported; only standard-library packages are used.

**Explain aloud:** Why is a palindromic subsequence not sufficient? Then state the base case, dependency order, and time/space cost. Record your own attempt in [NOTES.md](../../NOTES.md).
