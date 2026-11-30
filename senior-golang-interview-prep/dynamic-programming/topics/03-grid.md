# Phase 3: Grid and matrix DP

[DP index](../README.md) · [All pattern guides](README.md) · [Progress tracker](../NOTES.md)

## Building blocks

State what `dp[r][c]` means before choosing traversal direction. Right/down path problems form an acyclic dependency graph. Unique Paths adds predecessor counts; Minimum Path Sum adds the current cell’s cost to the cheapest valid predecessor. For obstacles, blocked cells contribute zero paths, including a blocked start or destination.

In a left-to-right rolling row, `dp[c]` still represents the cell above and `dp[c-1]` already represents the current row’s left neighbor. First-row and first-column initialization must obey the same movement rules. Triangle can work upward from a copy of the final row.

Maximal Square stores a side length ending at a cell. It needs top, left and diagonal; return the square of the maximum side to produce an area. Save the old diagonal during compression.

Dungeon Game stores minimum health **on entry** to a cell that permits survival to the end. Work backward: `need=max(1,min(next needs)-cellValue)`. At the destination use `max(1,1-cellValue)`. A minimum-total-sum route does not capture intermediate survival requirements.

## Checkpoint

- Trace a one-row grid, an obstacle on the boundary and a blocked start.
- Explain every rolling variable before and after an update.
- Distinguish square area from side length and triangle input mutation from auxiliary storage.
- Explain why Dungeon Game depends on future required health.

## Exercise index

| Exercise | Problem | Difficulty | Worked solution |
| --- | --- | --- | --- |
| Q18 | [62. Unique Paths](../18-unique-paths/README.md) | Medium | [Explanation](../18-unique-paths/solution/README.md) · [Code](../18-unique-paths/solution/01-recursion.go) |
| Q19 | [63. Unique Paths II](../19-unique-paths-ii/README.md) | Medium | [Explanation](../19-unique-paths-ii/solution/README.md) · [Code](../19-unique-paths-ii/solution/01-recursion.go) |
| Q20 | [64. Minimum Path Sum](../20-minimum-path-sum/README.md) | Medium | [Explanation](../20-minimum-path-sum/solution/README.md) · [Code](../20-minimum-path-sum/solution/01-recursion.go) |
| Q21 | [120. Triangle](../21-triangle/README.md) | Medium | [Explanation](../21-triangle/solution/README.md) · [Code](../21-triangle/solution/01-recursion.go) |
| Q22 | [221. Maximal Square](../22-maximal-square/README.md) | Medium | [Explanation](../22-maximal-square/solution/README.md) · [Code](../22-maximal-square/solution/01-recursion.go) |
| Q23 | [174. Dungeon Game](../23-dungeon-game/README.md) | Hard | [Explanation](../23-dungeon-game/solution/README.md) · [Code](../23-dungeon-game/solution/01-recursion.go) |
