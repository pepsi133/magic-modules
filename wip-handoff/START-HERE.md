# START HERE: work-in-progress handoff

This directory and `env.example` at the repository root are in one separate commit
("wip: handoff material ..."). Drop that commit before you open the real pull request:

    git reset --hard HEAD~1                  # when the handoff commit is the last commit
    git rebase --onto <handoff>~1 <handoff>  # when later commits sit on top of it

The goal: continue the issue and the pull request from this branch alone, on another machine.

## Contents

| File | Use |
|---|---|
| `review-pointers-tldr.md` | What the change is, what is proven, what is not |
| `commit-msg.txt` | Message of the provider commit |
| `issue-terraform-provider.md` | Issue text for `hashicorp/terraform-provider-google` |
| `issue-google-api.md` | Report to Google about the per-region API behavior |
| `pr-body.md` | Pull request body for `GoogleCloudPlatform/magic-modules` |
| `pr-self-review.md` | First comment on the pull request |
| `run-logs/` | Redacted logs of the manual runs. Each file names its redactions on line 1 |

## Open items for the owner

1. `LOGS_URL` in `pr-body.md` and `pr-self-review.md`: where the redacted logs go
   (gist, comment attachment, or none).
2. `ISSUE_ID`: open the provider issue first, then put its number in the PR texts.
3. Issue template: `issue-terraform-provider.md` follows the bug template (`00_bug.yml`).
   Decide between bug and enhancement.
4. `WORKAROUND_URL` in `issue-terraform-provider.md`: the workaround repository is private.
5. Trailer: removed from the commits (owner decision of 2026-12-17). Nothing to do.
6. Commit signing: the provider commit is unsigned. The owner signs commits.

## Real values

The test projects, billing account and similar values are not on this branch. See
`env.example` for the keys and where each value comes from.
