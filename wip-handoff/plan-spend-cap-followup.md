<!-- Sanitized copy of the local plan (revision 2, 2026-12-14). Identifiers are placeholders; real values are in .ai_local/env.local, keys in env.example. "This file is local and private" below refers to the original. The live test and the code in commit fc1211bf23 came after this plan; see pr-body.md for results. -->

# Plan: follow-up PR for `google_billing_budget.spend_cap` (state fix, lift retry, operations docs)

Written 2026-12-14 for a fresh session. Revision 2, after one adversarial review (24 findings,
all applied here). This file is local and private. It is not a git-tracked file.

Read first: `START-HERE.md` (rules section only, its state section is old), and the memory
files `spend-cap-pr-state-2026-12-11` and `spend-cap-workaround-repo`.

Temporary files, builds and logs go under `<workspace>/.ai_local/tmp/cap-followup/`.
Never under `/tmp`. `TF_LOG=DEBUG` output names the caller identity, so it stays there and is
never pasted into public text.

## 1. Goal

One small pull request to GoogleCloudPlatform/magic-modules that makes an enforced or lifted
spend cap safer to operate from a pipeline, plus proof from a live test on the owner's
organization.

Owner decisions of 2026-12-14 (do not reopen):

- D1. An apply that the API refuses because of the cap state must still fail. The provider
  adds no plan-time error for the cap state.
- D2. A plan must warn or show the discrepancy. The provider cannot emit a warning for this
  resource (F3), so the warning comes from Terraform `check` blocks in the user's
  configuration, and the PR documents that pattern.
- D3. The `lift_cap` variable pattern is wanted for daily operations, and the PR documents it.
- D4. The provider never lifts a cap by itself.

Owner rulings still needed. The session asks these at its start and does not guess:

- O1. Is the retry in C2 allowed under D1? The API answers `FAILED_PRECONDITION ... SPEND_CAP_LIFT_PENDING`
  for about one minute after a lift, and C2 waits instead of failing. Recommended: yes,
  because the request is valid and only early. If the answer is no, drop C2, its unit test,
  its release note and the retry rows of the matrix.
- O2. Identity and scope of the live test. `START-HERE.md` says "GCP access through the
  service-account key only". The service account has no billing role. The sessions of
  2026-12-09 and 2026-12-11 used the owner's personal Billing Account Administrator account
  with an inline token. Recommended: the same exception, for this test only. The scope to
  approve: change, lift, re-enforce and import the existing test cap budget (section 5),
  which keeps Vertex AI paused or unpaused on `<test-cap-project-id>`; and run the two
  existing acceptance tests, which create and delete `tf-test-*` projects and one budget each
  on `GOOGLE_BILLING_ACCOUNT`. No new spend is planned.
- O3. End state of the test cap budget: the same as at the start (enforced at 0.30 PLN,
  Vertex AI paused), or cleaned up. Recommended: ask, because it is a leftover of the
  2026-12-09 test.

## 2. Facts (with source)

Merged code: PR #20746, squash commit b27aa872bd on upstream `main` (checked at a1ad277562).
Files:
`mmv1/products/billingbudgets/Budget.yaml`,
`mmv1/templates/terraform/constants/billing_budget.tmpl`,
`mmv1/templates/terraform/custom_flatten/billing_budget_spend_cap.go.tmpl`,
`mmv1/templates/terraform/pre_update/billing_budget.go.tmpl`,
`mmv1/templates/terraform/samples/services/billingbudgets/billing_budget_spend_cap.tf.tmpl`,
`mmv1/third_party/terraform/services/billingbudgets/resource_billing_budget_internal_test.go`,
`mmv1/third_party/terraform/services/billingbudgets/resource_billing_budget_test.go`.

SDK source for reading: `.tools/gopath/pkg/mod/github.com/hashicorp/terraform-plugin-sdk/v2@v2.40.1`
(the version pinned in `mmv1/third_party/terraform/go.mod`).

