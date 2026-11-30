# Q54. 354. Russian Doll Envelopes

[DP index](../README.md) · [Open worked solution](solution/README.md) · [Pattern guide](../topics/08-hard-mixed.md) · [Revision notes](../NOTES.md) · [Previous exercise](../53-longest-increasing-path-in-a-matrix/README.md) · [Next exercise](../55-burst-balloons/README.md)

**Difficulty:** Hard · **First phase:** 8 · **Pattern:** Sorting plus LIS

[Official problem and constraints](https://leetcode.com/problems/russian-doll-envelopes/)

## Your task

Nest envelopes only when both width and height strictly increase, without rotation. Read the official constraints before choosing numeric types or allocating the table.

**Trace by hand:** envelopes=[[2,3],[2,4],[3,5]] gives 2.

## Practice progression

1. Describe the recursive choices and termination conditions; draw a small call tree. Run brute force only on tiny inputs.
2. Identify repeated states and memoize them with an explicit computed/uncomputed distinction.
3. Define a table and fill it in dependency order, explaining every boundary.
4. Reduce space where dependencies allow it. If rolling storage loses information needed for reconstruction, explain that trade-off.
5. State time and auxiliary space for each version, counting the recursion stack and output separately.

For a problem with a simpler direct, greedy, two-pointer or expansion solution, compare it after the DP exercise. Do not force four artificial implementations when a formulation does not benefit from them.

## Questions before reading hints

- Why would ascending heights for equal widths admit an invalid chain?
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

Sort width ascending and equal-width height descending, then take a strictly increasing LIS of heights.

</details>

<details>
<summary>Reveal the complexity target</summary>

O(n log n) time, O(n) auxiliary space. This is a target for the named approach, not evidence that an implementation has been completed. Include language-operation costs when relevant.

</details>

## Local practice

After your attempt, open the [worked solution and dry run](solution/README.md), [runnable Go variants](solution/01-recursion.go), and [tests](solution/main_test.go). Follow the [local Go workflow](../PRACTICE-GUIDE.md#local-go-workflow) to run the reference or create a separate attempt. Record your own results with the [problem note template](../PRACTICE-GUIDE.md#problem-note-template).
