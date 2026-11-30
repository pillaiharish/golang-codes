# Q40. 516. Longest Palindromic Subsequence — worked solution

[Question](../README.md) · [DP index](../../README.md) · [All solutions](../../SOLUTIONS.md) · [Go source](main.go) · [Tests](main_test.go) · [Revision notes](../../NOTES.md)

## Problem and input contract

Return the length of the longest palindromic subsequence, allowing skipped positions.

[Official statement and constraints](https://leetcode.com/problems/longest-palindromic-subsequence/). The reference API uses `(s string) → int`. Unless an extension is explicitly described below, use inputs within the statement’s constraints. All variants preserve their input.

## State, recurrence and correctness

best(l,r) is the longest palindromic subsequence within an inclusive interval. Equal endpoints can surround an optimal interior subsequence, adding two. If they differ, a palindrome must omit at least one endpoint; take the better omission. Empty intervals have length zero and singletons length one. Unlike substring DP, mismatched endpoints do not invalidate the whole interval because positions may be skipped.

**Recurrence to connect with the exercise:** Equal endpoints contribute 2 plus the interior; otherwise take max(skip left,skip right). Singletons have length 1, empty intervals 0.

## From recursion to tabulation

The [source](main.go) exposes separate entry points so you can compare approaches directly:

- `solveRecursive` runs the uncached recurrence on small inputs.
- `solveMemo` runs that recurrence with a cache local to one call. A comma-ok lookup distinguishes zero/false answers from missing states.
- `solveTabulated` fills the dependencies explicitly without recursion.
- `solveOptimized` applies the storage reduction or proven alternative described below.

The recursive and memoized entry points share the same recurrence helper with a `cached` flag. When false, the map stays nil and no writes occur; when true, answers are saved. Sharing the recurrence makes the effect of caching visible without duplicating the algorithm. Recursion is a learning baseline and can be too slow or too deep for large inputs.

## Dry run

| Interval of "bbbab" | Choice | Length |
| --- | --- | --- |
| "b" | Singleton | 1 |
| "bba" | Skip a, retain bb | 2 |
| "bbbab" | Equal outer b values around bba | 2+2=4 |

## Complexity by implementation

| Entry point | Time | Additional storage, including recursion |
| --- | --- | --- |
| `solveRecursive` | O(2^n) | O(n) stack |
| `solveMemo` | O(n^2) | O(n^2) |
| `solveTabulated` | O(n^2) | O(n^2) |
| `solveOptimized` | O(n^2) | O(n) |

Where not defined otherwise, n is input length; m and n are the two string/grid dimensions, r is the number of triangle rows, and k is the number of choices/items. Bounds are worst-case unless stated. Returned output is listed explicitly where it dominates storage; input storage is excluded. Map operations assume expected constant time, with string hashing called out when it matters.

## Optimization, edge cases and Go details

Move the left boundary backward and right boundary forward. Save the old dp[r] for the next diagonal; dp[r-1] has already become the current-row value. This returns length only, not the chosen subsequence.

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

- What does skipping either endpoint do to the interval?
- Explain why each base case has its chosen value rather than the default zero value.
- Point to the exact code that enforces evaluation order or prevents invalid choices.
- Change one input constraint and explain which part of the state or numeric representation must change.
- Rebuild the solution without opening this page, then record the attempt in [NOTES.md](../../NOTES.md).

Reference code is available for comparison; it does not mark the exercise mastered.
