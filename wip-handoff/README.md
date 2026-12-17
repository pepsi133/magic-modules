# WIP handoff: spend_cap follow-up (branch `spend-cap-lift-followup`)

This directory and `env.example` are in the last commit of the branch. Drop that commit
before the real PR, for example with `git rebase --onto HEAD~2 HEAD~1` or
`git reset --hard HEAD~1` when it is the tip.

## State on 2026-12-17

- Base: upstream `main` at a1ad277562. PR #20746 (spend_cap) is merged as b27aa872bd.
- Commit fc1211bf23 holds the provider change (C1 state fix, C2 lift-pending retry, C3 docs and
  sample, unit tests). It is unsigned and carries no trailer.
- Verified on 2026-12-17: generation (ga, billingbudgets), `gofmt`, `go vet`, and the
  `TestUnit` tests of the `billingbudgets` package pass. The live matrix ran on 2026-12-14
  against a real cap: results are in `pr-body.md`. The raw run logs stay local because they
  hold identifiers.
- Nothing is pushed. No PR is open.

## Files

| File | What |
|---|---|
| `commit-message.txt` | Message of fc1211bf23. |
| `pr-body.md` | PR title and body draft, with release notes. |
| `plan-spend-cap-followup.md` | Sanitized plan: facts F1 to F13, decisions D1 to D4, open rulings O1 to O3, test matrix. |
| `comment-20746-2026-12-11.md` | Earlier comment draft for #20746 (attribution). Check whether it is still needed. |
| `../env.example` | Keys for every identifier this work uses, with the source of each value. |

## Decisions

- D1 to D4 (plan section 1) stand.
- O1 to O3 stay open for the owner: O1 (the C2 retry under D1), O2 (identity and scope of the
  live test), O3 (end state of the test cap budget). The code in fc1211bf23 includes C2, so a
  "no" on O1 means removing C2, its unit tests, its release note and the retry rows.

## Before the real PR

1. The `Co-Authored-By` trailer is already removed from the commits (owner decision of 2026-12-17).
2. Sign the commit in the owner's terminal if the PR needs signed commits.
3. Drop this handoff commit.
4. Build the compare link with `.agents/scripts/build_pr_link.py` (title cap 63 characters).
