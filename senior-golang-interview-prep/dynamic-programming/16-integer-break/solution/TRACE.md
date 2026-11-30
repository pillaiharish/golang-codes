# Q16. 343. Integer Break — execution trace

[Explanation and code](README.md) · [Demo runner](main.go)

Input passed to each version:

```go
2
```

Expected result: `1`.

These records come from running temporary instrumented copies of the numbered source files. The solution files themselves contain no logging framework. Calls show integer state arguments; arrays and strings are the unchanged inputs above. A return belongs to the most recently entered call that has not returned yet. Table/rolling records show a value immediately after its assignment. Zero-initialized cells may not appear until they are explicitly changed.

## Recursive

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `call solveRecursive(n=2)` | — |
| 2 | `call recurse(k=2)` | — |
| 3 | `call recurse(k=1)` | — |
| 4 | `return recurse` | `0` |
| 5 | `return recurse` | `1` |
| 6 | `return solveRecursive` | `1` |

Final result: **`1`**.

## Memo

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `call solveMemo(n=2)` | — |
| 2 | `call memoHelper(k=2)` | — |
| 3 | `call memoHelper(k=1)` | — |
| 4 | `return memoHelper` | `0` |
| 5 | `return memoHelper` | `1` |
| 6 | `return solveMemo` | `1` |

Final result: **`1`**.

## Tabulated

Fill totals from 2 upward and try each possible first part.

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `start` | `solveTabulated` |
| 2 | `dp[2]` | `1` |

Final result: **`1`**.

## Optimized

The fourth method uses a proven factorization property, not rolling DP. The DP needs many earlier partitions and does not have a fixed-size dependency window.

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `start` | `solveOptimized` |

Final result: **`1`**.

Try changing one value in `main.go`, predict which state changes first, then run the program and check your final answer. The trace above is a recorded example, not runtime logging enabled in the solution.