| # | Fact | Source |
|---|---|---|
| F1 | State trap. `input_state = "AWAITING_NEXT_PERIOD"` on a cap whose `output_state` is `CONFIGURED`: apply fails with `Error 400: A spend cap in the CONFIGURED state can't be set to AWAITING_NEXT_PERIOD. Only an ENFORCED spend cap can be set to AWAITING_NEXT_PERIOD.` The refused value stays in state, and the next plan says `No changes.` | Live test 2026-12-11, provider built from the PR head, `.ai_local/tmp/migrate-verify/REPORT.md` item V6 |
| F2 | Cause of F1. Without partial mode the SDK saves the planned values after an update error (`helper/schema/resource_data.go` lines 298 to 307). The flattener keeps `input_state` from state because the API never returns `inputState`. With `d.Partial(true)` the SDK saves the prior state for every attribute (`resource_data.go` lines 458 to 460: `if d.partial { source = getSourceState }`). The ID still comes from `d.Id()`. | Read in source by the reviewer. Not run. |
| F3 | The generated resource uses `Read:` and `Update:` (functions that return `error`), and `CustomizeDiff` returns only `error`. The SDK gives these no warning channel, so the provider cannot warn at plan or apply for this resource. | `mmv1/templates/terraform/resource.go.tmpl` lines 110 to 149. No `diag.Warning` use in the mmv1 resource templates. |
| F4 | Hook `custom_code.post_update_request_failure`. It runs when the update request itself fails, has the signature `(d *schema.ResourceData, meta interface{}, err error) error`, and returning nil ignores the error. Call site `resource.go.tmpl` lines 1106 to 1114. The one user is `mmv1/products/vertexai/PublisherModelConfig.yaml`. Do NOT use `post_update_failure` (used by `serviceusagev2/ConsumerPolicy.yaml`): it runs only after an async operation wait, and this resource is synchronous, so it never fires. The generated update sends one PATCH. | Template and both YAML files on upstream main |
| F5 | `error_retry_predicates` in the resource YAML adds predicates to the Create, Read, Update and Delete requests (`resource.go.tmpl` lines 400, 790, 1095, 1515). Signature `func(err error) (bool, string)`. A name without a package resolves in the `billingbudgets` package. The wait is bound by the operation timeout (update: 20 minutes). Backoff starts at 0.5 s, doubles, and is capped at 10 s. A retried error writes the DEBUG line `Dismissed an error as retryable`. | `mmv1/api/resource.go` line 305, `transport/retry_utils.go`, SDK `helper/retry/state.go` |
| F6 | REST on a real enforced cap, 2026-12-09: PATCH `updateMask=spendCap.inputState` with `AWAITING_NEXT_PERIOD` is accepted. Result `outputState: AWAITING_NEXT_PERIOD, reconciling: true`. | Session `$LIVE_TEST_SESSION_2026_12_09` transcript, 12:59 to 13:03 UTC |
| F7 | Same test: after the lift, an edit fails with `FAILED_PRECONDITION`, message `Spend Cap cannot be modified because it is in state: SPEND_CAP_LIFT_PENDING, last transition time: ...`. Seen about 20 s and about 65 s after the lift. The next try, about 25 s later, no longer had this error. One observation only. The HTTP status code was not recorded. | Same |
| F8 | Same test: on a lifted cap, PATCH with amount and `inputState: AWAITING_NEXT_PERIOD` fails with `Spend cap is in state AWAITING_NEXT_PERIOD, input_state must be set to CONFIGURED, but got: AWAITING_NEXT_PERIOD`. PATCH with amount and `CONFIGURED` is accepted, and `outputState` returns to `CONFIGURED`. So this update arms the cap again. | Same |
| F9 | Same test: a later PATCH that set the amount below the current spend enforced the cap again within about 90 s. | Same, 13:08 to 13:09 UTC |
| F10 | NOT tested anywhere: an edit of another field while `ENFORCED` without a lift; removal of the `spend_cap` block or a delete while `ENFORCED` or lifted; import of an enforced or lifted cap. Google documents `FAILED_PRECONDITION` for the edit and for the delete. | Budget API reference text |
| F11 | NOT tested anywhere: any enforced or lifted state through the provider. | PR bodies, REPORT.md |
| F12 | The `inputState` description in the merged `Budget.yaml` says "After the next period starts, set it back to `CONFIGURED`" and "An update made while the cap is lifted also re-sends the current value of this field". F8 shows that an update of a lifted cap must send `CONFIGURED` in the same period too. | `Budget.yaml` near line 580 |
| F13 | The test cap budget of 2026-12-09 still exists: display name `<test-cap-display-name>`, budget id `$TEST_CAP_BUDGET_ID_2026_12_09`, project `<test-cap-project-id>`, service `services/C7E2-9256-1C43` (Vertex AI), amount 0.30 PLN (`nanos: 300000000`), `outputState: ENFORCED`. So Vertex AI is paused on that project. The billing account has 7 budgets. One other cap budget (`<other-cap-display-name>`, 20 PLN, `CONFIGURED`) belongs to another project. Do not touch it or the other five. | Budget API list, 2026-12-14 09:51 UTC |

