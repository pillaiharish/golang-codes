# Q25. 518. Coin Change II — simple progression

[Question](../README.md) · [All solutions](../../SOLUTIONS.md) · [Step-by-step trace](TRACE.md) · [Tests](main_test.go)

Count combinations of distinct positive denominations that total the amount; different orders are the same combination.

Read and write one version at a time: **recursion → memoization → tabulation → optimization**. The numbered files are separate implementations. `main.go` only runs the same example through them.

## Understand the state first

| State | Meaning |
| --- | --- |
| What to remember | ways(index,amount): combinations using this coin and later coins |
| Choice / recurrence | Skip this coin, or use it and stay at the same index |
| Base case | Amount 0 gives 1; no remaining coins with positive amount gives 0 |

## Small example

```go
solveRecursive([]int{1,2},3) // 2
```

| After introducing denomination | ways[0..3] |
| --- | --- |
| None | [1,0,0,0] |
| 1 | [1,1,1,1] |
| 2 | [1,1,2,2] |
| Amount 3 | 1+1+1 and 1+2: two combinations |

Use the [execution trace](TRACE.md) to follow this module’s actual demo input through each version. The table above explains the central recurrence.

## 1. Simple recursion

Start with the base case, then write the choices from the state table. Do not add a cache yet. Follow a single branch to its base case before tracing the other branches.

[Open 01-recursion.go](01-recursion.go) · [Trace this version](TRACE.md#recursive)

```go
package main

func solveRecursive(coins []int, amount int) int {
	return recurse(coins, 0, amount)
}

func recurse(coins []int, index, amountLeft int) int {
	if amountLeft == 0 {
		return 1
	}
	if index == len(coins) {
		return 0
	}
	answer := recurse(coins, index+1, amountLeft)
	if coins[index] <= amountLeft {
		answer += recurse(coins, index, amountLeft-coins[index])
	}
	return answer
}
```

**Time:** O(2^(k+A)) upper bound. **Space:** O(k+A) stack.

## 2. Add memoization

Keep the same recursive choices. Before solving a state, check its saved answer; after solving it, store the result. The memo starts at `-1`; valid stored answers here are nonnegative, so zero remains a valid cached answer.

[Open 02-memoization.go](02-memoization.go) · [Trace this version](TRACE.md#memo)

```go
package main

func solveMemo(coins []int, amount int) int {
	memo := make([][]int, len(coins)+1)
	for row := range memo {
		memo[row] = make([]int, amount+1)
		for col := range memo[row] {
			memo[row][col] = -1
		}
	}
	return memoHelper(coins, 0, amount, memo)
}

func memoHelper(coins []int, index, amountLeft int, memo [][]int) int {
	if amountLeft == 0 {
		return 1
	}
	if index == len(coins) {
		return 0
	}
	if memo[index][amountLeft] != -1 {
		return memo[index][amountLeft]
	}
	answer := memoHelper(coins, index+1, amountLeft, memo)
	if coins[index] <= amountLeft {
		answer += memoHelper(coins, index, amountLeft-coins[index], memo)
	}
	memo[index][amountLeft] = answer
	return answer
}
```

**Time:** O(k*A). **Space:** O(k*A+k+A).

## 3. Build a table

Each row depends on the next coin row and its own smaller amounts. The optimized coin-outer loop counts combinations. Replace recursive calls with already-filled entries.

[Open 03-tabulation.go](03-tabulation.go) · [Trace this version](TRACE.md#tabulated)

```go
package main

import "math/big"

func solveTabulated(coins []int, amount int) int {
	k := len(coins)
	dp := make([][]big.Int, k+1)
	for index := range dp {
		dp[index] = make([]big.Int, amount+1)
		dp[index][0].SetInt64(1)
	}
	for index := k - 1; index >= 0; index-- {
		for amountLeft := 1; amountLeft <= amount; amountLeft++ {
			dp[index][amountLeft].Set(&dp[index+1][amountLeft])
			if coins[index] <= amountLeft {
				dp[index][amountLeft].Add(&dp[index][amountLeft], &dp[index][amountLeft-coins[index]])
			}
		}
	}
	return int(dp[0][amount].Int64())
}
```

**Time:** O(k*A) big-integer additions. **Space:** O(k*A) big-integer cells.

## 4. Reduce space or use a simpler alternative

Denominations are distinct and positive. big.Int protects potentially large intermediate table counts even if the final answer fits 32 bits. Use Set/Add rather than copying big.Int values; bit length also contributes to arithmetic/storage cost.

[Open 04-optimized.go](04-optimized.go) · [Trace this version](TRACE.md#optimized)

```go
package main

import "math/big"

func solveOptimized(coins []int, amount int) int {
	dp := make([]big.Int, amount+1)
	dp[0].SetInt64(1)
	for _, coin := range coins {
		for amountLeft := coin; amountLeft <= amount; amountLeft++ {
			dp[amountLeft].Add(&dp[amountLeft], &dp[amountLeft-coin])
		}
	}
	return int(dp[amount].Int64())
}
```

**Time:** O(k*A) big-integer additions. **Space:** O(A) big-integer cells.

## Why the recurrence works

ways(i,a) uses only denominations at or after i. Skip denomination i, or take one copy and stay at i so it may be reused. These branches partition combinations without counting their permutations. The empty remainder has one construction even when no coins remain. A table row depends on the next item row and its own smaller amounts. Compression introduces each denomination once with an ascending amount loop.

## Compare the versions

| Version | Time | Space, including recursion |
| --- | --- | --- |
| Recursive | O(2^(k+A)) upper bound | O(k+A) stack |
| Memo | O(k*A) | O(k*A+k+A) |
| Tabulated | O(k*A) big-integer additions | O(k*A) big-integer cells |
| Optimized | O(k*A) big-integer additions | O(A) big-integer cells |

Unless stated otherwise, n is input length; m/n are the two string or grid dimensions. Other symbols are defined in the problem-specific notes below. Space excludes input; output is called out when it dominates. Big-integer bounds count arithmetic operations/cells; their bit length adds cost.

## Edge cases and implementation notes

Denominations are distinct and positive. big.Int protects potentially large intermediate table counts even if the final answer fits 32 bits. Use Set/Add rather than copying big.Int values; bit length also contributes to arithmetic/storage cost.

Use inputs within the [official statement](https://leetcode.com/problems/coin-change-ii/) unless an extension is described here. All versions preserve input. String indexing uses bytes for the stated ASCII constraints. The small recursive demo is for learning; check its complexity before trying large inputs.

Some intermediate counts can exceed the final answer’s bound. The relevant versions use `math/big` to keep those additions exact; the final result is converted to `int` under the statement’s answer bound. This numeric detail does not change the recurrence.

## Run, trace, then rewrite

From this `solution/` directory:

```sh
go run .
go test ./...
go vet ./...
```

Use `go run .` to include the numbered source files and helpers. Read the [trace](TRACE.md), cover the code, and rebuild each version yourself. When adapting to LeetCode, rename the chosen `solve...` entry point to the required signature and include its helper functions/imports. Do not paste multiple `package main` lines into one file.

The [tests](main_test.go) compare every version with expected answers and check input preservation. `bash verify.sh` from the [DP directory](../../README.md) verifies all 56 modules. Go 1.20 or later is supported; only standard-library packages are used.

**Explain aloud:** Why should 1+2 and 2+1 be counted only once? Then state the base case, dependency order, and time/space cost. Record your own attempt in [NOTES.md](../../NOTES.md).
