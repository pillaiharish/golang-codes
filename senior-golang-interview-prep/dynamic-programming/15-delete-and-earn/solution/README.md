# Q15. 740. Delete and Earn — worked solution

[Question](../README.md) · [DP index](../../README.md) · [All solutions](../../SOLUTIONS.md) · [Go source](main.go) · [Tests](main_test.go) · [Revision notes](../../NOTES.md)

## Problem and input contract

Taking value v earns v but removes all occurrences of v-1 and v+1; maximize total points.

[Official statement and constraints](https://leetcode.com/problems/delete-and-earn/). The reference API uses `(nums []int) → int`. Unless an extension is explicitly described below, use inputs within the statement’s constraints. All variants preserve their input.

## State, recurrence and correctness

Choosing value v removes only neighboring values, not other copies of v. Since values are positive, after choosing v it is always beneficial to take every copy, earning v*frequency(v). Aggregate onto a dense value axis and apply House Robber: taking value v excludes v+1. Missing values have zero points and preserve the distance between sparse values.

**Recurrence to connect with the exercise:** Aggregate points[v]=v*frequency[v], then apply House Robber along the value axis; sorted sparse keys need explicit gap handling.

## From recursion to tabulation

The [source](main.go) exposes separate entry points so you can compare approaches directly:

- `solveRecursive` runs the uncached recurrence on small inputs.
- `solveMemo` runs that recurrence with a cache local to one call. A comma-ok lookup distinguishes zero/false answers from missing states.
- `solveTabulated` fills the dependencies explicitly without recursion.
- `solveOptimized` applies the storage reduction or proven alternative described below.

The recursive and memoized entry points share the same recurrence helper with a `cached` flag. When false, the map stays nil and no writes occur; when true, answers are saved. Sharing the recurrence makes the effect of caching visible without duplicating the algorithm. Recursion is a learning baseline and can be too slow or too deep for large inputs.

## Dry run

| Value | Total points | Best through this value |
| --- | --- | --- |
| 1 | 0 | 0 |
| 2 | 4 | 4 |
| 3 | 9 | 9 |
| 4 | 4 | max(9,4+4)=9 |

## Complexity by implementation

| Entry point | Time | Additional storage, including recursion |
| --- | --- | --- |
| `solveRecursive` | O(n+2^U) | O(U) points + stack |
| `solveMemo` | O(n+U) | O(U) |
| `solveTabulated` | O(n+U) | O(U) |
| `solveOptimized` | O(n+U) | O(U) total; O(1) DP state |

Where not defined otherwise, n is input length; m and n are the two string/grid dimensions, r is the number of triangle rows, and k is the number of choices/items. Bounds are worst-case unless stated. Returned output is listed explicitly where it dominates storage; input storage is excluded. Map operations assume expected constant time, with string hashing called out when it matters.

## Optimization, edge cases and Go details

U is the maximum input value. Rolling DP removes the second array but the points array remains O(U); do not claim constant total space. Run uncached recursion only for tiny U.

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

- Why should choices be grouped by value instead of input position?
- Explain why each base case has its chosen value rather than the default zero value.
- Point to the exact code that enforces evaluation order or prevents invalid choices.
- Change one input constraint and explain which part of the state or numeric representation must change.
- Rebuild the solution without opening this page, then record the attempt in [NOTES.md](../../NOTES.md).

Reference code is available for comparison; it does not mark the exercise mastered.
