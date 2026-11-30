# Q50. 188. Best Time to Buy and Sell Stock IV — simple progression

[Question](../README.md) · [All solutions](../../SOLUTIONS.md) · [Step-by-step trace](TRACE.md) · [Tests](main_test.go)

Maximize profit using at most k buy/sell transactions.

Read and write one version at a time: **recursion → memoization → tabulation → optimization**. The numbered files are separate implementations. `main.go` only runs the same example through them.

## Understand the state first

| State | Meaning |
| --- | --- |
| What to remember | best(day,action): maximum profit with this next buy/sell action |
| Choice / recurrence | Even action buys, odd action sells; either take the action or skip today |
| Base case | No days or no actions left gives 0 |

## Small example

```go
solveRecursive(1,[]int{1,4,2,7}) // 6
```

| Transaction cap for [1,4,2,7] | Best trades | Profit |
| --- | --- | --- |
| 0 | None | 0 |
| 1 | Buy 1, sell 7 | 6 |
| 2 | 1→4 and 2→7 | 8 |

Use the [execution trace](TRACE.md) to follow this module’s actual demo input through each version. The table above explains the central recurrence.

## 1. Simple recursion

Start with the base case, then write the choices from the state table. Do not add a cache yet. Follow a single branch to its base case before tracing the other branches.

