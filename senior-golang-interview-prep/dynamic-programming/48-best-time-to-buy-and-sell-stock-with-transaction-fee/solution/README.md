# Q48. 714. Best Time to Buy and Sell Stock with Transaction Fee — worked solution

[Question](../README.md) · [DP index](../../README.md) · [All solutions](../../SOLUTIONS.md) · [Go source](main.go) · [Tests](main_test.go) · [Revision notes](../../NOTES.md)

## Problem and input contract

Maximize trading profit while paying one fee for each completed transaction.

[Official statement and constraints](https://leetcode.com/problems/best-time-to-buy-and-sell-stock-with-transaction-fee/). The reference API uses `(prices []int, fee int) → int`. Unless an extension is explicitly described below, use inputs within the statement’s constraints. All variants preserve their input.

## State, recurrence and correctness

Only day and holding status constrain future choices because there is no transaction cap or cooldown. From cash, either rest or buy; from hold, either rest or sell. Recursive/table states describe additional future profit, with terminal holding invalid. The rolling version changes viewpoint to best profit after each processed day: cash is realized profit and hold includes the cost of the current share. Both right-hand sides use old values in Go’s parallel assignment. Charge the fee once at sale. Splitting a rising run into unnecessary transactions can add fees, so the no-fee greedy sum does not apply.

**Recurrence to connect with the exercise:** Update cash=max(oldCash,oldHold+price-fee) and hold=max(oldHold,oldCash-price); initialize from the first price.

## From recursion to tabulation

The [source](main.go) exposes separate entry points so you can compare approaches directly:

- `solveRecursive` runs the uncached recurrence on small inputs.
- `solveMemo` runs that recurrence with a cache local to one call. A comma-ok lookup distinguishes zero/false answers from missing states.
- `solveTabulated` fills the dependencies explicitly without recursion.
- `solveOptimized` applies the storage reduction or proven alternative described below.

The recursive and memoized entry points share the same recurrence helper with a `cached` flag. When false, the map stays nil and no writes occur; when true, answers are saved. Sharing the recurrence makes the effect of caching visible without duplicating the algorithm. Recursion is a learning baseline and can be too slow or too deep for large inputs.

## Dry run

| Price, fee=2 | Cash | Hold |
| --- | --- | --- |
| 1 | 0 | -1 |
| 4 | 1 | -1 |
| 2 | 1 | -1 |
| 7 | 4 | -1 |

## Complexity by implementation

| Entry point | Time | Additional storage, including recursion |
| --- | --- | --- |
| `solveRecursive` | O(2^n) | O(n) stack |
| `solveMemo` | O(n) | O(n) |
| `solveTabulated` | O(n) | O(n) |
| `solveOptimized` | O(n) | O(1) |

Where not defined otherwise, n is input length; m and n are the two string/grid dimensions, r is the number of triangle rows, and k is the number of choices/items. Bounds are worst-case unless stated. Returned output is listed explicitly where it dominates storage; input storage is excluded. Map operations assume expected constant time, with string hashing called out when it matters.

## Optimization, edge cases and Go details

Return cash, never hold: the answer cannot retain an unsold share. Holding profit may become positive after earlier completed trades; it is still a valid accounting state, not a stock price.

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

- Why must the fee be charged exactly once per transaction?
- Explain why each base case has its chosen value rather than the default zero value.
- Point to the exact code that enforces evaluation order or prevents invalid choices.
- Change one input constraint and explain which part of the state or numeric representation must change.
- Rebuild the solution without opening this page, then record the attempt in [NOTES.md](../../NOTES.md).

Reference code is available for comparison; it does not mark the exercise mastered.
