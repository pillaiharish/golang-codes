# Q19. 63. Unique Paths II — execution trace

[Explanation and code](README.md) · [Demo runner](main.go)

Input passed to each version:

```go
[][]int{{0,1},{0,0}}
```

Expected result: `1`.

These records come from running temporary instrumented copies of the numbered source files. The solution files themselves contain no logging framework. Calls show integer state arguments; arrays and strings are the unchanged inputs above. A return belongs to the most recently entered call that has not returned yet. Table/rolling records show a value immediately after its assignment. Zero-initialized cells may not appear until they are explicitly changed.

## Recursive

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `call solveRecursive()` | — |
| 2 | `call recurse(rows=2, cols=2, row=0, col=0)` | — |
| 3 | `call recurse(rows=2, cols=2, row=1, col=0)` | — |
| 4 | `call recurse(rows=2, cols=2, row=2, col=0)` | — |
| 5 | `return recurse` | `0` |
| 6 | `call recurse(rows=2, cols=2, row=1, col=1)` | — |
| 7 | `return recurse` | `1` |
| 8 | `return recurse` | `1` |
| 9 | `call recurse(rows=2, cols=2, row=0, col=1)` | — |
| 10 | `return recurse` | `0` |
| 11 | `return recurse` | `1` |
| 12 | `return solveRecursive` | `1` |

Final result: **`1`**.

## Memo

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `call solveMemo()` | — |
| 2 | `call memoHelper(rows=2, cols=2, row=0, col=0)` | — |
| 3 | `call memoHelper(rows=2, cols=2, row=1, col=0)` | — |
| 4 | `call memoHelper(rows=2, cols=2, row=2, col=0)` | — |
| 5 | `return memoHelper` | `0` |
| 6 | `call memoHelper(rows=2, cols=2, row=1, col=1)` | — |
| 7 | `return memoHelper` | `1` |
| 8 | `return memoHelper` | `1` |
| 9 | `call memoHelper(rows=2, cols=2, row=0, col=1)` | — |
| 10 | `return memoHelper` | `0` |
| 11 | `return memoHelper` | `1` |
| 12 | `return solveMemo` | `1` |

Final result: **`1`**.

## Tabulated

The table counts prefix paths. A blocked cell resets its count to zero.

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `start` | `solveTabulated` |
| 2 | `dp[0][0]` | `1` |
| 3 | `dp[1][0]` | `1` |
| 4 | `dp[1][1]` | `0` |
| 5 | `dp[1][1]` | `1` |

Final result: **`1`**.

## Optimized

The number of bits per big.Int also affects arithmetic time and storage. An obstacle must clear an old rolling value rather than merely skipping its update.

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `start` | `solveOptimized` |
| 2 | `cols` | `2` |
| 3 | `dp[0]` | `1` |
| 4 | `dp[1]` | `0` |
| 5 | `dp[1]` | `1` |

Final result: **`1`**.

Try changing one value in `main.go`, predict which state changes first, then run the program and check your final answer. The trace above is a recorded example, not runtime logging enabled in the solution.
