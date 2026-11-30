# Q25. 518. Coin Change II — worked solution

[Question](../README.md) · [DP index](../../README.md) · [All solutions](../../SOLUTIONS.md) · [Go source](main.go) · [Tests](main_test.go) · [Revision notes](../../NOTES.md)

## Problem and input contract

Count combinations of distinct positive denominations that total the amount; different orders are the same combination.

[Official statement and constraints](https://leetcode.com/problems/coin-change-ii/). The reference API uses `(coins []int, amount int) → int`. Unless an extension is explicitly described below, use inputs within the statement’s constraints. All variants preserve their input.

## State, recurrence and correctness

ways(i,a) uses only denominations at or after i. Skip denomination i, or take one copy and stay at i so it may be reused. These branches partition combinations without counting their permutations. The empty remainder has one construction even when no coins remain. A table row depends on the next item row and its own smaller amounts. Compression introduces each denomination once with an ascending amount loop.

**Recurrence to connect with the exercise:** ways[0]=1; loop coins outside and amounts upward inside, adding ways[a-c] to ways[a].

## From recursion to tabulation

The [source](main.go) exposes separate entry points so you can compare approaches directly:

- `solveRecursive` runs the uncached recurrence on small inputs.
- `solveMemo` runs that recurrence with a cache local to one call. A comma-ok lookup distinguishes zero/false answers from missing states.
- `solveTabulated` fills the dependencies explicitly without recursion.
- `solveOptimized` applies the storage reduction or proven alternative described below.

The recursive and memoized entry points share the same recurrence helper with a `cached` flag. When false, the map stays nil and no writes occur; when true, answers are saved. Sharing the recurrence makes the effect of caching visible without duplicating the algorithm. Recursion is a learning baseline and can be too slow or too deep for large inputs.

## Dry run

| After introducing denomination | ways[0..3] |
| --- | --- |
| None | [1,0,0,0] |
| 1 | [1,1,1,1] |
| 2 | [1,1,2,2] |
| Amount 3 | 1+1+1 and 1+2: two combinations |

## Complexity by implementation

| Entry point | Time | Additional storage, including recursion |
| --- | --- | --- |
| `solveRecursive` | O(2^(k+A)) upper bound | O(k+A) stack |
| `solveMemo` | O(k*A) | O(k*A+k+A) |
| `solveTabulated` | O(k*A) big-integer additions | O(k*A) big-integer cells |
| `solveOptimized` | O(k*A) big-integer additions | O(A) big-integer cells |

Where not defined otherwise, n is input length; m and n are the two string/grid dimensions, r is the number of triangle rows, and k is the number of choices/items. Bounds are worst-case unless stated. Returned output is listed explicitly where it dominates storage; input storage is excluded. Map operations assume expected constant time, with string hashing called out when it matters.

## Optimization, edge cases and Go details

Denominations are distinct and positive. big.Int protects potentially large intermediate table counts even if the final answer fits 32 bits. Use Set/Add rather than copying big.Int values; bit length also contributes to arithmetic/storage cost.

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

- Why should 1+2 and 2+1 be counted only once?
- Explain why each base case has its chosen value rather than the default zero value.
- Point to the exact code that enforces evaluation order or prevents invalid choices.
- Change one input constraint and explain which part of the state or numeric representation must change.
- Rebuild the solution without opening this page, then record the attempt in [NOTES.md](../../NOTES.md).

Reference code is available for comparison; it does not mark the exercise mastered.