[Open 01-recursion.go](01-recursion.go) · [Trace this version](TRACE.md#recursive)

```go
package main

func solveRecursive(k int, prices []int) int {
	limit := 2 * minInt(k, len(prices)/2)
	return tradeRecursive(prices, 0, 0, limit)
}

// Actions alternate: buy, sell, buy, sell. A sale completes a transaction.
func tradeRecursive(prices []int, day, action, limit int) int {
	if day == len(prices) || action == limit {
		return 0
	}
	skip := tradeRecursive(prices, day+1, action, limit)
	var take int
	if action%2 == 0 {
		take = -prices[day] + tradeRecursive(prices, day+1, action+1, limit)
	} else {
		take = prices[day] + tradeRecursive(prices, day+1, action+1, limit)
	}
	answer := maxInt(skip, take)
	return answer
}
```

**Time:** O(2^n) upper bound. **Space:** O(n) stack.

## 2. Add memoization

Keep the same recursive choices. Before solving a state, check its saved answer; after solving it, store the result. The memo starts at `-1`; valid stored answers here are nonnegative, so zero remains a valid cached answer.

[Open 02-memoization.go](02-memoization.go) · [Trace this version](TRACE.md#memo)

```go
package main

func solveMemo(k int, prices []int) int {
	limit := 2 * minInt(k, len(prices)/2)
	memo := make([][]int, len(prices))
	for day := range memo {
		memo[day] = make([]int, limit)
		for action := range memo[day] {
			memo[day][action] = -1
		}
	}
	return tradeMemo(prices, 0, 0, limit, memo)
}

// Actions alternate: buy, sell, buy, sell. A sale completes a transaction.
func tradeMemo(prices []int, day, action, limit int, memo [][]int) int {
	if day == len(prices) || action == limit {
		return 0
	}
	if memo[day][action] != -1 {
		return memo[day][action]
	}
	skip := tradeMemo(prices, day+1, action, limit, memo)
	var take int
	if action%2 == 0 {
		take = -prices[day] + tradeMemo(prices, day+1, action+1, limit, memo)
	} else {
		take = prices[day] + tradeMemo(prices, day+1, action+1, limit, memo)
	}
	answer := maxInt(skip, take)
	memo[day][action] = answer
	return answer
}
```

**Time:** O(n*K). **Space:** O(n*K+n).

## 3. Build a table

Fill days backward over 4 actions for two transactions, or 2*K actions for K transactions. Each transition reads the next day. Replace recursive calls with already-filled entries.

[Open 03-tabulation.go](03-tabulation.go) · [Trace this version](TRACE.md#tabulated)

```go
package main

func solveTabulated(k int, prices []int) int {
	limit := 2 * minInt(k, len(prices)/2)
	dp := make([][]int, len(prices)+1)
	for day := range dp {
		dp[day] = make([]int, limit+1)
	}
	for day := len(prices) - 1; day >= 0; day-- {
		for action := limit - 1; action >= 0; action-- {
			skip := dp[day+1][action]
			var take int
			if action%2 == 0 {
				take = -prices[day] + dp[day+1][action+1]
			} else {
				take = prices[day] + dp[day+1][action+1]
			}
			dp[day][action] = maxInt(skip, take)
		}
	}
	return dp[0][0]
}
```

**Time:** O(n*K). **Space:** O(n*K).

## 4. Reduce space or use a simpler alternative

K=min(k,floor(n/2)). Empty input and k=0 return zero. At most floor(n/2) profitable completed transactions are needed, so a larger cap permits the unlimited-trading sum of positive adjacent differences. The source caps the state dimension before allocation.

[Open 04-optimized.go](04-optimized.go) · [Trace this version](TRACE.md#optimized)

```go
package main

func solveOptimized(k int, prices []int) int {
	if k >= len(prices)/2 {
		profit := 0
		for day := 1; day < len(prices); day++ {
			profit += maxInt(0, prices[day]-prices[day-1])
		}
		return profit
	}
	limit := 2 * minInt(k, len(prices)/2)
	next := make([]int, limit+1)
	for day := len(prices) - 1; day >= 0; day-- {
		current := make([]int, limit+1)
		for action := limit - 1; action >= 0; action-- {
			skip := next[action]
			var take int
			if action%2 == 0 {
				take = -prices[day] + next[action+1]
			} else {
				take = prices[day] + next[action+1]
			}
			current[action] = maxInt(skip, take)
		}
		next = current
	}
	return next[0]
}
```

**Time:** O(n*K), or O(n) when uncapped. **Space:** O(K), or O(1) when uncapped.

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

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}
```

## Why the recurrence works

best(day,action): maximum profit with this next buy/sell action. Even action buys, odd action sells; either take the action or skip today Fill days backward over 4 actions for two transactions, or 2*K actions for K transactions. Each transition reads the next day. At the end we allow no further action and return 0. With nonnegative prices, an unfinished purchase cannot improve the answer starting without stock, so this terminal rule is safe for the maximum-profit result. The code does not reconstruct a trading schedule.

## Compare the versions

| Version | Time | Space, including recursion |
| --- | --- | --- |
| Recursive | O(2^n) upper bound | O(n) stack |
| Memo | O(n*K) | O(n*K+n) |
| Tabulated | O(n*K) | O(n*K) |
| Optimized | O(n*K), or O(n) when uncapped | O(K), or O(1) when uncapped |

Unless stated otherwise, n is input length; m/n are the two string or grid dimensions. Other symbols are defined in the problem-specific notes below. Space excludes input; output is called out when it dominates. Big-integer bounds count arithmetic operations/cells; their bit length adds cost.

## Edge cases and implementation notes

K=min(k,floor(n/2)). Empty input and k=0 return zero. At most floor(n/2) profitable completed transactions are needed, so a larger cap permits the unlimited-trading sum of positive adjacent differences. The source caps the state dimension before allocation.

Use inputs within the [official statement](https://leetcode.com/problems/best-time-to-buy-and-sell-stock-iv/) unless an extension is described here. All versions preserve input. String indexing uses bytes for the stated ASCII constraints. The small recursive demo is for learning; check its complexity before trying large inputs.

## Run, trace, then rewrite

From this `solution/` directory:

```sh
go run .
go test ./...
go vet ./...
```

Use `go run .` to include the numbered source files and helpers. Read the [trace](TRACE.md), cover the code, and rebuild each version yourself. When adapting to LeetCode, rename the chosen `solve...` entry point to the required signature and include its helper functions/imports. Do not paste multiple `package main` lines into one file.

The [tests](main_test.go) compare every version with expected answers and check input preservation. `bash verify.sh` from the [DP directory](../../README.md) verifies all 56 modules. Go 1.20 or later is supported; only standard-library packages are used.

**Explain aloud:** When is k large enough to become the unlimited-transactions case? Then state the base case, dependency order, and time/space cost. Record your own attempt in [NOTES.md](../../NOTES.md).