## 3. Scope of the pull request

### C1. Keep a refused update out of state (fixes F1)

The apply still fails with the API error (D1). After the failure the state holds the old
values, so the next plan shows the diff again.

Implementation: a `post_update_request_failure` hook (F4) for `Budget.yaml`:

- If the error is a Google API error with code 400 (`transport_tpg.IsGoogleApiErrorWithCode(err, 400)`),
  call `d.Partial(true)`.
- Return `err` in every case.

Why only on 400: on a timeout or a 5xx the server can have accepted the PATCH. To revert
state then would leave `CONFIGURED` in state for a cap that is lifted. Record in T4 and T9
which HTTP code `FAILED_PRECONDITION` has here. If it is not 400, widen the condition to
that code and say so in the PR body.

Partial mode reverts every field of the failed update, not only `spend_cap`. That is correct
here, because the single PATCH failed as a whole.

Fallback only if the live test disproves this: in the hook, restore the old block with
`o, _ := d.GetChange("spend_cap")` and `d.Set("spend_cap", o)`, then return `err`.

### C2. Retry while the lift is pending (F7). Needs ruling O1.

Add a predicate to `constants/billing_budget.tmpl`, for example
`IsBillingBudgetSpendCapLiftPendingError(err error) (bool, string)`. It matches a Google API
error whose message or body contains `SPEND_CAP_LIFT_PENDING`. Put it inside the existing
guard for `terraformgoogleconversion` in that file, because the conversion templates render the
constants too. Name it in `error_retry_predicates` of `Budget.yaml`.

The predicate also applies to Create, Read and Delete (F5). That is harmless, and it helps
a delete directly after a lift.

### C3. Documentation and sample

Correct the `inputState` description (F12). It must say:

- On a lifted cap every update must send `CONFIGURED`, also in the same period.
- That update arms the cap again. If the new amount is not above the spend of the current
  period, the cap is enforced again within minutes (F8, F9).
- To keep a cap lifted for the rest of the period, leave `AWAITING_NEXT_PERIOD` and change
  nothing else on the budget until the next period.
- After a lift, edits are refused for about one minute.
- Do not describe what happens after the period rolls over while the configuration still
  says `AWAITING_NEXT_PERIOD`. It is not tested, and it cannot be tested before 2027-01-01.

Add the patterns as a second sample for the resource with `exclude_test: true`
(for example `billing_budget_spend_cap_operations`). A sample renders HCL code blocks
correctly. `docs.note` renders as one `~> **Note:**` line and suits code poorly. If a
maintainer refuses user-side patterns in provider docs, move them to the migration guide
and keep the corrected description (R5).

The patterns, written to be used together. They need Terraform 1.5 or later. A failed
`check` gives a warning and never fails plan or apply.

