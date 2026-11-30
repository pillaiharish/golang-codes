# Q7. 118. Pascal’s Triangle — execution trace

[Explanation and code](README.md) · [Demo runner](main.go)

Input passed to each version:

```go
4
```

Expected result: `[[1] [1 1] [1 2 1] [1 3 3 1]]`.

These records come from running temporary instrumented copies of the numbered source files. The solution files themselves contain no logging framework. Calls show integer state arguments; arrays and strings are the unchanged inputs above. A return belongs to the most recently entered call that has not returned yet. Table/rolling records show a value immediately after its assignment. Zero-initialized cells may not appear until they are explicitly changed.

## Recursive

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `call solveRecursive(rows=4)` | — |
| 2 | `call recurse(row=0, col=0)` | — |
| 3 | `return recurse` | `1` |
| 4 | `call recurse(row=1, col=0)` | — |
| 5 | `return recurse` | `1` |
| 6 | `call recurse(row=1, col=1)` | — |
| 7 | `return recurse` | `1` |
| 8 | `call recurse(row=2, col=0)` | — |
| 9 | `return recurse` | `1` |
| 10 | `call recurse(row=2, col=1)` | — |
| 11 | `call recurse(row=1, col=0)` | — |
| 12 | `return recurse` | `1` |
| 13 | `call recurse(row=1, col=1)` | — |
| 14 | `return recurse` | `1` |
| 15 | `return recurse` | `2` |
| 16 | `call recurse(row=2, col=2)` | — |
| 17 | `return recurse` | `1` |
| 18 | `call recurse(row=3, col=0)` | — |
| 19 | `return recurse` | `1` |
| 20 | `call recurse(row=3, col=1)` | — |
| 21 | `call recurse(row=2, col=0)` | — |
| 22 | `return recurse` | `1` |
| 23 | `call recurse(row=2, col=1)` | — |
| 24 | `call recurse(row=1, col=0)` | — |
| 25 | `return recurse` | `1` |
| 26 | `call recurse(row=1, col=1)` | — |
| 27 | `return recurse` | `1` |
| 28 | `return recurse` | `2` |
| 29 | `return recurse` | `3` |
| 30 | `call recurse(row=3, col=2)` | — |
| 31 | `call recurse(row=2, col=1)` | — |
| 32 | `call recurse(row=1, col=0)` | — |
| 33 | `return recurse` | `1` |
| 34 | `call recurse(row=1, col=1)` | — |
| 35 | `return recurse` | `1` |
| 36 | `return recurse` | `2` |
| 37 | `call recurse(row=2, col=2)` | — |
| 38 | `return recurse` | `1` |
| 39 | `return recurse` | `3` |
| 40 | `call recurse(row=3, col=3)` | — |
| 41 | `return recurse` | `1` |
| 42 | `return solveRecursive` | `[[1] [1 1] [1 2 1] [1 3 3 1]]` |

Final result: **`[[1] [1 1] [1 2 1] [1 3 3 1]]`**.

## Memo

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `call solveMemo(rows=4)` | — |
| 2 | `call memoHelper(row=0, col=0)` | — |
| 3 | `return memoHelper` | `1` |
| 4 | `call memoHelper(row=1, col=0)` | — |
| 5 | `return memoHelper` | `1` |
| 6 | `call memoHelper(row=1, col=1)` | — |
| 7 | `return memoHelper` | `1` |
| 8 | `call memoHelper(row=2, col=0)` | — |
| 9 | `return memoHelper` | `1` |
| 10 | `call memoHelper(row=2, col=1)` | — |
| 11 | `call memoHelper(row=1, col=0)` | — |
| 12 | `return memoHelper` | `1` |
| 13 | `call memoHelper(row=1, col=1)` | — |
| 14 | `return memoHelper` | `1` |
| 15 | `return memoHelper` | `2` |
| 16 | `call memoHelper(row=2, col=2)` | — |
| 17 | `return memoHelper` | `1` |
| 18 | `call memoHelper(row=3, col=0)` | — |
| 19 | `return memoHelper` | `1` |
| 20 | `call memoHelper(row=3, col=1)` | — |
| 21 | `call memoHelper(row=2, col=0)` | — |
| 22 | `return memoHelper` | `1` |
| 23 | `call memoHelper(row=2, col=1)` | — |
| 24 | `memo hit` | `reuse saved answer` |
| 25 | `return memoHelper` | `2` |
| 26 | `return memoHelper` | `3` |
| 27 | `call memoHelper(row=3, col=2)` | — |
| 28 | `call memoHelper(row=2, col=1)` | — |
| 29 | `memo hit` | `reuse saved answer` |
| 30 | `return memoHelper` | `2` |
| 31 | `call memoHelper(row=2, col=2)` | — |
| 32 | `return memoHelper` | `1` |
| 33 | `return memoHelper` | `3` |
| 34 | `call memoHelper(row=3, col=3)` | — |
| 35 | `return memoHelper` | `1` |
| 36 | `return solveMemo` | `[[1] [1 1] [1 2 1] [1 3 3 1]]` |

Final result: **`[[1] [1 1] [1 2 1] [1 3 3 1]]`**.

## Tabulated

Build rows from top to bottom; the output itself stores the previous rows.

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `start` | `solveTabulated` |
| 2 | `result[0][0]` | `1` |
| 3 | `result[0][0]` | `1` |
| 4 | `result[1][0]` | `1` |
| 5 | `result[1][1]` | `1` |
| 6 | `result[2][0]` | `1` |
| 7 | `result[2][2]` | `1` |
| 8 | `result[2][1]` | `2` |
| 9 | `result[3][0]` | `1` |
| 10 | `result[3][3]` | `1` |
| 11 | `result[3][1]` | `3` |
| 12 | `result[3][2]` | `3` |

Final result: **`[[1] [1 1] [1 2 1] [1 3 3 1]]`**.

Try changing one value in `main.go`, predict which state changes first, then run the program and check your final answer. The trace above is a recorded example, not runtime logging enabled in the solution.
