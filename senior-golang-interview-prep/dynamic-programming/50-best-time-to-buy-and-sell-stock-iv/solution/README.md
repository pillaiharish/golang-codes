# Q50. 188. Best Time to Buy and Sell Stock IV — worked solution

[Question](../README.md) · [DP index](../../README.md) · [All solutions](../../SOLUTIONS.md) · [Go source](main.go) · [Tests](main_test.go) · [Revision notes](../../NOTES.md)

## Problem and input contract

Maximize profit using at most k buy/sell transactions.

[Official statement and constraints](https://leetcode.com/problems/best-time-to-buy-and-sell-stock-iv/). The reference API uses `(k int, prices []int) → int`. Unless an extension is explicitly described below, use inputs within the statement’s constraints. All variants preserve their input.

## State, recurrence and correctness

The DP state (day,left,holding) stores the best additional net profit from this day, with left completed sales still permitted and either zero or one share held. Rest advances a day. Buying pays the price and keeps left; selling earns the price and decrements left. The initial state is (0,cap,0). A terminal nonholding state earns zero, while terminal holding is invalid because a completed strategy must liquidate the share. The negative sentinel is below any valid profit under the official price bounds; the buy transition explicitly skips invalid successors.

**Recurrence to connect with the exercise:** Extend the holding/cash state over completed-sale counts; handle k=0 and empty prices, and use the unlimited case when k>=len(prices)/2.

## From recursion to tabulation

The [source](main.go) exposes separate entry points so you can compare approaches directly:

- `solveRecursive` runs the uncached recurrence on small inputs.
- `solveMemo` runs that recurrence with a cache local to one call. A comma-ok lookup distinguishes zero/false answers from missing states.
- `solveTabulated` fills the dependencies explicitly without recursion.
- `solveOptimized` applies the storage reduction or proven alternative described below.

The recursive and memoized entry points share the same recurrence helper with a `cached` flag. When false, the map stays nil and no writes occur; when true, answers are saved. Sharing the recurrence makes the effect of caching visible without duplicating the algorithm. Recursion is a learning baseline and can be too slow or too deep for large inputs.

## Dry run

| Transaction cap for [1,4,2,7] | Best trades | Profit |
| --- | --- | --- |
| 0 | None | 0 |
| 1 | Buy 1, sell 7 | 6 |
| 2 | 1→4 and 2→7 | 8 |

## Complexity by implementation

| Entry point | Time | Additional storage, including recursion |
| --- | --- | --- |
| `solveRecursive` | O(2^n) upper bound | O(n) stack |
| `solveMemo` | O(n*K) | O(n*K+n) |
| `solveTabulated` | O(n*K) | O(n*K) |
| `solveOptimized` | O(n*K), or O(n) when uncapped | O(K), or O(1) when uncapped |

Where not defined otherwise, n is input length; m and n are the two string/grid dimensions, r is the number of triangle rows, and k is the number of choices/items. Bounds are worst-case unless stated. Returned output is listed explicitly where it dominates storage; input storage is excluded. Map operations assume expected constant time, with string hashing called out when it matters.

## Optimization, edge cases and Go details

K=min(k,floor(n/2)). Empty input and k=0 return zero. At most floor(n/2) profitable completed transactions are needed, so a larger cap permits the unlimited-trading sum of positive adjacent differences. The source caps the state dimension before allocation.

The [table-driven tests](main_test.go) run every included approach against expected answers and check that inputs are unchanged. They cover the representative and boundary cases listed in the test fixtures. Extra tests, where present, target an algorithm-specific invariant or a larger case without invoking the expensive recursive baseline.

Additional [exhaustive small-input checks](properties_test.go) compare the implementations with an independent oracle.

## Run and experiment

From this `solution/` directory:

```sh
go run .
go test ./...
go vet ./...
```

`main` prints each included variant’s result for the same small example. For all 56 modules, run `bash verify.sh` from the [DP track directory](../../README.md). Only the standard library is used; there are no third-party dependencies.

## Interview follow-ups

- When is k large enough to become the unlimited-transactions case?
- Explain why each base case has its chosen value rather than the default zero value.
- Point to the exact code that enforces evaluation order or prevents invalid choices.
- Change one input constraint and explain which part of the state or numeric representation must change.
- Rebuild the solution without opening this page, then record the attempt in [NOTES.md](../../NOTES.md).

Reference code is available for comparison; it does not mark the exercise mastered.
