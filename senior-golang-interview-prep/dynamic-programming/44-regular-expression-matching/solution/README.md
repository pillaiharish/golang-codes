# Q44. 10. Regular Expression Matching — worked solution

[Question](../README.md) · [DP index](../../README.md) · [All solutions](../../SOLUTIONS.md) · [Go source](main.go) · [Tests](main_test.go) · [Revision notes](../../NOTES.md)

## Problem and input contract

Match the entire text against a valid pattern where '.' matches one character and '*' repeats the preceding element zero or more times.

[Official statement and constraints](https://leetcode.com/problems/regular-expression-matching/). The reference API uses `(s string, p string) → bool`. Unless an extension is explicitly described below, use inputs within the statement’s constraints. All variants preserve their input.

## State, recurrence and correctness

match(i,j) asks whether the entire text suffix matches the entire pattern suffix. A literal or dot consumes one character. When the next pattern character is star, either skip the element/star pair (zero repetitions) or consume one matching text character while retaining the pair (more repetitions). Exhausting the pattern succeeds only if the text is also exhausted. Empty text can match a sequence of zero-repeat pairs; the table computes these states instead of assuming every empty row is false.

**Recurrence to connect with the exercise:** For '*', either ignore its preceding element (j-2) or consume one matching text character and retain j; initialize empty-text matches from repeated pairs.

## From recursion to tabulation

The [source](main.go) exposes separate entry points so you can compare approaches directly:

- `solveRecursive` runs the uncached recurrence on small inputs.
- `solveMemo` runs that recurrence with a cache local to one call. A comma-ok lookup distinguishes zero/false answers from missing states.
- `solveTabulated` fills the dependencies explicitly without recursion.
- `solveOptimized` applies the storage reduction or proven alternative described below.

The recursive and memoized entry points share the same recurrence helper with a `cached` flag. When false, the map stays nil and no writes occur; when true, answers are saved. Sharing the recurrence makes the effect of caching visible without duplicating the algorithm. Recursion is a learning baseline and can be too slow or too deep for large inputs.

## Dry run

| Text / pattern suffix | Choice |
| --- | --- |
| "aab" / "c*a*b" | Skip c* |
| "aab" / "a*b" | Consume one a, retain a* |
| "ab" / "a*b" | Consume another a |
| "b" / "a*b" | Skip a*, then match b |
| Empty / empty | true |

## Complexity by implementation

| Entry point | Time | Additional storage, including recursion |
| --- | --- | --- |
| `solveRecursive` | O(2^(m+n)) upper bound | O(m+n) stack |
| `solveMemo` | O((m+1)*(n+1)) | O((m+1)*(n+1)) |
| `solveTabulated` | O((m+1)*(n+1)) | O((m+1)*(n+1)) |
| `solveOptimized` | O((m+1)*(n+1)) | O(n+1) |

Where not defined otherwise, n is input length; m and n are the two string/grid dimensions, r is the number of triangle rows, and k is the number of choices/items. Bounds are worst-case unless stated. Returned output is listed explicitly where it dominates storage; input storage is excluded. Map operations assume expected constant time, with string hashing called out when it matters.

## Optimization, edge cases and Go details

The official pattern is valid: star repeats a preceding element, never an arbitrary substring by itself. This is not a general Go regexp parser. Rows move backward and pattern positions move backward; the current row supplies j+2 and the next row supplies consumed-text states.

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

- Why does skipping an x* pair move two pattern positions?
- Explain why each base case has its chosen value rather than the default zero value.
- Point to the exact code that enforces evaluation order or prevents invalid choices.
- Change one input constraint and explain which part of the state or numeric representation must change.
- Rebuild the solution without opening this page, then record the attempt in [NOTES.md](../../NOTES.md).

Reference code is available for comparison; it does not mark the exercise mastered.
