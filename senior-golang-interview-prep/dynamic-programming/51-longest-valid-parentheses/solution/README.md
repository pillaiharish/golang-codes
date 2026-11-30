# Q51. 32. Longest Valid Parentheses — simple progression

[Question](../README.md) · [All solutions](../../SOLUTIONS.md) · [Step-by-step trace](TRACE.md) · [Tests](main_test.go)

Return the length of the longest contiguous well-formed parentheses substring.

Read and write one version at a time: **recursion → memoization → tabulation → optimization**. The numbered files are separate implementations. `main.go` only runs the same example through them.

## Understand the state first

| State | Meaning |
| --- | --- |
| What to remember | ending(index): length of the valid suffix ending here |
| Choice / recurrence | For a closing bracket, jump over the previous valid block and look for its opening bracket |
| Base case | Opening bracket or past the left edge gives 0 |

## Small example

```go
solveRecursive("()(())") // 6
```

| Index in "()(())" | Character | Valid suffix length |
| --- | --- | --- |
| 0 | ( | 0 |
| 1 | ) | 2 |
| 2,3 | (, ( | 0,0 |
| 4 | ) | 2 |
| 5 | ) | 2+2+2=6 |

Use the [execution trace](TRACE.md) to follow this module’s actual demo input through each version. The table above explains the central recurrence.

## 1. Simple recursion

Start with the base case, then write the choices from the state table. Do not add a cache yet. Follow a single branch to its base case before tracing the other branches.

[Open 01-recursion.go](01-recursion.go) · [Trace this version](TRACE.md#recursive)

```go
package main

func solveRecursive(s string) int {
	best := 0
	for index := range s {
		best = maxInt(best, recurse(s, index))
	}
	return best
}

func recurse(s string, index int) int {
	if index < 0 || s[index] == '(' {
		return 0
	}
	previous := recurse(s, index-1)
	opening := index - previous - 1
	answer := 0
	if opening >= 0 && s[opening] == '(' {
		answer = previous + 2 + recurse(s, opening-1)
	}
	return answer
}
```

**Time:** O(n^2). **Space:** O(n) stack.

## 2. Add memoization

Keep the same recursive choices. Before solving a state, check its saved answer; after solving it, store the result. The memo starts at `-1`; valid stored answers here are nonnegative, so zero remains a valid cached answer.

[Open 02-memoization.go](02-memoization.go) · [Trace this version](TRACE.md#memo)

```go
package main

func solveMemo(s string) int {
	memo := make([]int, len(s))
	for position := range memo {
		memo[position] = -1
	}
	best := 0
	for index := range s {
		best = maxInt(best, memoHelper(s, index, memo))
	}
	return best
}

func memoHelper(s string, index int, memo []int) int {
	if index < 0 || s[index] == '(' {
		return 0
	}
	if memo[index] != -1 {
		return memo[index]
	}
	previous := memoHelper(s, index-1, memo)
	opening := index - previous - 1
	answer := 0
	if opening >= 0 && s[opening] == '(' {
		answer = previous + 2 + memoHelper(s, opening-1, memo)
	}
	memo[index] = answer
	return answer
}
```

**Time:** O(n). **Space:** O(n).

## 3. Build a table

Scan left to right, joining the matched pair, its inside block, and any valid block just before the opening. Replace recursive calls with already-filled entries.

[Open 03-tabulation.go](03-tabulation.go) · [Trace this version](TRACE.md#tabulated)

```go
package main

func solveTabulated(s string) int {
	dp := make([]int, len(s))
	best := 0
	for index := 0; index < len(s); index++ {
		if s[index] != ')' {
			continue
		}
		previous := 0
		if index > 0 {
			previous = dp[index-1]
		}
		opening := index - previous - 1
		if opening >= 0 && s[opening] == '(' {
			dp[index] = previous + 2
			if opening > 0 {
				dp[index] += dp[opening-1]
			}
			best = maxInt(best, dp[index])
		}
	}
	return best
}
```

**Time:** O(n). **Space:** O(n).

## 4. Reduce space or use a simpler alternative

The counter optimization is a different invariant, not a rolling version of the suffix table. Forward-only counting misses the inner pair in "(()"; reverse-only has the symmetric limitation.

[Open 04-optimized.go](04-optimized.go) · [Trace this version](TRACE.md#optimized)

```go
package main

func solveOptimized(s string) int {
	best, left, right := 0, 0, 0
	for index := 0; index < len(s); index++ {
		if s[index] == '(' {
			left++
		} else {
			right++
		}
		if left == right {
			best = maxInt(best, left+right)
		} else if right > left {
			left, right = 0, 0
		}
	}
	left, right = 0, 0
	for index := len(s) - 1; index >= 0; index-- {
		if s[index] == '(' {
			left++
		} else {
			right++
		}
		if left == right {
			best = maxInt(best, left+right)
		} else if left > right {
			left, right = 0, 0
		}
	}
	return best
}
```

**Time:** O(n). **Space:** O(1).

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

ending(i) is the length of the valid suffix ending at i, and it is zero for an opening parenthesis. For a closing parenthesis, first skip over the preceding valid suffix. The character immediately before that block must be an opening parenthesis to match the current close. If it is, add two plus the preceding block length and any connected valid suffix before the opening. The optimized two-pass scan counts openings and closings, resetting when the unmatched side makes the current direction impossible. A reverse scan catches valid suffixes hidden by excess openings in the forward scan.

## Compare the versions

| Version | Time | Space, including recursion |
| --- | --- | --- |
| Recursive | O(n^2) | O(n) stack |
| Memo | O(n) | O(n) |
| Tabulated | O(n) | O(n) |
| Optimized | O(n) | O(1) |

Unless stated otherwise, n is input length; m/n are the two string or grid dimensions. Other symbols are defined in the problem-specific notes below. Space excludes input; output is called out when it dominates. Big-integer bounds count arithmetic operations/cells; their bit length adds cost.

## Edge cases and implementation notes

The counter optimization is a different invariant, not a rolling version of the suffix table. Forward-only counting misses the inner pair in "(()"; reverse-only has the symmetric limitation.

Use inputs within the [official statement](https://leetcode.com/problems/longest-valid-parentheses/) unless an extension is described here. All versions preserve input. String indexing uses bytes for the stated ASCII constraints. The small recursive demo is for learning; check its complexity before trying large inputs.

## Run, trace, then rewrite

From this `solution/` directory:

```sh
go run .
go test ./...
go vet ./...
```

Use `go run .` to include the numbered source files and helpers. Read the [trace](TRACE.md), cover the code, and rebuild each version yourself. When adapting to LeetCode, rename the chosen `solve...` entry point to the required signature and include its helper functions/imports. Do not paste multiple `package main` lines into one file.

The [tests](main_test.go) compare every version with expected answers and check input preservation. `bash verify.sh` from the [DP directory](../../README.md) verifies all 56 modules. Go 1.20 or later is supported; only standard-library packages are used.

**Explain aloud:** How can a valid block ending before a matching opening bracket be joined? Then state the base case, dependency order, and time/space cost. Record your own attempt in [NOTES.md](../../NOTES.md).
