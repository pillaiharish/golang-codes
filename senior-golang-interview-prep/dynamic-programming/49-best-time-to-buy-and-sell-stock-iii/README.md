# Q49. 123. Best Time to Buy and Sell Stock III

[DP index](../README.md) · [Open worked solution](solution/README.md) · [Pattern guide](../topics/07-stock-states.md) · [Revision notes](../NOTES.md) · [Previous exercise](../48-best-time-to-buy-and-sell-stock-with-transaction-fee/README.md) · [Next exercise](../50-best-time-to-buy-and-sell-stock-iv/README.md)

**Difficulty:** Hard · **First phase:** 7 · **Pattern:** Two-transaction states

[Official problem and constraints](https://leetcode.com/problems/best-time-to-buy-and-sell-stock-iii/)

## Your task

Find the maximum profit using at most two complete transactions. Read the official constraints before choosing numeric types or allocating the table.

**Trace by hand:** prices=[1,4,2,7] gives 8.

## Practice progression

1. Describe the recursive choices and termination conditions; draw a small call tree. Run brute force only on tiny inputs.
2. Identify repeated states and memoize them with an explicit computed/uncomputed distinction.
3. Define a table and fill it in dependency order, explaining every boundary.
4. Reduce space where dependencies allow it. If rolling storage loses information needed for reconstruction, explain that trade-off.
5. State time and auxiliary space for each version, counting the recursion stack and output separately.

For a problem with a simpler direct, greedy, two-pointer or expansion solution, compare it after the DP exercise. Do not force four artificial implementations when a formulation does not benefit from them.

## Questions before reading hints

- How do you define whether a transaction is counted at buy or sell?
- What precisely does one state mean, and which choices can change the answer?
- What is the smallest legal input? Which zero, duplicate, impossible, boundary or tie cases apply under this problem’s constraints?
- Which old values would an in-place update overwrite too early?
- Can you justify the recurrence by separating all possible final or first choices?

## Acceptance checklist

- [ ] Define the state, recurrence, base cases and evaluation order in plain language.
- [ ] Implement the applicable versions in Go and compare their outputs on small inputs.
- [ ] Check the diagnostic example and add boundary and adversarial cases.
- [ ] Explain complexity, numeric bounds and any mutation of the input.
- [ ] Re-solve without notes and record the actual result in [NOTES.md](../NOTES.md).

## Hints after your attempt

<details>
<summary>Reveal the state and recurrence direction</summary>

Use day, holding status and completed-sale count; only a sell advances the count and at most two sells are allowed.

</details>

<details>
<summary>Reveal the complexity target</summary>

O(n) time, O(1) space for the fixed two-transaction state set. This is a target for the named approach, not evidence that an implementation has been completed. Include language-operation costs when relevant.

</details>

## Local practice

After your attempt, open the [worked solution and dry run](solution/README.md), [runnable Go variants](solution/01-recursion.go), and [tests](solution/main_test.go). Follow the [local Go workflow](../PRACTICE-GUIDE.md#local-go-workflow) to run the reference or create a separate attempt. Record your own results with the [problem note template](../PRACTICE-GUIDE.md#problem-note-template).
