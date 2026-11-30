# Phase 4: Knapsack, subset and coin change DP

[DP index](../README.md) · [All pattern guides](README.md) · [Progress tracker](../NOTES.md)

## Building blocks

Begin with an item-index plus remaining-capacity state. For 0/1 knapsack, choosing an item moves to the next item; for unbounded knapsack, the same item may remain available. This distinction survives compression: descending capacity uses the previous item layer, while ascending capacity permits reuse.

Keep feasibility (`bool`), minimum count and number of ways separate. Coin Change minimizes coins; Coin Change II counts combinations; Combination Sum IV counts ordered sequences. For counting, `ways[0]=1` represents the empty construction. Coins outside/amount ascending avoids permutations; amounts outside/candidate-last-number inside counts them.

For Target Sum, let positive and negative groups sum to P and N. Then `P+N=S` and `P-N=target`, so `P=(S+target)/2`. Reject impossible magnitude/parity first. Each zero doubles assignment choices, so preserve it in counting transitions. Last Stone Weight II seeks a subset as close as possible to half the total.

Ones and Zeroes has two capacities; both descend for each item. Word Break is prefix segmentation with dictionary membership, not a numerical capacity problem. Memoize false results too and account for substring hashing costs in Go.

## Checkpoint

- Trace `[1,2]`, target 3, for combinations versus ordered sequences.
- Demonstrate how ascending updates reuse a single 0/1 item incorrectly.
- Derive Target Sum’s transformation and explain zero handling.
- State the dimensions and loop directions for two-budget knapsack.

## Exercise index

| Exercise | Problem | Difficulty | Worked solution |
| --- | --- | --- | --- |
| Q24 | [322. Coin Change](../24-coin-change/README.md) | Medium | [Explanation](../24-coin-change/solution/README.md) · [Code](../24-coin-change/solution/01-recursion.go) |
| Q25 | [518. Coin Change II](../25-coin-change-ii/README.md) | Medium | [Explanation](../25-coin-change-ii/solution/README.md) · [Code](../25-coin-change-ii/solution/01-recursion.go) |
| Q26 | [416. Partition Equal Subset Sum](../26-partition-equal-subset-sum/README.md) | Medium | [Explanation](../26-partition-equal-subset-sum/solution/README.md) · [Code](../26-partition-equal-subset-sum/solution/01-recursion.go) |
| Q27 | [494. Target Sum](../27-target-sum/README.md) | Medium | [Explanation](../27-target-sum/solution/README.md) · [Code](../27-target-sum/solution/01-recursion.go) |
| Q28 | [377. Combination Sum IV](../28-combination-sum-iv/README.md) | Medium | [Explanation](../28-combination-sum-iv/solution/README.md) · [Code](../28-combination-sum-iv/solution/01-recursion.go) |
| Q29 | [474. Ones and Zeroes](../29-ones-and-zeroes/README.md) | Medium | [Explanation](../29-ones-and-zeroes/solution/README.md) · [Code](../29-ones-and-zeroes/solution/01-recursion.go) |
| Q30 | [1049. Last Stone Weight II](../30-last-stone-weight-ii/README.md) | Medium | [Explanation](../30-last-stone-weight-ii/solution/README.md) · [Code](../30-last-stone-weight-ii/solution/01-recursion.go) |
| Q31 | [139. Word Break](../31-word-break/README.md) | Medium | [Explanation](../31-word-break/solution/README.md) · [Code](../31-word-break/solution/01-recursion.go) |
