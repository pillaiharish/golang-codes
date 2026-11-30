# Q32. 300. Longest Increasing Subsequence

[DP index](../README.md) · [Open worked solution](solution/README.md) · [Pattern guide](../topics/05-sequences.md) · [Revision notes](../NOTES.md) · [Previous exercise](../31-word-break/README.md) · [Next exercise](../33-number-of-longest-increasing-subsequence/README.md)

**Difficulty:** Medium · **First phase:** 5 · **Pattern:** LIS

[Official problem and constraints](https://leetcode.com/problems/longest-increasing-subsequence/)

## Your task

Return the length of a strictly increasing subsequence. Read the official constraints before choosing numeric types or allocating the table.

**Trace by hand:** nums=[2,2,2] gives 1; [3,1,2,5] gives 3.

## Practice progression

1. Describe the recursive choices and termination conditions; draw a small call tree. Run brute force only on tiny inputs.
2. Identify repeated states and memoize them with an explicit computed/uncomputed distinction.
3. Define a table and fill it in dependency order, explaining every boundary.
4. Reduce space where dependencies allow it. If rolling storage loses information needed for reconstruction, explain that trade-off.
5. State time and auxiliary space for each version, counting the recursion stack and output separately.

For a problem with a simpler direct, greedy, two-pointer or expansion solution, compare it after the DP exercise. Do not force four artificial implementations when a formulation does not benefit from them.

## Questions before reading hints

- What changes if the sequence may be nondecreasing?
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

len[i]=1+max(len[j]) for j<i and nums[j]<nums[i], defaulting to 1. Compare the tails/binary-search method after the quadratic DP.

</details>

<details>
<summary>Reveal the complexity target</summary>

O(n^2) DP time, O(n) space; tails improves time to O(n log n). This is a target for the named approach, not evidence that an implementation has been completed. Include language-operation costs when relevant.

</details>

## Local practice

After your attempt, open the [worked solution and dry run](solution/README.md), [runnable Go variants](solution/01-recursion.go), and [tests](solution/main_test.go). Follow the [local Go workflow](../PRACTICE-GUIDE.md#local-go-workflow) to run the reference or create a separate attempt. Record your own results with the [problem note template](../PRACTICE-GUIDE.md#problem-note-template).
