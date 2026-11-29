# Q33. 673. Number of Longest Increasing Subsequence — worked solution

[Question](../README.md) · [DP index](../../README.md) · [All solutions](../../SOLUTIONS.md) · [Go source](main.go) · [Tests](main_test.go) · [Revision notes](../../NOTES.md)

## Problem and input contract

Count index-distinct subsequences whose length equals the longest strictly increasing subsequence.

[Official statement and constraints](https://leetcode.com/problems/number-of-longest-increasing-subsequence/). The reference API uses `(nums []int) → int`. Unless an extension is explicitly described below, use inputs within the statement’s constraints. All variants preserve their input.

## State, recurrence and correctness

Each endpoint needs both its best length and the number of index-distinct ways attaining that length. A predecessor producing a longer length replaces the count; one producing the same length adds its count. Different predecessors give distinct final predecessor indices, so adding does not double-count. Every single element starts with length 1 and count 1. Finally sum counts only at globally maximal lengths. Counts for shorter local optima can exceed the final bounded answer, so all count accumulation uses big.Int.

**Recurrence to connect with the exercise:** Maintain length[i] and count[i], initialized to 1; a better predecessor length replaces the count, an equal length adds it.

## From recursion to tabulation

The [source](main.go) exposes separate entry points so you can compare approaches directly:

- `solveRecursive` runs the uncached recurrence on small inputs.
- `solveMemo` runs that recurrence with a cache local to one call. A comma-ok lookup distinguishes zero/false answers from missing states.
- `solveTabulated` fills the dependencies explicitly without recursion.

The recursive and memoized entry points share the same recurrence helper with a `cached` flag. When false, the map stays nil and no writes occur; when true, answers are saved. Sharing the recurrence makes the effect of caching visible without duplicating the algorithm. Recursion is a learning baseline and can be too slow or too deep for large inputs.

## Dry run

| Endpoint in [1,3,2,4] | Length | Count |
| --- | --- | --- |
| 1 | 1 | 1 |
| 3 | 2 | 1 |
| 2 | 2 | 1 |
| 4 | 3 | 2 — via either 3 or 2 |

## Complexity by implementation

| Entry point | Time | Additional storage, including recursion |
| --- | --- | --- |
| `solveRecursive` | O(n^2*2^n) conservative bound, plus big-int costs | O(n) active states/stack and big-int digits |
| `solveMemo` | O(n^2) comparisons/combines | O(n) states + stack and big-int digits |
| `solveTabulated` | O(n^2) comparisons/combines | O(n) states and big-int digits |

Where not defined otherwise, n is input length; m and n are the two string/grid dimensions, r is the number of triangle rows, and k is the number of choices/items. Bounds are worst-case unless stated. Returned output is listed explicitly where it dominates storage; input storage is excluded. Map operations assume expected constant time, with string hashing called out when it matters.

## Optimization, edge cases and Go details

Arbitrary earlier endpoints remain relevant, so this implementation has no fixed-size rolling version. Plain LIS tails does not preserve multiplicities. big.Int Set copies values into an owned receiver; reassigning child pointers and mutating them would corrupt cached states.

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

- When do you replace a count and when do you add it?
- Explain why each base case has its chosen value rather than the default zero value.
- Point to the exact code that enforces evaluation order or prevents invalid choices.
- Change one input constraint and explain which part of the state or numeric representation must change.
- Rebuild the solution without opening this page, then record the attempt in [NOTES.md](../../NOTES.md).

Reference code is available for comparison; it does not mark the exercise mastered.
