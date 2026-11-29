# Q24. 322. Coin Change — worked solution

[Question](../README.md) · [DP index](../../README.md) · [All solutions](../../SOLUTIONS.md) · [Go source](main.go) · [Tests](main_test.go) · [Revision notes](../../NOTES.md)

## Problem and input contract

Using positive coin denominations any number of times, find the minimum coin count for an amount or return -1.

[Official statement and constraints](https://leetcode.com/problems/coin-change/). The reference API uses `(coins []int, amount int) → int`. Unless an extension is explicitly described below, use inputs within the statement’s constraints. All variants preserve their input.

## State, recurrence and correctness

best(a) tries each possible final coin. Positive denominations make every predecessor smaller, so recursion terminates and ascending amounts form a valid table order. Zero needs no coins. Use amount+1 for unreachable states: any reachable amount needs at most amount positive-valued coins. Never add one to an unreachable predecessor. Choosing the largest coin greedily fails for [1,3,4] and amount 6.

**Recurrence to connect with the exercise:** dp[0]=0; minimize dp[a-c]+1 over usable coins whose predecessor is reachable.

## From recursion to tabulation

The [source](main.go) exposes separate entry points so you can compare approaches directly:

- `solveRecursive` runs the uncached recurrence on small inputs.
- `solveMemo` runs that recurrence with a cache local to one call. A comma-ok lookup distinguishes zero/false answers from missing states.
- `solveTabulated` fills the dependencies explicitly without recursion.

The recursive and memoized entry points share the same recurrence helper with a `cached` flag. When false, the map stays nil and no writes occur; when true, answers are saved. Sharing the recurrence makes the effect of caching visible without duplicating the algorithm. Recursion is a learning baseline and can be too slow or too deep for large inputs.

## Dry run

| Amount | Best count for coins [1,3,4] |
| --- | --- |
| 0 | 0 |
| 1,2,3,4 | 1,2,1,1 |
| 5 | 2 |
| 6 | min(best[5],best[3],best[2])+1 = 2 |

## Complexity by implementation

| Entry point | Time | Additional storage, including recursion |
| --- | --- | --- |
| `solveRecursive` | O(k^A) for k>=2; O(A) for one coin | O(A) stack |
| `solveMemo` | O(k*A) | O(A) |
| `solveTabulated` | O(k*A) | O(A) |

Where not defined otherwise, n is input length; m and n are the two string/grid dimensions, r is the number of triangle rows, and k is the number of choices/items. Bounds are worst-case unless stated. Returned output is listed explicitly where it dominates storage; input storage is excluded. Map operations assume expected constant time, with string hashing called out when it matters.

## Optimization, edge cases and Go details

A is amount and k is the denomination count. The one-dimensional table is already compressed relative to item-by-amount knapsack; arbitrary coin offsets prevent a fixed-size rolling window. Coins must be positive.

The [table-driven tests](main_test.go) run every included approach against expected answers and check that inputs are unchanged. They cover the representative and boundary cases listed in the test fixtures. Extra tests, where present, target an algorithm-specific invariant or a larger case without invoking the expensive recursive baseline.

## Run and experiment

From this `solution/` directory:

```sh
go run .
go test ./...
go vet ./...
```

`main` prints each included variant’s result for the same small example. For all 56 modules, run `bash verify.sh` from the [DP track directory](../../README.md). Only the standard library is used; there are no third-party dependencies.

## Interview follow-ups

- How do you represent unreachable amounts without unsafe arithmetic?
- Explain why each base case has its chosen value rather than the default zero value.
- Point to the exact code that enforces evaluation order or prevents invalid choices.
- Change one input constraint and explain which part of the state or numeric representation must change.
- Rebuild the solution without opening this page, then record the attempt in [NOTES.md](../../NOTES.md).

Reference code is available for comparison; it does not mark the exercise mastered.
