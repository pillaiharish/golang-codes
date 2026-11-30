# Q36. 712. Minimum ASCII Delete Sum for Two Strings — execution trace

[Explanation and code](README.md) · [Demo runner](main.go)

Input passed to each version:

```go
"ab","b"
```

Expected result: `97`.

These records come from running temporary instrumented copies of the numbered source files. The solution files themselves contain no logging framework. Calls show integer state arguments; arrays and strings are the unchanged inputs above. A return belongs to the most recently entered call that has not returned yet. Table/rolling records show a value immediately after its assignment. Zero-initialized cells may not appear until they are explicitly changed.

## Recursive

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `call solveRecursive()` | — |
| 2 | `call recurse(firstIndex=0, secondIndex=0)` | — |
| 3 | `call recurse(firstIndex=1, secondIndex=0)` | — |
| 4 | `call recurse(firstIndex=2, secondIndex=1)` | — |
| 5 | `return recurse` | `0` |
| 6 | `return recurse` | `0` |
| 7 | `call recurse(firstIndex=0, secondIndex=1)` | — |
| 8 | `return recurse` | `195` |
| 9 | `return recurse` | `97` |
| 10 | `return solveRecursive` | `97` |

Final result: **`97`**.

## Memo

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `call solveMemo()` | — |
| 2 | `call memoHelper(firstIndex=0, secondIndex=0)` | — |
| 3 | `call memoHelper(firstIndex=1, secondIndex=0)` | — |
| 4 | `call memoHelper(firstIndex=2, secondIndex=1)` | — |
| 5 | `return memoHelper` | `0` |
| 6 | `return memoHelper` | `0` |
| 7 | `call memoHelper(firstIndex=0, secondIndex=1)` | — |
| 8 | `return memoHelper` | `195` |
| 9 | `return memoHelper` | `97` |
| 10 | `return solveMemo` | `97` |

Final result: **`97`**.

## Tabulated

Precompute suffix sums for recursive bases. The prefix table adds character weights on its empty-side borders.

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `start` | `solveTabulated` |
| 2 | `dp[1][0]` | `97` |
| 3 | `dp[2][0]` | `195` |
| 4 | `dp[0][1]` | `98` |
| 5 | `dp[1][1]` | `195` |
| 6 | `dp[2][1]` | `97` |

Final result: **`97`**.

## Optimized

The task is ASCII-specific; int(s[i]) is the deletion weight. A longest-by-length common subsequence need not maximize retained weight. The rolling table preserves the previous diagonal before replacing it.

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `start` | `solveOptimized` |
| 2 | `dp[1]` | `98` |
| 3 | `diagonal` | `0` |
| 4 | `dp[0]` | `97` |
| 5 | `old` | `98` |
| 6 | `dp[1]` | `195` |
| 7 | `diagonal` | `98` |
| 8 | `diagonal` | `97` |
| 9 | `dp[0]` | `195` |
| 10 | `old` | `195` |
| 11 | `dp[1]` | `97` |
| 12 | `diagonal` | `195` |

Final result: **`97`**.

Try changing one value in `main.go`, predict which state changes first, then run the program and check your final answer. The trace above is a recorded example, not runtime logging enabled in the solution.
