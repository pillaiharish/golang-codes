# Q8. 338. Counting Bits — execution trace

[Explanation and code](README.md) · [Demo runner](main.go)

Input passed to each version:

```go
4
```

Expected result: `[0 1 1 2 1]`.

These records come from running temporary instrumented copies of the numbered source files. The solution files themselves contain no logging framework. Calls show integer state arguments; arrays and strings are the unchanged inputs above. A return belongs to the most recently entered call that has not returned yet. Table/rolling records show a value immediately after its assignment. Zero-initialized cells may not appear until they are explicitly changed.

## Recursive

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `call solveRecursive(n=4)` | — |
| 2 | `call recurse(value=0)` | — |
| 3 | `return recurse` | `0` |
| 4 | `call recurse(value=1)` | — |
| 5 | `call recurse(value=0)` | — |
| 6 | `return recurse` | `0` |
| 7 | `return recurse` | `1` |
| 8 | `call recurse(value=2)` | — |
| 9 | `call recurse(value=1)` | — |
| 10 | `call recurse(value=0)` | — |
| 11 | `return recurse` | `0` |
| 12 | `return recurse` | `1` |
| 13 | `return recurse` | `1` |
| 14 | `call recurse(value=3)` | — |
| 15 | `call recurse(value=1)` | — |
| 16 | `call recurse(value=0)` | — |
| 17 | `return recurse` | `0` |
| 18 | `return recurse` | `1` |
| 19 | `return recurse` | `2` |
| 20 | `call recurse(value=4)` | — |
| 21 | `call recurse(value=2)` | — |
| 22 | `call recurse(value=1)` | — |
| 23 | `call recurse(value=0)` | — |
| 24 | `return recurse` | `0` |
| 25 | `return recurse` | `1` |
| 26 | `return recurse` | `1` |
| 27 | `return recurse` | `1` |
| 28 | `return solveRecursive` | `[0 1 1 2 1]` |

Final result: **`[0 1 1 2 1]`**.

## Memo

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `call solveMemo(n=4)` | — |
| 2 | `call memoHelper(value=0)` | — |
| 3 | `return memoHelper` | `0` |
| 4 | `call memoHelper(value=1)` | — |
| 5 | `call memoHelper(value=0)` | — |
| 6 | `return memoHelper` | `0` |
| 7 | `return memoHelper` | `1` |
| 8 | `call memoHelper(value=2)` | — |
| 9 | `call memoHelper(value=1)` | — |
| 10 | `memo hit` | `reuse saved answer` |
| 11 | `return memoHelper` | `1` |
| 12 | `return memoHelper` | `1` |
| 13 | `call memoHelper(value=3)` | — |
| 14 | `call memoHelper(value=1)` | — |
| 15 | `memo hit` | `reuse saved answer` |
| 16 | `return memoHelper` | `1` |
| 17 | `return memoHelper` | `2` |
| 18 | `call memoHelper(value=4)` | — |
| 19 | `call memoHelper(value=2)` | — |
| 20 | `memo hit` | `reuse saved answer` |
| 21 | `return memoHelper` | `1` |
| 22 | `return memoHelper` | `1` |
| 23 | `return solveMemo` | `[0 1 1 2 1]` |

Final result: **`[0 1 1 2 1]`**.

## Tabulated

Fill 1 through n; x>>1 is always smaller than x.

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `start` | `solveTabulated` |
| 2 | `out[1]` | `1` |
| 3 | `out[2]` | `1` |
| 4 | `out[3]` | `2` |
| 5 | `out[4]` | `1` |

Final result: **`[0 1 1 2 1]`**.

Try changing one value in `main.go`, predict which state changes first, then run the program and check your final answer. The trace above is a recorded example, not runtime logging enabled in the solution.
