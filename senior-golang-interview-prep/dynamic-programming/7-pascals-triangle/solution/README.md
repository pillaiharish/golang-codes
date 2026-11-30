# Q7. 118. Pascal’s Triangle — worked solution

[Question](../README.md) · [DP index](../../README.md) · [All solutions](../../SOLUTIONS.md) · [Go source](main.go) · [Tests](main_test.go) · [Revision notes](../../NOTES.md)

## Problem and input contract

Construct the requested number of rows of Pascal’s triangle.

[Official statement and constraints](https://leetcode.com/problems/pascals-triangle/). The reference API uses `(rows int) → [][]int`. Unless an extension is explicitly described below, use inputs within the statement’s constraints. All variants preserve their input.

## State, recurrence and correctness

A cell in row r and column c receives contributions from the two cells directly above it. Edges have only one route and equal 1. Recursion defines each requested cell independently; memoization shares repeated cells across the output. Tabulation builds previous rows first and uses the returned triangle itself as its storage.

**Recurrence to connect with the exercise:** Row edges are 1; each interior entry adds the two entries above it.

## From recursion to tabulation

The [source](main.go) exposes separate entry points so you can compare approaches directly:

- `solveRecursive` runs the uncached recurrence on small inputs.
- `solveMemo` runs that recurrence with a cache local to one call. A comma-ok lookup distinguishes zero/false answers from missing states.
- `solveTabulated` fills the dependencies explicitly without recursion.

The recursive and memoized entry points share the same recurrence helper with a `cached` flag. When false, the map stays nil and no writes occur; when true, answers are saved. Sharing the recurrence makes the effect of caching visible without duplicating the algorithm. Recursion is a learning baseline and can be too slow or too deep for large inputs.

## Dry run

| Row | Construction |
| --- | --- |
| 0 | [1] |
| 1 | [1,1] |
| 2 | [1,1+1,1] = [1,2,1] |
| 3 | [1,1+2,2+1,1] = [1,3,3,1] |

## Complexity by implementation

| Entry point | Time | Additional storage, including recursion |
| --- | --- | --- |
| `solveRecursive` | O(r^2*2^r) upper bound | O(r) stack + O(r^2) output |
| `solveMemo` | O(r^2) | O(r^2) cache/output + O(r) stack |
| `solveTabulated` | O(r^2) | O(r^2) output; O(1) extra |

Where not defined otherwise, n is input length; m and n are the two string/grid dimensions, r is the number of triangle rows, and k is the number of choices/items. Bounds are worst-case unless stated. Returned output is listed explicitly where it dominates storage; input storage is excluded. Map operations assume expected constant time, with string hashing called out when it matters.

## Optimization, edge cases and Go details

No separate optimized function is useful when every row must be returned: the output alone requires quadratic space. A rolling row would discard required output. Zero rows is an explicitly supported extension.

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

- Which space is output space and which is auxiliary space?
- Explain why each base case has its chosen value rather than the default zero value.
- Point to the exact code that enforces evaluation order or prevents invalid choices.
- Change one input constraint and explain which part of the state or numeric representation must change.
- Rebuild the solution without opening this page, then record the attempt in [NOTES.md](../../NOTES.md).

Reference code is available for comparison; it does not mark the exercise mastered.
