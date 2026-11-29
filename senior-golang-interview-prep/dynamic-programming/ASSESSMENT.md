# DP assessment and mock interviews

[DP index](README.md) · [Study plan](STUDY-PLAN.md) · [Evidence log](NOTES.md)

## Readiness rubric

Score each area from 0 to 2: **0** = cannot explain, **1** = needs a hint, **2** = explains and applies independently. Use the gaps to choose practice; this score does not predict an employer’s hiring decision.

| Area | Evidence for a score of 2 |
| --- | --- |
| Pattern recognition | Explains repeated work and why the proposed state contains enough information |
| State definition | Defines indices, remaining capacity or holding status unambiguously |
| Recurrence | Enumerates all legal choices without missing or double-counting solutions |
| Base cases | Handles empty prefixes, impossible states and the smallest legal inputs |
| Implementation | Produces correct Go with sound initialization, update order and numeric bounds |
| Complexity and communication | Counts states, work per state and stack/storage; explains a safe optimization |

Keep each score beside an actual problem attempt. Reading an answer outline is not independent recall.

## Mock 1: Take or skip, 40 minutes

- 5 min: Restate House Robber, its constraints and nonadjacency rule.
- 10 min: Derive recursion and a sufficient memoization key.
- 15 min: Implement tabulation, trace a two-house case and optimize storage.
- 10 min: Explain the circular variation and its one-house edge case.

Follow-up: return the selected house indices. Explain why two rolling values alone no longer provide the whole reconstruction.

## Mock 2: Counting and loop order, 45 minutes

- 5 min: Clarify whether order matters and whether items can be reused.
- 15 min: Derive and implement Coin Change II.
- 10 min: Trace `[1,2]` with amount 3 and explain why the answer is 2.
- 10 min: Change the task to ordered sequences, then to single-use items.
- 5 min: Explain impossible amounts, target zero, duplicate denominations and overflow assumptions.

Follow-up: why would allowing negative numbers make unbounded sequence counting potentially infinite without extra restrictions?

## Mock 3: String operations, 45 minutes

- 5 min: Distinguish substrings, subsequences and edit operations.
- 15 min: Derive Edit Distance with empty-prefix initialization.
- 15 min: Implement the table and test empty/equal/single-replacement cases.
- 10 min: Explain rolling rows and the extra work needed to reconstruct edits.

Follow-up: remove replacement from the allowed operations. Relate the resulting cost to LCS.

## Mock 4: Hard mixed patterns, 50 minutes

Choose Longest Increasing Path or Maximum Profit in Job Scheduling. Spend 10 minutes defining the state and dependency structure, 25 minutes implementing and checking edge cases, and 15 minutes defending the complexity and an alternative. For the matrix problem, explain why strict increase prevents cycles; for scheduling, demonstrate that an end time equal to a start time is compatible.

## Revision questions

1. When is recursion a useful starting point but memoization unnecessary?
2. Why does a memoized `false` need presence information?
3. Why can grid paths with four unrestricted directions fail a simple row-order DP?
4. Why does a minimum-cost problem need different impossible-state values from a counting problem?
5. When does 1D compression change a 0/1 problem into an unbounded one?
6. Why does `ways[0]=1` make counting recurrences work?
7. How can a negative value make the minimum product state useful?
8. Why can an O(n log n) LIS length method require more bookkeeping to reconstruct a subsequence?
9. Why are regex `*` and wildcard `*` different transitions?
10. Why is choosing the last balloon useful for interval DP?
11. When does returning a complete path change the space requirement?
12. Which Go operations make a nominal O(n²) transition count cost more than O(n²) time?

## Final checklist

- [ ] Re-solve one unfamiliar variation from each completed phase without hints.
- [ ] Explain state, recurrence, base cases and traversal before typing.
- [ ] Produce and trace an input that breaks a plausible wrong solution.
- [ ] Compare implementations on small inputs and record actual outcomes.
- [ ] Explain time, stack, auxiliary/output space and integer bounds.
- [ ] Identify a simpler alternative when DP is unnecessary.
