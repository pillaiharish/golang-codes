# Phase 8: Hard mixed DP

[DP index](../README.md) · [All pattern guides](README.md) · [Progress tracker](../NOTES.md)

## Building blocks

Longest Valid Parentheses stores the valid suffix ending at each position; connecting adjacent valid blocks needs the index immediately before the newly matched opening bracket. Compare a stack solution. Palindrome Partitioning II combines a palindrome table with a minimum-piece prefix DP; cuts are pieces minus one for a nonempty string.

Longest Increasing Path is DP on an implicit DAG. Strictly increasing edges cannot form a cycle, so memoized DFS visits each cell’s result once. A global visited flag that suppresses later callers is not a replacement for cached path lengths. Worst-case stack depth can be the number of cells; topological layers give an iterative alternative.

Russian Doll Envelopes requires sorting widths ascending and equal-width heights descending before a strict height LIS. Equal widths must never extend the chain.

For Burst Balloons, choose the **last** balloon in an open interval. The remaining boundaries are then known and its left and right subproblems are independent. Fill shorter intervals before longer ones; keep the full interval table unless you can prove a stronger storage reduction.

Weighted job scheduling compares skipping a job with taking its profit plus the next compatible suffix. Sort, then binary-search for a start time at least the current end time. Revisit Dungeon Game’s reversed state and Distinct Subsequences’ counting transitions to test transfer between patterns.

## Checkpoint

- Explain why choosing the first balloon leaves changing neighbors but choosing the last fixes them.
- Prove the increasing matrix graph is acyclic and account for stack depth.
- Give an equal-width envelope counterexample to the wrong sort order.
- Find a compatible job when one starts exactly as another ends.

## Exercise index

| Exercise | Problem | Difficulty | Worked solution |
| --- | --- | --- | --- |
| Q51 | [32. Longest Valid Parentheses](../51-longest-valid-parentheses/README.md) | Hard | [Explanation](../51-longest-valid-parentheses/solution/README.md) · [Code](../51-longest-valid-parentheses/solution/01-recursion.go) |
| Q52 | [132. Palindrome Partitioning II](../52-palindrome-partitioning-ii/README.md) | Hard | [Explanation](../52-palindrome-partitioning-ii/solution/README.md) · [Code](../52-palindrome-partitioning-ii/solution/01-recursion.go) |
| Q53 | [329. Longest Increasing Path in a Matrix](../53-longest-increasing-path-in-a-matrix/README.md) | Hard | [Explanation](../53-longest-increasing-path-in-a-matrix/solution/README.md) · [Code](../53-longest-increasing-path-in-a-matrix/solution/01-recursion.go) |
| Q54 | [354. Russian Doll Envelopes](../54-russian-doll-envelopes/README.md) | Hard | [Explanation](../54-russian-doll-envelopes/solution/README.md) · [Code](../54-russian-doll-envelopes/solution/01-recursion.go) |
| Q55 | [312. Burst Balloons](../55-burst-balloons/README.md) | Hard | [Explanation](../55-burst-balloons/solution/README.md) · [Code](../55-burst-balloons/solution/01-recursion.go) |
| Q56 | [1235. Maximum Profit in Job Scheduling](../56-maximum-profit-in-job-scheduling/README.md) | Hard | [Explanation](../56-maximum-profit-in-job-scheduling/solution/README.md) · [Code](../56-maximum-profit-in-job-scheduling/solution/01-recursion.go) |
| Q23 | [174. Dungeon Game](../23-dungeon-game/README.md) | Hard | [Explanation](../23-dungeon-game/solution/README.md) · [Code](../23-dungeon-game/solution/01-recursion.go) |
| Q42 | [115. Distinct Subsequences](../42-distinct-subsequences/README.md) | Hard | [Explanation](../42-distinct-subsequences/solution/README.md) · [Code](../42-distinct-subsequences/solution/01-recursion.go) |
