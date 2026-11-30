# Q55. 312. Burst Balloons — execution trace

[Explanation and code](README.md) · [Demo runner](main.go)

Input passed to each version:

```go
[]int{2,3}
```

Expected result: `9`.

These records come from running temporary instrumented copies of the numbered source files. The solution files themselves contain no logging framework. Calls show integer state arguments; arrays and strings are the unchanged inputs above. A return belongs to the most recently entered call that has not returned yet. Table/rolling records show a value immediately after its assignment. Zero-initialized cells may not appear until they are explicitly changed.

## Recursive

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `call solveRecursive()` | — |
| 2 | `call recurse(left=0, right=3)` | — |
| 3 | `call recurse(left=0, right=1)` | — |
| 4 | `return recurse` | `0` |
| 5 | `call recurse(left=1, right=3)` | — |
| 6 | `call recurse(left=1, right=2)` | — |
| 7 | `return recurse` | `0` |
| 8 | `call recurse(left=2, right=3)` | — |
| 9 | `return recurse` | `0` |
| 10 | `return recurse` | `6` |
| 11 | `call recurse(left=0, right=2)` | — |
| 12 | `call recurse(left=0, right=1)` | — |
| 13 | `return recurse` | `0` |
| 14 | `call recurse(left=1, right=2)` | — |
| 15 | `return recurse` | `0` |
| 16 | `return recurse` | `6` |
| 17 | `call recurse(left=2, right=3)` | — |
| 18 | `return recurse` | `0` |
| 19 | `return recurse` | `9` |
| 20 | `return solveRecursive` | `9` |

Final result: **`9`**.

## Memo

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `call solveMemo()` | — |
| 2 | `call memoHelper(left=0, right=3)` | — |
| 3 | `call memoHelper(left=0, right=1)` | — |
| 4 | `return memoHelper` | `0` |
| 5 | `call memoHelper(left=1, right=3)` | — |
| 6 | `call memoHelper(left=1, right=2)` | — |
| 7 | `return memoHelper` | `0` |
| 8 | `call memoHelper(left=2, right=3)` | — |
| 9 | `return memoHelper` | `0` |
| 10 | `return memoHelper` | `6` |
| 11 | `call memoHelper(left=0, right=2)` | — |
| 12 | `call memoHelper(left=0, right=1)` | — |
| 13 | `return memoHelper` | `0` |
| 14 | `call memoHelper(left=1, right=2)` | — |
| 15 | `return memoHelper` | `0` |
| 16 | `return memoHelper` | `6` |
| 17 | `call memoHelper(left=2, right=3)` | — |
| 18 | `return memoHelper` | `0` |
| 19 | `return memoHelper` | `9` |
| 20 | `return solveMemo` | `9` |

Final result: **`9`**.

## Tabulated

Pad with 1 at both ends. Fill increasing interval gaps so both smaller intervals are ready.

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `start` | `solveTabulated` |
| 2 | `dp[0][2]` | `6` |
| 3 | `dp[1][3]` | `6` |
| 4 | `dp[0][3]` | `8` |
| 5 | `dp[0][3]` | `9` |

Final result: **`9`**.

Try changing one value in `main.go`, predict which state changes first, then run the program and check your final answer. The trace above is a recorded example, not runtime logging enabled in the solution.
