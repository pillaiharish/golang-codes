# Q22. 221. Maximal Square — worked solution

[Question](../README.md) · [DP index](../../README.md) · [All solutions](../../SOLUTIONS.md) · [Go source](main.go) · [Tests](main_test.go) · [Revision notes](../../NOTES.md)

## Problem and input contract

Find the area of the largest square containing only '1' cells in a binary character matrix.

[Official statement and constraints](https://leetcode.com/problems/maximal-square/). The reference API uses `(matrix []string) → int`. Unless an extension is explicitly described below, use inputs within the statement’s constraints. All variants preserve their input.

## State, recurrence and correctness

Here side(r,c) means the largest all-ones square whose top-left corner is (r,c). A zero cell supports no square. A one cell extends a square only as far as all three neighboring squares—down, right and diagonal—permit. Taking their minimum enforces both edges and the interior. This is the reversed orientation of the common bottom-right-ending state. Track the largest side, then square it to return area.

**Recurrence to connect with the exercise:** At a '1', side[r][c]=1+min(top,left,diagonal); at '0', side=0. Return the square of the largest side.

## From recursion to tabulation

The [source](main.go) exposes separate entry points so you can compare approaches directly:

- `solveRecursive` runs the uncached recurrence on small inputs.
- `solveMemo` runs that recurrence with a cache local to one call. A comma-ok lookup distinguishes zero/false answers from missing states.
- `solveTabulated` fills the dependencies explicitly without recursion.
- `solveOptimized` applies the storage reduction or proven alternative described below.

The recursive and memoized entry points share the same recurrence helper with a `cached` flag. When false, the map stays nil and no writes occur; when true, answers are saved. Sharing the recurrence makes the effect of caching visible without duplicating the algorithm. Recursion is a learning baseline and can be too slow or too deep for large inputs.

## Dry run

| Cell in a 2×2 all-ones matrix | Side length |
| --- | --- |
| (1,1) | 1 |
| (1,0), (0,1) | 1 |
| (0,0) | 1+min(1,1,1)=2 |
| Answer | 2²=4 |

## Complexity by implementation

| Entry point | Time | Additional storage, including recursion |
| --- | --- | --- |
| `solveRecursive` | O(m*n*3^(m+n)) upper bound | O(m+n) stack |
| `solveMemo` | O(m*n) | O(m*n+m+n) |
| `solveTabulated` | O(m*n) | O(m*n) |
| `solveOptimized` | O(m*n) | O(n) |

Where not defined otherwise, n is input length; m and n are the two string/grid dimensions, r is the number of triangle rows, and k is the number of choices/items. Bounds are worst-case unless stated. Returned output is listed explicitly where it dominates storage; input storage is excluded. Map operations assume expected constant time, with string hashing called out when it matters.

## Optimization, edge cases and Go details

The runnable API accepts []string for readable ASCII matrix literals; LeetCode’s [][]byte can use the same indexing recurrence. Save the old below value before overwriting it so it becomes the next diagonal.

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

- Why do top and left alone fail without the diagonal?
- Explain why each base case has its chosen value rather than the default zero value.
- Point to the exact code that enforces evaluation order or prevents invalid choices.
- Change one input constraint and explain which part of the state or numeric representation must change.
- Rebuild the solution without opening this page, then record the attempt in [NOTES.md](../../NOTES.md).

Reference code is available for comparison; it does not mark the exercise mastered.
