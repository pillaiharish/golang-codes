# Q27. 494. Target Sum — worked solution

[Question](../README.md) · [DP index](../../README.md) · [All solutions](../../SOLUTIONS.md) · [Go source](main.go) · [Tests](main_test.go) · [Revision notes](../../NOTES.md)

## Problem and input contract

Assign a plus or minus to every nonnegative value and count assignments reaching target.

[Official statement and constraints](https://leetcode.com/problems/target-sum/). The reference API uses `(nums []int, target int) → int`. Unless an extension is explicitly described below, use inputs within the statement’s constraints. All variants preserve their input.

## State, recurrence and correctness

Direct recursion assigns a sign to each position and caches (index,current total). Plus and minus are distinct assignments even for zero, so both branches must be counted. For tabulation, positive and negative groups satisfy P+N=S and P-N=target, giving P=(S+target)/2. Range and parity checks decide whether this subset target is possible. Each input position is a one-use item, and zeros double counts, including at amount zero.

**Recurrence to connect with the exercise:** With S=sum(nums), count subsets totaling (S+target)/2 after range/parity checks; descending updates count each item once, including zeros.

## From recursion to tabulation

The [source](main.go) exposes separate entry points so you can compare approaches directly:

- `solveRecursive` runs the uncached recurrence on small inputs.
- `solveMemo` runs that recurrence with a cache local to one call. A comma-ok lookup distinguishes zero/false answers from missing states.
- `solveTabulated` fills the dependencies explicitly without recursion.
- `solveOptimized` applies the storage reduction or proven alternative described below.

The recursive and memoized entry points share the same recurrence helper with a `cached` flag. When false, the map stays nil and no writes occur; when true, answers are saved. Sharing the recurrence makes the effect of caching visible without duplicating the algorithm. Recursion is a learning baseline and can be too slow or too deep for large inputs.

## Dry run

| Item for [0,1], target 1 | ways[0] | ways[1] |
| --- | --- | --- |
| Before items | 1 | 0 |
| Zero | 2 | 0 |
| One | 2 | 2 |

## Complexity by implementation

| Entry point | Time | Additional storage, including recursion |
| --- | --- | --- |
| `solveRecursive` | O(2^n) | O(n) stack |
| `solveMemo` | O(n*(S+1)) | O(n*(S+1)) |
| `solveTabulated` | O(n*(T+1)) | O(n*(T+1)) |
| `solveOptimized` | O(n*(T+1)) | O(T+1) |

Where not defined otherwise, n is input length; m and n are the two string/grid dimensions, r is the number of triangle rows, and k is the number of choices/items. Bounds are worst-case unless stated. Returned output is listed explicitly where it dominates storage; input storage is excluded. Map operations assume expected constant time, with string hashing called out when it matters.

## Optimization, edge cases and Go details

S is the total sum; T is the transformed subset target. The official input has at most 20 numbers, so at most 2^20 sign assignments. Signed int loop indices allow the zero-item descending loop to terminate at -1.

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

- Why must a zero double the count even though it changes no sum?
- Explain why each base case has its chosen value rather than the default zero value.
- Point to the exact code that enforces evaluation order or prevents invalid choices.
- Change one input constraint and explain which part of the state or numeric representation must change.
- Rebuild the solution without opening this page, then record the attempt in [NOTES.md](../../NOTES.md).

Reference code is available for comparison; it does not mark the exercise mastered.
