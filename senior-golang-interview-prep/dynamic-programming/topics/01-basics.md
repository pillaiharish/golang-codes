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

| Exercise | Problem | Difficulty | Worked solution |
| --- | --- | --- | --- |
| Q1 | [509. Fibonacci Number](../1-fibonacci-number/README.md) | Easy | [Explanation](../1-fibonacci-number/solution/README.md) · [Code](../1-fibonacci-number/solution/01-recursion.go) |
| Q2 | [70. Climbing Stairs](../2-climbing-stairs/README.md) | Easy | [Explanation](../2-climbing-stairs/solution/README.md) · [Code](../2-climbing-stairs/solution/01-recursion.go) |
| Q3 | [746. Min Cost Climbing Stairs](../3-min-cost-climbing-stairs/README.md) | Easy | [Explanation](../3-min-cost-climbing-stairs/solution/README.md) · [Code](../3-min-cost-climbing-stairs/solution/01-recursion.go) |
| Q4 | [1137. N-th Tribonacci Number](../4-n-th-tribonacci-number/README.md) | Easy | [Explanation](../4-n-th-tribonacci-number/solution/README.md) · [Code](../4-n-th-tribonacci-number/solution/01-recursion.go) |
| Q5 | [392. Is Subsequence](../5-is-subsequence/README.md) | Easy | [Explanation](../5-is-subsequence/solution/README.md) · [Code](../5-is-subsequence/solution/01-recursion.go) |
| Q6 | [1025. Divisor Game](../6-divisor-game/README.md) | Easy | [Explanation](../6-divisor-game/solution/README.md) · [Code](../6-divisor-game/solution/01-recursion.go) |
| Q7 | [118. Pascal’s Triangle](../7-pascals-triangle/README.md) | Easy | [Explanation](../7-pascals-triangle/solution/README.md) · [Code](../7-pascals-triangle/solution/01-recursion.go) |
| Q8 | [338. Counting Bits](../8-counting-bits/README.md) | Easy | [Explanation](../8-counting-bits/solution/README.md) · [Code](../8-counting-bits/solution/01-recursion.go) |
| Q9 | [121. Best Time to Buy and Sell Stock](../9-best-time-to-buy-and-sell-stock/README.md) | Easy | [Explanation](../9-best-time-to-buy-and-sell-stock/solution/README.md) · [Code](../9-best-time-to-buy-and-sell-stock/solution/01-recursion.go) |
