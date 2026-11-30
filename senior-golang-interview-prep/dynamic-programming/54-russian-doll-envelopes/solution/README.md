# Q54. 354. Russian Doll Envelopes — simple progression

[Question](../README.md) · [All solutions](../../SOLUTIONS.md) · [Step-by-step trace](TRACE.md) · [Tests](main_test.go)

Nest envelopes only when both width and height strictly increase, without rotation.

Read and write one version at a time: **recursion → memoization → tabulation → optimization**. The numbered files are separate implementations. `main.go` only runs the same example through them.

## Understand the state first

| State | Meaning |
| --- | --- |
| What to remember | best(index,previous): maximum remaining nesting chain |
| Choice / recurrence | Skip the envelope, or take it if both dimensions increase |
| Base case | Past the final envelope gives 0 |

## Small example

```go
solveRecursive([][]int{{2,3},{2,4},{3,5}}) // 2
```

| Sorted envelopes | Height tails after item |
| --- | --- |
| [2,4] | [4] |
| [2,3] | [3] — same width cannot extend |
| [3,5] | [3,5] |
| Answer | 2 |

Use the [execution trace](TRACE.md) to follow this module’s actual demo input through each version. The table above explains the central recurrence.

## 1. Simple recursion

Start with the base case, then write the choices from the state table. Do not add a cache yet. Follow a single branch to its base case before tracing the other branches.

[Open 01-recursion.go](01-recursion.go) · [Trace this version](TRACE.md#recursive)

```go
package main

func solveRecursive(envelopes [][]int) int {
	items := ordered(envelopes)
	return recurse(items, 0, -1)
}

func recurse(items [][]int, index, previous int) int {
	if index == len(items) {
		return 0
	}
	answer := recurse(items, index+1, previous)
	if previous < 0 || (items[previous][0] < items[index][0] && items[previous][1] < items[index][1]) {
		answer = maxInt(answer, 1+recurse(items, index+1, index))
	}
	return answer
}
```

**Time:** O(n log n+2^n). **Space:** O(n) copy + stack.

## 2. Add memoization

Keep the same recursive choices. Before solving a state, check its saved answer; after solving it, store the result. The map’s comma-ok lookup checks whether a state was stored, so cached zero or false answers are reused too.

[Open 02-memoization.go](02-memoization.go) · [Trace this version](TRACE.md#memo)

```go
package main

func solveMemo(envelopes [][]int) int {
	items := ordered(envelopes)
	memo := make(map[[2]int]int)
	return memoHelper(items, 0, -1, memo)
}

func memoHelper(items [][]int, index, previous int, memo map[[2]int]int) int {
	if index == len(items) {
		return 0
	}
	key := [2]int{index, previous}
	if answer, ok := memo[key]; ok {
		return answer
	}
	answer := memoHelper(items, index+1, previous, memo)
	if previous < 0 || (items[previous][0] < items[index][0] && items[previous][1] < items[index][1]) {
		answer = maxInt(answer, 1+memoHelper(items, index+1, index, memo))
	}
	memo[key] = answer
	return answer
}
```

**Time:** O(n^2). **Space:** O(n^2).

## 3. Build a table

After sorting, the table uses LIS lengths ending at each envelope, explicitly checking width and height. Replace recursive calls with already-filled entries.

[Open 03-tabulation.go](03-tabulation.go) · [Trace this version](TRACE.md#tabulated)

```go
package main

func solveTabulated(envelopes [][]int) int {
	items := ordered(envelopes)
	dp := make([]int, len(items))
	best := 0
	for index := range items {
		dp[index] = 1
		for otherIndex := 0; otherIndex < index; otherIndex++ {
			if items[otherIndex][0] < items[index][0] && items[otherIndex][1] < items[index][1] {
				dp[index] = maxInt(dp[index], dp[otherIndex]+1)
			}
		}
		best = maxInt(best, dp[index])
	}
	return best
}
```

**Time:** O(n^2). **Space:** O(n).

## 4. Reduce space or use a simpler alternative

The input’s outer slice is copied before sorting. Rows are only read, so sharing those row slices does not mutate the caller. Envelopes are not rotated; both dimensions must increase strictly.

[Open 04-optimized.go](04-optimized.go) · [Trace this version](TRACE.md#optimized)

```go
package main

import "sort"

func solveOptimized(envelopes [][]int) int {
	items := ordered(envelopes)
	tails := []int{}
	for _, item := range items {
		index := sort.SearchInts(tails, item[1])
		if index == len(tails) {
			tails = append(tails, item[1])
		} else {
			tails[index] = item[1]
		}
	}
	return len(tails)
}
```

**Time:** O(n log n). **Space:** O(n).

## Small helpers used above

These are plain helpers for comparison or problem-specific preparation. Recursive and memoized versions have their own recurrence functions.

[helpers.go](helpers.go)

```go
package main

import "sort"

func ordered(envelopes [][]int) [][]int {
	out := append([][]int(nil), envelopes...)
	sort.Slice(out, func(index, otherIndex int) bool {
		if out[index][0] == out[otherIndex][0] {
			return out[index][1] > out[otherIndex][1]
		}
		return out[index][0] < out[otherIndex][0]
	})
	return out
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
```

## Why the recurrence works

A nesting chain must increase in both dimensions. After sorting widths ascending, take/skip recursion or quadratic endpoint DP can explicitly check both inequalities. For the fast reduction, sort heights descending among equal widths. A strictly increasing height subsequence then cannot choose two equal-width envelopes, because those heights appear in decreasing order. Every height LIS is therefore a valid two-dimensional chain, and every valid chain remains available in sorted order.

## Compare the versions

| Version | Time | Space, including recursion |
| --- | --- | --- |
| Recursive | O(n log n+2^n) | O(n) copy + stack |
| Memo | O(n^2) | O(n^2) |
| Tabulated | O(n^2) | O(n) |
| Optimized | O(n log n) | O(n) |

Unless stated otherwise, n is input length; m/n are the two string or grid dimensions. Other symbols are defined in the problem-specific notes below. Space excludes input; output is called out when it dominates. Big-integer bounds count arithmetic operations/cells; their bit length adds cost.

## Edge cases and implementation notes

The input’s outer slice is copied before sorting. Rows are only read, so sharing those row slices does not mutate the caller. Envelopes are not rotated; both dimensions must increase strictly.

Use inputs within the [official statement](https://leetcode.com/problems/russian-doll-envelopes/) unless an extension is described here. All versions preserve input. String indexing uses bytes for the stated ASCII constraints. The small recursive demo is for learning; check its complexity before trying large inputs.

## Run, trace, then rewrite

From this `solution/` directory:

```sh
go run .
go test ./...
go vet ./...
```

Use `go run .` to include the numbered source files and helpers. Read the [trace](TRACE.md), cover the code, and rebuild each version yourself. When adapting to LeetCode, rename the chosen `solve...` entry point to the required signature and include its helper functions/imports. Do not paste multiple `package main` lines into one file.

The [tests](main_test.go) compare every version with expected answers and check input preservation. `bash verify.sh` from the [DP directory](../../README.md) verifies all 56 modules. Go 1.20 or later is supported; only standard-library packages are used.

**Explain aloud:** Why would ascending heights for equal widths admit an invalid chain? Then state the base case, dependency order, and time/space cost. Record your own attempt in [NOTES.md](../../NOTES.md).
