# Q14. 152. Maximum Product Subarray — execution trace

[Explanation and code](README.md) · [Demo runner](main.go)

Input passed to each version:

```go
[]int{-2,3,-4}
```

Expected result: `24`.

These records come from running temporary instrumented copies of the numbered source files. The solution files themselves contain no logging framework. Calls show integer state arguments; arrays and strings are the unchanged inputs above. A return belongs to the most recently entered call that has not returned yet. Table/rolling records show a value immediately after its assignment. Zero-initialized cells may not appear until they are explicitly changed.

## Recursive

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `call solveRecursive()` | — |
| 2 | `call productsRecursive(index=0)` | — |
| 3 | `call productsRecursive(index=1)` | — |
| 4 | `call productsRecursive(index=0)` | — |
| 5 | `call productsRecursive(index=2)` | — |
| 6 | `call productsRecursive(index=1)` | — |
| 7 | `call productsRecursive(index=0)` | — |
| 8 | `return solveRecursive` | `24` |

Final result: **`24`**.

## Memo

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `call solveMemo()` | — |
| 2 | `call productsMemo(index=0)` | — |
| 3 | `call productsMemo(index=1)` | — |
| 4 | `call productsMemo(index=0)` | — |
| 5 | `call productsMemo(index=2)` | — |
| 6 | `call productsMemo(index=1)` | — |
| 7 | `memo hit` | `reuse saved answer` |
| 8 | `return solveMemo` | `24` |

Final result: **`24`**.

## Tabulated

Keep two arrays. A negative value can turn yesterday’s smallest product into today’s largest.

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `start` | `solveTabulated` |
| 2 | `smallest[0]` | `-2` |
| 3 | `largest[0]` | `-2` |
| 4 | `smallest[1]` | `-6` |
| 5 | `largest[1]` | `3` |
| 6 | `smallest[2]` | `-12` |
| 7 | `largest[2]` | `24` |

Final result: **`24`**.

## Optimized

This follows the official nonempty-array and product-range constraints. Zero naturally restarts both extremes; retaining only the maximum would lose the path to 24.

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `start` | `solveOptimized` |
| 2 | `previousSmallest` | `-2` |
| 3 | `previousLargest` | `-2` |
| 4 | `answer` | `-2` |
| 5 | `extendSmallest` | `-6` |
| 6 | `extendLargest` | `-6` |
| 7 | `currentSmallest` | `-6` |
| 8 | `currentLargest` | `3` |
| 9 | `answer` | `3` |
| 10 | `previousSmallest` | `-6` |
| 11 | `previousLargest` | `3` |
| 12 | `extendSmallest` | `24` |
| 13 | `extendLargest` | `-12` |
| 14 | `currentSmallest` | `-12` |
| 15 | `currentLargest` | `24` |
| 16 | `answer` | `24` |
| 17 | `previousSmallest` | `-12` |
| 18 | `previousLargest` | `24` |

Final result: **`24`**.

Try changing one value in `main.go`, predict which state changes first, then run the program and check your final answer. The trace above is a recorded example, not runtime logging enabled in the solution.
