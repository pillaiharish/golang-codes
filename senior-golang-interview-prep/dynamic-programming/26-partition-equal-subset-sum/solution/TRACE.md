# Q26. 416. Partition Equal Subset Sum — execution trace

[Explanation and code](README.md) · [Demo runner](main.go)

Input passed to each version:

```go
[]int{1,2,3}
```

Expected result: `true`.

These records come from running temporary instrumented copies of the numbered source files. The solution files themselves contain no logging framework. Calls show integer state arguments; arrays and strings are the unchanged inputs above. A return belongs to the most recently entered call that has not returned yet. Table/rolling records show a value immediately after its assignment. Zero-initialized cells may not appear until they are explicitly changed.

## Recursive

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `call solveRecursive()` | — |
| 2 | `call recurse(index=0, left=3)` | — |
| 3 | `call recurse(index=1, left=3)` | — |
| 4 | `call recurse(index=2, left=3)` | — |
| 5 | `call recurse(index=3, left=3)` | — |
| 6 | `return recurse` | `false` |
| 7 | `call recurse(index=3, left=0)` | — |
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
| 2 | `call memoHelper(index=0, left=3)` | — |
| 3 | `call memoHelper(index=1, left=3)` | — |
| 4 | `call memoHelper(index=2, left=3)` | — |
| 5 | `call memoHelper(index=3, left=3)` | — |
| 6 | `return memoHelper` | `false` |
| 7 | `call memoHelper(index=3, left=0)` | — |
| 8 | `return memoHelper` | `true` |
| 9 | `return memoHelper` | `true` |
| 10 | `return memoHelper` | `true` |
| 11 | `return memoHelper` | `true` |
| 12 | `return solveMemo` | `true` |

Final result: **`true`**.

## Tabulated

Reject odd total, then target half the sum. In the 1D version, amounts descend to prevent reusing an item.

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `start` | `solveTabulated` |
| 2 | `dp[0][0]` | `true` |
| 3 | `dp[1][0]` | `true` |
| 4 | `dp[2][0]` | `true` |
| 5 | `dp[3][0]` | `true` |
| 6 | `dp[1][1]` | `true` |
| 7 | `dp[1][2]` | `false` |
| 8 | `dp[1][3]` | `false` |
| 9 | `dp[2][1]` | `true` |
| 10 | `dp[2][2]` | `true` |
| 11 | `dp[2][3]` | `true` |
| 12 | `dp[3][1]` | `true` |
| 13 | `dp[3][2]` | `true` |
| 14 | `dp[3][3]` | `true` |

Final result: **`true`**.

## Optimized

T is half the total. The [2,2,3,5] test exposes incorrect reuse: target 6 must not be formed by repeatedly taking a single 2 or 3. Cached false states are distinguished from missing states.

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `start` | `solveOptimized` |
| 2 | `target` | `3` |
| 3 | `dp[0]` | `true` |
| 4 | `dp[3]` | `false` |
| 5 | `dp[2]` | `false` |
| 6 | `dp[1]` | `true` |
| 7 | `dp[3]` | `true` |
| 8 | `dp[2]` | `true` |
| 9 | `dp[3]` | `true` |

Final result: **`true`**.

Try changing one value in `main.go`, predict which state changes first, then run the program and check your final answer. The trace above is a recorded example, not runtime logging enabled in the solution.
