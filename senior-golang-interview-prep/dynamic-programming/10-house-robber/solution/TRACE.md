# Q10. 198. House Robber — execution trace

[Explanation and code](README.md) · [Demo runner](main.go)

Input passed to each version:

```go
[]int{3,2,5,10,7}
```

Expected result: `15`.

These records come from running temporary instrumented copies of the numbered source files. The solution files themselves contain no logging framework. Calls show integer state arguments; arrays and strings are the unchanged inputs above. A return belongs to the most recently entered call that has not returned yet. Table/rolling records show a value immediately after its assignment. Zero-initialized cells may not appear until they are explicitly changed.

## Recursive

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `call solveRecursive()` | — |
| 2 | `call robRecursive(count=5)` | — |
| 3 | `call robRecursive(count=4)` | — |
| 4 | `call robRecursive(count=3)` | — |
| 5 | `call robRecursive(count=2)` | — |
| 6 | `call robRecursive(count=1)` | — |
| 7 | `return robRecursive` | `3` |
| 8 | `call robRecursive(count=0)` | — |
| 9 | `return robRecursive` | `0` |
| 10 | `return robRecursive` | `3` |
| 11 | `call robRecursive(count=1)` | — |
| 12 | `return robRecursive` | `3` |
| 13 | `return robRecursive` | `8` |
| 14 | `call robRecursive(count=2)` | — |
| 15 | `call robRecursive(count=1)` | — |
| 16 | `return robRecursive` | `3` |
| 17 | `call robRecursive(count=0)` | — |
| 18 | `return robRecursive` | `0` |
| 19 | `return robRecursive` | `3` |
| 20 | `return robRecursive` | `13` |
| 21 | `call robRecursive(count=3)` | — |
| 22 | `call robRecursive(count=2)` | — |
| 23 | `call robRecursive(count=1)` | — |
| 24 | `return robRecursive` | `3` |
| 25 | `call robRecursive(count=0)` | — |
| 26 | `return robRecursive` | `0` |
| 27 | `return robRecursive` | `3` |
| 28 | `call robRecursive(count=1)` | — |
| 29 | `return robRecursive` | `3` |
| 30 | `return robRecursive` | `8` |
| 31 | `return robRecursive` | `15` |
| 32 | `return solveRecursive` | `15` |

Final result: **`15`**.

## Memo

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `call solveMemo()` | — |
| 2 | `call robMemoHelper(count=5)` | — |
| 3 | `call robMemoHelper(count=4)` | — |
| 4 | `call robMemoHelper(count=3)` | — |
| 5 | `call robMemoHelper(count=2)` | — |
| 6 | `call robMemoHelper(count=1)` | — |
| 7 | `return robMemoHelper` | `3` |
| 8 | `call robMemoHelper(count=0)` | — |
| 9 | `return robMemoHelper` | `0` |
| 10 | `return robMemoHelper` | `3` |
| 11 | `call robMemoHelper(count=1)` | — |
| 12 | `return robMemoHelper` | `3` |
| 13 | `return robMemoHelper` | `8` |
| 14 | `call robMemoHelper(count=2)` | — |
| 15 | `memo hit` | `reuse saved answer` |
| 16 | `return robMemoHelper` | `3` |
| 17 | `return robMemoHelper` | `13` |
| 18 | `call robMemoHelper(count=3)` | — |
| 19 | `memo hit` | `reuse saved answer` |
| 20 | `return robMemoHelper` | `8` |
| 21 | `return robMemoHelper` | `15` |
| 22 | `return solveMemo` | `15` |

Final result: **`15`**.

## Tabulated

Use prefix counts throughout: skip the last house, or take it and use the prefix two houses back.

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `start` | `solveTabulated` |
| 2 | `dp[0]` | `0` |
| 3 | `dp[1]` | `3` |
| 4 | `dp[2]` | `3` |
| 5 | `dp[3]` | `8` |
| 6 | `dp[4]` | `13` |
| 7 | `dp[5]` | `15` |

Final result: **`15`**.

## Optimized

Keep the best answers for the previous two prefixes. An empty input returns zero as a convenient extension; house values are nonnegative.

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `start` | `solveOptimized` |
| 2 | `prev2` | `0` |
| 3 | `prev1` | `0` |
| 4 | `skip` | `0` |
| 5 | `take` | `3` |
| 6 | `current` | `3` |
| 7 | `prev2` | `0` |
| 8 | `prev1` | `3` |
| 9 | `skip` | `3` |
| 10 | `take` | `2` |
| 11 | `current` | `3` |
| 12 | `prev2` | `3` |
| 13 | `prev1` | `3` |
| 14 | `skip` | `3` |
| 15 | `take` | `8` |
| 16 | `current` | `8` |
| 17 | `prev2` | `3` |
| 18 | `prev1` | `8` |
| 19 | `skip` | `8` |
| 20 | `take` | `13` |
| 21 | `current` | `13` |
| 22 | `prev2` | `8` |
| 23 | `prev1` | `13` |
| 24 | `skip` | `13` |
| 25 | `take` | `15` |
| 26 | `current` | `15` |
| 27 | `prev2` | `13` |
| 28 | `prev1` | `15` |

Final result: **`15`**.

Try changing one value in `main.go`, predict which state changes first, then run the program and check your final answer. The trace above is a recorded example, not runtime logging enabled in the solution.
