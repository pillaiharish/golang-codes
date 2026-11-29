# Q37. 1035. Uncrossed Lines — worked solution

[Question](../README.md) · [DP index](../../README.md) · [All solutions](../../SOLUTIONS.md) · [Go source](main.go) · [Tests](main_test.go) · [Revision notes](../../NOTES.md)

## Problem and input contract

Match equal values across two arrays without crossing lines; maximize matches.

[Official statement and constraints](https://leetcode.com/problems/uncrossed-lines/). The reference API uses `(a []int, b []int) → int`. Unless an extension is explicitly described below, use inputs within the statement’s constraints. All variants preserve their input.

## State, recurrence and correctness

A state compares two suffixes in recursion or two prefixes in tabulation. Equal boundary values can be matched, adding one to the diagonal subproblem; an optimal match can be chosen to use those equal boundaries. On mismatch, at least one boundary must be skipped, so take the better of skipping either side. An empty sequence has zero common matches. Noncrossing lines preserve index order in both arrays, exactly the definition of a common subsequence. Crossing would violate that shared order.

**Recurrence to connect with the exercise:** Use the same prefix recurrence as LCS, comparing integer values instead of bytes.

## From recursion to tabulation

The [source](main.go) exposes separate entry points so you can compare approaches directly:

- `solveRecursive` runs the uncached recurrence on small inputs.
- `solveMemo` runs that recurrence with a cache local to one call. A comma-ok lookup distinguishes zero/false answers from missing states.
- `solveTabulated` fills the dependencies explicitly without recursion.
- `solveOptimized` applies the storage reduction or proven alternative described below.

The recursive and memoized entry points share the same recurrence helper with a `cached` flag. When false, the map stays nil and no writes occur; when true, answers are saved. Sharing the recurrence makes the effect of caching visible without duplicating the algorithm. Recursion is a learning baseline and can be too slow or too deep for large inputs.

## Dry run

| Matching choice for [1,3,2] and [1,2,3] | Result |
| --- | --- |
| Match 1 | One line |
| Then match either 3 or 2 | Two lines |
| Match both 3 and 2 | Lines cross; invalid |

## Complexity by implementation

| Entry point | Time | Additional storage, including recursion |
| --- | --- | --- |
| `solveRecursive` | O(2^(m+n)) | O(m+n) stack |
| `solveMemo` | O(m*n) | O(m*n+m+n) |
| `solveTabulated` | O(m*n) | O(m*n) |
| `solveOptimized` | O(m*n) | O(min(m,n)) |

Where not defined otherwise, n is input length; m and n are the two string/grid dimensions, r is the number of triangle rows, and k is the number of choices/items. Bounds are worst-case unless stated. Returned output is listed explicitly where it dominates storage; input storage is excluded. Map operations assume expected constant time, with string hashing called out when it matters.

## Optimization, edge cases and Go details

Use the shorter input as the column axis. Save dp[j] before overwriting it so the next iteration receives the old diagonal. Length-only compression does not retain enough information for straightforward reconstruction.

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

- How does preserving order make this an LCS problem?
- Explain why each base case has its chosen value rather than the default zero value.
- Point to the exact code that enforces evaluation order or prevents invalid choices.
- Change one input constraint and explain which part of the state or numeric representation must change.
- Rebuild the solution without opening this page, then record the attempt in [NOTES.md](../../NOTES.md).

Reference code is available for comparison; it does not mark the exercise mastered.
