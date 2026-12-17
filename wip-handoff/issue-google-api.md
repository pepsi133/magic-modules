# Vertex AI enableModel: false success, no read method, global endpoint unstable after a partial enable

Target: Google Cloud public issue tracker, Vertex AI component.
Draft. Not posted.

## Summary

`POST https://{HOST}/v1beta1/projects/PROJECT_ID/publishers/anthropic/models/MODEL:enableModel` with body `{}` has these defects for Anthropic partner models:

1. The global host `aiplatform.googleapis.com` answers 200 `ENABLEMENT_STATE_SUCCEEDED` and had no effect on the four hosts checked.
2. Some regional hosts answer 200 `ENABLEMENT_STATE_SUCCEEDED` and the inference answer stays 404.
3. We found no API that reads the enablement state.
4. The global inference endpoint changed between 404 and 200 while one region was enabled. The cause is not proven.

Related: `regionalEnableModelResponses` was empty in every response we saw. We did not record `publisherEndpoint`. One call enables one region only, which the documentation does not say.

## Environment

* API: `aiplatform.googleapis.com`, v1beta1. The method is not in v1.
* Publisher: `anthropic`.
* Two organizations:
  * A second organization with an agreement that needs no per-project terms form. Here a call can turn a model from off to on.
  * Our organization, with no such agreement. Here a model whose terms were never accepted answers 404 `PUBLISHER_MODEL_NO_ENTITLEMENT` on the global host and on every regional host that serves it (hosts that do not serve it answer 404 `PUBLISHER_MODEL_NOT_FOUND`). Eight models were enabled in one project through the console.
* Credentials: user or service account access tokens. With user credentials the header `x-goog-user-project` was set.
* Date of the tests: 2026-12-10.

## Reproduction

Placeholders: `PROJECT_ID`, `QUOTA_PROJECT_ID`, `MODEL` (for example `claude-haiku-4-5`), `REGION` (for example `us-east5`). The caller needs `serviceusage.services.use` on `QUOTA_PROJECT_ID`.

```sh
TOKEN="$(gcloud auth print-access-token)"

# Enable on the global host
curl -sS -X POST \
  -H "Authorization: Bearer $TOKEN" \
  -H "x-goog-user-project: QUOTA_PROJECT_ID" \
  -H "Content-Type: application/json" \
  -d '{}' \
  "https://aiplatform.googleapis.com/v1beta1/projects/PROJECT_ID/publishers/anthropic/models/MODEL:enableModel"

# Enable on one regional host
curl -sS -X POST \
  -H "Authorization: Bearer $TOKEN" \
  -H "x-goog-user-project: QUOTA_PROJECT_ID" \
  -H "Content-Type: application/json" \
  -d '{}' \
  "https://REGION-aiplatform.googleapis.com/v1beta1/projects/PROJECT_ID/publishers/anthropic/models/MODEL:enableModel"

# Access check: one-token inference on a regional host
curl -sS -X POST \
  -H "Authorization: Bearer $TOKEN" \
  -H "x-goog-user-project: QUOTA_PROJECT_ID" \
  -H "Content-Type: application/json" \
  -d '{"anthropic_version":"vertex-2023-10-16","max_tokens":1,"messages":[{"role":"user","content":"hi"}]}' \
  "https://REGION-aiplatform.googleapis.com/v1/projects/PROJECT_ID/locations/REGION/publishers/anthropic/models/MODEL:rawPredict"

# Access check on the global endpoint
curl -sS -X POST \
  -H "Authorization: Bearer $TOKEN" \
  -H "x-goog-user-project: QUOTA_PROJECT_ID" \
  -H "Content-Type: application/json" \
  -d '{"anthropic_version":"vertex-2023-10-16","max_tokens":1,"messages":[{"role":"user","content":"hi"}]}' \
  "https://aiplatform.googleapis.com/v1/projects/PROJECT_ID/locations/global/publishers/anthropic/models/MODEL:rawPredict"
```

The access check reads 404 "not found or your project does not have access" as not enabled.

## Defect 1: the global host reports success and enables nothing

Steps (second organization, `claude-haiku-4-5`, console showed Enable):

1. Access check on global, us-east5, europe-west1, us-central1: 404 on all four.
2. `enableModel` on the global host, twice: 200 `ENABLEMENT_STATE_SUCCEEDED` both times. `regionalEnableModelResponses` was empty.
3. Access check on the same four hosts: 404 on all four.
4. Ten minutes later the console still showed Enable.
5. A second stage called the global host again (two calls, 200 `ENABLEMENT_STATE_SUCCEEDED`), then `enableModel` on the us-east5, europe-west1 and us-central1 hosts: 200 `ENABLEMENT_STATE_SUCCEEDED` on each. The access check between the global calls and the regional calls still showed 404 on all four hosts.
6. Access check: 200 on global, us-east5 and europe-west1. us-central1 answered 429 quota, which does not show access. The console showed "Open in Studio".

Expected: the global call enables the model, or it returns an error that says the global host cannot enable a model.

Actual: 200 `ENABLEMENT_STATE_SUCCEEDED` with no effect on the four hosts checked.

