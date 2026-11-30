# Q43. 97. Interleaving String — execution trace

[Explanation and code](README.md) · [Demo runner](main.go)

Input passed to each version:

```go
"ab","cd","acbd"
```

Expected result: `true`.

These records come from running temporary instrumented copies of the numbered source files. The solution files themselves contain no logging framework. Calls show integer state arguments; arrays and strings are the unchanged inputs above. A return belongs to the most recently entered call that has not returned yet. Table/rolling records show a value immediately after its assignment. Zero-initialized cells may not appear until they are explicitly changed.

## Recursive

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `call solveRecursive()` | — |
| 2 | `call recurse(firstIndex=0, secondIndex=0)` | — |
| 3 | `call recurse(firstIndex=1, secondIndex=0)` | — |
| 4 | `call recurse(firstIndex=1, secondIndex=1)` | — |
| 5 | `call recurse(firstIndex=2, secondIndex=1)` | — |
| 6 | `call recurse(firstIndex=2, secondIndex=2)` | — |
| 7 | `return recurse` | `true` |
| 8 | `return recurse` | `true` |
| 9 | `return recurse` | `true` |
| 10 | `return recurse` | `true` |
| 11 | `return recurse` | `true` |
| 12 | `return solveRecursive` | `true` |

Final result: **`true`**.

## Memo

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `call solveMemo()` | — |
| 2 | `call memoHelper(firstIndex=0, secondIndex=0)` | — |
| 3 | `call memoHelper(firstIndex=1, secondIndex=0)` | — |
| 4 | `call memoHelper(firstIndex=1, secondIndex=1)` | — |
| 5 | `call memoHelper(firstIndex=2, secondIndex=1)` | — |
| 6 | `call memoHelper(firstIndex=2, secondIndex=2)` | — |
| 7 | `return memoHelper` | `true` |
| 8 | `return memoHelper` | `true` |
| 9 | `return memoHelper` | `true` |
| 10 | `return memoHelper` | `true` |
| 11 | `return memoHelper` | `true` |
| 12 | `return solveMemo` | `true` |

Final result: **`true`**.

## Tabulated

The table marks reachable prefix pairs. Character position in merged is always i+j.

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `start` | `solveTabulated` |
| 2 | `dp[0][0]` | `true` |
| 3 | `dp[1][0]` | `true` |
| 4 | `dp[1][1]` | `true` |
| 5 | `dp[2][1]` | `true` |
| 6 | `dp[2][2]` | `true` |

Final result: **`true`**.

## Optimized

The source strings can be swapped because interleaving is symmetric between them. Rolling dp[j] comes from the old row (consume a), and dp[j-1] comes from the current row (consume b).

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `start` | `solveOptimized` |
| 2 | `dp[0]` | `true` |
| 3 | `dp[1]` | `false` |
| 4 | `dp[2]` | `false` |
| 5 | `dp[0]` | `true` |
| 6 | `dp[1]` | `true` |
| 7 | `dp[2]` | `false` |
| 8 | `dp[0]` | `false` |
| 9 | `dp[1]` | `true` |
| 10 | `dp[2]` | `true` |

Final result: **`true`**.

Try changing one value in `main.go`, predict which state changes first, then run the program and check your final answer. The trace above is a recorded example, not runtime logging enabled in the solution.
