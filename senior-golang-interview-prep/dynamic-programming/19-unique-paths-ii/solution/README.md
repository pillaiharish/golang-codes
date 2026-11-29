# Q19. 63. Unique Paths II — worked solution

[Question](../README.md) · [DP index](../../README.md) · [All solutions](../../SOLUTIONS.md) · [Go source](main.go) · [Tests](main_test.go) · [Revision notes](../../NOTES.md)

## Problem and input contract

Count right/down paths through a grid where 1 marks a blocked cell.

[Official statement and constraints](https://leetcode.com/problems/unique-paths-ii/). The reference API uses `(grid [][]int) → int`. Unless an extension is explicitly described below, use inputs within the statement’s constraints. All variants preserve their input.

## State, recurrence and correctness

Use the path-count recurrence only for open cells. A blocked cell contributes zero even when it is the start or destination. Top-down suffix states are reached from the start; with the stated final-answer bound, their counts fit the returned int. Forward tables can accumulate enormous prefix counts in a region that is later blocked from the exit, so the table and rolling versions use big.Int internally. Conversion at the final cell relies on the official 32-bit answer bound.

**Recurrence to connect with the exercise:** At blocked cells set dp[c]=0; otherwise combine old dp[c] from above with current-row dp[c-1].

## From recursion to tabulation

The [source](main.go) exposes separate entry points so you can compare approaches directly:

- `solveRecursive` runs the uncached recurrence on small inputs.
- `solveMemo` runs that recurrence with a cache local to one call. A comma-ok lookup distinguishes zero/false answers from missing states.
- `solveTabulated` fills the dependencies explicitly without recursion.
- `solveOptimized` applies the storage reduction or proven alternative described below.

The recursive and memoized entry points share the same recurrence helper with a `cached` flag. When false, the map stays nil and no writes occur; when true, answers are saved. Sharing the recurrence makes the effect of caching visible without duplicating the algorithm. Recursion is a learning baseline and can be too slow or too deep for large inputs.

## Dry run

| Row for [[0,1],[0,0]] | Rolling counts |
| --- | --- |
| Initial | [1,0] |
| First row | [1,0] — obstacle clears column 1 |
| Second row | [1,1] |

## Complexity by implementation

| Entry point | Time | Additional storage, including recursion |
| --- | --- | --- |
| `solveRecursive` | O(2^(m+n)) | O(m+n) stack |
| `solveMemo` | O(m*n) | O(m*n+m+n) |
| `solveTabulated` | O(m*n) big-integer additions | O(m*n) big-integer cells |
| `solveOptimized` | O(m*n) big-integer additions | O(n) big-integer cells |

Where not defined otherwise, n is input length; m and n are the two string/grid dimensions, r is the number of triangle rows, and k is the number of choices/items. Bounds are worst-case unless stated. Returned output is listed explicitly where it dominates storage; input storage is excluded. Map operations assume expected constant time, with string hashing called out when it matters.

## Optimization, edge cases and Go details

The number of bits per big.Int also affects arithmetic time and storage. An obstacle must clear an old rolling value rather than merely skipping its update.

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

- Why must an obstacle overwrite the rolling state with zero?
- Explain why each base case has its chosen value rather than the default zero value.
- Point to the exact code that enforces evaluation order or prevents invalid choices.
- Change one input constraint and explain which part of the state or numeric representation must change.
- Rebuild the solution without opening this page, then record the attempt in [NOTES.md](../../NOTES.md).

Reference code is available for comparison; it does not mark the exercise mastered.
