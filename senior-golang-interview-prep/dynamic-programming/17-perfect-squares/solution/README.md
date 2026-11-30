# Q17. 279. Perfect Squares — worked solution

[Question](../README.md) · [DP index](../../README.md) · [All solutions](../../SOLUTIONS.md) · [Go source](main.go) · [Tests](main_test.go) · [Revision notes](../../NOTES.md)

## Problem and input contract

Find the fewest positive perfect squares whose sum equals n.

[Official statement and constraints](https://leetcode.com/problems/perfect-squares/). The reference API uses `(n int) → int`. Unless an extension is explicitly described below, use inputs within the statement’s constraints. All variants preserve their input.

## State, recurrence and correctness

best(a) is the fewest squares that sum to a. Choosing any final square q*q leaves amount a-q*q, a smaller state; add one for that square. Zero needs no terms. Initializing best to a is safe because a copies of 1 always form a. Iterating amounts upward makes all candidate remainders available.

**Recurrence to connect with the exercise:** dp[0]=0; dp[a]=1+min(dp[a-q*q]) over q*q<=a.

## From recursion to tabulation

The [source](main.go) exposes separate entry points so you can compare approaches directly:

- `solveRecursive` runs the uncached recurrence on small inputs.
- `solveMemo` runs that recurrence with a cache local to one call. A comma-ok lookup distinguishes zero/false answers from missing states.
- `solveTabulated` fills the dependencies explicitly without recursion.

The recursive and memoized entry points share the same recurrence helper with a `cached` flag. When false, the map stays nil and no writes occur; when true, answers are saved. Sharing the recurrence makes the effect of caching visible without duplicating the algorithm. Recursion is a learning baseline and can be too slow or too deep for large inputs.

## Dry run

| Amount | Useful decomposition | Fewest squares |
| --- | --- | --- |
| 4 | 4 | 1 |
| 9 | 9 | 1 |
| 12 | 4+4+4 | 3 |
| 13 | 9+4 | 2 |

## Complexity by implementation

| Entry point | Time | Additional storage, including recursion |
| --- | --- | --- |
| `solveRecursive` | O(n*2^n) conservative bound | O(n) stack |
| `solveMemo` | O(n*sqrt(n)) | O(n) |
| `solveTabulated` | O(n*sqrt(n)) | O(n) |

Where not defined otherwise, n is input length; m and n are the two string/grid dimensions, r is the number of triangle rows, and k is the number of choices/items. Bounds are worst-case unless stated. Returned output is listed explicitly where it dominates storage; input storage is excluded. Map operations assume expected constant time, with string hashing called out when it matters.

## Optimization, edge cases and Go details

No constant-size rolling window follows from this recurrence: arbitrary square offsets refer to older amounts. Number-theory alternatives are outside this implementation; the complete tabulation is the final DP version.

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

- Why can the same square be selected again?
- Explain why each base case has its chosen value rather than the default zero value.
- Point to the exact code that enforces evaluation order or prevents invalid choices.
- Change one input constraint and explain which part of the state or numeric representation must change.
- Rebuild the solution without opening this page, then record the attempt in [NOTES.md](../../NOTES.md).

Reference code is available for comparison; it does not mark the exercise mastered.
