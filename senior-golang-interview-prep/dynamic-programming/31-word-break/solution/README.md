# Q31. 139. Word Break — worked solution

[Question](../README.md) · [DP index](../../README.md) · [All solutions](../../SOLUTIONS.md) · [Go source](main.go) · [Tests](main_test.go) · [Revision notes](../../NOTES.md)

## Problem and input contract

Decide whether a string can be segmented into dictionary words, with words reusable.

[Official statement and constraints](https://leetcode.com/problems/word-break/). The reference API uses `(s string, words []string) → bool`. Unless an extension is explicitly described below, use inputs within the statement’s constraints. All variants preserve their input.

## State, recurrence and correctness

A valid segmentation has a first dictionary word followed by a valid suffix. Recursion tries every possible first endpoint and advances only on nonempty substrings, so words can be reused without a cycle. Cache both true and false suffix results. The table reverses the viewpoint: a valid prefix ends with a dictionary word after a valid earlier prefix. Bounding candidate word length removes splits that cannot match any dictionary entry.

**Recurrence to connect with the exercise:** ok[0]=true; ok[i] holds if some j<i has ok[j] and s[j:i] in the dictionary.

## From recursion to tabulation

The [source](main.go) exposes separate entry points so you can compare approaches directly:

- `solveRecursive` runs the uncached recurrence on small inputs.
- `solveMemo` runs that recurrence with a cache local to one call. A comma-ok lookup distinguishes zero/false answers from missing states.
- `solveTabulated` fills the dependencies explicitly without recursion.
- `solveOptimized` applies the storage reduction or proven alternative described below.

The recursive and memoized entry points share the same recurrence helper with a `cached` flag. When false, the map stays nil and no writes occur; when true, answers are saved. Sharing the recurrence makes the effect of caching visible without duplicating the algorithm. Recursion is a learning baseline and can be too slow or too deep for large inputs.

## Dry run

| Prefix of "gogo" | Reason | Valid |
| --- | --- | --- |
| Empty | No words needed | true |
| "g" | Not a word | false |
| "go" | Empty + "go" | true |
| "gog" | No valid split | false |
| "gogo" | "go" + "go" | true |

## Complexity by implementation

| Entry point | Time | Additional storage, including recursion |
| --- | --- | --- |
| `solveRecursive` | O(n^2*2^n) conservative hashing bound | O(n) stack + dictionary |
| `solveMemo` | O(n^3) character work; O(n^2) split checks | O(n) + dictionary |
| `solveTabulated` | O(n^3) character work; O(n^2) split checks | O(n) + dictionary |
| `solveOptimized` | O(n*L^2) character work; O(n*L) checks | O(n) + dictionary |

Where not defined otherwise, n is input length; m and n are the two string/grid dimensions, r is the number of triangle rows, and k is the number of choices/items. Bounds are worst-case unless stated. Returned output is listed explicitly where it dominates storage; input storage is excluded. Map operations assume expected constant time, with string hashing called out when it matters.

## Optimization, edge cases and Go details

L is the maximum word length capped by n; dictionary construction adds its total character cost. Go substrings do not copy bytes, but map lookup hashes their contents. The optimized variant reduces candidate lengths, not DP storage.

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

- How do you distinguish an uncomputed false result from a computed false result?
- Explain why each base case has its chosen value rather than the default zero value.
- Point to the exact code that enforces evaluation order or prevents invalid choices.
- Change one input constraint and explain which part of the state or numeric representation must change.
- Rebuild the solution without opening this page, then record the attempt in [NOTES.md](../../NOTES.md).

Reference code is available for comparison; it does not mark the exercise mastered.
