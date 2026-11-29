# Q8. 338. Counting Bits — worked solution

[Question](../README.md) · [DP index](../../README.md) · [All solutions](../../SOLUTIONS.md) · [Go source](main.go) · [Tests](main_test.go) · [Revision notes](../../NOTES.md)

## Problem and input contract

Return the number of set bits for every integer from zero through n.

[Official statement and constraints](https://leetcode.com/problems/counting-bits/). The reference API uses `(n int) → []int`. Unless an extension is explicitly described below, use inputs within the statement’s constraints. All variants preserve their input.

## State, recurrence and correctness

Removing the lowest binary digit leaves i>>1; i&1 tells whether that removed digit was set. That predecessor is smaller, so an ascending pass is valid. A single recursive query has no branching, but evaluating every number independently repeats work across queries. The output slice already holds all reusable counts.

**Recurrence to connect with the exercise:** bits[0]=0; bits[i]=bits[i>>1]+(i&1). Compare bits[i&(i-1)]+1.

## From recursion to tabulation

The [source](main.go) exposes separate entry points so you can compare approaches directly:

- `solveRecursive` runs the uncached recurrence on small inputs.
- `solveMemo` runs that recurrence with a cache local to one call. A comma-ok lookup distinguishes zero/false answers from missing states.
- `solveTabulated` fills the dependencies explicitly without recursion.

The recursive and memoized entry points share the same recurrence helper with a `cached` flag. When false, the map stays nil and no writes occur; when true, answers are saved. Sharing the recurrence makes the effect of caching visible without duplicating the algorithm. Recursion is a learning baseline and can be too slow or too deep for large inputs.

## Dry run

| i | Binary | Earlier state + low bit | Count |
| --- | --- | --- | --- |
| 1 | 1 | bits[0]+1 | 1 |
| 2 | 10 | bits[1]+0 | 1 |
| 3 | 11 | bits[1]+1 | 2 |
| 4 | 100 | bits[2]+0 | 1 |

## Complexity by implementation

| Entry point | Time | Additional storage, including recursion |
| --- | --- | --- |
| `solveRecursive` | O(n log(n+1)) | O(log(n+1)) stack + O(n) output |
| `solveMemo` | O(n) | O(n) cache/output |
| `solveTabulated` | O(n) | O(n) output; O(1) extra |

Where not defined otherwise, n is input length; m and n are the two string/grid dimensions, r is the number of triangle rows, and k is the number of choices/items. Bounds are worst-case unless stated. Returned output is listed explicitly where it dominates storage; input storage is excluded. Map operations assume expected constant time, with string hashing called out when it matters.

## Optimization, edge cases and Go details

The required n+1 answers impose O(n) output space. Tabulation already uses only constant memory beyond that output; no artificial fourth variant is added.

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

- Why is the predecessor always already computed?
- Explain why each base case has its chosen value rather than the default zero value.
- Point to the exact code that enforces evaluation order or prevents invalid choices.
- Change one input constraint and explain which part of the state or numeric representation must change.
- Rebuild the solution without opening this page, then record the attempt in [NOTES.md](../../NOTES.md).

Reference code is available for comparison; it does not mark the exercise mastered.
