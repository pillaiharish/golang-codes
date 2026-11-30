# Q52. 132. Palindrome Partitioning II — simple progression

[Question](../README.md) · [All solutions](../../SOLUTIONS.md) · [Step-by-step trace](TRACE.md) · [Tests](main_test.go)

Split a nonempty string into palindromic substrings using the fewest cuts.

Read and write one version at a time: **recursion → memoization → tabulation → optimization**. The numbered files are separate implementations. `main.go` only runs the same example through them.

## Understand the state first

| State | Meaning |
| --- | --- |
| What to remember | pieces(start): minimum palindromic pieces in the suffix |
| Choice / recurrence | Try every palindromic first piece; 1+pieces(next) |
| Base case | Empty suffix needs 0 pieces |

## Small example

```go
solveRecursive("aab") // 1
```

| Prefix of "aab" | Best partition | Cuts |
| --- | --- | --- |
| "a" | a | 0 |
| "aa" | aa | 0 |
| "aab" | aa / b | 1 |

Use the [execution trace](TRACE.md) to follow this module’s actual demo input through each version. The table above explains the central recurrence.

## 1. Simple recursion

Start with the base case, then write the choices from the state table. Do not add a cache yet. Follow a single branch to its base case before tracing the other branches.

[Open 01-recursion.go](01-recursion.go) · [Trace this version](TRACE.md#recursive)

```go
package main

func solveRecursive(s string) int {
	if len(s) == 0 {
		return 0
	}
	pal := palindromes(s)
	return recurse(s, pal, 0) - 1
}

func recurse(s string, pal [][]bool, index int) int {
	if index == len(s) {
		return 0
	}
	best := len(s) - index
	for end := index; end < len(s); end++ {
		if pal[index][end] {
			best = minInt(best, 1+recurse(s, pal, end+1))
		}
	}
	return best
}
```

**Time:** O(n*2^n+n^2) upper bound. **Space:** O(n^2) palindrome table + O(n) stack.

## 2. Add memoization

Keep the same recursive choices. Before solving a state, check its saved answer; after solving it, store the result. The memo starts at `-1`; valid stored answers here are nonnegative, so zero remains a valid cached answer.

[Open 02-memoization.go](02-memoization.go) · [Trace this version](TRACE.md#memo)

```go
package main

func solveMemo(s string) int {
	if len(s) == 0 {
		return 0
	}
	pal := palindromes(s)
	memo := make([]int, len(s)+1)
	for position := range memo {
		memo[position] = -1
	}
	return memoHelper(s, pal, 0, memo) - 1
}

func memoHelper(s string, pal [][]bool, index int, memo []int) int {
	if index == len(s) {
		return 0
	}
	if memo[index] != -1 {
		return memo[index]
	}
	best := len(s) - index
	for end := index; end < len(s); end++ {
		if pal[index][end] {
			best = minInt(best, 1+memoHelper(s, pal, end+1, memo))
		}
	}
	memo[index] = best
	return best
}
```

**Time:** O(n^2). **Space:** O(n^2).

## 3. Build a table

Build suffix answers backward using a precomputed palindrome table. For nonempty input, cuts=pieces-1. Replace recursive calls with already-filled entries.

[Open 03-tabulation.go](03-tabulation.go) · [Trace this version](TRACE.md#tabulated)

```go
package main

func solveTabulated(s string) int {
	if len(s) == 0 {
		return 0
	}
	pal := palindromes(s)
	dp := make([]int, len(s)+1)
	for end := 1; end <= len(s); end++ {
		dp[end] = end
		for start := 0; start < end; start++ {
			if pal[start][end-1] {
				dp[end] = minInt(dp[end], dp[start]+1)
			}
		}
	}
	return dp[len(s)] - 1
}
```

**Time:** O(n^2). **Space:** O(n^2).

## 4. Reduce space or use a simpler alternative

The recursive baseline enumerates partitions but uses a precomputed palindrome predicate. In the center-based version cuts[0]=-1 makes a palindrome starting at zero need no cut. Empty input returns zero as a supported extension.

[Open 04-optimized.go](04-optimized.go) · [Trace this version](TRACE.md#optimized)

```go
package main

func solveOptimized(s string) int {
	if len(s) == 0 {
		return 0
	}
	cuts := make([]int, len(s)+1)
	for index := range cuts {
		cuts[index] = index - 1
	}
	expand := func(l, r int) {
		for l >= 0 && r < len(s) && s[l] == s[r] {
			cuts[r+1] = minInt(cuts[r+1], cuts[l]+1)
			l--
			r++
		}
	}
	for center := range s {
		expand(center, center)
		expand(center, center+1)
	}
	return cuts[len(s)]
}
```

**Time:** O(n^2). **Space:** O(n).

## Small helpers used above

These are plain helpers for comparison or problem-specific preparation. Recursive and memoized versions have their own recurrence functions.

[helpers.go](helpers.go)

```go
package main

func palindromes(s string) [][]bool {
	n := len(s)
	pal := make([][]bool, n)
	for index := range pal {
		pal[index] = make([]bool, n)
	}
	for l := n - 1; l >= 0; l-- {
		for r := l; r < n; r++ {
			pal[l][r] = s[l] == s[r] && (r-l < 2 || pal[l+1][r-1])
		}
	}
	return pal
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}
```

## Why the recurrence works

Precompute which inclusive intervals are palindromes. Then pieces(i) chooses the first palindromic piece s[i:end+1], adds one, and solves the remaining suffix. Empty suffix needs zero pieces. For a nonempty string, cuts are one fewer than pieces. The optimized method discovers palindrome intervals by center expansion and updates prefix cuts directly. Every predecessor prefix ends before the current center, so its relevant palindrome centers have already been processed; this makes the one-dimensional update order valid.

## Compare the versions

| Version | Time | Space, including recursion |
| --- | --- | --- |
| Recursive | O(n*2^n+n^2) upper bound | O(n^2) palindrome table + O(n) stack |
| Memo | O(n^2) | O(n^2) |
| Tabulated | O(n^2) | O(n^2) |
| Optimized | O(n^2) | O(n) |

Unless stated otherwise, n is input length; m/n are the two string or grid dimensions. Other symbols are defined in the problem-specific notes below. Space excludes input; output is called out when it dominates. Big-integer bounds count arithmetic operations/cells; their bit length adds cost.

## Edge cases and implementation notes

The recursive baseline enumerates partitions but uses a precomputed palindrome predicate. In the center-based version cuts[0]=-1 makes a palindrome starting at zero need no cut. Empty input returns zero as a supported extension.

Use inputs within the [official statement](https://leetcode.com/problems/palindrome-partitioning-ii/) unless an extension is described here. All versions preserve input. String indexing uses bytes for the stated ASCII constraints. The small recursive demo is for learning; check its complexity before trying large inputs.

## Run, trace, then rewrite

From this `solution/` directory:

```sh
go run .
go test ./...
go vet ./...
```

Use `go run .` to include the numbered source files and helpers. Read the [trace](TRACE.md), cover the code, and rebuild each version yourself. When adapting to LeetCode, rename the chosen `solve...` entry point to the required signature and include its helper functions/imports. Do not paste multiple `package main` lines into one file.

The [tests](main_test.go) compare every version with expected answers and check input preservation. `bash verify.sh` from the [DP directory](../../README.md) verifies all 56 modules. Go 1.20 or later is supported; only standard-library packages are used.

**Explain aloud:** Why are cuts one fewer than the number of pieces? Then state the base case, dependency order, and time/space cost. Record your own attempt in [NOTES.md](../../NOTES.md).
