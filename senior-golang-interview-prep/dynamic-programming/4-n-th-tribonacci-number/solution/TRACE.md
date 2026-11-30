# Q4. 1137. N-th Tribonacci Number — execution trace

[Explanation and code](README.md) · [Demo runner](main.go)

Input passed to each version:

```go
4
```

Expected result: `4`.

These records come from running temporary instrumented copies of the numbered source files. The solution files themselves contain no logging framework. Calls show integer state arguments; arrays and strings are the unchanged inputs above. A return belongs to the most recently entered call that has not returned yet. Table/rolling records show a value immediately after its assignment. Zero-initialized cells may not appear until they are explicitly changed.

## Recursive

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `call solveRecursive(n=4)` | — |
| 2 | `call solveRecursive(n=3)` | — |
| 3 | `call solveRecursive(n=2)` | — |
| 4 | `return solveRecursive` | `1` |
| 5 | `call solveRecursive(n=1)` | — |
| 6 | `return solveRecursive` | `1` |
| 7 | `call solveRecursive(n=0)` | — |
| 8 | `return solveRecursive` | `0` |
| 9 | `return solveRecursive` | `2` |
| 10 | `call solveRecursive(n=2)` | — |
| 11 | `return solveRecursive` | `1` |
| 12 | `call solveRecursive(n=1)` | — |
| 13 | `return solveRecursive` | `1` |
| 14 | `return solveRecursive` | `4` |

Final result: **`4`**.

## Memo

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `call solveMemo(n=4)` | — |
| 2 | `call tribonacciMemoHelper(n=4)` | — |
| 3 | `call tribonacciMemoHelper(n=3)` | — |
| 4 | `call tribonacciMemoHelper(n=2)` | — |
| 5 | `return tribonacciMemoHelper` | `1` |
| 6 | `call tribonacciMemoHelper(n=1)` | — |
| 7 | `return tribonacciMemoHelper` | `1` |
| 8 | `call tribonacciMemoHelper(n=0)` | — |
| 9 | `return tribonacciMemoHelper` | `0` |
| 10 | `return tribonacciMemoHelper` | `2` |
| 11 | `call tribonacciMemoHelper(n=2)` | — |
| 12 | `return tribonacciMemoHelper` | `1` |
| 13 | `call tribonacciMemoHelper(n=1)` | — |
| 14 | `return tribonacciMemoHelper` | `1` |
| 15 | `return tribonacciMemoHelper` | `4` |
| 16 | `return solveMemo` | `4` |

Final result: **`4`**.

## Tabulated

Initialize three entries, then build from 3 upward.

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `start` | `solveTabulated` |
| 2 | `dp[0]` | `0` |
| 3 | `dp[1]` | `1` |
| 4 | `dp[2]` | `1` |
| 5 | `dp[3]` | `2` |
| 6 | `dp[4]` | `4` |

Final result: **`4`**.

## Optimized

Only the previous three values are needed. Compute current first, then shift the named variables. No slice or copying loop is needed. Inputs are nonnegative and within the statement’s numeric bounds.

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `start` | `solveOptimized` |
| 2 | `prev3` | `0` |
| 3 | `prev2` | `1` |
| 4 | `prev1` | `1` |
| 5 | `current` | `2` |
| 6 | `prev3` | `1` |
| 7 | `prev2` | `1` |
| 8 | `prev1` | `2` |
| 9 | `current` | `4` |
| 10 | `prev3` | `1` |
| 11 | `prev2` | `2` |
| 12 | `prev1` | `4` |

Final result: **`4`**.

Try changing one value in `main.go`, predict which state changes first, then run the program and check your final answer. The trace above is a recorded example, not runtime logging enabled in the solution.
