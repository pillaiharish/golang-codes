# Q4. 1137. N-th Tribonacci Number

[DP index](../README.md) · [Open worked solution](solution/README.md) · [Pattern guide](../topics/01-basics.md) · [Revision notes](../NOTES.md) · [Previous exercise](../3-min-cost-climbing-stairs/README.md) · [Next exercise](../5-is-subsequence/README.md)

**Difficulty:** Easy · **First phase:** 1 · **Pattern:** Three-predecessor recurrence

[Official problem and constraints](https://leetcode.com/problems/n-th-tribonacci-number/)

## Your task

Compute T(n) with T(0)=0, T(1)=T(2)=1 and the sum of the preceding three terms. Read the official constraints before choosing numeric types or allocating the table.

**Trace by hand:** n=4 gives 4.

## Practice progression

1. Describe the recursive choices and termination conditions; draw a small call tree. Run brute force only on tiny inputs.
2. Identify repeated states and memoize them with an explicit computed/uncomputed distinction.
3. Define a table and fill it in dependency order, explaining every boundary.
4. Reduce space where dependencies allow it. If rolling storage loses information needed for reconstruction, explain that trade-off.
5. State time and auxiliary space for each version, counting the recursion stack and output separately.

For a problem with a simpler direct, greedy, two-pointer or expansion solution, compare it after the DP exercise. Do not force four artificial implementations when a formulation does not benefit from them.

## Questions before reading hints

- Which three old values must survive an update?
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

Use three base cases and T(n)=T(n-1)+T(n-2)+T(n-3).

</details>

<details>
<summary>Reveal the complexity target</summary>

O(n) time, O(1) optimized auxiliary space. This is a target for the named approach, not evidence that an implementation has been completed. Include language-operation costs when relevant.

</details>

## Local practice

After your attempt, open the [worked solution and dry run](solution/README.md), [runnable Go variants](solution/01-recursion.go), and [tests](solution/main_test.go). Follow the [local Go workflow](../PRACTICE-GUIDE.md#local-go-workflow) to run the reference or create a separate attempt. Record your own results with the [problem note template](../PRACTICE-GUIDE.md#problem-note-template).
