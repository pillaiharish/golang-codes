# Q26. 416. Partition Equal Subset Sum — worked solution

[Question](../README.md) · [DP index](../../README.md) · [All solutions](../../SOLUTIONS.md) · [Go source](main.go) · [Tests](main_test.go) · [Revision notes](../../NOTES.md)

## Problem and input contract

Decide whether all positive numbers can be split into two subsets with equal sum.

[Official statement and constraints](https://leetcode.com/problems/partition-equal-subset-sum/). The reference API uses `(nums []int) → bool`. Unless an extension is explicitly described below, use inputs within the statement’s constraints. All variants preserve their input.

## State, recurrence and correctness

A partition exists exactly when some subset totals half the overall sum; an odd sum fails immediately. State (i,left) decides whether items from i onward can form the remaining target. Both take and skip advance i because each item may be used once. In the compressed table, amounts descend so dp[a-x] still belongs to the previous item layer.

**Recurrence to connect with the exercise:** Reject odd totals; reachable[0]=true; process each value with target sums descending to enforce one use per item.

## From recursion to tabulation

The [source](main.go) exposes separate entry points so you can compare approaches directly:

- `solveRecursive` runs the uncached recurrence on small inputs.
- `solveMemo` runs that recurrence with a cache local to one call. A comma-ok lookup distinguishes zero/false answers from missing states.
- `solveTabulated` fills the dependencies explicitly without recursion.
- `solveOptimized` applies the storage reduction or proven alternative described below.

The recursive and memoized entry points share the same recurrence helper with a `cached` flag. When false, the map stays nil and no writes occur; when true, answers are saved. Sharing the recurrence makes the effect of caching visible without duplicating the algorithm. Recursion is a learning baseline and can be too slow or too deep for large inputs.

## Dry run

| Items processed for [1,2,3], target 3 | Reachable sums ≤3 |
| --- | --- |
| None | {0} |
| 1 | {0,1} |
| 2 | {0,1,2,3} |
| 3 | Target remains reachable |

## Complexity by implementation

| Entry point | Time | Additional storage, including recursion |
| --- | --- | --- |
| `solveRecursive` | O(2^n) | O(n) stack |
| `solveMemo` | O(n*T) | O(n*T+n) |
| `solveTabulated` | O(n*T) | O(n*T) |
| `solveOptimized` | O(n*T) | O(T) |

Where not defined otherwise, n is input length; m and n are the two string/grid dimensions, r is the number of triangle rows, and k is the number of choices/items. Bounds are worst-case unless stated. Returned output is listed explicitly where it dominates storage; input storage is excluded. Map operations assume expected constant time, with string hashing called out when it matters.

## Optimization, edge cases and Go details

T is half the total. The [2,2,3,5] test exposes incorrect reuse: target 6 must not be formed by repeatedly taking a single 2 or 3. Cached false states are distinguished from missing states.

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

- Why does an ascending 1D loop accidentally reuse an item?
- Explain why each base case has its chosen value rather than the default zero value.
- Point to the exact code that enforces evaluation order or prevents invalid choices.
- Change one input constraint and explain which part of the state or numeric representation must change.
- Rebuild the solution without opening this page, then record the attempt in [NOTES.md](../../NOTES.md).

Reference code is available for comparison; it does not mark the exercise mastered.
