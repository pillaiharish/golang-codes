# Q45. 44. Wildcard Matching — worked solution

[Question](../README.md) · [DP index](../../README.md) · [All solutions](../../SOLUTIONS.md) · [Go source](main.go) · [Tests](main_test.go) · [Revision notes](../../NOTES.md)

## Problem and input contract

Match the entire text with '?' for one arbitrary character and '*' for any sequence, including empty.

[Official statement and constraints](https://leetcode.com/problems/wildcard-matching/). The reference API uses `(s string, p string) → bool`. Unless an extension is explicitly described below, use inputs within the statement’s constraints. All variants preserve their input.

## State, recurrence and correctness

match(i,j) requires a whole-string match. A wildcard star either matches no character (advance only the pattern) or consumes one text character and remains available. A question mark or matching literal consumes one character from both. These two star choices cover every possible matched length. An exhausted pattern requires exhausted text; empty text matches only a suffix of stars.

**Recurrence to connect with the exercise:** For '*', combine skipping the star with consuming one character while retaining it; for literals/'?', use the diagonal. Empty text matches only an all-star prefix.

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
| "abc" / "a?*" | Literal a matches |
| "bc" / "?*" | ? consumes b |
| "c" / "*" | * consumes c |
| Empty / "*" | Skip * |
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

Here star stands alone for any sequence, unlike regex star. Consecutive stars are legal and handled without special preprocessing. Two rows preserve the current-row skip-star state and the next-row consume-character state.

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

- How does this star differ from a regex star?
- Explain why each base case has its chosen value rather than the default zero value.
- Point to the exact code that enforces evaluation order or prevents invalid choices.
- Change one input constraint and explain which part of the state or numeric representation must change.
- Rebuild the solution without opening this page, then record the attempt in [NOTES.md](../../NOTES.md).

Reference code is available for comparison; it does not mark the exercise mastered.
