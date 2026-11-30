# Q40. 516. Longest Palindromic Subsequence — simple progression

[Question](../README.md) · [All solutions](../../SOLUTIONS.md) · [Step-by-step trace](TRACE.md) · [Tests](main_test.go)

Return the length of the longest palindromic subsequence, allowing skipped positions.

Read and write one version at a time: **recursion → memoization → tabulation → optimization**. The numbered files are separate implementations. `main.go` only runs the same example through them.

## Understand the state first

| State | Meaning |
| --- | --- |
| What to remember | best(left,right): longest palindromic subsequence in this interval |
| Choice / recurrence | Equal endpoints: 2+interior; otherwise max(skip left,skip right) |
| Base case | Empty interval gives 0; one character gives 1 |

## Small example

```go
solveRecursive("bbbab") // 4
```

| Interval of "bbbab" | Choice | Length |
| --- | --- | --- |
| "b" | Singleton | 1 |
| "bba" | Skip a, retain bb | 2 |
| "bbbab" | Equal outer b values around bba | 2+2=4 |

Use the [execution trace](TRACE.md) to follow this module’s actual demo input through each version. The table above explains the central recurrence.

## 1. Simple recursion

Start with the base case, then write the choices from the state table. Do not add a cache yet. Follow a single branch to its base case before tracing the other branches.

[Open 01-recursion.go](01-recursion.go) · [Trace this version](TRACE.md#recursive)

```go
package main

func solveRecursive(s string) int {
	return recurse(s, 0, len(s)-1)
}

func recurse(s string, left, right int) int {
	if left > right {
		return 0
	}
	if left == right {
		return 1
	}
	answer := 0
	if s[left] == s[right] {
		answer = 2 + recurse(s, left+1, right-1)
	} else {
		answer = maxInt(recurse(s, left+1, right), recurse(s, left, right-1))
	}
	return answer
}
```

**Time:** O(2^n). **Space:** O(n) stack.

## 2. Add memoization

Keep the same recursive choices. Before solving a state, check its saved answer; after solving it, store the result. The memo starts at `-1`; valid stored answers here are nonnegative, so zero remains a valid cached answer.

[Open 02-memoization.go](02-memoization.go) · [Trace this version](TRACE.md#memo)

```go
package main

func solveMemo(s string) int {
	memo := make([][]int, len(s))
	for row := range memo {
		memo[row] = make([]int, len(s))
		for col := range memo[row] {
			memo[row][col] = -1
		}
	}
	return memoHelper(s, 0, len(s)-1, memo)
}

func memoHelper(s string, left, right int, memo [][]int) int {
	if left > right {
		return 0
	}
	if left == right {
		return 1
	}
	if memo[left][right] != -1 {
		return memo[left][right]
	}
	answer := 0
	if s[left] == s[right] {
		answer = 2 + memoHelper(s, left+1, right-1, memo)
	} else {
		answer = maxInt(memoHelper(s, left+1, right, memo), memoHelper(s, left, right-1, memo))
	}
	memo[left][right] = answer
	return answer
}
```

**Time:** O(n^2). **Space:** O(n^2).

## 3. Build a table

Move the left boundary backward and the right boundary forward so inner intervals are ready. Replace recursive calls with already-filled entries.

[Open 03-tabulation.go](03-tabulation.go) · [Trace this version](TRACE.md#tabulated)

```go
package main

func solveTabulated(s string) int {
	n := len(s)
	if n == 0 {
		return 0
	}
	dp := make([][]int, n)
	for index := range dp {
		dp[index] = make([]int, n)
	}
	for left := n - 1; left >= 0; left-- {
		dp[left][left] = 1
		for right := left + 1; right < n; right++ {
			if s[left] == s[right] {
				dp[left][right] = 2
				if left+1 < right {
					dp[left][right] += dp[left+1][right-1]
				}
			} else {
				dp[left][right] = maxInt(dp[left+1][right], dp[left][right-1])
			}
		}
	}
	return dp[0][n-1]
}
```

**Time:** O(n^2). **Space:** O(n^2).

## 4. Reduce space or use a simpler alternative

Move the left boundary backward and right boundary forward. Save the old dp[r] for the next diagonal; dp[r-1] has already become the current-row value. This returns length only, not the chosen subsequence.

[Open 04-optimized.go](04-optimized.go) · [Trace this version](TRACE.md#optimized)

```go
package main

func solveOptimized(s string) int {
	n := len(s)
	if n == 0 {
		return 0
	}
	dp := make([]int, n)
	for left := n - 1; left >= 0; left-- {
		diagonal := 0
		dp[left] = 1
		for right := left + 1; right < n; right++ {
			below := dp[right]
			if s[left] == s[right] {
				dp[right] = 2 + diagonal
			} else {
				dp[right] = maxInt(dp[right], dp[right-1])
			}
			diagonal = below
		}
	}
	return dp[n-1]
}
```

**Time:** O(n^2). **Space:** O(n).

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

best(l,r) is the longest palindromic subsequence within an inclusive interval. Equal endpoints can surround an optimal interior subsequence, adding two. If they differ, a palindrome must omit at least one endpoint; take the better omission. Empty intervals have length zero and singletons length one. Unlike substring DP, mismatched endpoints do not invalidate the whole interval because positions may be skipped.

## Compare the versions

| Version | Time | Space, including recursion |
| --- | --- | --- |
| Recursive | O(2^n) | O(n) stack |
| Memo | O(n^2) | O(n^2) |
| Tabulated | O(n^2) | O(n^2) |
| Optimized | O(n^2) | O(n) |

Unless stated otherwise, n is input length; m/n are the two string or grid dimensions. Other symbols are defined in the problem-specific notes below. Space excludes input; output is called out when it dominates. Big-integer bounds count arithmetic operations/cells; their bit length adds cost.

## Edge cases and implementation notes

Move the left boundary backward and right boundary forward. Save the old dp[r] for the next diagonal; dp[r-1] has already become the current-row value. This returns length only, not the chosen subsequence.

Use inputs within the [official statement](https://leetcode.com/problems/longest-palindromic-subsequence/) unless an extension is described here. All versions preserve input. String indexing uses bytes for the stated ASCII constraints. The small recursive demo is for learning; check its complexity before trying large inputs.

## Run, trace, then rewrite

From this `solution/` directory:

```sh
go run .
go test ./...
go vet ./...
```

Use `go run .` to include the numbered source files and helpers. Read the [trace](TRACE.md), cover the code, and rebuild each version yourself. When adapting to LeetCode, rename the chosen `solve...` entry point to the required signature and include its helper functions/imports. Do not paste multiple `package main` lines into one file.

The [tests](main_test.go) compare every version with expected answers and check input preservation. `bash verify.sh` from the [DP directory](../../README.md) verifies all 56 modules. Go 1.20 or later is supported; only standard-library packages are used.

**Explain aloud:** What does skipping either endpoint do to the interval? Then state the base case, dependency order, and time/space cost. Record your own attempt in [NOTES.md](../../NOTES.md).
