# Q41. 72. Edit Distance — worked solution

[Question](../README.md) · [DP index](../../README.md) · [All solutions](../../SOLUTIONS.md) · [Go source](main.go) · [Tests](main_test.go) · [Revision notes](../../NOTES.md)

## Problem and input contract

Find the minimum insertions, deletions and replacements to transform one string into another.

[Official statement and constraints](https://leetcode.com/problems/edit-distance/). The reference API uses `(a string, b string) → int`. Unless an extension is explicitly described below, use inputs within the statement’s constraints. All variants preserve their input.

## State, recurrence and correctness

State (i,j) is the minimum edits to transform source suffix a[i:] into target suffix b[j:]. Matching characters require no operation. On mismatch, deleting consumes only a character, inserting consumes only a target character, and replacing consumes both. Each costs one. Empty-side cases require all remaining insertions or deletions. The table uses prefix lengths with the same operation meanings; initialize its first column to i and first row to j.

**Recurrence to connect with the exercise:** dp[i][0]=i and dp[0][j]=j; equal characters take the diagonal, otherwise 1+min(delete,insert,replace).

## From recursion to tabulation

The [source](main.go) exposes separate entry points so you can compare approaches directly:

- `solveRecursive` runs the uncached recurrence on small inputs.
- `solveMemo` runs that recurrence with a cache local to one call. A comma-ok lookup distinguishes zero/false answers from missing states.
- `solveTabulated` fills the dependencies explicitly without recursion.
- `solveOptimized` applies the storage reduction or proven alternative described below.

The recursive and memoized entry points share the same recurrence helper with a `cached` flag. When false, the map stays nil and no writes occur; when true, answers are saved. Sharing the recurrence makes the effect of caching visible without duplicating the algorithm. Recursion is a learning baseline and can be too slow or too deep for large inputs.

## Dry run

| Prefix of cat / cut | Empty | c | cu | cut |
| --- | --- | --- | --- | --- |
| Empty | 0 | 1 | 2 | 3 |
| c | 1 | 0 | 1 | 2 |
| ca | 2 | 1 | 1 | 2 |
| cat | 3 | 2 | 2 | 1 |

## Complexity by implementation

| Entry point | Time | Additional storage, including recursion |
| --- | --- | --- |
| `solveRecursive` | O(3^(m+n)) upper bound | O(m+n) stack |
| `solveMemo` | O(m*n+m+n) | O((m+1)*(n+1)) |
| `solveTabulated` | O(m*n+m+n) | O((m+1)*(n+1)) |
| `solveOptimized` | O(m*n+m+n) | O(min(m,n)+1) |

Where not defined otherwise, n is input length; m and n are the two string/grid dimensions, r is the number of triangle rows, and k is the number of choices/items. Bounds are worst-case unless stated. Returned output is listed explicitly where it dominates storage; input storage is excluded. Map operations assume expected constant time, with string hashing called out when it matters.

## Optimization, edge cases and Go details

The cost is symmetric, so the shorter string can be the column axis. Save the old diagonal before overwriting dp[j]. Reconstructing the edit sequence requires retaining parents or a reconstruction algorithm, beyond this distance-only API.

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

- Which prefix moves correspond to each allowed edit?
- Explain why each base case has its chosen value rather than the default zero value.
- Point to the exact code that enforces evaluation order or prevents invalid choices.
- Change one input constraint and explain which part of the state or numeric representation must change.
- Rebuild the solution without opening this page, then record the attempt in [NOTES.md](../../NOTES.md).

Reference code is available for comparison; it does not mark the exercise mastered.
