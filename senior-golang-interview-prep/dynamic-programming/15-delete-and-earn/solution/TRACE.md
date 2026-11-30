# Q15. 740. Delete and Earn — execution trace

[Explanation and code](README.md) · [Demo runner](main.go)

Input passed to each version:

```go
[]int{2,2,3,3,3,4}
```

Expected result: `9`.

These records come from running temporary instrumented copies of the numbered source files. The solution files themselves contain no logging framework. Calls show integer state arguments; arrays and strings are the unchanged inputs above. A return belongs to the most recently entered call that has not returned yet. Table/rolling records show a value immediately after its assignment. Zero-initialized cells may not appear until they are explicitly changed.

## Recursive

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `call solveRecursive()` | — |
| 2 | `call recurse(value=0)` | — |
| 3 | `call recurse(value=1)` | — |
| 4 | `call recurse(value=2)` | — |
| 5 | `call recurse(value=3)` | — |
| 6 | `call recurse(value=4)` | — |
| 7 | `call recurse(value=5)` | — |
| 8 | `return recurse` | `0` |
| 9 | `call recurse(value=6)` | — |
| 10 | `return recurse` | `0` |
| 11 | `return recurse` | `4` |
| 12 | `call recurse(value=5)` | — |
| 13 | `return recurse` | `0` |
| 14 | `return recurse` | `9` |
| 15 | `call recurse(value=4)` | — |
| 16 | `call recurse(value=5)` | — |
| 17 | `return recurse` | `0` |
| 18 | `call recurse(value=6)` | — |
| 19 | `return recurse` | `0` |
| 20 | `return recurse` | `4` |
| 21 | `return recurse` | `9` |
| 22 | `call recurse(value=3)` | — |
| 23 | `call recurse(value=4)` | — |
| 24 | `call recurse(value=5)` | — |
| 25 | `return recurse` | `0` |
| 26 | `call recurse(value=6)` | — |
| 27 | `return recurse` | `0` |
| 28 | `return recurse` | `4` |
| 29 | `call recurse(value=5)` | — |
| 30 | `return recurse` | `0` |
| 31 | `return recurse` | `9` |
| 32 | `return recurse` | `9` |
| 33 | `call recurse(value=2)` | — |
| 34 | `call recurse(value=3)` | — |
| 35 | `call recurse(value=4)` | — |
| 36 | `call recurse(value=5)` | — |
| 37 | `return recurse` | `0` |
| 38 | `call recurse(value=6)` | — |
| 39 | `return recurse` | `0` |
| 40 | `return recurse` | `4` |
| 41 | `call recurse(value=5)` | — |
| 42 | `return recurse` | `0` |
| 43 | `return recurse` | `9` |
| 44 | `call recurse(value=4)` | — |
| 45 | `call recurse(value=5)` | — |
| 46 | `return recurse` | `0` |
| 47 | `call recurse(value=6)` | — |
| 48 | `return recurse` | `0` |
| 49 | `return recurse` | `4` |
| 50 | `return recurse` | `9` |
| 51 | `return recurse` | `9` |
| 52 | `return solveRecursive` | `9` |

Final result: **`9`**.

## Memo

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `call solveMemo()` | — |
| 2 | `call memoHelper(value=0)` | — |
| 3 | `call memoHelper(value=1)` | — |
| 4 | `call memoHelper(value=2)` | — |
| 5 | `call memoHelper(value=3)` | — |
| 6 | `call memoHelper(value=4)` | — |
| 7 | `call memoHelper(value=5)` | — |
| 8 | `return memoHelper` | `0` |
| 9 | `call memoHelper(value=6)` | — |
| 10 | `return memoHelper` | `0` |
| 11 | `return memoHelper` | `4` |
| 12 | `call memoHelper(value=5)` | — |
| 13 | `return memoHelper` | `0` |
| 14 | `return memoHelper` | `9` |
| 15 | `call memoHelper(value=4)` | — |
| 16 | `memo hit` | `reuse saved answer` |
| 17 | `return memoHelper` | `4` |
| 18 | `return memoHelper` | `9` |
| 19 | `call memoHelper(value=3)` | — |
| 20 | `memo hit` | `reuse saved answer` |
| 21 | `return memoHelper` | `9` |
| 22 | `return memoHelper` | `9` |
| 23 | `call memoHelper(value=2)` | — |
| 24 | `memo hit` | `reuse saved answer` |
| 25 | `return memoHelper` | `9` |
| 26 | `return memoHelper` | `9` |
| 27 | `return solveMemo` | `9` |

Final result: **`9`**.

## Tabulated

First add equal values into points[value]. Then apply House Robber to this value axis.

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `start` | `solveTabulated` |
| 2 | `dp[4]` | `4` |
| 3 | `dp[3]` | `9` |
| 4 | `dp[2]` | `9` |
| 5 | `dp[1]` | `9` |
| 6 | `dp[0]` | `9` |

Final result: **`9`**.

## Optimized

U is the maximum input value. Rolling DP removes the second array but the points array remains O(U); do not claim constant total space. Run uncached recursion only for tiny U.

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `start` | `solveOptimized` |
| 2 | `earnedPoints` | `[0 0 4 9 4]` |
| 3 | `a` | `0` |
| 4 | `b` | `0` |
| 5 | `a` | `0` |
| 6 | `b` | `0` |
| 7 | `a` | `0` |
| 8 | `b` | `0` |
| 9 | `a` | `0` |
| 10 | `b` | `4` |
| 11 | `a` | `4` |
| 12 | `b` | `9` |
| 13 | `a` | `9` |
| 14 | `b` | `9` |

Final result: **`9`**.

Try changing one value in `main.go`, predict which state changes first, then run the program and check your final answer. The trace above is a recorded example, not runtime logging enabled in the solution.
