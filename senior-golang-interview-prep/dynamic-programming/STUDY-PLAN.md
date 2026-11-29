# Four-week DP study and revision plan

[DP index](README.md) · [Practice method](PRACTICE-GUIDE.md) · [Assessment](ASSESSMENT.md) · [Progress tracker](NOTES.md)

Use this as a suggested sequence, not a deadline. Spend roughly 60–90 minutes per study session: recall a previous state, attempt one problem or a pair of close variants, and finish with a short explanation and evidence note. For hard topics, carry the same problem into the next session. The full roadmap has 56 exercises; this month emphasizes coverage and revision rather than requiring all 56.

## Weekly priorities

| Week | Focus | Core work | Stretch or follow-up |
| --- | --- | --- | --- |
| 1 | Easy foundations and 1D DP | [509. Fibonacci Number](1-fibonacci-number/README.md) · [70. Climbing Stairs](2-climbing-stairs/README.md) · [746. Min Cost Climbing Stairs](3-min-cost-climbing-stairs/README.md) · [198. House Robber](10-house-robber/README.md) · [213. House Robber II](11-house-robber-ii/README.md) · [91. Decode Ways](12-decode-ways/README.md) · [53. Maximum Subarray](13-maximum-subarray/README.md) · [152. Maximum Product Subarray](14-maximum-product-subarray/README.md) | [392. Is Subsequence](5-is-subsequence/README.md) · [121. Best Time to Buy and Sell Stock](9-best-time-to-buy-and-sell-stock/README.md) · [1137. N-th Tribonacci Number](4-n-th-tribonacci-number/README.md) · [740. Delete and Earn](15-delete-and-earn/README.md) |
| 2 | Grid and knapsack | [62. Unique Paths](18-unique-paths/README.md) · [64. Minimum Path Sum](20-minimum-path-sum/README.md) · [221. Maximal Square](22-maximal-square/README.md) · [322. Coin Change](24-coin-change/README.md) · [518. Coin Change II](25-coin-change-ii/README.md) · [416. Partition Equal Subset Sum](26-partition-equal-subset-sum/README.md) · [494. Target Sum](27-target-sum/README.md) | [63. Unique Paths II](19-unique-paths-ii/README.md) · [120. Triangle](21-triangle/README.md) · [377. Combination Sum IV](28-combination-sum-iv/README.md) · [474. Ones and Zeroes](29-ones-and-zeroes/README.md) |
| 3 | LIS, LCS, palindrome and edits | [300. Longest Increasing Subsequence](32-longest-increasing-subsequence/README.md) · [1143. Longest Common Subsequence](34-longest-common-subsequence/README.md) · [5. Longest Palindromic Substring](38-longest-palindromic-substring/README.md) · [647. Palindromic Substrings](39-palindromic-substrings/README.md) · [516. Longest Palindromic Subsequence](40-longest-palindromic-subsequence/README.md) · [72. Edit Distance](41-edit-distance/README.md) | [673. Number of Longest Increasing Subsequence](33-number-of-longest-increasing-subsequence/README.md) · [583. Delete Operation for Two Strings](35-delete-operation-for-two-strings/README.md) · [712. Minimum ASCII Delete Sum for Two Strings](36-minimum-ascii-delete-sum-for-two-strings/README.md) · [97. Interleaving String](43-interleaving-string/README.md) |
| 4 | Stock states, hard patterns and revision | [121. Best Time to Buy and Sell Stock](9-best-time-to-buy-and-sell-stock/README.md) · [309. Best Time to Buy and Sell Stock with Cooldown](47-best-time-to-buy-and-sell-stock-with-cooldown/README.md) · [329. Longest Increasing Path in a Matrix](53-longest-increasing-path-in-a-matrix/README.md) · [312. Burst Balloons](55-burst-balloons/README.md) · [32. Longest Valid Parentheses](51-longest-valid-parentheses/README.md) | [122. Best Time to Buy and Sell Stock II](46-best-time-to-buy-and-sell-stock-ii/README.md) · [714. Best Time to Buy and Sell Stock with Transaction Fee](48-best-time-to-buy-and-sell-stock-with-transaction-fee/README.md) · [1235. Maximum Profit in Job Scheduling](56-maximum-profit-in-job-scheduling/README.md) · [174. Dungeon Game](23-dungeon-game/README.md) · [115. Distinct Subsequences](42-distinct-subsequences/README.md) |

## Weekly rhythm

1. **Sessions 1–4:** attempt the week’s core problems in listed order; use one session for a difficult problem or split a close pair across sessions as needed.
2. **Session 5:** finish the remaining core work and write the state/recurrence for a related variant without coding first.
3. **Session 6:** take a timed mock or cold solve; revisit the first failed assumption.
4. **Session 7:** review notes, retry the weakest problem and leave time for rest or unfinished work.

If the core list exceeds your available sessions, extend the week before adding stretch work. Revisit a problem after a short gap and again about a week later; choose dates in the tracker based on what you can still explain.

## Weekly checkpoints

- **Week 1:** derive recursion and memoization, convert to a loop, and explain when two rolling values suffice. Contrast a prefix optimum with a best-ending-here state.
- **Week 2:** trace grid boundaries and obstacles, then explain 0/1 versus unbounded loop direction and combinations versus ordered sequences.
- **Week 3:** distinguish substring and subsequence, derive two-prefix transitions, and handle empty-string base cases. Reconstruct a small answer by hand before compressing storage.
- **Week 4:** describe state-machine transitions, prove why matrix DFS terminates, and derive an interval recurrence. Run mixed mocks using the assessment page.

## Short-on-time route

Use the [minimum preparation set](README.md#minimum-interview-preparation-set) as a coverage checklist and the [direct 20-problem progression](README.md#direct-20-problem-progression) as a solve order. Start with a cold attempt; if you cannot define the state, return to the relevant pattern guide. Prioritize correct state definitions and edge cases before harder exercises.

## Final revision session

- Write one state and recurrence from each completed phase on a blank page.
- Explain the loop order for a counting problem and a compressed grid problem.
- Re-solve one previously failed exercise without opening hints.
- Complete one mixed mock, then record actual outcomes and remaining gaps.

The [progress tracker](NOTES.md) keeps implementation stages and cold recall separate. Leave future dates and confidence blank until you have chosen or completed a real review.
