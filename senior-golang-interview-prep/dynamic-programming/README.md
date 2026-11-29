# Senior Go dynamic programming interview preparation

[Senior preparation index](../README.md) · [Repository index](../../README.md) · [Concurrency track](../concurrency/README.md)

A pattern-based progression for Go developers preparing for product-company interviews: **56 unique exercises across eight phases**, with numbered question-first folders, diagnostic examples, recall prompts and expandable hints. Study from easy fundamentals through 1D, grid, knapsack, sequence/string, stock-state and interval DP.

For each suitable problem, practice **brute-force recursion → top-down memoization → bottom-up tabulation → space optimization**, then explain the state, recurrence, base cases and complexity. These pages are practice specifications and guidance; full runnable solutions are not included and no exercises are marked solved.

## Navigation

- [Starter core set: first 20](#starter-core-set-first-20)
- [Full progression: eight phases](#full-progression-eight-phases)
- [Recommended topic order](#recommended-topic-order)
- [Minimum interview preparation set](#minimum-interview-preparation-set)
- [Direct 20-problem progression](#direct-20-problem-progression)
- [Practice method and local Go workflow](PRACTICE-GUIDE.md)
- [Go-specific pitfalls and examples](GO-DP-TIPS.md)
- [Four-week study plan](STUDY-PLAN.md)
- [Assessment and mock interviews](ASSESSMENT.md)
- [Progress tracker and revision evidence](NOTES.md)
- [Pattern guide index](topics/README.md)

## How to use this track

Start with the starter core set or direct progression below, then fill the remaining exercises phase by phase. Open the question page, attempt it before revealing hints, and record what you can reproduce without help. Folder Q numbers follow first appearance in the full roadmap; a starter table’s **Order** column is its own practice order.

Some problems appear in more than one phase. Stock I (121), Dungeon Game (174) and Distinct Subsequences (115) each have one canonical exercise folder; later appearances are deliberate revisits. Difficulty labels describe the platform problem, not a strict prerequisite order. Edit Distance (72) and Interleaving String (97) are labeled **Medium** on their linked official pages, although both remain in the advanced string phase.

## Starter core set: first 20

This preserves the supplied foundation ladder, including Is Subsequence and one-transaction stock tracking as useful comparisons with simpler approaches.

| Order | Exercise | Problem | Difficulty | Pattern |
| ---: | --- | --- | --- | --- |
| 1 | Q1 | [509. Fibonacci Number](1-fibonacci-number/README.md) | Easy | Recursion and memoization |
| 2 | Q2 | [70. Climbing Stairs](2-climbing-stairs/README.md) | Easy | Fibonacci-style counting |
| 3 | Q3 | [746. Min Cost Climbing Stairs](3-min-cost-climbing-stairs/README.md) | Easy | Minimum-cost 1D DP |
| 4 | Q5 | [392. Is Subsequence](5-is-subsequence/README.md) | Easy | Subsequence recognition |
| 5 | Q9 | [121. Best Time to Buy and Sell Stock](9-best-time-to-buy-and-sell-stock/README.md) | Easy | One-transaction state tracking |
| 6 | Q10 | [198. House Robber](10-house-robber/README.md) | Medium | Take or skip |
| 7 | Q11 | [213. House Robber II](11-house-robber-ii/README.md) | Medium | Circular take or skip |
| 8 | Q12 | [91. Decode Ways](12-decode-ways/README.md) | Medium | Counting valid prefixes |
| 9 | Q13 | [53. Maximum Subarray](13-maximum-subarray/README.md) | Medium | Best ending here |
| 10 | Q14 | [152. Maximum Product Subarray](14-maximum-product-subarray/README.md) | Medium | Minimum and maximum states |
| 11 | Q18 | [62. Unique Paths](18-unique-paths/README.md) | Medium | Grid path counting |
| 12 | Q20 | [64. Minimum Path Sum](20-minimum-path-sum/README.md) | Medium | Minimum-cost grid |
| 13 | Q22 | [221. Maximal Square](22-maximal-square/README.md) | Medium | Local matrix formation |
| 14 | Q24 | [322. Coin Change](24-coin-change/README.md) | Medium | Unbounded minimum coins |
| 15 | Q25 | [518. Coin Change II](25-coin-change-ii/README.md) | Medium | Unordered unbounded counting |
| 16 | Q26 | [416. Partition Equal Subset Sum](26-partition-equal-subset-sum/README.md) | Medium | 0/1 subset feasibility |
| 17 | Q32 | [300. Longest Increasing Subsequence](32-longest-increasing-subsequence/README.md) | Medium | LIS |
| 18 | Q34 | [1143. Longest Common Subsequence](34-longest-common-subsequence/README.md) | Medium | LCS |
| 19 | Q38 | [5. Longest Palindromic Substring](38-longest-palindromic-substring/README.md) | Medium | Palindrome intervals |
| 20 | Q41 | [72. Edit Distance](41-edit-distance/README.md) | Medium | Prefix operations |

## Full progression: eight phases

### Phase 1: Absolute DP basics

**Goal:** Recognize repeated states, write memoized recursion, and translate dependencies into an iteration order.

[Pattern guide and checkpoint](topics/01-basics.md)

| Exercise | Problem | Difficulty | Pattern |
| --- | --- | --- | --- |
| Q1 | [509. Fibonacci Number](1-fibonacci-number/README.md) | Easy | Recursion and memoization |
| Q2 | [70. Climbing Stairs](2-climbing-stairs/README.md) | Easy | Fibonacci-style counting |
| Q3 | [746. Min Cost Climbing Stairs](3-min-cost-climbing-stairs/README.md) | Easy | Minimum-cost 1D DP |
| Q4 | [1137. N-th Tribonacci Number](4-n-th-tribonacci-number/README.md) | Easy | Three-predecessor recurrence |
| Q5 | [392. Is Subsequence](5-is-subsequence/README.md) | Easy | Subsequence recognition |
| Q6 | [1025. Divisor Game](6-divisor-game/README.md) | Easy | Winning and losing states |
| Q7 | [118. Pascal’s Triangle](7-pascals-triangle/README.md) | Easy | 2D construction |
| Q8 | [338. Counting Bits](8-counting-bits/README.md) | Easy | DP on binary representation |
| Q9 | [121. Best Time to Buy and Sell Stock](9-best-time-to-buy-and-sell-stock/README.md) | Easy | One-transaction state tracking |

### Phase 2: 1D decision DP

**Goal:** Explain take/skip, counting, and best-ending-here states; reduce memory only after identifying live dependencies.

[Pattern guide and checkpoint](topics/02-one-dimensional.md)

| Exercise | Problem | Difficulty | Pattern |
| --- | --- | --- | --- |
| Q10 | [198. House Robber](10-house-robber/README.md) | Medium | Take or skip |
| Q11 | [213. House Robber II](11-house-robber-ii/README.md) | Medium | Circular take or skip |
| Q12 | [91. Decode Ways](12-decode-ways/README.md) | Medium | Counting valid prefixes |
| Q13 | [53. Maximum Subarray](13-maximum-subarray/README.md) | Medium | Best ending here |
| Q14 | [152. Maximum Product Subarray](14-maximum-product-subarray/README.md) | Medium | Minimum and maximum states |
| Q15 | [740. Delete and Earn](15-delete-and-earn/README.md) | Medium | Value-axis take or skip |
| Q16 | [343. Integer Break](16-integer-break/README.md) | Medium | Partition optimization |
| Q17 | [279. Perfect Squares](17-perfect-squares/README.md) | Medium | Unbounded minimum count |

### Phase 3: Grid and matrix DP

**Goal:** Define a cell state, handle boundaries and obstacles, and compare forward and reverse traversal.

[Pattern guide and checkpoint](topics/03-grid.md)

| Exercise | Problem | Difficulty | Pattern |
| --- | --- | --- | --- |
| Q18 | [62. Unique Paths](18-unique-paths/README.md) | Medium | Grid path counting |
| Q19 | [63. Unique Paths II](19-unique-paths-ii/README.md) | Medium | Grid paths with obstacles |
| Q20 | [64. Minimum Path Sum](20-minimum-path-sum/README.md) | Medium | Minimum-cost grid |
| Q21 | [120. Triangle](21-triangle/README.md) | Medium | Triangular grid DP |
| Q22 | [221. Maximal Square](22-maximal-square/README.md) | Medium | Local matrix formation |
| Q23 | [174. Dungeon Game](23-dungeon-game/README.md) | Hard | Reverse grid DP |

### Phase 4: Knapsack, subset and coin change DP

**Goal:** Separate one-use and reusable items, feasibility and counting, and ordered versus unordered outcomes.

[Pattern guide and checkpoint](topics/04-knapsack.md)

| Exercise | Problem | Difficulty | Pattern |
| --- | --- | --- | --- |
| Q24 | [322. Coin Change](24-coin-change/README.md) | Medium | Unbounded minimum coins |
| Q25 | [518. Coin Change II](25-coin-change-ii/README.md) | Medium | Unordered unbounded counting |
| Q26 | [416. Partition Equal Subset Sum](26-partition-equal-subset-sum/README.md) | Medium | 0/1 subset feasibility |
| Q27 | [494. Target Sum](27-target-sum/README.md) | Medium | Signed choices and subset counting |
| Q28 | [377. Combination Sum IV](28-combination-sum-iv/README.md) | Medium | Ordered unbounded counting |
| Q29 | [474. Ones and Zeroes](29-ones-and-zeroes/README.md) | Medium | Two-budget 0/1 knapsack |
| Q30 | [1049. Last Stone Weight II](30-last-stone-weight-ii/README.md) | Medium | Minimum subset difference |
| Q31 | [139. Word Break](31-word-break/README.md) | Medium | Prefix segmentation |

### Phase 5: LIS, LCS and palindrome DP

**Goal:** Distinguish subsequences from substrings and reason about paired prefixes or intervals.

[Pattern guide and checkpoint](topics/05-sequences.md)

| Exercise | Problem | Difficulty | Pattern |
| --- | --- | --- | --- |
| Q32 | [300. Longest Increasing Subsequence](32-longest-increasing-subsequence/README.md) | Medium | LIS |
| Q33 | [673. Number of Longest Increasing Subsequence](33-number-of-longest-increasing-subsequence/README.md) | Medium | LIS length and count |
| Q34 | [1143. Longest Common Subsequence](34-longest-common-subsequence/README.md) | Medium | LCS |
| Q35 | [583. Delete Operation for Two Strings](35-delete-operation-for-two-strings/README.md) | Medium | LCS-derived deletion cost |
| Q36 | [712. Minimum ASCII Delete Sum for Two Strings](36-minimum-ascii-delete-sum-for-two-strings/README.md) | Medium | Weighted string alignment |
| Q37 | [1035. Uncrossed Lines](37-uncrossed-lines/README.md) | Medium | LCS on integer sequences |
| Q38 | [5. Longest Palindromic Substring](38-longest-palindromic-substring/README.md) | Medium | Palindrome intervals |
| Q39 | [647. Palindromic Substrings](39-palindromic-substrings/README.md) | Medium | Palindrome counting |
| Q40 | [516. Longest Palindromic Subsequence](40-longest-palindromic-subsequence/README.md) | Medium | Interval subsequence DP |

### Phase 6: Edit distance and advanced string DP

**Goal:** Map operations to transitions and initialize empty prefixes for boolean, minimum-cost and counting tables.

[Pattern guide and checkpoint](topics/06-advanced-strings.md)

| Exercise | Problem | Difficulty | Pattern |
| --- | --- | --- | --- |
| Q41 | [72. Edit Distance](41-edit-distance/README.md) | Medium | Prefix operations |
| Q42 | [115. Distinct Subsequences](42-distinct-subsequences/README.md) | Hard | Counting subsequence matches |
| Q43 | [97. Interleaving String](43-interleaving-string/README.md) | Medium | Two-source prefix DP |
| Q44 | [10. Regular Expression Matching](44-regular-expression-matching/README.md) | Hard | Regex prefix matching |
| Q45 | [44. Wildcard Matching](45-wildcard-matching/README.md) | Hard | Wildcard prefix matching |

### Phase 7: Stock trading and state machines

**Goal:** Name every holding/cash/cooldown/transaction state and derive updates from the previous day.

[Pattern guide and checkpoint](topics/07-stock-states.md)

| Exercise | Problem | Difficulty | Pattern |
| --- | --- | --- | --- |
| Q9 | [121. Best Time to Buy and Sell Stock](9-best-time-to-buy-and-sell-stock/README.md) | Easy | One-transaction state tracking |
| Q46 | [122. Best Time to Buy and Sell Stock II](46-best-time-to-buy-and-sell-stock-ii/README.md) | Medium | Unlimited-transaction states |
| Q47 | [309. Best Time to Buy and Sell Stock with Cooldown](47-best-time-to-buy-and-sell-stock-with-cooldown/README.md) | Medium | Stock state machine |
| Q48 | [714. Best Time to Buy and Sell Stock with Transaction Fee](48-best-time-to-buy-and-sell-stock-with-transaction-fee/README.md) | Medium | Stock states with cost |
| Q49 | [123. Best Time to Buy and Sell Stock III](49-best-time-to-buy-and-sell-stock-iii/README.md) | Hard | Two-transaction states |
| Q50 | [188. Best Time to Buy and Sell Stock IV](50-best-time-to-buy-and-sell-stock-iv/README.md) | Hard | K-transaction states |

### Phase 8: Hard mixed DP

**Goal:** Combine DP with intervals, DAG traversal, sorting and binary search; revisit reverse-grid and subsequence counting.

[Pattern guide and checkpoint](topics/08-hard-mixed.md)

| Exercise | Problem | Difficulty | Pattern |
| --- | --- | --- | --- |
| Q51 | [32. Longest Valid Parentheses](51-longest-valid-parentheses/README.md) | Hard | Valid suffix length |
| Q52 | [132. Palindrome Partitioning II](52-palindrome-partitioning-ii/README.md) | Hard | Palindrome cuts |
| Q53 | [329. Longest Increasing Path in a Matrix](53-longest-increasing-path-in-a-matrix/README.md) | Hard | DAG DFS and memoization |
| Q54 | [354. Russian Doll Envelopes](54-russian-doll-envelopes/README.md) | Hard | Sorting plus LIS |
| Q55 | [312. Burst Balloons](55-burst-balloons/README.md) | Hard | Interval DP |
| Q56 | [1235. Maximum Profit in Job Scheduling](56-maximum-profit-in-job-scheduling/README.md) | Hard | Weighted interval scheduling |
| Q23 | [174. Dungeon Game](23-dungeon-game/README.md) | Hard | Reverse grid DP |
| Q42 | [115. Distinct Subsequences](42-distinct-subsequences/README.md) | Hard | Counting subsequence matches |

## Recommended topic order

1. Fibonacci-style DP.
2. Climbing stairs and minimum cost.
3. House Robber and take/skip choices.
4. Decode Ways and counting.
5. Maximum subarray and product states.
6. Grid DP.
7. Coin Change.
8. Knapsack and subset sum.
9. LIS.
10. LCS.
11. Palindrome DP.
12. Edit distance and advanced string operations.
13. Stock state machines.
14. Interval DP and hard mixed problems.

The eight phases group related exercises; this list gives the finer topic order. Revisit a prerequisite when a later problem exposes a gap.

## Minimum interview preparation set

Use these 20 as a coverage checklist when time is limited. Their inclusion is a study priority, not a guarantee about any employer’s interview questions.

- [ ] [70. Climbing Stairs](2-climbing-stairs/README.md)
- [ ] [746. Min Cost Climbing Stairs](3-min-cost-climbing-stairs/README.md)
- [ ] [198. House Robber](10-house-robber/README.md)
- [ ] [213. House Robber II](11-house-robber-ii/README.md)
- [ ] [91. Decode Ways](12-decode-ways/README.md)
- [ ] [53. Maximum Subarray](13-maximum-subarray/README.md)
- [ ] [152. Maximum Product Subarray](14-maximum-product-subarray/README.md)
- [ ] [62. Unique Paths](18-unique-paths/README.md)
- [ ] [64. Minimum Path Sum](20-minimum-path-sum/README.md)
- [ ] [221. Maximal Square](22-maximal-square/README.md)
- [ ] [322. Coin Change](24-coin-change/README.md)
- [ ] [518. Coin Change II](25-coin-change-ii/README.md)
- [ ] [416. Partition Equal Subset Sum](26-partition-equal-subset-sum/README.md)
- [ ] [300. Longest Increasing Subsequence](32-longest-increasing-subsequence/README.md)
- [ ] [1143. Longest Common Subsequence](34-longest-common-subsequence/README.md)
- [ ] [5. Longest Palindromic Substring](38-longest-palindromic-substring/README.md)
- [ ] [72. Edit Distance](41-edit-distance/README.md)
- [ ] [121. Best Time to Buy and Sell Stock](9-best-time-to-buy-and-sell-stock/README.md)
- [ ] [309. Best Time to Buy and Sell Stock with Cooldown](47-best-time-to-buy-and-sell-stock-with-cooldown/README.md)
- [ ] [329. Longest Increasing Path in a Matrix](53-longest-increasing-path-in-a-matrix/README.md)

## Direct 20-problem progression

This second starter route moves quickly from fundamentals to cooldown states and matrix memoization. It intentionally differs from the foundation core set: it replaces Is Subsequence and Stock I with Stock with Cooldown and Longest Increasing Path.

| Order | Exercise | Problem | Difficulty | Pattern |
| ---: | --- | --- | --- | --- |
| 1 | Q1 | [509. Fibonacci Number](1-fibonacci-number/README.md) | Easy | Recursion and memoization |
| 2 | Q2 | [70. Climbing Stairs](2-climbing-stairs/README.md) | Easy | Fibonacci-style counting |
| 3 | Q3 | [746. Min Cost Climbing Stairs](3-min-cost-climbing-stairs/README.md) | Easy | Minimum-cost 1D DP |
| 4 | Q10 | [198. House Robber](10-house-robber/README.md) | Medium | Take or skip |
| 5 | Q11 | [213. House Robber II](11-house-robber-ii/README.md) | Medium | Circular take or skip |
| 6 | Q12 | [91. Decode Ways](12-decode-ways/README.md) | Medium | Counting valid prefixes |
| 7 | Q13 | [53. Maximum Subarray](13-maximum-subarray/README.md) | Medium | Best ending here |
| 8 | Q14 | [152. Maximum Product Subarray](14-maximum-product-subarray/README.md) | Medium | Minimum and maximum states |
| 9 | Q18 | [62. Unique Paths](18-unique-paths/README.md) | Medium | Grid path counting |
| 10 | Q20 | [64. Minimum Path Sum](20-minimum-path-sum/README.md) | Medium | Minimum-cost grid |
| 11 | Q22 | [221. Maximal Square](22-maximal-square/README.md) | Medium | Local matrix formation |
| 12 | Q24 | [322. Coin Change](24-coin-change/README.md) | Medium | Unbounded minimum coins |
| 13 | Q25 | [518. Coin Change II](25-coin-change-ii/README.md) | Medium | Unordered unbounded counting |
| 14 | Q26 | [416. Partition Equal Subset Sum](26-partition-equal-subset-sum/README.md) | Medium | 0/1 subset feasibility |
| 15 | Q32 | [300. Longest Increasing Subsequence](32-longest-increasing-subsequence/README.md) | Medium | LIS |
| 16 | Q34 | [1143. Longest Common Subsequence](34-longest-common-subsequence/README.md) | Medium | LCS |
| 17 | Q38 | [5. Longest Palindromic Substring](38-longest-palindromic-substring/README.md) | Medium | Palindrome intervals |
| 18 | Q41 | [72. Edit Distance](41-edit-distance/README.md) | Medium | Prefix operations |
| 19 | Q47 | [309. Best Time to Buy and Sell Stock with Cooldown](47-best-time-to-buy-and-sell-stock-with-cooldown/README.md) | Medium | Stock state machine |
| 20 | Q53 | [329. Longest Increasing Path in a Matrix](53-longest-increasing-path-in-a-matrix/README.md) | Hard | DAG DFS and memoization |

## Interview explanation checklist

- Recognize a useful pattern and justify why subproblems can be reused.
- Define a state precisely enough that two calls with the same state have the same answer.
- Derive exhaustive transitions and valid base cases.
- Trace edge cases and explain the evaluation order.
- Justify time and space, including recursion depth and Go string/map costs.
- Optimize only after showing correctness; explain simpler alternatives when available.

Use the [assessment rubric](ASSESSMENT.md) to check those skills with new inputs and follow-ups.

## Sources and scope

The supplied roadmap determines the problem selection and study sequences. Every exercise links to its official LeetCode statement for current constraints and difficulty. Prompts, diagnostic cases and hints here are study adaptations; employer-specific frequency is not asserted. [Go references](GO-DP-TIPS.md#primary-references) support the language guidance. The four-week schedule is adjustable; completion of the pages is not evidence of interview readiness.
