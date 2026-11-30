# Q54. 354. Russian Doll Envelopes — execution trace

[Explanation and code](README.md) · [Demo runner](main.go)

Input passed to each version:

```go
[][]int{{2,3},{2,4},{3,5}}
```

Expected result: `2`.

These records come from running temporary instrumented copies of the numbered source files. The solution files themselves contain no logging framework. Calls show integer state arguments; arrays and strings are the unchanged inputs above. A return belongs to the most recently entered call that has not returned yet. Table/rolling records show a value immediately after its assignment. Zero-initialized cells may not appear until they are explicitly changed.

## Recursive

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `call solveRecursive()` | — |
| 2 | `call recurse(index=0, previous=-1)` | — |
| 3 | `call recurse(index=1, previous=-1)` | — |
| 4 | `call recurse(index=2, previous=-1)` | — |
| 5 | `call recurse(index=3, previous=-1)` | — |
| 6 | `return recurse` | `0` |
| 7 | `call recurse(index=3, previous=2)` | — |
| 8 | `return recurse` | `0` |
| 9 | `return recurse` | `1` |
| 10 | `call recurse(index=2, previous=1)` | — |
| 11 | `call recurse(index=3, previous=1)` | — |
| 12 | `return recurse` | `0` |
| 13 | `call recurse(index=3, previous=2)` | — |
| 14 | `return recurse` | `0` |
| 15 | `return recurse` | `1` |
| 16 | `return recurse` | `2` |
| 17 | `call recurse(index=1, previous=0)` | — |
| 18 | `call recurse(index=2, previous=0)` | — |
| 19 | `call recurse(index=3, previous=0)` | — |
| 20 | `return recurse` | `0` |
| 21 | `call recurse(index=3, previous=2)` | — |
| 22 | `return recurse` | `0` |
| 23 | `return recurse` | `1` |
| 24 | `return recurse` | `1` |
| 25 | `return recurse` | `2` |
| 26 | `return solveRecursive` | `2` |

Final result: **`2`**.

## Memo

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `call solveMemo()` | — |
| 2 | `call memoHelper(index=0, previous=-1)` | — |
| 3 | `call memoHelper(index=1, previous=-1)` | — |
| 4 | `call memoHelper(index=2, previous=-1)` | — |
| 5 | `call memoHelper(index=3, previous=-1)` | — |
| 6 | `return memoHelper` | `0` |
| 7 | `call memoHelper(index=3, previous=2)` | — |
| 8 | `return memoHelper` | `0` |
| 9 | `return memoHelper` | `1` |
| 10 | `call memoHelper(index=2, previous=1)` | — |
| 11 | `call memoHelper(index=3, previous=1)` | — |
| 12 | `return memoHelper` | `0` |
| 13 | `call memoHelper(index=3, previous=2)` | — |
| 14 | `return memoHelper` | `0` |
| 15 | `return memoHelper` | `1` |
| 16 | `return memoHelper` | `2` |
| 17 | `call memoHelper(index=1, previous=0)` | — |
| 18 | `call memoHelper(index=2, previous=0)` | — |
| 19 | `call memoHelper(index=3, previous=0)` | — |
| 20 | `return memoHelper` | `0` |
| 21 | `call memoHelper(index=3, previous=2)` | — |
| 22 | `return memoHelper` | `0` |
| 23 | `return memoHelper` | `1` |
| 24 | `return memoHelper` | `1` |
| 25 | `return memoHelper` | `2` |
| 26 | `return solveMemo` | `2` |

Final result: **`2`**.

## Tabulated

After sorting, the table uses LIS lengths ending at each envelope, explicitly checking width and height.

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `start` | `solveTabulated` |
| 2 | `dp[0]` | `1` |
| 3 | `dp[1]` | `1` |
| 4 | `dp[2]` | `1` |
| 5 | `dp[2]` | `2` |
| 6 | `dp[2]` | `2` |

Final result: **`2`**.

## Optimized

The input’s outer slice is copied before sorting. Rows are only read, so sharing those row slices does not mutate the caller. Envelopes are not rotated; both dimensions must increase strictly.

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `start` | `solveOptimized` |
| 2 | `items` | `[[2 4] [2 3] [3 5]]` |
| 3 | `tails` | `[]` |
| 4 | `index` | `0` |
| 5 | `tails` | `[4]` |
| 6 | `index` | `0` |
| 7 | `tails[0]` | `3` |
| 8 | `index` | `1` |
| 9 | `tails` | `[3 5]` |

Final result: **`2`**.

Try changing one value in `main.go`, predict which state changes first, then run the program and check your final answer. The trace above is a recorded example, not runtime logging enabled in the solution.
