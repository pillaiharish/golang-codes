# Q27. 494. Target Sum

[DP index](../README.md) · [Open worked solution](solution/README.md) · [Pattern guide](../topics/04-knapsack.md) · [Revision notes](../NOTES.md) · [Previous exercise](../26-partition-equal-subset-sum/README.md) · [Next exercise](../28-combination-sum-iv/README.md)

**Difficulty:** Medium · **First phase:** 4 · **Pattern:** Signed choices and subset counting

[Official problem and constraints](https://leetcode.com/problems/target-sum/)

## Your task

Assign a plus or minus to every nonnegative value and count assignments reaching target. Read the official constraints before choosing numeric types or allocating the table.

**Trace by hand:** `[1,1,1,1,1]`, target `3` gives `5`; `[1,0]`, target `1` gives `2`; `[0,0]`, target `0` gives `4`.

Start with the [five checkpoints](solution/README.md#five-checkpoints-before-coding), compare them with [Partition Equal Subset Sum](../26-partition-equal-subset-sum/solution/README.md), then follow the [zero and counting traces](solution/TRACE.md). Remember: **derive P → take/skip → add counts → process every item → backward sums including zero**.

## Practice progression

1. Describe the recursive choices and termination conditions; draw a small call tree. Run brute force only on tiny inputs.
2. Identify repeated states and memoize them with an explicit computed/uncomputed distinction.
3. Define a table and fill it in dependency order, explaining every boundary.
4. Reduce space where dependencies allow it. If rolling storage loses information needed for reconstruction, explain that trade-off.
5. State time and auxiliary space for each version, counting the recursion stack and output separately.

For a problem with a simpler direct, greedy, two-pointer or expansion solution, compare it after the DP exercise. Do not force four artificial implementations when a formulation does not benefit from them.

## Questions before reading hints

- Why must a zero double the count even though it changes no sum?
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

With S=sum(nums), count subsets totaling (S+target)/2 after range/parity checks; descending updates count each item once, including zeros.

</details>

<details>
<summary>Reveal the complexity target</summary>

O(n*(P+1)) time, O(P+1) space for P=(sum(nums)+target)/2; the +1 includes the valid P=0 case. This is a target for the named approach, not evidence that an implementation has been completed. Include language-operation costs when relevant.

</details>

## Local practice

After your attempt, open the [worked solution and dry run](solution/README.md), [recursive code](solution/01-recursion.go), [one-row solution](solution/04-optimized.go), and [tests](solution/main_test.go). Follow the [local Go workflow](../PRACTICE-GUIDE.md#local-go-workflow) to run the reference or create a separate attempt. Record your own results with the [problem note template](../PRACTICE-GUIDE.md#problem-note-template).
