# Q5. 392. Is Subsequence — worked solution

[Question](../README.md) · [DP index](../../README.md) · [All solutions](../../SOLUTIONS.md) · [Go source](main.go) · [Tests](main_test.go) · [Revision notes](../../NOTES.md)

## Problem and input contract

Decide whether s occurs in t in order, allowing skipped characters.

[Official statement and constraints](https://leetcode.com/problems/is-subsequence/). The reference API uses `(s string, t string) → bool`. Unless an extension is explicitly described below, use inputs within the statement’s constraints. All variants preserve their input.

## State, recurrence and correctness

The recursive state (i,j) asks whether s[i:] can be matched inside t[j:]. Skip the current t character, or consume both characters when equal. Exhausting s succeeds; exhausting only t fails. The table instead uses prefix lengths: the empty source matches every target prefix. For the final scan, taking the earliest possible matching character can never leave less room than taking a later match, which proves the two-pointer greedy choice.

**Recurrence to connect with the exercise:** For DP practice, use whether s[:i] is a subsequence of t[:j]; an empty s matches every prefix. Compare with greedy two pointers.

## From recursion to tabulation

The [source](main.go) exposes separate entry points so you can compare approaches directly:

- `solveRecursive` runs the uncached recurrence on small inputs.
- `solveMemo` runs that recurrence with a cache local to one call. A comma-ok lookup distinguishes zero/false answers from missing states.
- `solveTabulated` fills the dependencies explicitly without recursion.
- `solveOptimized` applies the storage reduction or proven alternative described below.

The recursive and memoized entry points share the same recurrence helper with a `cached` flag. When false, the map stays nil and no writes occur; when true, answers are saved. Sharing the recurrence makes the effect of caching visible without duplicating the algorithm. Recursion is a learning baseline and can be too slow or too deep for large inputs.

## Dry run

| t character | Next needed before scan | Matched prefix after scan |
| --- | --- | --- |
| a | a | a |
| b | c | a |
| c | c | ac |
| d | e | ac |
| e | e | ace |

## Complexity by implementation

| Entry point | Time | Additional storage, including recursion |
| --- | --- | --- |
| `solveRecursive` | O(2^n) upper bound | O(n) stack |
| `solveMemo` | O(m*n) | O(m*n+n) |
| `solveTabulated` | O(m*n) | O(m*n) |
| `solveOptimized` | O(n) | O(1) |

Where not defined otherwise, n is input length; m and n are the two string/grid dimensions, r is the number of triangle rows, and k is the number of choices/items. Bounds are worst-case unless stated. Returned output is listed explicitly where it dominates storage; input storage is excluded. Map operations assume expected constant time, with string hashing called out when it matters.

## Optimization, edge cases and Go details

m=len(s), n=len(t); the optimized method is a simpler two-pointer algorithm, not a compressed DP. Strings use ASCII bytes under the statement’s constraints.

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

- Why can two pointers replace a DP table for this decision?
- Explain why each base case has its chosen value rather than the default zero value.
- Point to the exact code that enforces evaluation order or prevents invalid choices.
- Change one input constraint and explain which part of the state or numeric representation must change.
- Rebuild the solution without opening this page, then record the attempt in [NOTES.md](../../NOTES.md).

Reference code is available for comparison; it does not mark the exercise mastered.
