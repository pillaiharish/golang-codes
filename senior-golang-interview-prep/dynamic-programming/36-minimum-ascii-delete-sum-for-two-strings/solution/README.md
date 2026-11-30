# Q36. 712. Minimum ASCII Delete Sum for Two Strings — worked solution

[Question](../README.md) · [DP index](../../README.md) · [All solutions](../../SOLUTIONS.md) · [Go source](main.go) · [Tests](main_test.go) · [Revision notes](../../NOTES.md)

## Problem and input contract

Minimize the total ASCII value of deleted characters so both strings become equal.

[Official statement and constraints](https://leetcode.com/problems/minimum-ascii-delete-sum-for-two-strings/). The reference API uses `(a string, b string) → int`. Unless an extension is explicitly described below, use inputs within the statement’s constraints. All variants preserve their input.

## State, recurrence and correctness

This is deletion alignment with weighted operations. On mismatch, deleting a[i] pays its ASCII value and advances only i; deleting b[j] advances only j. Equal boundary characters can be retained for free. An empty side requires deleting the entire remaining suffix, whose cost is a sum of character weights, not its length. Precomputed suffix sums make recursive boundary evaluation constant-time.

**Recurrence to connect with the exercise:** Equal final characters keep the diagonal cost; otherwise minimize deleting either final byte. Empty-prefix costs are cumulative ASCII sums.

## From recursion to tabulation

The [source](main.go) exposes separate entry points so you can compare approaches directly:

- `solveRecursive` runs the uncached recurrence on small inputs.
- `solveMemo` runs that recurrence with a cache local to one call. A comma-ok lookup distinguishes zero/false answers from missing states.
- `solveTabulated` fills the dependencies explicitly without recursion.
- `solveOptimized` applies the storage reduction or proven alternative described below.

The recursive and memoized entry points share the same recurrence helper with a `cached` flag. When false, the map stays nil and no writes occur; when true, answers are saved. Sharing the recurrence makes the effect of caching visible without duplicating the algorithm. Recursion is a learning baseline and can be too slow or too deep for large inputs.

## Dry run

| Prefix pair | Minimum deletion cost |
| --- | --- |
| Empty, "b" | 98 |
| "a", empty | 97 |
| "a", "b" | 97+98=195 |
| "ab", "b" | Keep b, delete a: 97 |

## Complexity by implementation

| Entry point | Time | Additional storage, including recursion |
| --- | --- | --- |
| `solveRecursive` | O(2^(m+n)+m+n) | O(m+n) sums + stack |
| `solveMemo` | O(m*n+m+n) | O(m*n+m+n) |
| `solveTabulated` | O(m*n+m+n) | O((m+1)*(n+1)) |
| `solveOptimized` | O(m*n+m+n) | O(min(m,n)+1) |

Where not defined otherwise, n is input length; m and n are the two string/grid dimensions, r is the number of triangle rows, and k is the number of choices/items. Bounds are worst-case unless stated. Returned output is listed explicitly where it dominates storage; input storage is excluded. Map operations assume expected constant time, with string hashing called out when it matters.

## Optimization, edge cases and Go details

The task is ASCII-specific; int(s[i]) is the deletion weight. A longest-by-length common subsequence need not maximize retained weight. The rolling table preserves the previous diagonal before replacing it.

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

- Why does maximizing the number of kept characters ignore deletion weights?
- Explain why each base case has its chosen value rather than the default zero value.
- Point to the exact code that enforces evaluation order or prevents invalid choices.
- Change one input constraint and explain which part of the state or numeric representation must change.
- Rebuild the solution without opening this page, then record the attempt in [NOTES.md](../../NOTES.md).

Reference code is available for comparison; it does not mark the exercise mastered.
