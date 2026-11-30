# Q28. 377. Combination Sum IV — worked solution

[Question](../README.md) · [DP index](../../README.md) · [All solutions](../../SOLUTIONS.md) · [Go source](main.go) · [Tests](main_test.go) · [Revision notes](../../NOTES.md)

## Problem and input contract

Count ordered sequences of distinct positive numbers that sum to target.

[Official statement and constraints](https://leetcode.com/problems/combination-sum-iv/). The reference API uses `(nums []int, target int) → int`. Unless an extension is explicitly described below, use inputs within the statement’s constraints. All variants preserve their input.

## State, recurrence and correctness

ways(a) separates ordered sequences by their final number. Each choice x appends x to every sequence for a-x. Different final numbers or preceding sequences are distinct, so their counts add. The empty sequence gives ways(0)=1. Amounts go outside the candidate-number loop; swapping these loops would count unordered combinations instead. All numbers must be positive to ensure decreasing recursion and finite sequence counts.

**Recurrence to connect with the exercise:** ways[0]=1; loop amounts outside and numbers inside so each final number extends every ordered smaller sequence.

## From recursion to tabulation

The [source](main.go) exposes separate entry points so you can compare approaches directly:

- `solveRecursive` runs the uncached recurrence on small inputs.
- `solveMemo` runs that recurrence with a cache local to one call. A comma-ok lookup distinguishes zero/false answers from missing states.
- `solveTabulated` fills the dependencies explicitly without recursion.

The recursive and memoized entry points share the same recurrence helper with a `cached` flag. When false, the map stays nil and no writes occur; when true, answers are saved. Sharing the recurrence makes the effect of caching visible without duplicating the algorithm. Recursion is a learning baseline and can be too slow or too deep for large inputs.

## Dry run

| Amount with [1,2] | Recurrence | Count |
| --- | --- | --- |
| 0 | Empty sequence | 1 |
| 1 | ways(0) | 1 |
| 2 | ways(1)+ways(0) | 2 |
| 3 | ways(2)+ways(1) | 3: 111,12,21 |

## Complexity by implementation

| Entry point | Time | Additional storage, including recursion |
| --- | --- | --- |
| `solveRecursive` | O(k^T) for k>=2; O(T) for one value | O(T) stack |
| `solveMemo` | O(k*T) | O(T) |
| `solveTabulated` | O(k*T) big-integer additions | O(T) big-integer cells |

Where not defined otherwise, n is input length; m and n are the two string/grid dimensions, r is the number of triangle rows, and k is the number of choices/items. Bounds are worst-case unless stated. Returned output is listed explicitly where it dominates storage; input storage is excluded. Map operations assume expected constant time, with string hashing called out when it matters.

## Optimization, edge cases and Go details

The table is already one-dimensional and arbitrary number offsets prevent constant rolling storage. big.Int avoids intermediate overflow on unreachable final targets; only the final bounded answer is converted to int. Bit complexity depends on count sizes.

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

- Why is this count different from Coin Change II?
- Explain why each base case has its chosen value rather than the default zero value.
- Point to the exact code that enforces evaluation order or prevents invalid choices.
- Change one input constraint and explain which part of the state or numeric representation must change.
- Rebuild the solution without opening this page, then record the attempt in [NOTES.md](../../NOTES.md).

Reference code is available for comparison; it does not mark the exercise mastered.
