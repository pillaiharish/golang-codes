# Q17. 279. Perfect Squares — execution trace

[Explanation and code](README.md) · [Demo runner](main.go)

Input passed to each version:

```go
0
```

Expected result: `0`.

These records come from running temporary instrumented copies of the numbered source files. The solution files themselves contain no logging framework. Calls show integer state arguments; arrays and strings are the unchanged inputs above. A return belongs to the most recently entered call that has not returned yet. Table/rolling records show a value immediately after its assignment. Zero-initialized cells may not appear until they are explicitly changed.

## Recursive

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `call solveRecursive(n=0)` | — |
| 2 | `call recurse(a=0)` | — |
| 3 | `return recurse` | `0` |
| 4 | `return solveRecursive` | `0` |

Final result: **`0`**.

## Memo

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `call solveMemo(n=0)` | — |
| 2 | `call memoHelper(a=0)` | — |
| 3 | `return memoHelper` | `0` |
| 4 | `return solveMemo` | `0` |

Final result: **`0`**.

## Tabulated

Build amounts upward. The initial upper bound is amount copies of 1.

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `start` | `solveTabulated` |

Final result: **`0`**.

Try changing one value in `main.go`, predict which state changes first, then run the program and check your final answer. The trace above is a recorded example, not runtime logging enabled in the solution.
