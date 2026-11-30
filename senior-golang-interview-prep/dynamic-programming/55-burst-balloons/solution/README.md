# Q55. 312. Burst Balloons — simple progression

[Question](../README.md) · [All solutions](../../SOLUTIONS.md) · [Step-by-step trace](TRACE.md) · [Tests](main_test.go)

Burst balloons in some order to maximize products of each balloon with its current neighbors; virtual outside neighbors are 1.

Read and write one version at a time: **recursion → memoization → tabulation → optimization**. The numbered files are separate implementations. `main.go` only runs the same example through them.

## Understand the state first

| State | Meaning |
| --- | --- |
| What to remember | best(left,right): coins inside two still-unburst boundaries |
| Choice / recurrence | Choose last balloon mid: left interval + right interval + boundary product |
| Base case | No balloon between the boundaries gives 0 |

## Small example

```go
solveRecursive([]int{2,3}) // 9
```

| Last balloon for [2,3], padded [1,2,3,1] | Earlier reward | Final reward | Total |
| --- | --- | --- | --- |
| 2 | Burst 3 between 2 and 1: 6 | 1*2*1=2 | 8 |
| 3 | Burst 2 between 1 and 3: 6 | 1*3*1=3 | 9 |

Use the [execution trace](TRACE.md) to follow this module’s actual demo input through each version. The table above explains the central recurrence.

## 1. Simple recursion

Start with the base case, then write the choices from the state table. Do not add a cache yet. Follow a single branch to its base case before tracing the other branches.

[Open 01-recursion.go](01-recursion.go) · [Trace this version](TRACE.md#recursive)

```go
package main

func solveRecursive(nums []int) int {
	balloons := padded(nums)
	return recurse(balloons, 0, len(balloons)-1)
}

func recurse(balloons []int, left, right int) int {
	if right-left < 2 {
		return 0
	}
	best := 0
	for last := left + 1; last < right; last++ {
		best = maxInt(best, recurse(balloons, left, last)+balloons[left]*balloons[last]*balloons[right]+recurse(balloons, last, right))
	}
	return best
}
```

**Time:** O(3^n) for this interval recursion. **Space:** O(n) stack and padded input.

## 2. Add memoization

Keep the same recursive choices. Before solving a state, check its saved answer; after solving it, store the result. The memo starts at `-1`; valid stored answers here are nonnegative, so zero remains a valid cached answer.

[Open 02-memoization.go](02-memoization.go) · [Trace this version](TRACE.md#memo)

```go
package main

func solveMemo(nums []int) int {
	balloons := padded(nums)
	memo := make([][]int, len(balloons))
	for row := range memo {
		memo[row] = make([]int, len(balloons))
		for col := range memo[row] {
			memo[row][col] = -1
		}
	}
	return memoHelper(balloons, 0, len(balloons)-1, memo)
}

func memoHelper(balloons []int, left, right int, memo [][]int) int {
	if right-left < 2 {
		return 0
	}
	if memo[left][right] != -1 {
		return memo[left][right]
	}
	best := 0
	for last := left + 1; last < right; last++ {
		best = maxInt(best, memoHelper(balloons, left, last, memo)+balloons[left]*balloons[last]*balloons[right]+memoHelper(balloons, last, right, memo))
	}
	memo[left][right] = best
	return best
}
```

**Time:** O(n^3). **Space:** O(n^2) cache + O(n) stack.

## 3. Build a table

Pad with 1 at both ends. Fill increasing interval gaps so both smaller intervals are ready. Replace recursive calls with already-filled entries.

[Open 03-tabulation.go](03-tabulation.go) · [Trace this version](TRACE.md#tabulated)

```go
package main

func solveTabulated(nums []int) int {
	balloons := padded(nums)
	n := len(balloons)
	dp := make([][]int, n)
	for index := range dp {
		dp[index] = make([]int, n)
	}
	for gap := 2; gap < n; gap++ {
		for left := 0; left+gap < n; left++ {
			right := left + gap
			for last := left + 1; last < right; last++ {
				dp[left][right] = maxInt(dp[left][right], dp[left][last]+balloons[left]*balloons[last]*balloons[right]+dp[last][right])
			}
		}
	}
	return dp[0][n-1]
}
```

**Time:** O(n^3). **Space:** O(n^2).

## 4. Check whether space can be reduced

The uncached baseline uses the same last-choice recurrence rather than physically deleting balloons. No rolling-row reduction is applied: a split can refer to many earlier interval lengths and boundaries. The official bounded nonnegative values keep products and totals within int.

## Small helpers used above

These are plain helpers for comparison or problem-specific preparation. Recursive and memoized versions have their own recurrence functions.

[helpers.go](helpers.go)

```go
package main

func padded(nums []int) []int {
	balloons := make([]int, len(nums)+2)
	balloons[0], balloons[len(balloons)-1] = 1, 1
	copy(balloons[1:], nums)
	return balloons
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
```

## Why the recurrence works

Use open interval boundaries l and r that remain unburst until the interval is cleared. Choose k as the last balloon burst inside. At that moment its neighbors must be a[l] and a[r], so its reward is fixed and the left/right intervals are independent. Every complete order has exactly one last balloon, so maximizing over k covers every order. Virtual boundary values of 1 handle edges uniformly. Empty open intervals score zero; shorter gaps must be computed first.

## Compare the versions

| Version | Time | Space, including recursion |
| --- | --- | --- |
| Recursive | O(3^n) for this interval recursion | O(n) stack and padded input |
| Memo | O(n^3) | O(n^2) cache + O(n) stack |
| Tabulated | O(n^3) | O(n^2) |

Unless stated otherwise, n is input length; m/n are the two string or grid dimensions. Other symbols are defined in the problem-specific notes below. Space excludes input; output is called out when it dominates. Big-integer bounds count arithmetic operations/cells; their bit length adds cost.

## Input and numeric assumptions

Use inputs within the [official statement](https://leetcode.com/problems/burst-balloons/) unless an extension is described here. All versions preserve input. String indexing uses bytes for the stated ASCII constraints. The small recursive demo is for learning; check its complexity before trying large inputs.

## Run, trace, then rewrite

From this `solution/` directory:

```sh
go run .
go test ./...
go vet ./...
```

Use `go run .` to include the numbered source files and helpers. Read the [trace](TRACE.md), cover the code, and rebuild each version yourself. When adapting to LeetCode, rename the chosen `solve...` entry point to the required signature and include its helper functions/imports. Do not paste multiple `package main` lines into one file.

The [tests](main_test.go) compare every version with expected answers and check input preservation. `bash verify.sh` from the [DP directory](../../README.md) verifies all 56 modules. Go 1.20 or later is supported; only standard-library packages are used.

**Explain aloud:** Why does choosing the last balloon in an interval fix its two neighbors? Then state the base case, dependency order, and time/space cost. Record your own attempt in [NOTES.md](../../NOTES.md).
