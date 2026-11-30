# Q24. 322. Coin Change — simple progression

[Question](../README.md) · [All solutions](../../SOLUTIONS.md) · [Step-by-step trace](TRACE.md) · [Tests](main_test.go)

Using positive coin denominations any number of times, find the minimum coin count for an amount or return -1.

Read and write one version at a time: **recursion → memoization → tabulation → optimization**. The numbered files are separate implementations. `main.go` only runs the same example through them.

## Understand the state first

| State | Meaning |
| --- | --- |
| What to remember | best(amount): fewest coins for this remaining amount |
| Choice / recurrence | Try each final coin and add 1 to a reachable smaller answer |
| Base case | Amount 0 needs 0 coins; amount+1 marks unreachable |

## Small example

```go
solveRecursive([]int{1,3,4},6) // 2
```

| Amount | Best count for coins [1,3,4] |
| --- | --- |
| 0 | 0 |
| 1,2,3,4 | 1,2,1,1 |
| 5 | 2 |
| 6 | min(best[5],best[3],best[2])+1 = 2 |

Use the [execution trace](TRACE.md) to follow this module’s actual demo input through each version. The table above explains the central recurrence.

## 1. Simple recursion

Start with the base case, then write the choices from the state table. Do not add a cache yet. Follow a single branch to its base case before tracing the other branches.

[Open 01-recursion.go](01-recursion.go) · [Trace this version](TRACE.md#recursive)

```go
package main

func solveRecursive(coins []int, amount int) int {
	inf := amount + 1
	answer := recurse(coins, inf, amount)
	if answer == inf {
		return -1
	}
	return answer
}

func recurse(coins []int, inf int, amountLeft int) int {
	if amountLeft == 0 {
		return 0
	}
	best := inf
	for _, coin := range coins {
		if coin <= amountLeft {
			previous := recurse(coins, inf, amountLeft-coin)
			if previous != inf {
				best = minInt(best, previous+1)
			}
		}
	}
	return best
}
```

**Time:** O(k^A) for k>=2; O(A) for one coin. **Space:** O(A) stack.

## 2. Add memoization

Keep the same recursive choices. Before solving a state, check its saved answer; after solving it, store the result. The memo starts at `-1`; valid stored answers here are nonnegative, so zero remains a valid cached answer.

[Open 02-memoization.go](02-memoization.go) · [Trace this version](TRACE.md#memo)

```go
package main

func solveMemo(coins []int, amount int) int {
	inf := amount + 1
	memo := make([]int, amount+1)
	for position := range memo {
		memo[position] = -1
	}
	answer := memoHelper(coins, inf, amount, memo)
	if answer == inf {
		return -1
	}
	return answer
}

func memoHelper(coins []int, inf int, amountLeft int, memo []int) int {
	if amountLeft == 0 {
		return 0
	}
	if memo[amountLeft] != -1 {
		return memo[amountLeft]
	}
	best := inf
	for _, coin := range coins {
		if coin <= amountLeft {
			previous := memoHelper(coins, inf, amountLeft-coin, memo)
			if previous != inf {
				best = minInt(best, previous+1)
			}
		}
	}
	memo[amountLeft] = best
	return best
}
```

**Time:** O(k*A). **Space:** O(A).

## 3. Build a table

Fill amounts upward. Do not add to the unreachable marker; return -1 when the target stays unreachable. Replace recursive calls with already-filled entries.

[Open 03-tabulation.go](03-tabulation.go) · [Trace this version](TRACE.md#tabulated)

```go
package main

func solveTabulated(coins []int, amount int) int {
	inf := amount + 1
	dp := make([]int, amount+1)
	for amountLeft := 1; amountLeft <= amount; amountLeft++ {
		dp[amountLeft] = inf
		for _, coin := range coins {
			if coin <= amountLeft && dp[amountLeft-coin] != inf {
				dp[amountLeft] = minInt(dp[amountLeft], dp[amountLeft-coin]+1)
			}
		}
	}
	if dp[amount] == inf {
		return -1
	}
	return dp[amount]
}
```

**Time:** O(k*A). **Space:** O(A).

## 4. Check whether space can be reduced

A is amount and k is the denomination count. The one-dimensional table is already compressed relative to item-by-amount knapsack; arbitrary coin offsets prevent a fixed-size rolling window. Coins must be positive.

## Small helpers used above

These are plain helpers for comparison or problem-specific preparation. Recursive and memoized versions have their own recurrence functions.

[helpers.go](helpers.go)

```go
package main

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}
```

## Why the recurrence works

best(a) tries each possible final coin. Positive denominations make every predecessor smaller, so recursion terminates and ascending amounts form a valid table order. Zero needs no coins. Use amount+1 for unreachable states: any reachable amount needs at most amount positive-valued coins. Never add one to an unreachable predecessor. Choosing the largest coin greedily fails for [1,3,4] and amount 6.

## Compare the versions

| Version | Time | Space, including recursion |
| --- | --- | --- |
| Recursive | O(k^A) for k>=2; O(A) for one coin | O(A) stack |
| Memo | O(k*A) | O(A) |
| Tabulated | O(k*A) | O(A) |

Unless stated otherwise, n is input length; m/n are the two string or grid dimensions. Other symbols are defined in the problem-specific notes below. Space excludes input; output is called out when it dominates. Big-integer bounds count arithmetic operations/cells; their bit length adds cost.

## Input and numeric assumptions

Use inputs within the [official statement](https://leetcode.com/problems/coin-change/) unless an extension is described here. All versions preserve input. String indexing uses bytes for the stated ASCII constraints. The small recursive demo is for learning; check its complexity before trying large inputs.

## Run, trace, then rewrite

From this `solution/` directory:

```sh
go run .
go test ./...
go vet ./...
```

Use `go run .` to include the numbered source files and helpers. Read the [trace](TRACE.md), cover the code, and rebuild each version yourself. When adapting to LeetCode, rename the chosen `solve...` entry point to the required signature and include its helper functions/imports. Do not paste multiple `package main` lines into one file.

The [tests](main_test.go) compare every version with expected answers and check input preservation. `bash verify.sh` from the [DP directory](../../README.md) verifies all 56 modules. Go 1.20 or later is supported; only standard-library packages are used.

**Explain aloud:** How do you represent unreachable amounts without unsafe arithmetic? Then state the base case, dependency order, and time/space cost. Record your own attempt in [NOTES.md](../../NOTES.md).
