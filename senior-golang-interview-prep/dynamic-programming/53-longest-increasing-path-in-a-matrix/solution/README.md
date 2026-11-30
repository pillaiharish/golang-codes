# Q53. 329. Longest Increasing Path in a Matrix — worked solution

[Question](../README.md) · [DP index](../../README.md) · [All solutions](../../SOLUTIONS.md) · [Go source](main.go) · [Tests](main_test.go) · [Revision notes](../../NOTES.md)

## Problem and input contract

Find the longest strictly increasing path using four-neighbor moves; measure length in cells.

[Official statement and constraints](https://leetcode.com/problems/longest-increasing-path-in-a-matrix/). The reference API uses `(matrix [][]int) → int`. Unless an extension is explicitly described below, use inputs within the statement’s constraints. All variants preserve their input.

## State, recurrence and correctness

Each cell is a vertex with edges to strictly larger four-neighbors. Strict increase makes a directed cycle impossible. best(r,c) is one plus the longest path from any larger neighbor, defaulting to one. Memoization evaluates each cell once; no path-specific visited set is needed. Tabulation sorts cells from larger to smaller so dependencies are ready. The optimized iterative alternative removes local maxima in topological layers: a smaller cell becomes ready only after every larger successor is removed, so its layer is one more than the maximum successor layer.

**Recurrence to connect with the exercise:** best[r][c]=1+max(best[larger neighbor]), or 1 with no larger neighbor; memoize once per cell. A topological-layer solution is iterative.

## From recursion to tabulation

The [source](main.go) exposes separate entry points so you can compare approaches directly:

- `solveRecursive` runs the uncached recurrence on small inputs.
- `solveMemo` runs that recurrence with a cache local to one call. A comma-ok lookup distinguishes zero/false answers from missing states.
- `solveTabulated` fills the dependencies explicitly without recursion.
- `solveOptimized` applies the storage reduction or proven alternative described below.

The recursive and memoized entry points share the same recurrence helper with a `cached` flag. When false, the map stays nil and no writes occur; when true, answers are saved. Sharing the recurrence makes the effect of caching visible without duplicating the algorithm. Recursion is a learning baseline and can be too slow or too deep for large inputs.

## Dry run

| Matrix [[1,2],[4,3]] value | Larger neighbor used | Path length |
| --- | --- | --- |
| 4 | None | 1 |
| 3 | 4 | 2 |
| 2 | 3 | 3 |
| 1 | 2 | 4 |

## Complexity by implementation

| Entry point | Time | Additional storage, including recursion |
| --- | --- | --- |
| `solveRecursive` | O(V*4^V) upper bound | O(V) stack |
| `solveMemo` | O(V) | O(V) cache + stack |
| `solveTabulated` | O(V log V) | O(V) |
| `solveOptimized` | O(V) | O(V) degree + queue |

Where not defined otherwise, n is input length; m and n are the two string/grid dimensions, r is the number of triangle rows, and k is the number of choices/items. Bounds are worst-case unless stated. Returned output is listed explicitly where it dominates storage; input storage is excluded. Map operations assume expected constant time, with string hashing called out when it matters.

## Optimization, edge cases and Go details

V=m*n. Topological layers remove sorting and recursion but do not reduce asymptotic memory below O(V). A cached path length can be reused by many starting cells; a global visited flag that merely skips repeated cells would lose answers.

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

- Why can a strictly increasing path never cycle?
- Explain why each base case has its chosen value rather than the default zero value.
- Point to the exact code that enforces evaluation order or prevents invalid choices.
- Change one input constraint and explain which part of the state or numeric representation must change.
- Rebuild the solution without opening this page, then record the attempt in [NOTES.md](../../NOTES.md).

Reference code is available for comparison; it does not mark the exercise mastered.
