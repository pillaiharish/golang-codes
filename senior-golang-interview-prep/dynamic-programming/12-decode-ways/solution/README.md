# Q12. 91. Decode Ways — worked solution

[Question](../README.md) · [DP index](../../README.md) · [All solutions](../../SOLUTIONS.md) · [Go source](main.go) · [Tests](main_test.go) · [Revision notes](../../NOTES.md)

## Problem and input contract

Count decodings of a digit string using 1 through 26 as letters; zero is not a standalone code.

[Official statement and constraints](https://leetcode.com/problems/decode-ways/). The reference API uses `(s string) → int`. Unless an extension is explicitly described below, use inputs within the statement’s constraints. All variants preserve their input.

## State, recurrence and correctness

ways(i) counts complete decodings of s[i:]. A nonzero first digit can stand alone. A pair is another disjoint choice only from 10 through 26. Reaching the end completes one construction; a leading zero completes none. The backward table and rolling implementation preserve that suffix meaning. The pair helper assumes digit-only input.

**Recurrence to connect with the exercise:** dp[0]=1; add dp[i-1] for a nonzero final digit and dp[i-2] for a final pair from 10 through 26.

## From recursion to tabulation

The [source](main.go) exposes separate entry points so you can compare approaches directly:

- `solveRecursive` runs the uncached recurrence on small inputs.
- `solveMemo` runs that recurrence with a cache local to one call. A comma-ok lookup distinguishes zero/false answers from missing states.
- `solveTabulated` fills the dependencies explicitly without recursion.
- `solveOptimized` applies the storage reduction or proven alternative described below.

The recursive and memoized entry points share the same recurrence helper with a `cached` flag. When false, the map stays nil and no writes occur; when true, answers are saved. Sharing the recurrence makes the effect of caching visible without duplicating the algorithm. Recursion is a learning baseline and can be too slow or too deep for large inputs.

## Dry run

| Suffix of "111" | Calculation | Ways |
| --- | --- | --- |
| Empty | Completed decoding | 1 |
| "1" | Single digit | 1 |
| "11" | 1+1 or 11 | 2 |
| "111" | ways("11") + ways("1") | 3 |

## Complexity by implementation

| Entry point | Time | Additional storage, including recursion |
| --- | --- | --- |
| `solveRecursive` | O(2^n) | O(n) stack |
| `solveMemo` | O(n) | O(n) |
| `solveTabulated` | O(n) | O(n) |
| `solveOptimized` | O(n) | O(1) |

Where not defined otherwise, n is input length; m and n are the two string/grid dimensions, r is the number of triangle rows, and k is the number of choices/items. Bounds are worst-case unless stated. Returned output is listed explicitly where it dominates storage; input storage is excluded. Map operations assume expected constant time, with string hashing called out when it matters.

## Optimization, edge cases and Go details

The rolling pair holds answers for suffixes i+1 and i+2. Tests cover standalone zero, invalid pairs and zero that is legal only as part of 10 or 20.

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

- When does a zero invalidate one branch but permit another?
- Explain why each base case has its chosen value rather than the default zero value.
- Point to the exact code that enforces evaluation order or prevents invalid choices.
- Change one input constraint and explain which part of the state or numeric representation must change.
- Rebuild the solution without opening this page, then record the attempt in [NOTES.md](../../NOTES.md).

Reference code is available for comparison; it does not mark the exercise mastered.