```hcl
variable "lift_cap" {
  description = "Set to true in a separate change to lift an enforced spend cap."
  type        = bool
  default     = false
}

resource "google_billing_budget" "cap" {
  # ...
  spend_cap {
    input_state = var.lift_cap ? "AWAITING_NEXT_PERIOD" : "CONFIGURED"
  }
}

locals {
  cap_state = one(google_billing_budget.cap.spend_cap[*].output_state)
}

check "spend_cap_state" {
  assert {
    condition     = var.lift_cap || local.cap_state != "ENFORCED"
    error_message = "The spend cap is ENFORCED and the service is paused. Any other change to this budget fails. Lift the cap in a separate change: set lift_cap = true and apply."
  }

  assert {
    condition     = !var.lift_cap || local.cap_state != "CONFIGURED"
    error_message = "lift_cap is true, but the spend cap is not enforced. The apply fails. Set lift_cap = false."
  }

  assert {
    condition     = !var.lift_cap || local.cap_state != "AWAITING_NEXT_PERIOD"
    error_message = "The spend cap is lifted. Any change to this budget must set lift_cap = false in the same change, and that arms the cap again."
  }
}
```

Reviewer checks already done with `terraform console` 1.16.5: `one([])` is `null`,
`null != "ENFORCED"` is `true`, the splat with `one()` returns the state string. Not done:
`terraform validate` and a real plan of these blocks, and whether `locals` inside a `check`
reference behaves the same. Do both in T0.

Operating sequence for the documentation:

1. Change 1: `lift_cap = true`. Apply. The service starts again. Recovery can take up to one hour.
2. Either leave it so until the next period, and change nothing else on the budget.
3. Or change 2: `lift_cap = false` plus a new amount above the spend of the current period.
   Apply. This arms the cap again at the new amount. With C2 the apply waits when the lift
   is still pending.

### Out of scope

- Any plan-time error (D1). Any automatic lift (D4).
- A change of the shared template to context-aware CRUD so that warnings become possible (F3).
- The uncommitted edit in `mm-variant-a`. Upstream already has it. Leave that worktree alone.

## 4. Unit tests

In `resource_billing_budget_internal_test.go`:

- C2 predicate, table test. Matches: the exact F7 message. Does not match: the F1 message,
  the F8 message, the messages recorded in T4 and T9, a non-API error.
- C1 hook. Try this seam: build `d` with
  `schema.InternalMap(resource.SchemaMap()).Data(priorState, diff)`, call the hook with a 400
  error, and assert `d.State().Attributes["spend_cap.0.input_state"]` is the prior value.
  Call it with a non-400 error and assert the planned value. If the seam does not work in
  the generated package, say so in the PR body and rely on T1.

No new acceptance test in CI: CI cannot reach an enforced cap. The PR author said the same
on #20746. Say it in the PR body. No field is added, so the CI report on missing field
coverage ("exhaustive test report") has nothing new to flag.

## 5. Live test on the owner's organization

Runs only after rulings O1 to O3. No GitHub write is part of it.

### Setup

- Identity (O2): the gcloud account that is Billing Account Administrator, `$BILLING_ADMIN_GCLOUD_ACCOUNT`. It is not the active gcloud account. Do not change
  the active account or configuration, and do not run `gcloud auth login`. Mint the token
  inline in each command: `GOOGLE_OAUTH_ACCESS_TOKEN="$(gcloud auth print-access-token --account=...)"`.
  A token lasts about one hour. Never print or store it.
- Provider environment: `GOOGLE_USE_DEFAULT_CREDENTIALS=true`, `GOOGLE_BILLING_PROJECT=<test-cap-project-id>`,
  `USER_PROJECT_OVERRIDE=true`.
- Acceptance tests in addition: `TF_ACC=1` and the values of `.env` (`GOOGLE_ORG`,
  `GOOGLE_BILLING_ACCOUNT`, `GOOGLE_PROJECT`, region). Source `.env`, never print it.
- Two provider binaries through `dev_overrides` and `TF_CLI_CONFIG_FILE`:
  PATCHED = the follow-up branch. CONTROL = upstream `main` at the branch point (the build in
  `.ai_local/tmp/migrate-verify/bin/` is from PR head 1ebb061dd7, whose files equal the merge,
  and can serve as CONTROL). `migrate-verify/tf.rc` is the model for the override file.
