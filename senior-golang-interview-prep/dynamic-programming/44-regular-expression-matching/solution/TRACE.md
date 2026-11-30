# Q44. 10. Regular Expression Matching — execution trace

[Explanation and code](README.md) · [Demo runner](main.go)

Input passed to each version:

```go
"aaa","a*"
```

Expected result: `true`.

These records come from running temporary instrumented copies of the numbered source files. The solution files themselves contain no logging framework. Calls show integer state arguments; arrays and strings are the unchanged inputs above. A return belongs to the most recently entered call that has not returned yet. Table/rolling records show a value immediately after its assignment. Zero-initialized cells may not appear until they are explicitly changed.

## Recursive

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `call solveRecursive()` | — |
| 2 | `call recurse(firstIndex=0, secondIndex=0)` | — |
| 3 | `call recurse(firstIndex=0, secondIndex=2)` | — |
| 4 | `return recurse` | `false` |
| 5 | `call recurse(firstIndex=1, secondIndex=0)` | — |
| 6 | `call recurse(firstIndex=1, secondIndex=2)` | — |
| 7 | `return recurse` | `false` |
| 8 | `call recurse(firstIndex=2, secondIndex=0)` | — |
| 9 | `call recurse(firstIndex=2, secondIndex=2)` | — |
| 10 | `return recurse` | `false` |
| 11 | `call recurse(firstIndex=3, secondIndex=0)` | — |
| 12 | `call recurse(firstIndex=3, secondIndex=2)` | — |
| 13 | `return recurse` | `true` |
| 14 | `return recurse` | `true` |
| 15 | `return recurse` | `true` |
| 16 | `return recurse` | `true` |
| 17 | `return recurse` | `true` |
| 18 | `return solveRecursive` | `true` |

Final result: **`true`**.

## Memo

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `call solveMemo()` | — |
| 2 | `call memoHelper(firstIndex=0, secondIndex=0)` | — |
| 3 | `call memoHelper(firstIndex=0, secondIndex=2)` | — |
| 4 | `return memoHelper` | `false` |
| 5 | `call memoHelper(firstIndex=1, secondIndex=0)` | — |
| 6 | `call memoHelper(firstIndex=1, secondIndex=2)` | — |
| 7 | `return memoHelper` | `false` |
| 8 | `call memoHelper(firstIndex=2, secondIndex=0)` | — |
| 9 | `call memoHelper(firstIndex=2, secondIndex=2)` | — |
| 10 | `return memoHelper` | `false` |
| 11 | `call memoHelper(firstIndex=3, secondIndex=0)` | — |
| 12 | `call memoHelper(firstIndex=3, secondIndex=2)` | — |
| 13 | `return memoHelper` | `true` |
| 14 | `return memoHelper` | `true` |
| 15 | `return memoHelper` | `true` |
| 16 | `return memoHelper` | `true` |
| 17 | `return memoHelper` | `true` |
| 18 | `return solveMemo` | `true` |

Final result: **`true`**.

## Tabulated

Work backward over text and pattern. Ordinary literal/dot consumes both; star needs current-row j+2 or next-row j.

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `start` | `solveTabulated` |
| 2 | `dp[3][2]` | `true` |
| 3 | `dp[3][1]` | `false` |
| 4 | `dp[3][0]` | `true` |
| 5 | `dp[2][1]` | `false` |
| 6 | `dp[2][0]` | `true` |
| 7 | `dp[1][1]` | `false` |
| 8 | `dp[1][0]` | `true` |
| 9 | `dp[0][1]` | `false` |
| 10 | `dp[0][0]` | `true` |

Final result: **`true`**.

## Optimized

The official pattern is valid: star repeats a preceding element, never an arbitrary substring by itself. This is not a general Go regexp parser. Rows move backward and pattern positions move backward; the current row supplies j+2 and the next row supplies consumed-text states.

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `start` | `solveOptimized` |
| 2 | `m` | `3` |
| 3 | `n` | `2` |
| 4 | `current[2]` | `true` |
| 5 | `matched` | `false` |
| 6 | `current[1]` | `false` |
| 7 | `matched` | `false` |
| 8 | `current[0]` | `true` |
| 9 | `next` | `[true false true]` |
| 10 | `current` | `[false false false]` |
| 11 | `current[2]` | `false` |
| 12 | `matched` | `false` |
| 13 | `current[1]` | `false` |
| 14 | `matched` | `true` |
| 15 | `current[0]` | `true` |
| 16 | `next` | `[true false false]` |
| 17 | `current` | `[true false true]` |
| 18 | `current[2]` | `false` |
| 19 | `matched` | `false` |
| 20 | `current[1]` | `false` |
| 21 | `matched` | `true` |
| 22 | `current[0]` | `true` |
| 23 | `next` | `[true false false]` |
| 24 | `current` | `[true false false]` |
| 25 | `current[2]` | `false` |
| 26 | `matched` | `false` |
| 27 | `current[1]` | `false` |
| 28 | `matched` | `true` |
| 29 | `current[0]` | `true` |
| 30 | `next` | `[true false false]` |
| 31 | `current` | `[true false false]` |

Final result: **`true`**.

Try changing one value in `main.go`, predict which state changes first, then run the program and check your final answer. The trace above is a recorded example, not runtime logging enabled in the solution.
