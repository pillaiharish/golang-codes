# Q27. 494. Target Sum — execution trace

[Explanation and code](README.md) · [Demo runner](main.go)

Input passed to each version:

```go
[]int{0,1},1
```

Expected result: `2`.

These records come from running temporary instrumented copies of the numbered source files. The solution files themselves contain no logging framework. Calls show integer state arguments; arrays and strings are the unchanged inputs above. A return belongs to the most recently entered call that has not returned yet. Table/rolling records show a value immediately after its assignment. Zero-initialized cells may not appear until they are explicitly changed.

## Recursive

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `call solveRecursive(target=1)` | — |
| 2 | `call recurse(target=1, index=0, total=0)` | — |
| 3 | `call recurse(target=1, index=1, total=0)` | — |
| 4 | `call recurse(target=1, index=2, total=1)` | — |
| 5 | `return recurse` | `1` |
| 6 | `call recurse(target=1, index=2, total=-1)` | — |
| 7 | `return recurse` | `0` |
| 8 | `return recurse` | `1` |
| 9 | `call recurse(target=1, index=1, total=0)` | — |
| 10 | `call recurse(target=1, index=2, total=1)` | — |
| 11 | `return recurse` | `1` |
| 12 | `call recurse(target=1, index=2, total=-1)` | — |
| 13 | `return recurse` | `0` |
| 14 | `return recurse` | `1` |
| 15 | `return recurse` | `2` |
| 16 | `return solveRecursive` | `2` |

Final result: **`2`**.

## Memo

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `call solveMemo(target=1)` | — |
| 2 | `call memoHelper(target=1, index=0, total=0)` | — |
| 3 | `call memoHelper(target=1, index=1, total=0)` | — |
| 4 | `call memoHelper(target=1, index=2, total=1)` | — |
| 5 | `return memoHelper` | `1` |
| 6 | `call memoHelper(target=1, index=2, total=-1)` | — |
| 7 | `return memoHelper` | `0` |
| 8 | `return memoHelper` | `1` |
| 9 | `call memoHelper(target=1, index=1, total=0)` | — |
| 10 | `memo hit` | `reuse saved answer` |
| 11 | `return memoHelper` | `1` |
| 12 | `return memoHelper` | `2` |
| 13 | `return solveMemo` | `2` |

Final result: **`2`**.

## Tabulated

For the table use subset target (sum+target)/2, after range/parity checks. Each zero doubles counts.

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `start` | `solveTabulated` |
| 2 | `dp[0][0]` | `1` |
| 3 | `dp[1][0]` | `1` |
| 4 | `dp[1][0]` | `2` |
| 5 | `dp[1][1]` | `0` |
| 6 | `dp[1][1]` | `0` |
| 7 | `dp[2][0]` | `2` |
| 8 | `dp[2][1]` | `0` |
| 9 | `dp[2][1]` | `2` |

Final result: **`2`**.

## Optimized

S is the total sum; T is the transformed subset target. The official input has at most 20 numbers, so at most 2^20 sign assignments. Signed int loop indices allow the zero-item descending loop to terminate at -1.

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `start` | `solveOptimized` |
| 2 | `goal` | `1` |
| 3 | `dp[0]` | `1` |
| 4 | `dp[1]` | `0` |
| 5 | `dp[0]` | `2` |
| 6 | `dp[1]` | `2` |

Final result: **`2`**.

Try changing one value in `main.go`, predict which state changes first, then run the program and check your final answer. The trace above is a recorded example, not runtime logging enabled in the solution.
