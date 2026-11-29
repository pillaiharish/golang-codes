# Phase 1: Absolute DP basics

[DP index](../README.md) · [All pattern guides](README.md) · [Progress tracker](../NOTES.md)

## Building blocks

Use Fibonacci to separate the recursion tree from the much smaller set of unique arguments. Draw `F(5)` and highlight repeated `F(3)` and `F(2)` calls. A cache evaluates each state once; a table computes the same states in dependency order. There are O(n) states with O(1) work each, plus O(n) stack depth for the recursive formulation.

Climbing Stairs counts constructions, while Min Cost Climbing Stairs minimizes a cost. The same dependency shape can use different aggregation and base cases. Define whether an index means the step you paid for or the position you reached. Tribonacci adds one more live predecessor; Pascal’s Triangle introduces row dependencies and output-space accounting.

Counting Bits uses a smaller binary state. Divisor Game asks whether any move leaves a losing state for the opponent; derive its recurrence before proving the parity shortcut. Is Subsequence and Stock I show when a compact direct scan is preferable to a general DP table.

## Checkpoint

- Draw a call tree, identify repeated states and write both memoized and iterative versions.
- Explain why Fibonacci uses `F(0)=0` but a counting recurrence can use `ways(0)=1`.
- Trace two rolling variables without overwriting a value too early.
- Explain where DP is a learning exercise and a simpler algorithm is the final choice.

## Exercise index

| Exercise | Problem | Difficulty |
| --- | --- | --- |
| Q1 | [509. Fibonacci Number](../1-fibonacci-number/README.md) | Easy |
| Q2 | [70. Climbing Stairs](../2-climbing-stairs/README.md) | Easy |
| Q3 | [746. Min Cost Climbing Stairs](../3-min-cost-climbing-stairs/README.md) | Easy |
| Q4 | [1137. N-th Tribonacci Number](../4-n-th-tribonacci-number/README.md) | Easy |
| Q5 | [392. Is Subsequence](../5-is-subsequence/README.md) | Easy |
| Q6 | [1025. Divisor Game](../6-divisor-game/README.md) | Easy |
| Q7 | [118. Pascal’s Triangle](../7-pascals-triangle/README.md) | Easy |
| Q8 | [338. Counting Bits](../8-counting-bits/README.md) | Easy |
| Q9 | [121. Best Time to Buy and Sell Stock](../9-best-time-to-buy-and-sell-stock/README.md) | Easy |
