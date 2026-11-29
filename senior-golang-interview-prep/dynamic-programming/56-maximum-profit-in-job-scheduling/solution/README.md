# Q56. 1235. Maximum Profit in Job Scheduling — worked solution

[Question](../README.md) · [DP index](../../README.md) · [All solutions](../../SOLUTIONS.md) · [Go source](main.go) · [Tests](main_test.go) · [Revision notes](../../NOTES.md)

## Problem and input contract

Choose nonoverlapping jobs for maximum total profit; a job may start exactly when another ends.

[Official statement and constraints](https://leetcode.com/problems/maximum-profit-in-job-scheduling/). The reference API uses `(start []int, end []int, profit []int) → int`. Unless an extension is explicitly described below, use inputs within the statement’s constraints. All variants preserve their input.

## State, recurrence and correctness

Sort jobs by start time. best(i) either skips job i or takes its profit and jumps to the first job beginning at or after its end. These choices cover all valid schedules. Binary search finds that compatible index; equal end/start times are allowed. With strictly positive job durations, the successor index is later, so suffix recursion terminates and reverse iteration is valid. Precompute all successors once instead of searching again inside every repeated recursive call.

**Recurrence to connect with the exercise:** Sort by start; dp[i]=max(dp[i+1],profit[i]+dp[nextCompatible]); find the first start>=end[i] by binary search.

## From recursion to tabulation

The [source](main.go) exposes separate entry points so you can compare approaches directly:

- `solveRecursive` runs the uncached recurrence on small inputs.
- `solveMemo` runs that recurrence with a cache local to one call. A comma-ok lookup distinguishes zero/false answers from missing states.
- `solveTabulated` fills the dependencies explicitly without recursion.

The recursive and memoized entry points share the same recurrence helper with a `cached` flag. When false, the map stays nil and no writes occur; when true, answers are saved. Sharing the recurrence makes the effect of caching visible without duplicating the algorithm. Recursion is a learning baseline and can be too slow or too deep for large inputs.

## Dry run

| Job (start,end,profit) | Next compatible job | Suffix best |
| --- | --- | --- |
| (3,5,30) | End | 30 |
| (2,4,50) | End | max(30,50)=50 |
| (1,2,20) | (2,4,50) | max(50,20+50)=70 |

## Complexity by implementation

| Entry point | Time | Additional storage, including recursion |
| --- | --- | --- |
| `solveRecursive` | O(n log n+2^n) | O(n) jobs/successors + stack |
| `solveMemo` | O(n log n) | O(n) |
| `solveTabulated` | O(n log n) | O(n) |

Where not defined otherwise, n is input length; m and n are the two string/grid dimensions, r is the number of triangle rows, and k is the number of choices/items. Bounds are worst-case unless stated. Returned output is listed explicitly where it dominates storage; input storage is excluded. Map operations assume expected constant time, with string hashing called out when it matters.

## Optimization, edge cases and Go details

The one-dimensional suffix table is already the compact DP. A selected job may jump far ahead, so two rolling values cannot preserve all needed suffix results. Inputs must have equal lengths and start[i]<end[i]; copied job records preserve all three caller slices.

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

- Why must compatibility allow start==previous end?
- Explain why each base case has its chosen value rather than the default zero value.
- Point to the exact code that enforces evaluation order or prevents invalid choices.
- Change one input constraint and explain which part of the state or numeric representation must change.
- Rebuild the solution without opening this page, then record the attempt in [NOTES.md](../../NOTES.md).

Reference code is available for comparison; it does not mark the exercise mastered.
