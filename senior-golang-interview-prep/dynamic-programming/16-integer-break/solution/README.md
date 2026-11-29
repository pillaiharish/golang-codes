# Q16. 343. Integer Break — worked solution

[Question](../README.md) · [DP index](../../README.md) · [All solutions](../../SOLUTIONS.md) · [Go source](main.go) · [Tests](main_test.go) · [Revision notes](../../NOTES.md)

## Problem and input contract

Split n into at least two positive integers and maximize their product.

[Official statement and constraints](https://leetcode.com/problems/integer-break/). The reference API uses `(n int) → int`. Unless an extension is explicitly described below, use inputs within the statement’s constraints. All variants preserve their input.

## State, recurrence and correctness

best(k) requires at least one split. Choose first part j; the remainder k-j may remain whole or be split optimally, hence j*max(k-j,best(k-j)). The loop j<k guarantees two positive parts. For the mathematical optimization, a part x>=5 improves when split into 3 and x-3 because 3(x-3)>x. Avoid a leftover 1 by retaining 4 as 2+2. Values 2 and 3 need special handling because a split is mandatory.

**Recurrence to connect with the exercise:** For n>=2, try first part j and maximize j*max(n-j, best[n-j]); best[1]=0 enforces an actual split at the top level.

## From recursion to tabulation

The [source](main.go) exposes separate entry points so you can compare approaches directly:

- `solveRecursive` runs the uncached recurrence on small inputs.
- `solveMemo` runs that recurrence with a cache local to one call. A comma-ok lookup distinguishes zero/false answers from missing states.
- `solveTabulated` fills the dependencies explicitly without recursion.
- `solveOptimized` applies the storage reduction or proven alternative described below.

The recursive and memoized entry points share the same recurrence helper with a `cached` flag. When false, the map stays nil and no writes occur; when true, answers are saved. Sharing the recurrence makes the effect of caching visible without duplicating the algorithm. Recursion is a learning baseline and can be too slow or too deep for large inputs.

## Dry run

| Remaining total | Action | Accumulated product |
| --- | --- | --- |
| 8 | Take 3 | 3 |
| 5 | Take 3 | 9 |
| 2 | Keep remainder 2 | 18 |

## Complexity by implementation

| Entry point | Time | Additional storage, including recursion |
| --- | --- | --- |
| `solveRecursive` | O(n*2^n) upper bound | O(n) stack |
| `solveMemo` | O(n^2) | O(n) |
| `solveTabulated` | O(n^2) | O(n) |
| `solveOptimized` | O(n) | O(1) |

Where not defined otherwise, n is input length; m and n are the two string/grid dimensions, r is the number of triangle rows, and k is the number of choices/items. Bounds are worst-case unless stated. Returned output is listed explicitly where it dominates storage; input storage is excluded. Map operations assume expected constant time, with string hashing called out when it matters.

## Optimization, edge cases and Go details

The fourth method uses a proven factorization property, not rolling DP. The DP needs many earlier partitions and does not have a fixed-size dependency window.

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

- How do you distinguish using a remainder whole from splitting it again?
- Explain why each base case has its chosen value rather than the default zero value.
- Point to the exact code that enforces evaluation order or prevents invalid choices.
- Change one input constraint and explain which part of the state or numeric representation must change.
- Rebuild the solution without opening this page, then record the attempt in [NOTES.md](../../NOTES.md).

Reference code is available for comparison; it does not mark the exercise mastered.
