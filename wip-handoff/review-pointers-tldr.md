# Review pointers, short version

Sanitized copy of the local review map from 2026-12-14. Local paths, project IDs and
repository names are left out.

## In one paragraph

The released resource (google-beta 8.12.0, magic-modules #18036) enables a partner model on
one regional host only. The change adds optional `region`, `regions` and `all_regions`,
and the outputs `enabled_regions` and `unserved_regions`. The default behavior stays the
same.

## The change

Commit "vertexai: add region, regions and all_regions to model_garden_enable_model" on this
branch, on top of upstream `52a8ada0c5`.

- Modified: `mmv1/products/vertexai/ModelGardenEnableModel.yaml` and the acceptance test
  `resource_vertex_ai_model_garden_enable_model_test.go.tmpl`.
- Deleted: `mmv1/templates/terraform/post_create/resource_vertexai_model_garden_enable_model.go.tmpl`
  (its body moved into the single-region create path).
- New: `constants/` (main logic), `custom_create/`, `post_create_request_failure/`,
  `state_migrations/`, two samples, and the unit tests
  `resource_vertex_ai_model_garden_enable_model_internal_test.go.tmpl`.

## Texts to post (none posted)

| File | Target |
|---|---|
| `issue-terraform-provider.md` | Issue on `hashicorp/terraform-provider-google` |
| `pr-body.md` | Pull request on `GoogleCloudPlatform/magic-modules`. Holds `ISSUE_ID` and `LOGS_URL` |
| `pr-self-review.md` | First comment on the pull request |
| `commit-msg.txt` | Commit message |
| `issue-google-api.md` | Report to Google. The owner posts it |
| `run-logs/01..14-*.log` | Redacted logs for `LOGS_URL` |

## Test projects (placeholders)

- `PROJECT_A`: partner terms accepted. Its spend cap refuses the location list.
- `PROJECT_B`: no partner terms. The acceptance tests ran here.
- `QUOTA_PROJECT`: pays for API quota in the manual runs.

Real values: see `env.example` at the repository root.

## Limits set by the owner

- No push, pull request, issue or comment without shown text and explicit approval.
- Do not call `modelGardenEula:accept`. Do not change the spend cap on `PROJECT_A`.
- Public text uses placeholders (`PROJECT_A`, `PROJECT_B`, `QUOTA_PROJECT`).

## Not proven

- `all_regions` success for a partner model (needs terms acceptance in the test project).
- The off-to-on change through the released resource on a regional host.
- The acceptance tests in the upstream CI.
- The last fix pass (round 5) had no separate review.
