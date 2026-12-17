Title: vertexai: add `region`, `regions` and `all_regions` to `google_vertex_ai_model_garden_enable_model`

Fixes hashicorp/terraform-provider-google#ISSUE_ID

## What maintainers need to decide

1. **`custom_create` instead of the generated create.** The generated create resolves the regional URL before `pre_create`, so `all_regions` without a provider region fails ("Cannot determine region"), and it makes one call only.
2. **`schema_version: 1` with a state upgrader.** Without it, every plan after a provider upgrade shows an in-place update (`enabled_regions` and `unserved_regions` from null to unknown; `TestVertexAIModelGardenEnableModelGRPCUpgradeFromReleased` fails this way when the upgrader leaves `unserved_regions` null), and the resource has no update. The upgrader writes `unserved_regions = []` and takes `enabled_regions` and `region` from `publisher_endpoint`. An earlier provider version cannot read a version 1 state; to downgrade: `terraform state rm`, then apply again. Do you want a `release-note:note` for this?
3. **Whether CI may run `TestAccVertexAIModelGardenEnableModel_allRegions`.** A recording holds about 47 calls: the location list and one per region (46 here).
4. **Names.** Are `region`, `regions`, `all_regions`, `enabled_regions` and `unserved_regions` the names you want?
5. **Test size.** The internal test (1,560 lines) has a small gRPC harness (4 tests through the SDK server: state upgrade, plan after create, plan-time mode check, create timeout); I can drop it for function-level tests only.
6. **Validation.** `region` and `regions` accept only `^[a-z]+-[a-z]+[0-9]+$`, to keep out `global` and `us`/`eu`. I can reduce this to a deny-list of `global`, `us` and `eu`.

## Problem

`EnableModel` is a per-region call for partner models, and the resource calls only the provider region. A region that does not serve the model (404 `PUBLISHER_MODEL_NOT_FOUND`) fails the apply. In another organization's project the global host answered `ENABLEMENT_STATE_SUCCEEDED` and the model stayed unusable.

## Change

Three optional, mutually exclusive, immutable arguments (beta):

| Argument | Behaviour |
|---|---|
| `region` | One region, overrides the provider region. `global` is rejected. |
| `regions` | Explicit set; one `EnableModel` call per region. A listed region that does not serve the model is an error. |
| `all_regions` | Lists the project's Vertex AI locations, calls every regional host, records regions that answer `PUBLISHER_MODEL_NOT_FOUND` as unserved. |

- `all_regions = false` counts as unset; `all_regions = true` with `region` or `regions` fails the plan (`custom_diff`), and the create checks again.
- With none of them set, the request is unchanged (URL, body, billing project, timeout, ID).
- New outputs `enabled_regions` and `unserved_regions` (sorted). A non-regional provider region such as `global` is called as before but not recorded.
- The multi-region modes try every region, then fail once with each failed region and its reason (regions not reached before the create timeout count as not called). Retries of one regional call stop after two minutes. A failed create leaves no state.
- For `regions` and `all_regions`, the host of a custom Vertex AI endpoint must start with `{{region}}-`: the provider puts in each region, and removes the prefix for the location list. For `region` it must contain `{{region}}`. With no argument set, the endpoint is used as before.
- Single region: the generated create plus the body of the removed `post_create` template; `post_create_request_failure` adds the entitlement hint; helpers in `constants`. `region` is Optional+Computed: unset, it records the provider region.
- Errors for `PUBLISHER_MODEL_NO_ENTITLEMENT` and `ENABLEMENT_STATE_FAILED` name the prerequisites. Docs: partner-model notes, two samples.

## Verified

- Projects: A has the terms accepted, and its spend cap refuses the location list; B has no terms accepted.
- 20 unit tests and 18 subtests pass (fake API over `httptest`, fake clock).
- An empty `{}` answer fails a region in the multi-region modes; the single-region mode accepts it as released (empty `enablement_state`; unit test).
- `main` at `d8cbabea64` with this change: beta generation, `go build ./...`, `go vet` of `services/vertexai`, these tests and the `tools/template-check` CI steps (`mmv1-lint` included) pass.
- `TestAccVertexAIModelGardenEnableModel_basic`, `_region`, `_regions` and `_allRegions` pass live against project B (beta; not recorded for VCR; log 14).
- Manual runs (locally built provider, Terraform 1.16.5); redacted logs: LOGS_URL. Rows 1-5, 8, 9: project A; rows 6, 7: project B.

| Case | Result |
|---|---|
| `region = "us-east5"`, `claude-haiku-4-5` (already enabled before log 01) | `ENABLEMENT_STATE_SUCCEEDED`, `enabled_regions = ["us-east5"]`; again: "No changes." |
| Hand-made version-0 state (released schema), no `region` in the configuration | "No changes."; `region` and `enabled_regions = ["us-east5"]` taken from `publisher_endpoint` |
| `regions = ["us-east5", "europe-west1"]` | both in `enabled_regions`; again: "No changes." |
| `regions = ["us-east5", "africa-south1"]` | "EnableModel failed in 1 of 2 regions: africa-south1: PUBLISHER_MODEL_NOT_FOUND ..."; no state |
| `all_regions`, location list refused | "Error 403: Spend cap breached ...", then the "Listing needs ..." hint; no state |
| `all_regions`, same model, project B | whole apply 56 s: "EnableModel failed in 10 of 46 regions: ...", all `PUBLISHER_MODEL_NO_ENTITLEMENT`; no state |
| `all_regions`, `paligemma` | whole apply 51 s (create 49 s), `enabled_regions = ["us-central1"]`, 45 `unserved_regions`; again: "No changes." |
| same `regions`, `all_regions = false` | same result |
| `regions`, `all_regions = true` | plan error "only one of region, regions and all_regions = true can be set ..." |

Not tested: `all_regions` success for a partner model (project A refuses the location list, project B has no entitlement); `all_regions` in a project whose organization policy denies some locations.

Not measured: the upgrade of a state created through a custom global endpoint; the upgrader records a region only if `publisher_endpoint` names one.

---

**Release Note Template for Downstream PRs (will be copied)**

See [Write release notes](https://googlecloudplatform.github.io/magic-modules/contribute/release-notes/) for guidance.

```release-note:enhancement
vertexai: added `region`, `regions`, `all_regions`, `enabled_regions`, and `unserved_regions` fields to `google_vertex_ai_model_garden_enable_model` resource (beta)
```
