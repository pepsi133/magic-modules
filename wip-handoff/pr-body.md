<!-- Draft PR body, copied from the local pr-drafts/pr-spend-cap-followup.md (2026-12-14). No identifiers needed sanitizing. Title on the first line. -->

Title: billingbudgets: keep refused spend_cap updates out of state and retry while a lift is pending

Follow-up to #20746, from running `google_billing_budget.spend_cap` against a real enforced cap.

## Problem

1. When the API refuses an update, the planned values still land in state. For example, `input_state = "AWAITING_NEXT_PERIOD"` on a cap that is not enforced fails with `Error 400: A spend cap in the CONFIGURED state can't be set to AWAITING_NEXT_PERIOD`, and the next plan says "No changes." The same happens when an identity without write permission runs apply (403).
2. After a lift, the API refuses every change and delete for up to about 100 seconds with `FAILED_PRECONDITION ... SPEND_CAP_LIFT_PENDING`. So "lift, then re-arm" or "lift, then destroy" in one pipeline fails.

## Changes

- `post_update_request_failure`: on a 4xx the resource keeps the prior state (`d.Partial(true)`). The apply still fails, and the next plan shows the diff again.
- `error_retry_predicates`: `SPEND_CAP_LIFT_PENDING` is retried until the operation timeout.
- Docs: the `input_state` description covers the enforced and lifted states. A new sample, `billing_budget_spend_cap_operations` (`exclude_test`), shows a `lift_cap` variable and a `check` block that warns at plan time.

## Testing

- Unit tests: a refused update (400, 403) keeps the prior state and a 5xx does not, a lift-pending 400 followed by a 200 is retried, and a table test for the predicate.
- `TestAccBillingBudget_spendCapAdd`, `TestAccBillingBudget_spendCapUpdate` and `TestAccBillingBudgetsBudget_billingBudgetSpendCapExample` pass on a real billing account. CI cannot reach an enforced cap, so there is no new acceptance test.
- Manual run with a build of this branch on a real cap whose spend is above its amount, as service accounts with project custom roles only (plan: `billing.resourcebudgets.read`, `serviceusage.services.use`; apply adds `billing.resourcebudgets.write`, `billing.resourcebudgets.configureSpendCap`):

  | Case | Result |
  |---|---|
  | Lift, then re-arm right away | Retried, passed after 13 to 101 s. Without this PR it fails on the first refusal. |
  | Lift, then destroy right away | Retried, deleted after 77 s |
  | `AWAITING_NEXT_PERIOD` on a cap that is not enforced | Refused. Before: next plan "No changes.". Now: the diff stays. |
  | Lift as a plan-only identity | Plan works, apply gets 403, the diff stays |
  | Re-arm with a 10 s update timeout during the pending window | Fails with the last 400, the diff stays |
  | Amount change, `spend_cap` removal or destroy while enforced | Refused with 400 |

- Not tested: the period rollover while a cap is lifted.

**Release Note Template for Downstream PRs (will be copied)**

See [Write release notes](https://googlecloudplatform.github.io/magic-modules/contribute/release-notes/) for guidance.

```release-note:bug
billingbudgets: fixed refused updates of `google_billing_budget` being saved to state
```

```release-note:enhancement
billingbudgets: added a retry to `google_billing_budget` while a spend cap lift is pending
```

🤖 Generated with [Claude Code](https://claude.com/claude-code)
