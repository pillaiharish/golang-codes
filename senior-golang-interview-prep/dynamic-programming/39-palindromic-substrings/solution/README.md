# Q39. 647. Palindromic Substrings — worked solution

[Question](../README.md) · [DP index](../../README.md) · [All solutions](../../SOLUTIONS.md) · [Go source](main.go) · [Tests](main_test.go) · [Revision notes](../../NOTES.md)

## Problem and input contract

Count palindromic substring occurrences, including overlapping ones.

[Official statement and constraints](https://leetcode.com/problems/palindromic-substrings/). The reference API uses `(s string) → int`. Unless an extension is explicitly described below, use inputs within the statement’s constraints. All variants preserve their input.

## State, recurrence and correctness

Use the same equal-endpoints/interior predicate as longest palindromic substring, but count every valid interval. Occurrences at different positions are distinct even when their text is identical. Every palindrome has a unique center and radius, so incrementing on each successful odd/even center expansion counts each occurrence exactly once.

**Recurrence to connect with the exercise:** Count every true interval in a palindrome table, or expand around all odd and even centers.

## From recursion to tabulation

The [source](main.go) exposes separate entry points so you can compare approaches directly:

- `solveRecursive` runs the uncached recurrence on small inputs.
- `solveMemo` runs that recurrence with a cache local to one call. A comma-ok lookup distinguishes zero/false answers from missing states.
- `solveTabulated` fills the dependencies explicitly without recursion.
- `solveOptimized` applies the storage reduction or proven alternative described below.

The recursive and memoized entry points share the same recurrence helper with a `cached` flag. When false, the map stays nil and no writes occur; when true, answers are saved. Sharing the recurrence makes the effect of caching visible without duplicating the algorithm. Recursion is a learning baseline and can be too slow or too deep for large inputs.

## Dry run

| Length in "aaa" | Palindromic occurrences | Count |
| --- | --- | --- |
| 1 | Positions 0,1,2 | 3 |
| 2 | Intervals [0,1], [1,2] | 2 |
| 3 | Interval [0,2] | 1 |
| Total | All intervals | 6 |

## Complexity by implementation

| Entry point | Time | Additional storage, including recursion |
| --- | --- | --- |
| `solveRecursive` | O(n^3) | O(n) stack |
| `solveMemo` | O(n^2) | O(n^2) cache + O(n) stack |
| `solveTabulated` | O(n^2) | O(n^2) |
| `solveOptimized` | O(n^2) | O(1) auxiliary |

Where not defined otherwise, n is input length; m and n are the two string/grid dimensions, r is the number of triangle rows, and k is the number of choices/items. Bounds are worst-case unless stated. Returned output is listed explicitly where it dominates storage; input storage is excluded. Map operations assume expected constant time, with string hashing called out when it matters.

## Optimization, edge cases and Go details

Expansion removes the DP table entirely. Both odd and even centers are required. These implementations use ASCII byte positions; convert to runes consistently for code-point semantics. The empty string is supported as an extension.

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

- Why do identical text values at different positions count separately?
- Explain why each base case has its chosen value rather than the default zero value.
- Point to the exact code that enforces evaluation order or prevents invalid choices.
- Change one input constraint and explain which part of the state or numeric representation must change.
- Rebuild the solution without opening this page, then record the attempt in [NOTES.md](../../NOTES.md).

Reference code is available for comparison; it does not mark the exercise mastered.
