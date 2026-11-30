# Q35. 583. Delete Operation for Two Strings — worked solution

[Question](../README.md) · [DP index](../../README.md) · [All solutions](../../SOLUTIONS.md) · [Go source](main.go) · [Tests](main_test.go) · [Revision notes](../../NOTES.md)

## Problem and input contract

Find the fewest deletions needed to make two strings equal.

[Official statement and constraints](https://leetcode.com/problems/delete-operation-for-two-strings/). The reference API uses `(a string, b string) → int`. Unless an extension is explicitly described below, use inputs within the statement’s constraints. All variants preserve their input.

## State, recurrence and correctness

The direct state is the minimum deletions needed to make two suffixes equal. Matching boundary characters may be kept; on mismatch, at least one must be deleted, costing one plus its successor state. If one side is empty, delete every remaining character on the other side. Equivalently, keep a longest common subsequence of length L and delete all other characters: m+n-2L. The source implements the direct cost recurrence so the allowed operations stay visible.

**Recurrence to connect with the exercise:** Use m+n-2*LCS(a,b), or a direct prefix DP whose mismatch deletes from either side.

## From recursion to tabulation

The [source](main.go) exposes separate entry points so you can compare approaches directly:

- `solveRecursive` runs the uncached recurrence on small inputs.
- `solveMemo` runs that recurrence with a cache local to one call. A comma-ok lookup distinguishes zero/false answers from missing states.
- `solveTabulated` fills the dependencies explicitly without recursion.
- `solveOptimized` applies the storage reduction or proven alternative described below.

The recursive and memoized entry points share the same recurrence helper with a `cached` flag. When false, the map stays nil and no writes occur; when true, answers are saved. Sharing the recurrence makes the effect of caching visible without duplicating the algorithm. Recursion is a learning baseline and can be too slow or too deep for large inputs.

## Dry run

| Strings | Operation | Remaining strings |
| --- | --- | --- |
| abc, adc | Keep matching a | bc, dc |
| bc, dc | Delete b and d | c, c |
| c, c | Keep matching c | Empty, empty |
| Total | Two deletions | 2 |

## Complexity by implementation

| Entry point | Time | Additional storage, including recursion |
| --- | --- | --- |
| `solveRecursive` | O(2^(m+n)) | O(m+n) stack |
| `solveMemo` | O(m*n) | O(m*n+m+n) |
| `solveTabulated` | O(m*n) | O(m*n) |
| `solveOptimized` | O(m*n) | O(min(m,n)) |

Where not defined otherwise, n is input length; m and n are the two string/grid dimensions, r is the number of triangle rows, and k is the number of choices/items. Bounds are worst-case unless stated. Returned output is listed explicitly where it dominates storage; input storage is excluded. Map operations assume expected constant time, with string hashing called out when it matters.

## Optimization, edge cases and Go details

Unlike Edit Distance, replacement is not available. Turning b into d costs two deletions across the two strings, not one replacement. ASCII indexing matches the stated input.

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

- Why does each character outside a common subsequence require a deletion?
- Explain why each base case has its chosen value rather than the default zero value.
- Point to the exact code that enforces evaluation order or prevents invalid choices.
- Change one input constraint and explain which part of the state or numeric representation must change.
- Rebuild the solution without opening this page, then record the attempt in [NOTES.md](../../NOTES.md).

Reference code is available for comparison; it does not mark the exercise mastered.
