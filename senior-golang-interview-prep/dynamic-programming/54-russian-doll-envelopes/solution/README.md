# Q54. 354. Russian Doll Envelopes — worked solution

[Question](../README.md) · [DP index](../../README.md) · [All solutions](../../SOLUTIONS.md) · [Go source](main.go) · [Tests](main_test.go) · [Revision notes](../../NOTES.md)

## Problem and input contract

Nest envelopes only when both width and height strictly increase, without rotation.

[Official statement and constraints](https://leetcode.com/problems/russian-doll-envelopes/). The reference API uses `(envelopes [][]int) → int`. Unless an extension is explicitly described below, use inputs within the statement’s constraints. All variants preserve their input.

## State, recurrence and correctness

A nesting chain must increase in both dimensions. After sorting widths ascending, take/skip recursion or quadratic endpoint DP can explicitly check both inequalities. For the fast reduction, sort heights descending among equal widths. A strictly increasing height subsequence then cannot choose two equal-width envelopes, because those heights appear in decreasing order. Every height LIS is therefore a valid two-dimensional chain, and every valid chain remains available in sorted order.

**Recurrence to connect with the exercise:** Sort width ascending and equal-width height descending, then take a strictly increasing LIS of heights.

## From recursion to tabulation

The [source](main.go) exposes separate entry points so you can compare approaches directly:

- `solveRecursive` runs the uncached recurrence on small inputs.
- `solveMemo` runs that recurrence with a cache local to one call. A comma-ok lookup distinguishes zero/false answers from missing states.
- `solveTabulated` fills the dependencies explicitly without recursion.
- `solveOptimized` applies the storage reduction or proven alternative described below.

The recursive and memoized entry points share the same recurrence helper with a `cached` flag. When false, the map stays nil and no writes occur; when true, answers are saved. Sharing the recurrence makes the effect of caching visible without duplicating the algorithm. Recursion is a learning baseline and can be too slow or too deep for large inputs.

## Dry run

| Sorted envelopes | Height tails after item |
| --- | --- |
| [2,4] | [4] |
| [2,3] | [3] — same width cannot extend |
| [3,5] | [3,5] |
| Answer | 2 |

## Complexity by implementation

| Entry point | Time | Additional storage, including recursion |
| --- | --- | --- |
| `solveRecursive` | O(n log n+2^n) | O(n) copy + stack |
| `solveMemo` | O(n^2) | O(n^2) |
| `solveTabulated` | O(n^2) | O(n) |
| `solveOptimized` | O(n log n) | O(n) |

Where not defined otherwise, n is input length; m and n are the two string/grid dimensions, r is the number of triangle rows, and k is the number of choices/items. Bounds are worst-case unless stated. Returned output is listed explicitly where it dominates storage; input storage is excluded. Map operations assume expected constant time, with string hashing called out when it matters.

## Optimization, edge cases and Go details

The input’s outer slice is copied before sorting. Rows are only read, so sharing those row slices does not mutate the caller. Envelopes are not rotated; both dimensions must increase strictly.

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

- Why would ascending heights for equal widths admit an invalid chain?
- Explain why each base case has its chosen value rather than the default zero value.
- Point to the exact code that enforces evaluation order or prevents invalid choices.
- Change one input constraint and explain which part of the state or numeric representation must change.
- Rebuild the solution without opening this page, then record the attempt in [NOTES.md](../../NOTES.md).

Reference code is available for comparison; it does not mark the exercise mastered.
