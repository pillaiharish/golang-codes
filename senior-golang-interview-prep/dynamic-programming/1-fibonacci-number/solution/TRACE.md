# Q1. 509. Fibonacci Number — execution trace

[Explanation and code](README.md) · [Demo runner](main.go)

Input passed to each version:

```go
6
```

Expected result: `8`.

These records come from running temporary instrumented copies of the numbered source files. The solution files themselves contain no logging framework. Calls show integer state arguments; arrays and strings are the unchanged inputs above. A return belongs to the most recently entered call that has not returned yet. Table/rolling records show a value immediately after its assignment. Zero-initialized cells may not appear until they are explicitly changed.

## Recursive

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `call solveRecursive(n=6)` | — |
| 2 | `call solveRecursive(n=5)` | — |
| 3 | `call solveRecursive(n=4)` | — |
| 4 | `call solveRecursive(n=3)` | — |
| 5 | `call solveRecursive(n=2)` | — |
| 6 | `call solveRecursive(n=1)` | — |
| 7 | `return solveRecursive` | `1` |
| 8 | `call solveRecursive(n=0)` | — |
| 9 | `return solveRecursive` | `0` |
| 10 | `return solveRecursive` | `1` |
| 11 | `call solveRecursive(n=1)` | — |
| 12 | `return solveRecursive` | `1` |
| 13 | `return solveRecursive` | `2` |
| 14 | `call solveRecursive(n=2)` | — |
| 15 | `call solveRecursive(n=1)` | — |
| 16 | `return solveRecursive` | `1` |
| 17 | `call solveRecursive(n=0)` | — |
| 18 | `return solveRecursive` | `0` |
| 19 | `return solveRecursive` | `1` |
| 20 | `return solveRecursive` | `3` |
| 21 | `call solveRecursive(n=3)` | — |
| 22 | `call solveRecursive(n=2)` | — |
| 23 | `call solveRecursive(n=1)` | — |
| 24 | `return solveRecursive` | `1` |
| 25 | `call solveRecursive(n=0)` | — |
| 26 | `return solveRecursive` | `0` |
| 27 | `return solveRecursive` | `1` |
| 28 | `call solveRecursive(n=1)` | — |
| 29 | `return solveRecursive` | `1` |
| 30 | `return solveRecursive` | `2` |
| 31 | `return solveRecursive` | `5` |
| 32 | `call solveRecursive(n=4)` | — |
| 33 | `call solveRecursive(n=3)` | — |
| 34 | `call solveRecursive(n=2)` | — |
| 35 | `call solveRecursive(n=1)` | — |
| 36 | `return solveRecursive` | `1` |
| 37 | `call solveRecursive(n=0)` | — |
| 38 | `return solveRecursive` | `0` |
| 39 | `return solveRecursive` | `1` |
| 40 | `call solveRecursive(n=1)` | — |
| 41 | `return solveRecursive` | `1` |
| 42 | `return solveRecursive` | `2` |
| 43 | `call solveRecursive(n=2)` | — |
| 44 | `call solveRecursive(n=1)` | — |
| 45 | `return solveRecursive` | `1` |
| 46 | `call solveRecursive(n=0)` | — |
| 47 | `return solveRecursive` | `0` |
| 48 | `return solveRecursive` | `1` |
| 49 | `return solveRecursive` | `3` |
| 50 | `return solveRecursive` | `8` |

Final result: **`8`**.

## Memo

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `call solveMemo(n=6)` | — |
| 2 | `call fibMemoHelper(n=6)` | — |
| 3 | `call fibMemoHelper(n=5)` | — |
| 4 | `call fibMemoHelper(n=4)` | — |
| 5 | `call fibMemoHelper(n=3)` | — |
| 6 | `call fibMemoHelper(n=2)` | — |
| 7 | `call fibMemoHelper(n=1)` | — |
| 8 | `return fibMemoHelper` | `1` |
| 9 | `call fibMemoHelper(n=0)` | — |
| 10 | `return fibMemoHelper` | `0` |
| 11 | `return fibMemoHelper` | `1` |
| 12 | `call fibMemoHelper(n=1)` | — |
| 13 | `return fibMemoHelper` | `1` |
| 14 | `return fibMemoHelper` | `2` |
| 15 | `call fibMemoHelper(n=2)` | — |
| 16 | `memo hit` | `reuse saved answer` |
| 17 | `return fibMemoHelper` | `1` |
| 18 | `return fibMemoHelper` | `3` |
| 19 | `call fibMemoHelper(n=3)` | — |
| 20 | `memo hit` | `reuse saved answer` |
| 21 | `return fibMemoHelper` | `2` |
| 22 | `return fibMemoHelper` | `5` |
| 23 | `call fibMemoHelper(n=4)` | — |
| 24 | `memo hit` | `reuse saved answer` |
| 25 | `return fibMemoHelper` | `3` |
| 26 | `return fibMemoHelper` | `8` |
| 27 | `return solveMemo` | `8` |

Final result: **`8`**.

## Tabulated

Build dp[2] through dp[n]. Each entry reads the previous two entries.

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `start` | `solveTabulated` |
| 2 | `dp[0]` | `0` |
| 3 | `dp[1]` | `1` |
| 4 | `dp[2]` | `1` |
| 5 | `dp[3]` | `2` |
| 6 | `dp[4]` | `3` |
| 7 | `dp[5]` | `5` |
| 8 | `dp[6]` | `8` |

Final result: **`8`**.

## Optimized

Only the previous two values are needed. Compute current first, then shift the named variables. No slice or copying loop is needed. Inputs are nonnegative and within the statement’s numeric bounds.

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `start` | `solveOptimized` |
| 2 | `prev2` | `0` |
| 3 | `prev1` | `1` |
| 4 | `current` | `1` |
| 5 | `prev2` | `1` |
| 6 | `prev1` | `1` |
| 7 | `current` | `2` |
| 8 | `prev2` | `1` |
| 9 | `prev1` | `2` |
| 10 | `current` | `3` |
| 11 | `prev2` | `2` |
| 12 | `prev1` | `3` |
| 13 | `current` | `5` |
| 14 | `prev2` | `3` |
| 15 | `prev1` | `5` |
| 16 | `current` | `8` |
| 17 | `prev2` | `5` |
| 18 | `prev1` | `8` |

Final result: **`8`**.

Try changing one value in `main.go`, predict which state changes first, then run the program and check your final answer. The trace above is a recorded example, not runtime logging enabled in the solution.