One further model may show the same through Terraform. In the second organization, `google_vertex_ai_model_garden_enable_model` with the provider endpoint set to `https://aiplatform.googleapis.com/v1beta1/` recorded `ENABLEMENT_STATE_SUCCEEDED` for `claude-haiku-5-5` on the global host. A later inference check returned 404 "publisher model not found or project has no access" on the global and us-east5 hosts. The cause is not proven: enablement may have lagged, or the state may not match the live project. Enable calls on seven hosts followed. The console was not checked before them; afterwards it showed "Open in Studio". No inference check ran after them.

## Defect 2: some regional hosts answer SUCCEEDED and the inference answer stays 404

Measured in our project with eight models enabled through the console. That project's spend cap was breached, so most hosts answered "Spend cap breached", which does not prove access. The defect rests only on the 404 "does not have access" answer that did not change. One `enableModel` run covered 25 hosts. The access check ran on all 25 before it and on five of them after it.

| Host | Models | Before | `enableModel` | After |
|---|---|---|---|---|
| us-west4 | five of the eight, including `claude-haiku-4-5`, `claude-sonnet-5`, `claude-opus-4-8`, `claude-opus-5` | 404 no access | 200 `ENABLEMENT_STATE_SUCCEEDED` | 404 no access, also about eight minutes later (second check, raw output not kept) |
| northamerica-northeast1 | `claude-sonnet-5-5` | 404 no access | 200 `ENABLEMENT_STATE_SUCCEEDED` | 404 no access |
| asia-northeast1 (control) | five models, including `claude-haiku-4-5` | 404 no access | 200 `ENABLEMENT_STATE_SUCCEEDED` | 400 (the answer changed from 404, so the call had an effect on this host; the 400 message was not recorded) |

Either the enablement had no effect, or the host does not serve the model and should have answered `PUBLISHER_MODEL_NOT_FOUND`. For the other three models us-west4 answered 500 or 400 before and after.

Hosts that answered 404 `PUBLISHER_MODEL_NOT_FOUND` to `enableModel` were not counted here.

Expected: `ENABLEMENT_STATE_SUCCEEDED` means the model is enabled on that host, and a host that does not serve the model answers `PUBLISHER_MODEL_NOT_FOUND`.

Actual: on us-west4 and northamerica-northeast1 the success was followed by an unchanged 404. Which of the two readings is right is not proven.

## Defect 3: no read method for the enablement state

We found no API that tells whether a model is enabled in a region:

* We found no `get` or `list` method for the enablement.
* `modelGardenEula:check` says nothing useful for Anthropic models.
* Service Usage shows nothing.
* The `PublisherModel` description names no region. The per-region catalog read returned an empty list on most regional hosts, also on hosts where `enableModel` succeeded.
* We found no API that lists the regions that serve a model.

The only signal is a one-token inference call per host. It costs tokens, needs permission to call the model (`aiplatform.endpoints.predict` per the documentation) and hits quota. With a 429 or a spend cap answer it tells nothing: both were also seen for a model with no entitlement.

Expected: a read method that returns the enablement state per region, and a way to list the regions that serve a model.

## Defect 4: the global inference endpoint is unstable after a partial enable

Measured in the second organization, `claude-sonnet-4-6`, only us-east5 enabled:

| Moment | global | us-east5 | europe-west1 | europe-west4 |
|---|---|---|---|---|
| Before the first us-east5 call | 404 | 404 | 404 | 404 |
| After the first us-east5 call | 404 | 200 | 404 | 404 |
| About ten minutes later | 200 | 200 | 404 | 404 |
| After a second us-east5 call, minutes later | 404 | 200 | 404 | 404 |

The audit log showed no project change in that window that explains the change on the global endpoint. The cause is not proven. One reading is that the global endpoint routes each request to some region and fails when that region is not enabled. Other causes not ruled out: backend differences on the global host, a reset of the global state, or a side effect of the second enable call. This was seen once, for one model.

Expected: the global endpoint either works or fails in a stable way, and the documentation says which regions must be enabled for it.

## Impact

* Automation (Terraform, scripts) receives success and records the model as enabled while inference fails.
* To enable a model reliably, a client must call every regional host and skip `PUBLISHER_MODEL_NOT_FOUND`, with no way to confirm the result except paid inference.
* Traffic on the global endpoint can fail after a partial enable.

## Not tested

* Whether the global host enables nothing for every model. It was tested directly for one model; one further model showed the same through Terraform, cause not proven.
* Which set of regions makes the global endpoint dependable. "All regions that serve the model" is our safe reading. The console showed "Open in Studio" once after three regions.
* Whether the regional no-effect cases persist past the checks above, and why they happen.
* Why some models (three models in our tests) answer 200 `ENABLEMENT_STATE_FAILED` with no reason. Inference for those models says that the publisher data sharing setting is required. The cause is not proven.
* Whether a successful call creates a Marketplace entitlement on the billing account.
* Whether the organization policy `vertexai.allowedModels` governs `enableModel` in an entitled project.
* The v1 API (the method is v1beta1 only).
