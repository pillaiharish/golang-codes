# Phase 5: LIS, LCS and palindrome DP

[DP index](../README.md) · [All pattern guides](README.md) · [Progress tracker](../NOTES.md)

## Building blocks

LIS uses the best increasing subsequence ending at each index: inspect earlier smaller values, start each length at one, then take the global maximum. Strict comparison matters for duplicate values. The O(n log n) tails method maintains the smallest possible tail for each length; its tails array is not necessarily one actual subsequence. Counting LIS additionally tracks how many ways attain each length.

For LCS, `dp[i][j]` compares two prefixes. Matching final characters extend the diagonal; mismatches skip one side. Empty prefixes have length zero. Delete Operation uses `m+n-2*LCS`; Minimum ASCII Delete Sum optimizes weighted deletions instead of character count. Uncrossed Lines is the same order-preserving match on arrays.

A substring is contiguous; a subsequence may skip positions. Palindrome substrings require equal endpoints and a palindromic interior, filled in increasing interval length. Center expansion gives O(n²) time and O(1) auxiliary space for longest-substring and counting tasks. Palindrome subsequences may skip either endpoint; singletons have length one and empty intervals zero.

## Checkpoint

- Explain the roles of ending index, paired prefixes and interval boundaries.
- Trace duplicate LIS values and replace-versus-add count updates.
- Distinguish palindrome substring and subsequence on an input with gaps.
- Compress LCS length safely and explain what reconstruction would require.

## Exercise index

| Exercise | Problem | Difficulty |
| --- | --- | --- |
| Q32 | [300. Longest Increasing Subsequence](../32-longest-increasing-subsequence/README.md) | Medium |
| Q33 | [673. Number of Longest Increasing Subsequence](../33-number-of-longest-increasing-subsequence/README.md) | Medium |
| Q34 | [1143. Longest Common Subsequence](../34-longest-common-subsequence/README.md) | Medium |
| Q35 | [583. Delete Operation for Two Strings](../35-delete-operation-for-two-strings/README.md) | Medium |
| Q36 | [712. Minimum ASCII Delete Sum for Two Strings](../36-minimum-ascii-delete-sum-for-two-strings/README.md) | Medium |
| Q37 | [1035. Uncrossed Lines](../37-uncrossed-lines/README.md) | Medium |
| Q38 | [5. Longest Palindromic Substring](../38-longest-palindromic-substring/README.md) | Medium |
| Q39 | [647. Palindromic Substrings](../39-palindromic-substrings/README.md) | Medium |
| Q40 | [516. Longest Palindromic Subsequence](../40-longest-palindromic-subsequence/README.md) | Medium |
