# Q6. 1025. Divisor Game — worked solution

[Question](../README.md) · [DP index](../../README.md) · [All solutions](../../SOLUTIONS.md) · [Go source](main.go) · [Tests](main_test.go) · [Revision notes](../../NOTES.md)

## Problem and input contract

Players subtract a positive proper divisor of n in turn; decide whether the first player can force a win.

[Official statement and constraints](https://leetcode.com/problems/divisor-game/). The reference API uses `(n int) → bool`. Unless an extension is explicitly described below, use inputs within the statement’s constraints. All variants preserve their input.

## State, recurrence and correctness

win(k) is true if a legal divisor move leaves the opponent a losing state. One such move suffices; if all successors win, this state loses. The base k=1 has no move. For the shortcut, even k can subtract 1 to reach an odd value. Every divisor of odd k is odd, so every move from an odd k reaches an even value. Induction starting at 1 proves even states win and odd states lose.

**Recurrence to connect with the exercise:** win[n] is true if some divisor x with 0<x<n and n%x==0 leads to !win[n-x]; win[1]=false. Prove the parity shortcut afterwards.

## From recursion to tabulation

The [source](main.go) exposes separate entry points so you can compare approaches directly:

- `solveRecursive` runs the uncached recurrence on small inputs.
- `solveMemo` runs that recurrence with a cache local to one call. A comma-ok lookup distinguishes zero/false answers from missing states.
- `solveTabulated` fills the dependencies explicitly without recursion.
- `solveOptimized` applies the storage reduction or proven alternative described below.

The recursive and memoized entry points share the same recurrence helper with a `cached` flag. When false, the map stays nil and no writes occur; when true, answers are saved. Sharing the recurrence makes the effect of caching visible without duplicating the algorithm. Recursion is a learning baseline and can be too slow or too deep for large inputs.

## Dry run

| n | Relevant move | Outcome |
| --- | --- | --- |
| 1 | None | Lose |
| 2 | Subtract 1 → 1 | Win |
| 3 | Subtract 1 → 2 | Lose |
| 4 | Subtract 1 → 3 | Win |

## Complexity by implementation

| Entry point | Time | Additional storage, including recursion |
| --- | --- | --- |
| `solveRecursive` | O(n*2^n) conservative bound | O(n) stack |
| `solveMemo` | O(n^2) | O(n) |
| `solveTabulated` | O(n^2) | O(n) |
| `solveOptimized` | O(1) | O(1) |

Where not defined otherwise, n is input length; m and n are the two string/grid dimensions, r is the number of triangle rows, and k is the number of choices/items. Bounds are worst-case unless stated. Returned output is listed explicitly where it dominates storage; input storage is excluded. Map operations assume expected constant time, with string hashing called out when it matters.

## Optimization, edge cases and Go details

Parity is a proof-based alternative. Cached false values use comma-ok presence checks, so losing states are not recomputed.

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

- Why does one move to a losing state suffice?
- Explain why each base case has its chosen value rather than the default zero value.
- Point to the exact code that enforces evaluation order or prevents invalid choices.
- Change one input constraint and explain which part of the state or numeric representation must change.
- Rebuild the solution without opening this page, then record the attempt in [NOTES.md](../../NOTES.md).

Reference code is available for comparison; it does not mark the exercise mastered.
