# Q51. 32. Longest Valid Parentheses — worked solution

[Question](../README.md) · [DP index](../../README.md) · [All solutions](../../SOLUTIONS.md) · [Go source](main.go) · [Tests](main_test.go) · [Revision notes](../../NOTES.md)

## Problem and input contract

Return the length of the longest contiguous well-formed parentheses substring.

[Official statement and constraints](https://leetcode.com/problems/longest-valid-parentheses/). The reference API uses `(s string) → int`. Unless an extension is explicitly described below, use inputs within the statement’s constraints. All variants preserve their input.

## State, recurrence and correctness

ending(i) is the length of the valid suffix ending at i, and it is zero for an opening parenthesis. For a closing parenthesis, first skip over the preceding valid suffix. The character immediately before that block must be an opening parenthesis to match the current close. If it is, add two plus the preceding block length and any connected valid suffix before the opening. The optimized two-pass scan counts openings and closings, resetting when the unmatched side makes the current direction impossible. A reverse scan catches valid suffixes hidden by excess openings in the forward scan.

**Recurrence to connect with the exercise:** For each closing parenthesis, locate its candidate opening bracket using the preceding valid suffix length, then add the preceding connected block if present.

## From recursion to tabulation

The [source](main.go) exposes separate entry points so you can compare approaches directly:

- `solveRecursive` runs the uncached recurrence on small inputs.
- `solveMemo` runs that recurrence with a cache local to one call. A comma-ok lookup distinguishes zero/false answers from missing states.
- `solveTabulated` fills the dependencies explicitly without recursion.
- `solveOptimized` applies the storage reduction or proven alternative described below.

The recursive and memoized entry points share the same recurrence helper with a `cached` flag. When false, the map stays nil and no writes occur; when true, answers are saved. Sharing the recurrence makes the effect of caching visible without duplicating the algorithm. Recursion is a learning baseline and can be too slow or too deep for large inputs.

## Dry run

| Index in "()(())" | Character | Valid suffix length |
| --- | --- | --- |
| 0 | ( | 0 |
| 1 | ) | 2 |
| 2,3 | (, ( | 0,0 |
| 4 | ) | 2 |
| 5 | ) | 2+2+2=6 |

## Complexity by implementation

| Entry point | Time | Additional storage, including recursion |
| --- | --- | --- |
| `solveRecursive` | O(n^2) | O(n) stack |
| `solveMemo` | O(n) | O(n) |
| `solveTabulated` | O(n) | O(n) |
| `solveOptimized` | O(n) | O(1) |

Where not defined otherwise, n is input length; m and n are the two string/grid dimensions, r is the number of triangle rows, and k is the number of choices/items. Bounds are worst-case unless stated. Returned output is listed explicitly where it dominates storage; input storage is excluded. Map operations assume expected constant time, with string hashing called out when it matters.

## Optimization, edge cases and Go details

The counter optimization is a different invariant, not a rolling version of the suffix table. Forward-only counting misses the inner pair in "(()"; reverse-only has the symmetric limitation.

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

- How can a valid block ending before a matching opening bracket be joined?
- Explain why each base case has its chosen value rather than the default zero value.
- Point to the exact code that enforces evaluation order or prevents invalid choices.
- Change one input constraint and explain which part of the state or numeric representation must change.
- Rebuild the solution without opening this page, then record the attempt in [NOTES.md](../../NOTES.md).

Reference code is available for comparison; it does not mark the exercise mastered.
