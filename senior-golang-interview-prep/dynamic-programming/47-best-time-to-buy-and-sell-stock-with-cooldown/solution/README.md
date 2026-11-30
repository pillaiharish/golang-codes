# Q47. 309. Best Time to Buy and Sell Stock with Cooldown — simple progression

[Question](../README.md) · [All solutions](../../SOLUTIONS.md) · [Step-by-step trace](TRACE.md) · [Tests](main_test.go)

Maximize profit with unlimited transactions but forbid buying on the day after a sale.

Read and write one version at a time: **recursion → memoization → tabulation → optimization**. The numbered files are separate implementations. `main.go` only runs the same example through them.

## Understand the state first

| State | Meaning |
| --- | --- |
| What to remember | best(day,holding): maximum additional profit from here |
| Choice / recurrence | Not holding: max(skip,buy); holding: max(skip,sell). Selling jumps two days to enforce the cooldown. |
| Base case | No days left gives 0; skipping is always allowed |

## Small example

```go
solveRecursive([]int{1,2,3,0,2}) // 3
```

| Day / price | Optimal action for [1,2,3,0,2] | Realized cash flow |
| --- | --- | --- |
| 0 / 1 | Buy | -1 |
| 1 / 2 | Sell | +2 |
| 2 / 3 | Cooldown | 0 |
| 3 / 0 | Buy | 0 |
| 4 / 2 | Sell | +2 |
| Total | Valid strategy | 3 |

Use the [execution trace](TRACE.md) to follow this module’s actual demo input through each version. The table above explains the central recurrence.

## 1. Simple recursion

Start with the base case, then write the choices from the state table. Do not add a cache yet. Follow a single branch to its base case before tracing the other branches.

