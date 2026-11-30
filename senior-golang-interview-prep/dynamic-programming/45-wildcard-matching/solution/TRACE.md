# Q45. 44. Wildcard Matching — execution trace

[Explanation and code](README.md) · [Demo runner](main.go)

Input passed to each version:

```go
"abc","a?*"
```

Expected result: `true`.

These records come from running temporary instrumented copies of the numbered source files. The solution files themselves contain no logging framework. Calls show integer state arguments; arrays and strings are the unchanged inputs above. A return belongs to the most recently entered call that has not returned yet. Table/rolling records show a value immediately after its assignment. Zero-initialized cells may not appear until they are explicitly changed.

## Recursive

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `call solveRecursive()` | — |
| 2 | `call recurse(firstIndex=0, secondIndex=0)` | — |
| 3 | `call recurse(firstIndex=1, secondIndex=1)` | — |
| 4 | `call recurse(firstIndex=2, secondIndex=2)` | — |
| 5 | `call recurse(firstIndex=2, secondIndex=3)` | — |
| 6 | `return recurse` | `false` |
| 7 | `call recurse(firstIndex=3, secondIndex=2)` | — |
| 8 | `call recurse(firstIndex=3, secondIndex=3)` | — |
| 9 | `return recurse` | `true` |
| 10 | `return recurse` | `true` |
| 11 | `return recurse` | `true` |
| 12 | `return recurse` | `true` |
| 13 | `return recurse` | `true` |
| 14 | `return solveRecursive` | `true` |

Final result: **`true`**.

## Memo

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `call solveMemo()` | — |
| 2 | `call memoHelper(firstIndex=0, secondIndex=0)` | — |
| 3 | `call memoHelper(firstIndex=1, secondIndex=1)` | — |
| 4 | `call memoHelper(firstIndex=2, secondIndex=2)` | — |
| 5 | `call memoHelper(firstIndex=2, secondIndex=3)` | — |
| 6 | `return memoHelper` | `false` |
| 7 | `call memoHelper(firstIndex=3, secondIndex=2)` | — |
| 8 | `call memoHelper(firstIndex=3, secondIndex=3)` | — |
| 9 | `return memoHelper` | `true` |
| 10 | `return memoHelper` | `true` |
| 11 | `return memoHelper` | `true` |
| 12 | `return memoHelper` | `true` |
| 13 | `return memoHelper` | `true` |
| 14 | `return solveMemo` | `true` |

Final result: **`true`**.

## Tabulated

Fill backward. Unlike regex, * stands alone; ? consumes exactly one arbitrary character.

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `start` | `solveTabulated` |
| 2 | `dp[3][3]` | `true` |
| 3 | `dp[3][2]` | `true` |
| 4 | `dp[3][1]` | `false` |
| 5 | `dp[3][0]` | `false` |
| 6 | `dp[2][2]` | `true` |
| 7 | `dp[2][1]` | `true` |
| 8 | `dp[2][0]` | `false` |
| 9 | `dp[1][2]` | `true` |
| 10 | `dp[1][1]` | `true` |
| 11 | `dp[1][0]` | `false` |
| 12 | `dp[0][2]` | `true` |
| 13 | `dp[0][1]` | `true` |
| 14 | `dp[0][0]` | `true` |

Final result: **`true`**.

## Optimized

Here star stands alone for any sequence, unlike regex star. Consecutive stars are legal and handled without special preprocessing. Two rows preserve the current-row skip-star state and the next-row consume-character state.

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `start` | `solveOptimized` |
| 2 | `m` | `3` |
| 3 | `n` | `3` |
| 4 | `current[3]` | `true` |
| 5 | `current[2]` | `true` |
| 6 | `current[1]` | `false` |
| 7 | `current[0]` | `false` |
| 8 | `next` | `[false false true true]` |
| 9 | `current` | `[false false false false]` |
| 10 | `current[3]` | `false` |
| 11 | `current[2]` | `true` |
| 12 | `current[1]` | `true` |
| 13 | `current[0]` | `false` |
| 14 | `next` | `[false true true false]` |
| 15 | `current` | `[false false true true]` |
| 16 | `current[3]` | `false` |
| 17 | `current[2]` | `true` |
| 18 | `current[1]` | `true` |
| 19 | `current[0]` | `false` |
| 20 | `next` | `[false true true false]` |
| 21 | `current` | `[false true true false]` |
| 22 | `current[3]` | `false` |
| 23 | `current[2]` | `true` |
| 24 | `current[1]` | `true` |
| 25 | `current[0]` | `true` |
| 26 | `next` | `[true true true false]` |
| 27 | `current` | `[false true true false]` |

Final result: **`true`**.

Try changing one value in `main.go`, predict which state changes first, then run the program and check your final answer. The trace above is a recorded example, not runtime logging enabled in the solution.
