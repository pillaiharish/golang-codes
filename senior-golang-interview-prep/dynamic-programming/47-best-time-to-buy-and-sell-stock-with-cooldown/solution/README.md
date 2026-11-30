# Q47. 309. Best Time to Buy and Sell Stock with Cooldown — worked solution

[Question](../README.md) · [DP index](../../README.md) · [All solutions](../../SOLUTIONS.md) · [Go source](main.go) · [Tests](main_test.go) · [Revision notes](../../NOTES.md)

## Problem and input contract

Maximize profit with unlimited transactions but forbid buying on the day after a sale.

[Official statement and constraints](https://leetcode.com/problems/best-time-to-buy-and-sell-stock-with-cooldown/). The reference API uses `(prices []int) → int`. Unless an extension is explicitly described below, use inputs within the statement’s constraints. All variants preserve their input.

## State, recurrence and correctness

A sale on day d forbids buying on d+1. The suffix recurrence encodes that by jumping to day d+2 after a sale, while rest and buy move to d+1. This is equivalent to adding an explicit cooldown state, but keeps only holding/nonholding states plus two successor days. Terminal cash is zero and terminal holding is invalid. The table needs two padded future rows so a last-day sale remains legal.

**Recurrence to connect with the exercise:** Use hold, sold-today and rest states; hold may buy only from old rest, sold comes from old hold, rest from old rest or old sold.

## From recursion to tabulation

The [source](main.go) exposes separate entry points so you can compare approaches directly:

- `solveRecursive` runs the uncached recurrence on small inputs.
- `solveMemo` runs that recurrence with a cache local to one call. A comma-ok lookup distinguishes zero/false answers from missing states.
- `solveTabulated` fills the dependencies explicitly without recursion.
- `solveOptimized` applies the storage reduction or proven alternative described below.

The recursive and memoized entry points share the same recurrence helper with a `cached` flag. When false, the map stays nil and no writes occur; when true, answers are saved. Sharing the recurrence makes the effect of caching visible without duplicating the algorithm. Recursion is a learning baseline and can be too slow or too deep for large inputs.

## Dry run

| Day / price | Optimal action for [1,2,3,0,2] | Realized cash flow |
| --- | --- | --- |
| 0 / 1 | Buy | -1 |
| 1 / 2 | Sell | +2 |
| 2 / 3 | Cooldown | 0 |
| 3 / 0 | Buy | 0 |
| 4 / 2 | Sell | +2 |
| Total | Valid strategy | 3 |

## Complexity by implementation

| Entry point | Time | Additional storage, including recursion |
| --- | --- | --- |
| `solveRecursive` | O(2^n) | O(n) stack |
| `solveMemo` | O(n) | O(n) |
| `solveTabulated` | O(n) | O(n) |
| `solveOptimized` | O(n) | O(1) |

Where not defined otherwise, n is input length; m and n are the two string/grid dimensions, r is the number of triangle rows, and k is the number of choices/items. Bounds are worst-case unless stated. Returned output is listed explicitly where it dominates storage; input storage is excluded. Map operations assume expected constant time, with string hashing called out when it matters.

## Optimization, edge cases and Go details

The optimized suffix DP keeps the next day and the day after it. Updating both arrays only after computing the current pair preserves the cooldown dependency. Summing positive adjacent differences would incorrectly return 4 on the main example.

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

- Which previous state is allowed to buy today?
- Explain why each base case has its chosen value rather than the default zero value.
- Point to the exact code that enforces evaluation order or prevents invalid choices.
- Change one input constraint and explain which part of the state or numeric representation must change.
- Rebuild the solution without opening this page, then record the attempt in [NOTES.md](../../NOTES.md).

Reference code is available for comparison; it does not mark the exercise mastered.
