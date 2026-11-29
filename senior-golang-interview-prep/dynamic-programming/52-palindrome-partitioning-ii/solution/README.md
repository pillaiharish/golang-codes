# Q52. 132. Palindrome Partitioning II — worked solution

[Question](../README.md) · [DP index](../../README.md) · [All solutions](../../SOLUTIONS.md) · [Go source](main.go) · [Tests](main_test.go) · [Revision notes](../../NOTES.md)

## Problem and input contract

Split a nonempty string into palindromic substrings using the fewest cuts.

[Official statement and constraints](https://leetcode.com/problems/palindrome-partitioning-ii/). The reference API uses `(s string) → int`. Unless an extension is explicitly described below, use inputs within the statement’s constraints. All variants preserve their input.

## State, recurrence and correctness

Precompute which inclusive intervals are palindromes. Then pieces(i) chooses the first palindromic piece s[i:end+1], adds one, and solves the remaining suffix. Empty suffix needs zero pieces. For a nonempty string, cuts are one fewer than pieces. The optimized method discovers palindrome intervals by center expansion and updates prefix cuts directly. Every predecessor prefix ends before the current center, so its relevant palindrome centers have already been processed; this makes the one-dimensional update order valid.

**Recurrence to connect with the exercise:** Precompute palindromic intervals; pieces[0]=0; pieces[i]=min(pieces[j]+1) for palindromic s[j:i]. Return pieces[n]-1.

## From recursion to tabulation

The [source](main.go) exposes separate entry points so you can compare approaches directly:

- `solveRecursive` runs the uncached recurrence on small inputs.
- `solveMemo` runs that recurrence with a cache local to one call. A comma-ok lookup distinguishes zero/false answers from missing states.
- `solveTabulated` fills the dependencies explicitly without recursion.
- `solveOptimized` applies the storage reduction or proven alternative described below.

The recursive and memoized entry points share the same recurrence helper with a `cached` flag. When false, the map stays nil and no writes occur; when true, answers are saved. Sharing the recurrence makes the effect of caching visible without duplicating the algorithm. Recursion is a learning baseline and can be too slow or too deep for large inputs.

## Dry run

| Prefix of "aab" | Best partition | Cuts |
| --- | --- | --- |
| "a" | a | 0 |
| "aa" | aa | 0 |
| "aab" | aa / b | 1 |

## Complexity by implementation

| Entry point | Time | Additional storage, including recursion |
| --- | --- | --- |
| `solveRecursive` | O(n*2^n+n^2) upper bound | O(n^2) palindrome table + O(n) stack |
| `solveMemo` | O(n^2) | O(n^2) |
| `solveTabulated` | O(n^2) | O(n^2) |
| `solveOptimized` | O(n^2) | O(n) |

Where not defined otherwise, n is input length; m and n are the two string/grid dimensions, r is the number of triangle rows, and k is the number of choices/items. Bounds are worst-case unless stated. Returned output is listed explicitly where it dominates storage; input storage is excluded. Map operations assume expected constant time, with string hashing called out when it matters.

## Optimization, edge cases and Go details

The recursive baseline enumerates partitions but uses a precomputed palindrome predicate. In the center-based version cuts[0]=-1 makes a palindrome starting at zero need no cut. Empty input returns zero as a supported extension.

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

- Why are cuts one fewer than the number of pieces?
- Explain why each base case has its chosen value rather than the default zero value.
- Point to the exact code that enforces evaluation order or prevents invalid choices.
- Change one input constraint and explain which part of the state or numeric representation must change.
- Rebuild the solution without opening this page, then record the attempt in [NOTES.md](../../NOTES.md).

Reference code is available for comparison; it does not mark the exercise mastered.
