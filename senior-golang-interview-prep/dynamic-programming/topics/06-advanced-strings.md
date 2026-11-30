# Phase 6: Edit distance and advanced string DP

[DP index](../README.md) · [All pattern guides](README.md) · [Progress tracker](../NOTES.md)

## Building blocks

For Edit Distance, `dp[i][j]` is the cost to transform the first i source characters into the first j target characters. Deleting moves to `(i-1,j)`, inserting to `(i,j-1)` and replacing to `(i-1,j-1)`. Matching characters need no edit. Initialize the empty-column cost to i and the empty-row cost to j.

Distinct Subsequences counts selections, not a maximum length. Skipping a source character is always possible; using it adds another branch only when it matches the target character. Every source prefix contains the empty target in one way. In a compressed table, update target positions downward so the current source character is used at most once.

For Interleaving String, consuming i characters of one source and j of the other fixes the target position to i+j. Reject total-length mismatch; consider either source if its next character matches. Avoid a greedy choice when both sources match.

Regex Matching and Wildcard Matching have different grammars. Regex `*` repeats the **preceding element**, so zero repetitions skip a pair. Wildcard `*` stands alone for any sequence, so skipping it moves one pattern position. Both require a whole-string match and careful empty-text initialization.

## Checkpoint

- Explain each edit as a move between prefixes, including empty inputs.
- Trace why repeated source letters create multiple distinct selections.
- Produce an interleaving example where a first-match greedy choice fails.
- Describe the two star semantics without treating the problems as interchangeable.

## Exercise index

| Exercise | Problem | Difficulty | Worked solution |
| --- | --- | --- | --- |
| Q41 | [72. Edit Distance](../41-edit-distance/README.md) | Medium | [Explanation](../41-edit-distance/solution/README.md) · [Code](../41-edit-distance/solution/01-recursion.go) |
| Q42 | [115. Distinct Subsequences](../42-distinct-subsequences/README.md) | Hard | [Explanation](../42-distinct-subsequences/solution/README.md) · [Code](../42-distinct-subsequences/solution/01-recursion.go) |
| Q43 | [97. Interleaving String](../43-interleaving-string/README.md) | Medium | [Explanation](../43-interleaving-string/solution/README.md) · [Code](../43-interleaving-string/solution/01-recursion.go) |
| Q44 | [10. Regular Expression Matching](../44-regular-expression-matching/README.md) | Hard | [Explanation](../44-regular-expression-matching/solution/README.md) · [Code](../44-regular-expression-matching/solution/01-recursion.go) |
| Q45 | [44. Wildcard Matching](../45-wildcard-matching/README.md) | Hard | [Explanation](../45-wildcard-matching/solution/README.md) · [Code](../45-wildcard-matching/solution/01-recursion.go) |
