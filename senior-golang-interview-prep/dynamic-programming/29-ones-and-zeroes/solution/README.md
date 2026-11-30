# Q29. 474. Ones and Zeroes — simple progression

[Question](../README.md) · [All solutions](../../SOLUTIONS.md) · [Step-by-step trace](TRACE.md) · [Tests](main_test.go)

Choose the largest subset of binary strings within a zero budget m and a one budget n.

Read and write one version at a time: **recursion → memoization → tabulation → optimization**. The numbered files are separate implementations. `main.go` only runs the same example through them.

## Understand the state first

| State | Meaning |
| --- | --- |
| What to remember | best(index,zeros,ones): largest selection within both budgets |
| Choice / recurrence | Skip the string, or pay both costs and take it |
| Base case | No remaining strings gives 0 |

## Small example

```go
solveRecursive([]string{"0","1","01"},1,1) // 2
```

| Item with budgets (1,1) | Best dp[1][1] |
| --- | --- |
| "0" | 1 |
| "1" | 2 |
| "01" | max(2,1+dp[0][0])=2 |

Use the [execution trace](TRACE.md) to follow this module’s actual demo input through each version. The table above explains the central recurrence.

## 1. Simple recursion

Start with the base case, then write the choices from the state table. Do not add a cache yet. Follow a single branch to its base case before tracing the other branches.

