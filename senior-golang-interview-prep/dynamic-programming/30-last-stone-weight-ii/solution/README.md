# Q30. 1049. Last Stone Weight II — worked solution

[Question](../README.md) · [DP index](../../README.md) · [All solutions](../../SOLUTIONS.md) · [Go source](main.go) · [Tests](main_test.go) · [Revision notes](../../NOTES.md)

## Problem and input contract

Minimize the remaining weight after repeatedly replacing two stones by their absolute difference.

[Official statement and constraints](https://leetcode.com/problems/last-stone-weight-ii/). The reference API uses `(stones []int) → int`. Unless an extension is explicitly described below, use inputs within the statement’s constraints. All variants preserve their input.

## State, recurrence and correctness

Every smash computes a difference, so the final residue can be viewed as an absolute signed sum of original weights. To minimize it, split total S into groups P and S-P with P as close as possible to S/2. An optimal partition can be reduced by smashing opposite-group stones: if one group empties with multiple stones in the other, moving a smaller residual to the other side would improve the optimal difference; hence the optimum is attainable as one residue (or zero). The DP maximizes attainable P≤S/2 using each stone once, then returns S-2P.

**Recurrence to connect with the exercise:** Find the largest reachable subset sum p<=S/2 using 0/1 DP; the answer is S-2*p.

## From recursion to tabulation

The [source](main.go) exposes separate entry points so you can compare approaches directly:

- `solveRecursive` runs the uncached recurrence on small inputs.
- `solveMemo` runs that recurrence with a cache local to one call. A comma-ok lookup distinguishes zero/false answers from missing states.
- `solveTabulated` fills the dependencies explicitly without recursion.
- `solveOptimized` applies the storage reduction or proven alternative described below.

The recursive and memoized entry points share the same recurrence helper with a `cached` flag. When false, the map stays nil and no writes occur; when true, answers are saved. Sharing the recurrence makes the effect of caching visible without duplicating the algorithm. Recursion is a learning baseline and can be too slow or too deep for large inputs.

## Dry run

| Stones [1,2,4] | Best subset ≤3 |
| --- | --- |
| None | 0 |
| 1 | 1 |
| 2 | 3 |
| 4 | Still 3 |
| Residue | 7-2*3=1 |

## Complexity by implementation

| Entry point | Time | Additional storage, including recursion |
| --- | --- | --- |
| `solveRecursive` | O(2^n) | O(n) stack |
| `solveMemo` | O(n*S) | O(n*S) |
| `solveTabulated` | O(n*S) | O(n*S) |
| `solveOptimized` | O(n*S) | O(S) |

Where not defined otherwise, n is input length; m and n are the two string/grid dimensions, r is the number of triangle rows, and k is the number of choices/items. Bounds are worst-case unless stated. Returned output is listed explicitly where it dominates storage; input storage is excluded. Map operations assume expected constant time, with string hashing called out when it matters.

## Optimization, edge cases and Go details

Descending capacity ensures each stone is selected at most once. The table stores the maximum used weight under a capacity, so an all-zero initialization is valid.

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

- How does a partition near half the total relate to the residual?
- Explain why each base case has its chosen value rather than the default zero value.
- Point to the exact code that enforces evaluation order or prevents invalid choices.
- Change one input constraint and explain which part of the state or numeric representation must change.
- Rebuild the solution without opening this page, then record the attempt in [NOTES.md](../../NOTES.md).

Reference code is available for comparison; it does not mark the exercise mastered.
