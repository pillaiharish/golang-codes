# Phase 2: 1D decision DP

[DP index](../README.md) · [All pattern guides](README.md) · [Progress tracker](../NOTES.md)

## Building blocks

For take/skip, define `dp[i]` over the first i items. House Robber compares skipping the last house with taking it and using the answer two positions earlier. House Robber II removes one circular endpoint at a time; separately handle a single house. Delete and Earn changes the axis from input index to value, so aggregate equal values first.

Decode Ways adds valid single-digit and two-digit endings. Zero is a validity constraint, not a standalone encoding. Integer Break chooses a first part and decides whether to split the remainder again; at least one split is mandatory. Perfect Squares minimizes the number of reusable square terms.

Maximum Subarray uses a different invariant: the best nonempty subarray **ending at i**, then a separate global maximum. Initialize from the first element to handle all-negative arrays. Maximum Product Subarray needs both a minimum and a maximum ending here because a negative multiplier reverses their roles. Compute new values from the old pair.

## Checkpoint

- Explain the difference between best-for-a-prefix and best-ending-here.
- Derive House Robber’s recurrence and its O(1) storage version.
- Trace Decode Ways on `10`, `06` and `111`.
- Trace a negative product and a zero without losing a useful minimum state.

## Exercise index

| Exercise | Problem | Difficulty | Worked solution |
| --- | --- | --- | --- |
| Q10 | [198. House Robber](../10-house-robber/README.md) | Medium | [Explanation](../10-house-robber/solution/README.md) · [Code](../10-house-robber/solution/01-recursion.go) |
| Q11 | [213. House Robber II](../11-house-robber-ii/README.md) | Medium | [Explanation](../11-house-robber-ii/solution/README.md) · [Code](../11-house-robber-ii/solution/01-recursion.go) |
| Q12 | [91. Decode Ways](../12-decode-ways/README.md) | Medium | [Explanation](../12-decode-ways/solution/README.md) · [Code](../12-decode-ways/solution/01-recursion.go) |
| Q13 | [53. Maximum Subarray](../13-maximum-subarray/README.md) | Medium | [Explanation](../13-maximum-subarray/solution/README.md) · [Code](../13-maximum-subarray/solution/01-recursion.go) |
| Q14 | [152. Maximum Product Subarray](../14-maximum-product-subarray/README.md) | Medium | [Explanation](../14-maximum-product-subarray/solution/README.md) · [Code](../14-maximum-product-subarray/solution/01-recursion.go) |
| Q15 | [740. Delete and Earn](../15-delete-and-earn/README.md) | Medium | [Explanation](../15-delete-and-earn/solution/README.md) · [Code](../15-delete-and-earn/solution/01-recursion.go) |
| Q16 | [343. Integer Break](../16-integer-break/README.md) | Medium | [Explanation](../16-integer-break/solution/README.md) · [Code](../16-integer-break/solution/01-recursion.go) |
| Q17 | [279. Perfect Squares](../17-perfect-squares/README.md) | Medium | [Explanation](../17-perfect-squares/solution/README.md) · [Code](../17-perfect-squares/solution/01-recursion.go) |
