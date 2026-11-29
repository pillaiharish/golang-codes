# Q55. 312. Burst Balloons — worked solution

[Question](../README.md) · [DP index](../../README.md) · [All solutions](../../SOLUTIONS.md) · [Go source](main.go) · [Tests](main_test.go) · [Revision notes](../../NOTES.md)

## Problem and input contract

Burst balloons in some order to maximize products of each balloon with its current neighbors; virtual outside neighbors are 1.

[Official statement and constraints](https://leetcode.com/problems/burst-balloons/). The reference API uses `(nums []int) → int`. Unless an extension is explicitly described below, use inputs within the statement’s constraints. All variants preserve their input.

## State, recurrence and correctness

Use open interval boundaries l and r that remain unburst until the interval is cleared. Choose k as the last balloon burst inside. At that moment its neighbors must be a[l] and a[r], so its reward is fixed and the left/right intervals are independent. Every complete order has exactly one last balloon, so maximizing over k covers every order. Virtual boundary values of 1 handle edges uniformly. Empty open intervals score zero; shorter gaps must be computed first.

**Recurrence to connect with the exercise:** Pad with 1s; best(l,r) uses open boundaries and tries last k: best(l,k)+a[l]*a[k]*a[r]+best(k,r). Empty intervals score 0.

## From recursion to tabulation

The [source](main.go) exposes separate entry points so you can compare approaches directly:

- `solveRecursive` runs the uncached recurrence on small inputs.
- `solveMemo` runs that recurrence with a cache local to one call. A comma-ok lookup distinguishes zero/false answers from missing states.
- `solveTabulated` fills the dependencies explicitly without recursion.

The recursive and memoized entry points share the same recurrence helper with a `cached` flag. When false, the map stays nil and no writes occur; when true, answers are saved. Sharing the recurrence makes the effect of caching visible without duplicating the algorithm. Recursion is a learning baseline and can be too slow or too deep for large inputs.

## Dry run

| Last balloon for [2,3], padded [1,2,3,1] | Earlier reward | Final reward | Total |
| --- | --- | --- | --- |
| 2 | Burst 3 between 2 and 1: 6 | 1*2*1=2 | 8 |
| 3 | Burst 2 between 1 and 3: 6 | 1*3*1=3 | 9 |

## Complexity by implementation

| Entry point | Time | Additional storage, including recursion |
| --- | --- | --- |
| `solveRecursive` | O(3^n) for this interval recursion | O(n) stack and padded input |
| `solveMemo` | O(n^3) | O(n^2) cache + O(n) stack |
| `solveTabulated` | O(n^3) | O(n^2) |

Where not defined otherwise, n is input length; m and n are the two string/grid dimensions, r is the number of triangle rows, and k is the number of choices/items. Bounds are worst-case unless stated. Returned output is listed explicitly where it dominates storage; input storage is excluded. Map operations assume expected constant time, with string hashing called out when it matters.

## Optimization, edge cases and Go details

The uncached baseline uses the same last-choice recurrence rather than physically deleting balloons. No rolling-row reduction is applied: a split can refer to many earlier interval lengths and boundaries. The official bounded nonnegative values keep products and totals within int.

The [table-driven tests](main_test.go) run every included approach against expected answers and check that inputs are unchanged. They cover the representative and boundary cases listed in the test fixtures. Extra tests, where present, target an algorithm-specific invariant or a larger case without invoking the expensive recursive baseline.

Additional [exhaustive small-input checks](properties_test.go) compare the implementations with an independent oracle.

## Run and experiment

From this `solution/` directory:

```sh
go run .
go test ./...
go vet ./...
```

`main` prints each included variant’s result for the same small example. For all 56 modules, run `bash verify.sh` from the [DP track directory](../../README.md). Only the standard library is used; there are no third-party dependencies.

## Interview follow-ups

- Why does choosing the last balloon in an interval fix its two neighbors?
- Explain why each base case has its chosen value rather than the default zero value.
- Point to the exact code that enforces evaluation order or prevents invalid choices.
- Change one input constraint and explain which part of the state or numeric representation must change.
- Rebuild the solution without opening this page, then record the attempt in [NOTES.md](../../NOTES.md).

Reference code is available for comparison; it does not mark the exercise mastered.
