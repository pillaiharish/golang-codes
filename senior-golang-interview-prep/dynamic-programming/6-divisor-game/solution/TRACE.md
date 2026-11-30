# Q6. 1025. Divisor Game — execution trace

[Explanation and code](README.md) · [Demo runner](main.go)

Input passed to each version:

```go
1
```

Expected result: `false`.

These records come from running temporary instrumented copies of the numbered source files. The solution files themselves contain no logging framework. Calls show integer state arguments; arrays and strings are the unchanged inputs above. A return belongs to the most recently entered call that has not returned yet. Table/rolling records show a value immediately after its assignment. Zero-initialized cells may not appear until they are explicitly changed.

## Recursive

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `call solveRecursive(n=1)` | — |
| 2 | `call recurse(k=1)` | — |
| 3 | `return recurse` | `false` |
| 4 | `return solveRecursive` | `false` |

Final result: **`false`**.

## Memo

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `call solveMemo(n=1)` | — |
| 2 | `call memoHelper(k=1)` | — |
| 3 | `return memoHelper` | `false` |
| 4 | `return solveMemo` | `false` |

Final result: **`false`**.

## Tabulated

Fill smaller numbers before larger numbers. Stop checking moves when one reaches a losing state.

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `start` | `solveTabulated` |

Final result: **`false`**.

## Optimized

Parity is a proof-based alternative. Cached false values use comma-ok presence checks, so losing states are not recomputed.

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `start` | `solveOptimized` |

Final result: **`false`**.

Try changing one value in `main.go`, predict which state changes first, then run the program and check your final answer. The trace above is a recorded example, not runtime logging enabled in the solution.