- Test subject: the existing cap budget of F13. Do not create a second cap on that project
  and service: the API refuses it (`Overlap detected`).
- Before any write: save the budget list of the billing account (id, display name, amount,
  `spendCap`) to the temporary directory. The cleanup check compares against it.
- No spend is needed in December: the month-to-date spend is above 0.30 PLN, so an amount of
  0.30 PLN enforces the cap again within about 90 s (F9), and an amount of 5 PLN keeps it
  `CONFIGURED`. If the test runs after 2026-12-31, the spend is 0 again. Then five Gemini Pro
  calls against a 0.50 PLN cap are needed (cost about 0.50 PLN), and the owner must approve
  that first.

### Emergency step

If the session must stop while the cap is in a state that differs from the start state:
lift with REST (F6: PATCH `updateMask=spendCap.inputState`, body
`{"spendCap":{"inputState":"AWAITING_NEXT_PERIOD"}}`) or set the amount back with
`inputState: CONFIGURED`, wait out the pending window, and report the exact state left.

### Matrix

Record for every row: the plan summary line, each check warning, the PATCH mask and body
from the DEBUG log (never the token), the HTTP code and API message, `output_state`, and
the next plan. PLN amounts: LOW = 0.30 (below spend), HIGH = 5.

| # | Build | Start state | Action | Expected |
|---|---|---|---|---|
| T0 | PATCHED | none | `terraform validate` of the section 3 configuration. Then import the F13 budget with an import block, `lift_cap = false`, amount LOW. | Valid. Import of an ENFORCED cap: record the plan (expected `1 to import, 0 to change`). Check 1 warns. Exit code 0. |
| T1 | PATCHED | `ENFORCED` | Plan only, no change. | `No changes.` Check 1 warning. Exit code 0 (`-detailed-exitcode` gives 0). |
| T2 | PATCHED | `ENFORCED` | Amount HIGH, `lift_cap = false`. | Records F10. Expected: apply fails with `FAILED_PRECONDITION`. Record the HTTP code. Next plan shows the amount diff. |
| T3 | PATCHED | `ENFORCED` | `lift_cap = true` only. | Check 1 silent, apply passes, `output_state = AWAITING_NEXT_PERIOD`. |
| T4 | PATCHED | lifted, start under 20 s after T3 | `lift_cap = false`, amount HIGH. | With C2: apply waits and passes. The DEBUG log must hold `Dismissed an error as retryable`. Without that line the row proves nothing: repeat it in cycle 2. Record the wait time and the HTTP code of the pending error. `output_state = CONFIGURED`. |
| T5 | PATCHED | `CONFIGURED` | Plan only. | `No changes.`, no check warning. |
| T6 | CONTROL then PATCHED | `CONFIGURED` | `lift_cap = true`. | Check 2 warns at plan. Apply fails with the F1 message on both builds. Next plan: CONTROL says `No changes.` (the trap). PATCHED shows `CONFIGURED -> AWAITING_NEXT_PERIOD` again. Run CONTROL first, then repair with `lift_cap = false` and apply, then PATCHED. This row is the proof of C1. |
| T7 | PATCHED | `CONFIGURED` | `display_name` change, then amount change (stay above spend). | Both pass in place (regression). |
| T8 | PATCHED | `CONFIGURED` | Amount LOW. | Apply passes. Within about 90 s `output_state = ENFORCED` (cycle 2 starts). |
| T9 | PATCHED | `ENFORCED` | `terraform destroy` (plan it, then apply). | Records F10: expected refusal. Record code and message. If the destroy passes, the subject is gone: record it, create a new cap at HIGH, lower to LOW, and continue. |
| T10 | CONTROL | `ENFORCED` | `lift_cap = true`, apply. Then under 20 s: `lift_cap = false`, amount HIGH. | Second apply fails with the F7 message (control for C2). Skip if O1 is no. |
| T11 | PATCHED | lifted | Amount change with `lift_cap` still true. | Check 3 warns. Apply fails with the F8 message. Next plan shows the amount diff again. |
| T12 | PATCHED | lifted | `terraform state rm`, then import again with `lift_cap = true`, plan, and apply if the plan has a change. | Records import of a lifted cap: the flattener sets `CONFIGURED`, so a diff to `AWAITING_NEXT_PERIOD` is expected, and the apply result is unknown. Record it for the migration guide. |
| T13 | PATCHED | lifted | Remove the `spend_cap` block. Plan only, unless the owner approved the apply in O2. | Record the plan. An apply sends `updateMask=spendCap` and can turn the budget into an alerts-only budget for good. |
| T14 | PATCHED | lifted | `lift_cap = false` and amount per O3 (LOW restores the start state). | Apply passes. State per O3. |