[Open 01-recursion.go](01-recursion.go) · [Trace this version](TRACE.md#recursive)

```go
package main

func solveRecursive(strs []string, m, n int) int {
	items := costs(strs)
	return recurse(items, 0, m, n)
}

func recurse(items []item, index, z, o int) int {
	if index == len(items) {
		return 0
	}
	answer := recurse(items, index+1, z, o)
	value := items[index]
	if value.zeros <= z && value.ones <= o {
		answer = maxInt(answer, 1+recurse(items, index+1, z-value.zeros, o-value.ones))
	}
	return answer
}
```

**Time:** O(L+2^k). **Space:** O(k) preprocessing + stack.

## 2. Add memoization

Keep the same recursive choices. Before solving a state, check its saved answer; after solving it, store the result. The map’s comma-ok lookup checks whether a state was stored, so cached zero or false answers are reused too.

[Open 02-memoization.go](02-memoization.go) · [Trace this version](TRACE.md#memo)

```go
package main

func solveMemo(strs []string, m, n int) int {
	items := costs(strs)
	memo := make(map[[3]int]int)
	return memoHelper(items, 0, m, n, memo)
}

func memoHelper(items []item, index, z, o int, memo map[[3]int]int) int {
	if index == len(items) {
		return 0
	}
	key := [3]int{index, z, o}
	if answer, ok := memo[key]; ok {
		return answer
	}
	answer := memoHelper(items, index+1, z, o, memo)
	value := items[index]
	if value.zeros <= z && value.ones <= o {
		answer = maxInt(answer, 1+memoHelper(items, index+1, z-value.zeros, o-value.ones, memo))
	}
	memo[key] = answer
	return answer
}
```

**Time:** O(L+k*(m+1)*(n+1)). **Space:** O(k*(m+1)*(n+1)).

## 3. Build a table

Build item layers. The compressed version descends both budgets so one string cannot be selected twice. Replace recursive calls with already-filled entries.

[Open 03-tabulation.go](03-tabulation.go) · [Trace this version](TRACE.md#tabulated)

```go
package main

func solveTabulated(strs []string, m, n int) int {
	items := costs(strs)
	dp := make([][][]int, len(items)+1)
	for index := range dp {
		dp[index] = make([][]int, m+1)
		for z := range dp[index] {
			dp[index][z] = make([]int, n+1)
		}
	}
	for index, value := range items {
		for z := 0; z <= m; z++ {
			for o := 0; o <= n; o++ {
				dp[index+1][z][o] = dp[index][z][o]
				if value.zeros <= z && value.ones <= o {
					dp[index+1][z][o] = maxInt(dp[index+1][z][o], 1+dp[index][z-value.zeros][o-value.ones])
				}
			}
		}
	}
	return dp[len(items)][m][n]
}
```

**Time:** O(L+k*(m+1)*(n+1)). **Space:** O(k*(m+1)*(n+1)).

## 4. Reduce space or use a simpler alternative

L is total characters and k is the number of strings. Precomputed costs consume O(k) in every implementation; the final table uses O(m*n) cells when both budgets are positive.

[Open 04-optimized.go](04-optimized.go) · [Trace this version](TRACE.md#optimized)

```go
package main

func solveOptimized(strs []string, m, n int) int {
	items := costs(strs)
	dp := make([][]int, m+1)
	for z := range dp {
		dp[z] = make([]int, n+1)
	}
	for _, value := range items {
		for z := m; z >= value.zeros; z-- {
			for o := n; o >= value.ones; o-- {
				dp[z][o] = maxInt(dp[z][o], 1+dp[z-value.zeros][o-value.ones])
			}
		}
	}
	return dp[m][n]
}
```

**Time:** O(L+k*(m+1)*(n+1)). **Space:** O(k+(m+1)*(n+1)).

## Small helpers used above

These are plain helpers for comparison or problem-specific preparation. Recursive and memoized versions have their own recurrence functions.

[helpers.go](helpers.go)

```go
package main

type item struct{ zeros, ones int }

func costs(strs []string) []item {
	out := make([]item, len(strs))
	for index, s := range strs {
		for otherIndex := range s {
			if s[otherIndex] == '0' {
				out[index].zeros++
			} else {
				out[index].ones++
			}
		}
	}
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

Each string is a one-use item with two costs: zeros and ones. State (i,z,o) is the largest selection from the remaining strings with those budgets. Skip an item or pay both costs and add one to the selected count. The full table keeps an item layer, while compression removes it by descending both budget axes. This remains necessary when one of an item’s costs is zero.

## Compare the versions

| Version | Time | Space, including recursion |
| --- | --- | --- |
| Recursive | O(L+2^k) | O(k) preprocessing + stack |
| Memo | O(L+k*(m+1)*(n+1)) | O(k*(m+1)*(n+1)) |
| Tabulated | O(L+k*(m+1)*(n+1)) | O(k*(m+1)*(n+1)) |
| Optimized | O(L+k*(m+1)*(n+1)) | O(k+(m+1)*(n+1)) |

Unless stated otherwise, n is input length; m/n are the two string or grid dimensions. Other symbols are defined in the problem-specific notes below. Space excludes input; output is called out when it dominates. Big-integer bounds count arithmetic operations/cells; their bit length adds cost.

## Edge cases and implementation notes

L is total characters and k is the number of strings. Precomputed costs consume O(k) in every implementation; the final table uses O(m*n) cells when both budgets are positive.

Use inputs within the [official statement](https://leetcode.com/problems/ones-and-zeroes/) unless an extension is described here. All versions preserve input. String indexing uses bytes for the stated ASCII constraints. The small recursive demo is for learning; check its complexity before trying large inputs.

## Run, trace, then rewrite

From this `solution/` directory:

```sh
go run .
go test ./...
go vet ./...
```

Use `go run .` to include the numbered source files and helpers. Read the [trace](TRACE.md), cover the code, and rebuild each version yourself. When adapting to LeetCode, rename the chosen `solve...` entry point to the required signature and include its helper functions/imports. Do not paste multiple `package main` lines into one file.

The [tests](main_test.go) compare every version with expected answers and check input preservation. `bash verify.sh` from the [DP directory](../../README.md) verifies all 56 modules. Go 1.20 or later is supported; only standard-library packages are used.

**Explain aloud:** Why must both capacity axes move downward? Then state the base case, dependency order, and time/space cost. Record your own attempt in [NOTES.md](../../NOTES.md).
