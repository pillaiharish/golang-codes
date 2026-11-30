# Q42. 115. Distinct Subsequences — worked solution

[Question](../README.md) · [DP index](../../README.md) · [All solutions](../../SOLUTIONS.md) · [Go source](main.go) · [Tests](main_test.go) · [Revision notes](../../NOTES.md)

## Problem and input contract

Count index selections from source s that spell target t.

[Official statement and constraints](https://leetcode.com/problems/distinct-subsequences/). The reference API uses `(s string, t string) → int`. Unless an extension is explicitly described below, use inputs within the statement’s constraints. All variants preserve their input.

## State, recurrence and correctness

A source position may be skipped, or used when it matches the next required target character. These choices use different index sets, so their counts add even when the characters are identical. An exhausted target has one successful empty continuation; too few remaining source characters has none. The prefix table starts ways[i][0]=1. Its intermediate counts for a short target prefix may be huge even when no complete target matches, so the tabulated and rolling versions use big.Int. Reachable top-down suffix counts are bounded by the official final answer because each can be attached to at least one valid matched prefix.

**Recurrence to connect with the exercise:** ways[i][0]=1; skip s[i-1], plus use it when it matches t[j-1]. Descend target indices in a 1D implementation.

## From recursion to tabulation

The [source](main.go) exposes separate entry points so you can compare approaches directly:

- `solveRecursive` runs the uncached recurrence on small inputs.
- `solveMemo` runs that recurrence with a cache local to one call. A comma-ok lookup distinguishes zero/false answers from missing states.
- `solveTabulated` fills the dependencies explicitly without recursion.
- `solveOptimized` applies the storage reduction or proven alternative described below.

The recursive and memoized entry points share the same recurrence helper with a `cached` flag. When false, the map stays nil and no writes occur; when true, answers are saved. Sharing the recurrence makes the effect of caching visible without duplicating the algorithm. Recursion is a learning baseline and can be too slow or too deep for large inputs.

## Dry run

| Source prefix | Ways to empty target | Ways to "a" | Ways to "aa" |
| --- | --- | --- | --- |
| Empty | 1 | 0 | 0 |
| a | 1 | 1 | 0 |
| aa | 1 | 2 | 1 |
| aaa | 1 | 3 | 3 |
| aaaa | 1 | 4 | 6 |

## Complexity by implementation

| Entry point | Time | Additional storage, including recursion |
| --- | --- | --- |
| `solveRecursive` | O(2^m) | O(m) stack |
| `solveMemo` | O(m*n) | O(m*n+m) |
| `solveTabulated` | O(m*n) big-integer additions | O(m*n) big-integer cells |
| `solveOptimized` | O(m*n) big-integer additions | O(n) big-integer cells |

Where not defined otherwise, n is input length; m and n are the two string/grid dimensions, r is the number of triangle rows, and k is the number of choices/items. Bounds are worst-case unless stated. Returned output is listed explicitly where it dominates storage; input storage is excluded. Map operations assume expected constant time, with string hashing called out when it matters.

## Optimization, edge cases and Go details

Here m=len(s), n=len(t). Update target indices downward so one source character cannot be reused in the same iteration. big.Int digit sizes affect the listed arithmetic/storage bounds; convert only the final 32-bit-bounded answer.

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

- Why must matching characters allow both use and skip branches?
- Explain why each base case has its chosen value rather than the default zero value.
- Point to the exact code that enforces evaluation order or prevents invalid choices.
- Change one input constraint and explain which part of the state or numeric representation must change.
- Rebuild the solution without opening this page, then record the attempt in [NOTES.md](../../NOTES.md).

Reference code is available for comparison; it does not mark the exercise mastered.