Rollover with `lift_cap = true` across a period boundary is NOT tested. Say so in the PR body.

### Cleanup, then verify

- The budget list equals the saved list, except for the amount and state that O3 names.
- No `tf-test-*` project of the acceptance tests is left active (they go to `DELETE_REQUESTED`).
- `GOOGLE_BILLING_ACCOUNT` has the same number of budgets as before the acceptance tests.
- No service account, key or IAM binding was added.
- Say plainly what is left when a step fails.

Also run: provider generation, `gofmt`, `go vet`, the unit tests of the `billingbudgets`
package, and live: `TestAccBillingBudget_spendCapAdd`, `TestAccBillingBudget_spendCapUpdate`
and the generated example test `TestAccBillingBudgetsBudget_billingBudgetSpendCapExample`.

## 6. Delivery

- New worktree and branch from fresh `upstream/main`, for example `mm-cap-followup/` on
  `spend-cap-lift-followup`. Do not reuse the variant worktrees.
- One commit. In this repository a commit carries no trailer at all, also no
  `Co-Authored-By` line: `START-HERE.md` records that the trailer blocks the CLA check, and
  that rule overrides the global default and the harness attribution. Placeholders for
  identifiers.
- The agent does not sign and does not pass `-S`. The owner commits in their own terminal
  with the key. Prepare the exact `git add` and `git commit -m` lines.
- Draft the PR body in `pr-drafts/`. Short and factual: what fails today (F1 with the
  reproduction), what changes (C1, C2, C3), what was tested live, what CI cannot test, what
  is not tested (rollover). Reference #20746. No history of our work. One release-note block
  per change, type `bug` for C1 and `enhancement` for C2, each with the `billingbudgets:`
  prefix. Example for C1: billingbudgets: fixed a refused `spend_cap.input_state` staying in
  state after a failed update of `google_billing_budget`. Check the allowed types in
  `docs/content/code-review/release-notes.md`.
- Every GitHub write (push, PR open, comment) waits for the owner's explicit approval, with
  the full text shown first.
- An independent reviewer agent tries to break the code and the PR text before they go to
  the owner (agent-delegation skill, adversarial review).
- After the PR, each with the owner's approval: update the migration guide artifact (`$MIGRATION_GUIDE_ARTIFACT_ID`,
  slug `$MIGRATION_GUIDE_ARTIFACT_SLUG`) with the lift
  sequence, the patterns and the import results of T0 and T12, and correct the workaround
  README.

## 7. Known risks

- R1. Closed by source reading (F2), open at run time until T6 passes.
- R2. The retry in C2 can hold an apply up to the update timeout of 20 minutes if the
  pending state lasts long. Record the real duration in T4. If it is over two minutes, tell
  the owner before the PR.
- R3. `check` blocks read `output_state` from the refresh. With `-refresh=false` they judge
  the old state. A cap that triggers between plan and apply gives no warning at plan. The
  documentation must say both.
- R4. Closed: a budget without a cap gives `null`, and all three asserts pass then.
- R5. A maintainer can reject documentation of user-side patterns in provider docs. Then
  keep C1, C2 and the corrected description, and move the patterns to the migration guide.
- R6. The F7 window rests on one observation. The documentation says "about one minute"
  only if T4 and T10 agree.
