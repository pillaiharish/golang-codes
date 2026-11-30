# Q43. 97. Interleaving String — worked solution

[Question](../README.md) · [DP index](../../README.md) · [All solutions](../../SOLUTIONS.md) · [Go source](main.go) · [Tests](main_test.go) · [Revision notes](../../NOTES.md)

## Problem and input contract

Decide whether s3 can be formed by merging s1 and s2 while preserving each source’s order.

[Official statement and constraints](https://leetcode.com/problems/interleaving-string/). The reference API uses `(a string, b string, s string) → bool`. Unless an extension is explicitly described below, use inputs within the statement’s constraints. All variants preserve their input.

## State, recurrence and correctness

After consuming i characters from a and j from b, exactly i+j characters of the merged string have been consumed, so no third index is necessary. A legal next character comes from either source whose next character matches. Both options must be considered when both match; greedy first-match selection can get stuck. Total length must match before indexing. The table stores reachability of consumed-prefix pairs and initializes the all-empty state true.

**Recurrence to connect with the exercise:** Reject length mismatch; reachable[i][j] consumes i+j characters, extending from either matching source. reachable[0][0]=true.

## From recursion to tabulation

The [source](main.go) exposes separate entry points so you can compare approaches directly:

- `solveRecursive` runs the uncached recurrence on small inputs.
- `solveMemo` runs that recurrence with a cache local to one call. A comma-ok lookup distinguishes zero/false answers from missing states.
- `solveTabulated` fills the dependencies explicitly without recursion.
- `solveOptimized` applies the storage reduction or proven alternative described below.

The recursive and memoized entry points share the same recurrence helper with a `cached` flag. When false, the map stays nil and no writes occur; when true, answers are saved. Sharing the recurrence makes the effect of caching visible without duplicating the algorithm. Recursion is a learning baseline and can be too slow or too deep for large inputs.

## Dry run

| Target "acbd" prefix | Consumed from ab | Consumed from cd |
| --- | --- | --- |
| Empty | 0 | 0 |
| a | 1 | 0 |
| ac | 1 | 1 |
| acb | 2 | 1 |
| acbd | 2 | 2 |

## Complexity by implementation

| Entry point | Time | Additional storage, including recursion |
| --- | --- | --- |
| `solveRecursive` | O(2^(m+n)) | O(m+n) stack |
| `solveMemo` | O((m+1)*(n+1)) | O((m+1)*(n+1)) |
| `solveTabulated` | O((m+1)*(n+1)) | O((m+1)*(n+1)) |
| `solveOptimized` | O((m+1)*(n+1)) | O(min(m,n)+1) |

Where not defined otherwise, n is input length; m and n are the two string/grid dimensions, r is the number of triangle rows, and k is the number of choices/items. Bounds are worst-case unless stated. Returned output is listed explicitly where it dominates storage; input storage is excluded. Map operations assume expected constant time, with string hashing called out when it matters.

## Optimization, edge cases and Go details

The source strings can be swapped because interleaving is symmetric between them. Rolling dp[j] comes from the old row (consume a), and dp[j-1] comes from the current row (consume b).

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

- Why is the position in s3 determined by the other two indices?
- Explain why each base case has its chosen value rather than the default zero value.
- Point to the exact code that enforces evaluation order or prevents invalid choices.
- Change one input constraint and explain which part of the state or numeric representation must change.
- Rebuild the solution without opening this page, then record the attempt in [NOTES.md](../../NOTES.md).

Reference code is available for comparison; it does not mark the exercise mastered.
