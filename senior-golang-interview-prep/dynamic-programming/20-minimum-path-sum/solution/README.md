# Q20. 64. Minimum Path Sum — worked solution

[Question](../README.md) · [DP index](../../README.md) · [All solutions](../../SOLUTIONS.md) · [Go source](main.go) · [Tests](main_test.go) · [Revision notes](../../NOTES.md)

## Problem and input contract

Find the minimum sum along a top-left to bottom-right path moving right or down.

[Official statement and constraints](https://leetcode.com/problems/minimum-path-sum/). The reference API uses `(grid [][]int) → int`. Unless an extension is explicitly described below, use inputs within the statement’s constraints. All variants preserve their input.

## State, recurrence and correctness

The state stores minimum path cost including the current cell. A route chooses one valid neighbor; pay the current value and take the cheaper suffix. At the destination, the suffix cost is its own value. The table uses top-left prefixes instead and handles boundaries explicitly, preventing an out-of-grid zero from appearing to be a free route. The recursive sentinel is always replaced by a valid successor before addition.

**Recurrence to connect with the exercise:** dp[r][c]=grid[r][c]+min(valid top, valid left); initialize the start and boundaries explicitly.

## From recursion to tabulation

The [source](main.go) exposes separate entry points so you can compare approaches directly:

- `solveRecursive` runs the uncached recurrence on small inputs.
- `solveMemo` runs that recurrence with a cache local to one call. A comma-ok lookup distinguishes zero/false answers from missing states.
- `solveTabulated` fills the dependencies explicitly without recursion.
- `solveOptimized` applies the storage reduction or proven alternative described below.

The recursive and memoized entry points share the same recurrence helper with a `cached` flag. When false, the map stays nil and no writes occur; when true, answers are saved. Sharing the recurrence makes the effect of caching visible without duplicating the algorithm. Recursion is a learning baseline and can be too slow or too deep for large inputs.

## Dry run

| Cell in [[1,2],[3,4]] | Best prefix cost |
| --- | --- |
| (0,0) | 1 |
| (0,1) | 1+2=3 |
| (1,0) | 1+3=4 |
| (1,1) | min(3,4)+4=7 |

## Complexity by implementation

| Entry point | Time | Additional storage, including recursion |
| --- | --- | --- |
| `solveRecursive` | O(2^(m+n)) | O(m+n) stack |
| `solveMemo` | O(m*n) | O(m*n+m+n) |
| `solveTabulated` | O(m*n) | O(m*n) |
| `solveOptimized` | O(m*n) | O(n) |

Where not defined otherwise, n is input length; m and n are the two string/grid dimensions, r is the number of triangle rows, and k is the number of choices/items. Bounds are worst-case unless stated. Returned output is listed explicitly where it dominates storage; input storage is excluded. Map operations assume expected constant time, with string hashing called out when it matters.

## Optimization, edge cases and Go details

Inputs are nonempty rectangular grids. Rolling storage preserves top and left and does not mutate the supplied grid.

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

- Why is an out-of-bounds predecessor not a zero-cost route?
- Explain why each base case has its chosen value rather than the default zero value.
- Point to the exact code that enforces evaluation order or prevents invalid choices.
- Change one input constraint and explain which part of the state or numeric representation must change.
- Rebuild the solution without opening this page, then record the attempt in [NOTES.md](../../NOTES.md).

Reference code is available for comparison; it does not mark the exercise mastered.