[Open 01-recursion.go](01-recursion.go) · [Trace this version](TRACE.md#recursive)

```go
package main

// holding=0 means no share; holding=1 means one share.
func solveRecursive(prices []int) int {
	return tradeRecursive(prices, 0, 0)
}

func tradeRecursive(prices []int, day, holding int) int {
	if day >= len(prices) {
		return 0
	}
	skip := tradeRecursive(prices, day+1, holding)
	var take int
	if holding == 0 {
		// Buy today, then decide what to do tomorrow.
		take = -prices[day] + tradeRecursive(prices, day+1, 1)
	} else {
		// Sell today; buying tomorrow is forbidden.
		take = prices[day] + tradeRecursive(prices, day+2, 0)
	}
	answer := maxInt(skip, take)
	return answer
}
```

**Time:** O(2^n). **Space:** O(n) stack.

## 2. Add memoization

Keep the same recursive choices. Before solving a state, check its saved answer; after solving it, store the result. The memo starts at `-1`; valid stored answers here are nonnegative, so zero remains a valid cached answer.

[Open 02-memoization.go](02-memoization.go) · [Trace this version](TRACE.md#memo)

```go
package main

// holding=0 means no share; holding=1 means one share.
func solveMemo(prices []int) int {
	memo := make([][2]int, len(prices))
	for day := range memo {
		memo[day] = [2]int{-1, -1}
	}
	return tradeMemo(prices, 0, 0, memo)
}

func tradeMemo(prices []int, day, holding int, memo [][2]int) int {
	if day >= len(prices) {
		return 0
	}
	if memo[day][holding] != -1 {
		return memo[day][holding]
	}
	skip := tradeMemo(prices, day+1, holding, memo)
	var take int
	if holding == 0 {
		// Buy today, then decide what to do tomorrow.
		take = -prices[day] + tradeMemo(prices, day+1, 1, memo)
	} else {
		// Sell today; buying tomorrow is forbidden.
		take = prices[day] + tradeMemo(prices, day+2, 0, memo)
	}
	answer := maxInt(skip, take)
	memo[day][holding] = answer
	return answer
}
```

**Time:** O(n). **Space:** O(n).

## 3. Build a table

Fill days backward with two states: 0 means not holding, 1 means holding. Selling jumps two days to enforce the cooldown. Replace recursive calls with already-filled entries.

[Open 03-tabulation.go](03-tabulation.go) · [Trace this version](TRACE.md#tabulated)

```go
package main

func solveTabulated(prices []int) int {
	dp := make([][2]int, len(prices)+2)
	// dp[day][0]: best profit when free to buy; dp[day][1]: when holding.
	for day := len(prices) - 1; day >= 0; day-- {
		skipBuy := dp[day+1][0]
		buy := -prices[day] + dp[day+1][1]
		dp[day][0] = maxInt(skipBuy, buy)
		skipSell := dp[day+1][1]
		sell := prices[day] + dp[day+2][0]
		dp[day][1] = maxInt(skipSell, sell)
	}
	return dp[0][0]
}
```

**Time:** O(n). **Space:** O(n).

## 4. Reduce space or use a simpler alternative

Keep nextCash, nextHold, and cashAfterCooldown. Selling uses cashAfterCooldown; buying and skipping use the next-day states. Shift only after computing both current states.

[Open 04-optimized.go](04-optimized.go) · [Trace this version](TRACE.md#optimized)

```go
package main

func solveOptimized(prices []int) int {
	nextCash, nextHold := 0, 0
	cashAfterCooldown := 0
	for day := len(prices) - 1; day >= 0; day-- {
		buy := -prices[day] + nextHold
		currentCash := maxInt(nextCash, buy)
		sell := prices[day] + cashAfterCooldown
		currentHold := maxInt(nextHold, sell)
		cashAfterCooldown = nextCash
		nextCash = currentCash
		nextHold = currentHold
	}
	return nextCash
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

best(day,holding): maximum additional profit from here. Not holding: max(skip,buy); holding: max(skip,sell). Selling jumps two days to enforce the cooldown. Fill days backward with two states: 0 means not holding, 1 means holding. Selling jumps two days to enforce the cooldown. At the end we allow no further action and return 0. With nonnegative prices, an unfinished purchase cannot improve the answer starting without stock, so this terminal rule is safe for the maximum-profit result. The code does not reconstruct a trading schedule.

## Compare the versions

| Version | Time | Space, including recursion |
| --- | --- | --- |
| Recursive | O(2^n) | O(n) stack |
| Memo | O(n) | O(n) |
| Tabulated | O(n) | O(n) |
| Optimized | O(n) | O(1) |

Unless stated otherwise, n is input length; m/n are the two string or grid dimensions. Other symbols are defined in the problem-specific notes below. Space excludes input; output is called out when it dominates. Big-integer bounds count arithmetic operations/cells; their bit length adds cost.

## Edge cases and implementation notes

Keep nextCash, nextHold, and cashAfterCooldown. Selling uses cashAfterCooldown; buying and skipping use the next-day states. Shift only after computing both current states.

Use inputs within the [official statement](https://leetcode.com/problems/best-time-to-buy-and-sell-stock-with-cooldown/) unless an extension is described here. All versions preserve input. String indexing uses bytes for the stated ASCII constraints. The small recursive demo is for learning; check its complexity before trying large inputs.

## Run, trace, then rewrite

From this `solution/` directory:

```sh
go run .
go test ./...
go vet ./...
```

Use `go run .` to include the numbered source files and helpers. Read the [trace](TRACE.md), cover the code, and rebuild each version yourself. When adapting to LeetCode, rename the chosen `solve...` entry point to the required signature and include its helper functions/imports. Do not paste multiple `package main` lines into one file.

The [tests](main_test.go) compare every version with expected answers and check input preservation. `bash verify.sh` from the [DP directory](../../README.md) verifies all 56 modules. Go 1.20 or later is supported; only standard-library packages are used.

**Explain aloud:** Which previous state is allowed to buy today? Then state the base case, dependency order, and time/space cost. Record your own attempt in [NOTES.md](../../NOTES.md).
