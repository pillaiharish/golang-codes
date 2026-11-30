# Q51. 32. Longest Valid Parentheses — execution trace

[Explanation and code](README.md) · [Demo runner](main.go)

Input passed to each version:

```go
"()(())"
```

Expected result: `6`.

These records come from running temporary instrumented copies of the numbered source files. The solution files themselves contain no logging framework. Calls show integer state arguments; arrays and strings are the unchanged inputs above. A return belongs to the most recently entered call that has not returned yet. Table/rolling records show a value immediately after its assignment. Zero-initialized cells may not appear until they are explicitly changed.

## Recursive

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `call solveRecursive()` | — |
| 2 | `call recurse(index=0)` | — |
| 3 | `return recurse` | `0` |
| 4 | `call recurse(index=1)` | — |
| 5 | `call recurse(index=0)` | — |
| 6 | `return recurse` | `0` |
| 7 | `call recurse(index=-1)` | — |
| 8 | `return recurse` | `0` |
| 9 | `return recurse` | `2` |
| 10 | `call recurse(index=2)` | — |
| 11 | `return recurse` | `0` |
| 12 | `call recurse(index=3)` | — |
| 13 | `return recurse` | `0` |
| 14 | `call recurse(index=4)` | — |
| 15 | `call recurse(index=3)` | — |
| 16 | `return recurse` | `0` |
| 17 | `call recurse(index=2)` | — |
| 18 | `return recurse` | `0` |
| 19 | `return recurse` | `2` |
| 20 | `call recurse(index=5)` | — |
| 21 | `call recurse(index=4)` | — |
| 22 | `call recurse(index=3)` | — |
| 23 | `return recurse` | `0` |
| 24 | `call recurse(index=2)` | — |
| 25 | `return recurse` | `0` |
| 26 | `return recurse` | `2` |
| 27 | `call recurse(index=1)` | — |
| 28 | `call recurse(index=0)` | — |
| 29 | `return recurse` | `0` |
| 30 | `call recurse(index=-1)` | — |
| 31 | `return recurse` | `0` |
| 32 | `return recurse` | `2` |
| 33 | `return recurse` | `6` |
| 34 | `return solveRecursive` | `6` |

Final result: **`6`**.

## Memo

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `call solveMemo()` | — |
| 2 | `call memoHelper(index=0)` | — |
| 3 | `return memoHelper` | `0` |
| 4 | `call memoHelper(index=1)` | — |
| 5 | `call memoHelper(index=0)` | — |
| 6 | `return memoHelper` | `0` |
| 7 | `call memoHelper(index=-1)` | — |
| 8 | `return memoHelper` | `0` |
| 9 | `return memoHelper` | `2` |
| 10 | `call memoHelper(index=2)` | — |
| 11 | `return memoHelper` | `0` |
| 12 | `call memoHelper(index=3)` | — |
| 13 | `return memoHelper` | `0` |
| 14 | `call memoHelper(index=4)` | — |
| 15 | `call memoHelper(index=3)` | — |
| 16 | `return memoHelper` | `0` |
| 17 | `call memoHelper(index=2)` | — |
| 18 | `return memoHelper` | `0` |
| 19 | `return memoHelper` | `2` |
| 20 | `call memoHelper(index=5)` | — |
| 21 | `call memoHelper(index=4)` | — |
| 22 | `memo hit` | `reuse saved answer` |
| 23 | `return memoHelper` | `2` |
| 24 | `call memoHelper(index=1)` | — |
| 25 | `memo hit` | `reuse saved answer` |
| 26 | `return memoHelper` | `2` |
| 27 | `return memoHelper` | `6` |
| 28 | `return solveMemo` | `6` |

Final result: **`6`**.

## Tabulated

Scan left to right, joining the matched pair, its inside block, and any valid block just before the opening.

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `start` | `solveTabulated` |
| 2 | `dp[1]` | `2` |
| 3 | `dp[4]` | `2` |
| 4 | `dp[4]` | `2` |
| 5 | `dp[5]` | `4` |
| 6 | `dp[5]` | `6` |

Final result: **`6`**.

## Optimized

The counter optimization is a different invariant, not a rolling version of the suffix table. Forward-only counting misses the inner pair in "(()"; reverse-only has the symmetric limitation.

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `start` | `solveOptimized` |
| 2 | `best` | `0` |
| 3 | `left` | `0` |
| 4 | `right` | `0` |
| 5 | `best` | `2` |
| 6 | `best` | `6` |
| 7 | `left` | `0` |
| 8 | `right` | `0` |
| 9 | `best` | `6` |
| 10 | `best` | `6` |

Final result: **`6`**.

Try changing one value in `main.go`, predict which state changes first, then run the program and check your final answer. The trace above is a recorded example, not runtime logging enabled in the solution.
