# Q2. 70. Climbing Stairs — execution trace

[Explanation and code](README.md) · [Demo runner](main.go)

Input passed to each version:

```go
4
```

Expected result: `5`.

These records come from running temporary instrumented copies of the numbered source files. The solution files themselves contain no logging framework. Calls show integer state arguments; arrays and strings are the unchanged inputs above. A return belongs to the most recently entered call that has not returned yet. Table/rolling records show a value immediately after its assignment. Zero-initialized cells may not appear until they are explicitly changed.

## Recursive

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `call solveRecursive(n=4)` | — |
| 2 | `call solveRecursive(n=3)` | — |
| 3 | `call solveRecursive(n=2)` | — |
| 4 | `call solveRecursive(n=1)` | — |
| 5 | `return solveRecursive` | `1` |
| 6 | `call solveRecursive(n=0)` | — |
| 7 | `return solveRecursive` | `1` |
| 8 | `return solveRecursive` | `2` |
| 9 | `call solveRecursive(n=1)` | — |
| 10 | `return solveRecursive` | `1` |
| 11 | `return solveRecursive` | `3` |
| 12 | `call solveRecursive(n=2)` | — |
| 13 | `call solveRecursive(n=1)` | — |
| 14 | `return solveRecursive` | `1` |
| 15 | `call solveRecursive(n=0)` | — |
| 16 | `return solveRecursive` | `1` |
| 17 | `return solveRecursive` | `2` |
| 18 | `return solveRecursive` | `5` |

Final result: **`5`**.

## Memo

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `call solveMemo(n=4)` | — |
| 2 | `call stairsMemoHelper(n=4)` | — |
| 3 | `call stairsMemoHelper(n=3)` | — |
| 4 | `call stairsMemoHelper(n=2)` | — |
| 5 | `call stairsMemoHelper(n=1)` | — |
| 6 | `return stairsMemoHelper` | `1` |
| 7 | `call stairsMemoHelper(n=0)` | — |
| 8 | `return stairsMemoHelper` | `1` |
| 9 | `return stairsMemoHelper` | `2` |
| 10 | `call stairsMemoHelper(n=1)` | — |
| 11 | `return stairsMemoHelper` | `1` |
| 12 | `return stairsMemoHelper` | `3` |
| 13 | `call stairsMemoHelper(n=2)` | — |
| 14 | `memo hit` | `reuse saved answer` |
| 15 | `return stairsMemoHelper` | `2` |
| 16 | `return stairsMemoHelper` | `5` |
| 17 | `return solveMemo` | `5` |

Final result: **`5`**.

## Tabulated

Build from 2 upward. The last move was either one step or two steps.

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `start` | `solveTabulated` |
| 2 | `dp[0]` | `1` |
| 3 | `dp[1]` | `1` |
| 4 | `dp[2]` | `2` |
| 5 | `dp[3]` | `3` |
| 6 | `dp[4]` | `5` |

Final result: **`5`**.

## Optimized

Only the previous two values are needed. Compute current first, then shift the named variables. No slice or copying loop is needed. Inputs are nonnegative and within the statement’s numeric bounds.

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `start` | `solveOptimized` |
| 2 | `prev2` | `1` |
| 3 | `prev1` | `1` |
| 4 | `current` | `2` |
| 5 | `prev2` | `1` |
| 6 | `prev1` | `2` |
| 7 | `current` | `3` |
| 8 | `prev2` | `2` |
| 9 | `prev1` | `3` |
| 10 | `current` | `5` |
| 11 | `prev2` | `3` |
| 12 | `prev1` | `5` |

Final result: **`5`**.

Try changing one value in `main.go`, predict which state changes first, then run the program and check your final answer. The trace above is a recorded example, not runtime logging enabled in the solution.
