# Q32. 300. Longest Increasing Subsequence — worked solution

[Question](../README.md) · [DP index](../../README.md) · [All solutions](../../SOLUTIONS.md) · [Go source](main.go) · [Tests](main_test.go) · [Revision notes](../../NOTES.md)

## Problem and input contract

Return the length of a strictly increasing subsequence.

[Official statement and constraints](https://leetcode.com/problems/longest-increasing-subsequence/). The reference API uses `(nums []int) → int`. Unless an extension is explicitly described below, use inputs within the statement’s constraints. All variants preserve their input.

## State, recurrence and correctness

Take/skip recursion must remember the previous selected index because it restricts the next choice. The memo key is (current index,previous index). Tabulation uses a smaller equivalent state: the longest increasing subsequence ending exactly at i, extending any earlier smaller value. The optimized tails array records the minimum possible final value for each length. Replacing a tail by a smaller value keeps the length achievable and makes future extension no harder. Lower-bound search prevents equal values from extending a strictly increasing sequence.

**Recurrence to connect with the exercise:** len[i]=1+max(len[j]) for j<i and nums[j]<nums[i], defaulting to 1. Compare the tails/binary-search method after the quadratic DP.

## From recursion to tabulation

The [source](main.go) exposes separate entry points so you can compare approaches directly:

- `solveRecursive` runs the uncached recurrence on small inputs.
- `solveMemo` runs that recurrence with a cache local to one call. A comma-ok lookup distinguishes zero/false answers from missing states.
- `solveTabulated` fills the dependencies explicitly without recursion.
- `solveOptimized` applies the storage reduction or proven alternative described below.

The recursive and memoized entry points share the same recurrence helper with a `cached` flag. When false, the map stays nil and no writes occur; when true, answers are saved. Sharing the recurrence makes the effect of caching visible without duplicating the algorithm. Recursion is a learning baseline and can be too slow or too deep for large inputs.

## Dry run

| Value in [3,1,2,5] | tails after update |
| --- | --- |
| 3 | [3] |
| 1 | [1] |
| 2 | [1,2] |
| 5 | [1,2,5] |

## Complexity by implementation

| Entry point | Time | Additional storage, including recursion |
| --- | --- | --- |
| `solveRecursive` | O(2^n) | O(n) stack |
| `solveMemo` | O(n^2) | O(n^2) |
| `solveTabulated` | O(n^2) | O(n) |
| `solveOptimized` | O(n log n) | O(n) |

Where not defined otherwise, n is input length; m and n are the two string/grid dimensions, r is the number of triangle rows, and k is the number of choices/items. Bounds are worst-case unless stated. Returned output is listed explicitly where it dominates storage; input storage is excluded. Map operations assume expected constant time, with string hashing called out when it matters.

## Optimization, edge cases and Go details

The tails array gives a length but is not necessarily an actual subsequence. Reconstruction needs predecessor indices. The empty array is supported as an extension.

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

- What changes if the sequence may be nondecreasing?
- Explain why each base case has its chosen value rather than the default zero value.
- Point to the exact code that enforces evaluation order or prevents invalid choices.
- Change one input constraint and explain which part of the state or numeric representation must change.
- Rebuild the solution without opening this page, then record the attempt in [NOTES.md](../../NOTES.md).

Reference code is available for comparison; it does not mark the exercise mastered.
