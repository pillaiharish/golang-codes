# Q32. 300. Longest Increasing Subsequence — execution trace

[Explanation and code](README.md) · [Demo runner](main.go)

Input passed to each version:

```go
[]int{3,1,2,5}
```

Expected result: `3`.

These records come from running temporary instrumented copies of the numbered source files. The solution files themselves contain no logging framework. Calls show integer state arguments; arrays and strings are the unchanged inputs above. A return belongs to the most recently entered call that has not returned yet. Table/rolling records show a value immediately after its assignment. Zero-initialized cells may not appear until they are explicitly changed.

## Recursive

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `call solveRecursive()` | — |
| 2 | `call lisEndingRecursive(index=0)` | — |
| 3 | `return lisEndingRecursive` | `1` |
| 4 | `call lisEndingRecursive(index=1)` | — |
| 5 | `return lisEndingRecursive` | `1` |
| 6 | `call lisEndingRecursive(index=2)` | — |
| 7 | `call lisEndingRecursive(index=1)` | — |
| 8 | `return lisEndingRecursive` | `1` |
| 9 | `return lisEndingRecursive` | `2` |
| 10 | `call lisEndingRecursive(index=3)` | — |
| 11 | `call lisEndingRecursive(index=0)` | — |
| 12 | `return lisEndingRecursive` | `1` |
| 13 | `call lisEndingRecursive(index=1)` | — |
| 14 | `return lisEndingRecursive` | `1` |
| 15 | `call lisEndingRecursive(index=2)` | — |
| 16 | `call lisEndingRecursive(index=1)` | — |
| 17 | `return lisEndingRecursive` | `1` |
| 18 | `return lisEndingRecursive` | `2` |
| 19 | `return lisEndingRecursive` | `3` |
| 20 | `return solveRecursive` | `3` |

Final result: **`3`**.

## Memo

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `call solveMemo()` | — |
| 2 | `call lisEndingMemo(index=0)` | — |
| 3 | `return lisEndingMemo` | `1` |
| 4 | `call lisEndingMemo(index=1)` | — |
| 5 | `return lisEndingMemo` | `1` |
| 6 | `call lisEndingMemo(index=2)` | — |
| 7 | `call lisEndingMemo(index=1)` | — |
| 8 | `memo hit` | `reuse saved answer` |
| 9 | `return lisEndingMemo` | `1` |
| 10 | `return lisEndingMemo` | `2` |
| 11 | `call lisEndingMemo(index=3)` | — |
| 12 | `call lisEndingMemo(index=0)` | — |
| 13 | `memo hit` | `reuse saved answer` |
| 14 | `return lisEndingMemo` | `1` |
| 15 | `call lisEndingMemo(index=1)` | — |
| 16 | `memo hit` | `reuse saved answer` |
| 17 | `return lisEndingMemo` | `1` |
| 18 | `call lisEndingMemo(index=2)` | — |
| 19 | `memo hit` | `reuse saved answer` |
| 20 | `return lisEndingMemo` | `2` |
| 21 | `return lisEndingMemo` | `3` |
| 22 | `return solveMemo` | `3` |

Final result: **`3`**.

## Tabulated

Scan endpoints left to right; check all smaller earlier values. Take the maximum endpoint length.

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `start` | `solveTabulated` |
| 2 | `dp[0]` | `1` |
| 3 | `dp[1]` | `1` |
| 4 | `dp[2]` | `1` |
| 5 | `dp[2]` | `2` |
| 6 | `dp[3]` | `1` |
| 7 | `dp[3]` | `2` |
| 8 | `dp[3]` | `2` |
| 9 | `dp[3]` | `3` |

Final result: **`3`**.

## Optimized

The tails array gives a length but is not necessarily an actual subsequence. Reconstruction needs predecessor indices. The empty array is supported as an extension.

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `start` | `solveOptimized` |
| 2 | `index` | `0` |
| 3 | `tails` | `[3]` |
| 4 | `index` | `0` |
| 5 | `tails[0]` | `1` |
| 6 | `index` | `1` |
| 7 | `tails` | `[1 2]` |
| 8 | `index` | `2` |
| 9 | `tails` | `[1 2 5]` |

Final result: **`3`**.

Try changing one value in `main.go`, predict which state changes first, then run the program and check your final answer. The trace above is a recorded example, not runtime logging enabled in the solution.
