<!-- Target: hashicorp/terraform-provider-google, bug template (00_bug.yml). Draft. Not posted. -->
# google_vertex_ai_model_garden_enable_model enables a partner model in one region only

### Community Note

* Please vote on this issue by adding a 👍 [reaction](https://blog.github.com/2016-03-10-add-reactions-to-pull-requests-issues-and-comments/) to the original issue to help the community and maintainers prioritize this request.
* Please do not leave _+1_ or _me too_ comments, they generate extra noise for issue followers and do not help prioritize the request.
* If you are interested in working on this issue or have submitted a pull request, please leave a comment.
* If an issue is assigned to a user, that user is claiming responsibility for the issue.
* Customers working with a Google Technical Account Manager or Customer Engineer can ask them to [reach out internally](https://github.com/hashicorp/terraform-provider-google/wiki/Customer-Contact#raising-gcp-internal-issues-with-the-provider-development-team) to expedite investigation and resolution of this issue.

### Terraform Version & Provider Version(s)

```
Terraform v1.16.5
on linux_amd64
+ provider registry.terraform.io/hashicorp/google v8.12.0
+ provider registry.terraform.io/hashicorp/google-beta v8.12.0
```

(Versions of the configuration above. The measurements below are direct HTTP calls.)

### Affected Resource(s)

* `google_vertex_ai_model_garden_enable_model` (google-beta)

### Terraform Configuration

```tf
provider "google-beta" {
  project = "PROJECT_ID"
  region  = "us-east5"
}

resource "google_vertex_ai_model_garden_enable_model" "claude" {
  provider             = google-beta
  publisher_model_name = "publishers/anthropic/models/claude-sonnet-4-6"
}
```

### Debug Output

Not attached. I did not apply the released resource on a regional host.

### Expected Behavior

The resource documentation says that it "Enables a Model Garden publisher model for a project so that it can be deployed". For a partner model, enablement is per region (table below), so either one resource can enable the model in every region that serves it, or the documentation says that the resource enables one region only.

### Actual Behavior

Evidence: direct `enableModel` HTTP calls (the same request the resource sends) and the resource code (magic-modules `main` at `d8cbabea64`; since v8.12.0 only a `delete_minutes` timeout entry changed).

The resource sends one `POST` with body `{}` to `https://{region}-aiplatform.googleapis.com/v1beta1/projects/PROJECT_ID/publishers/anthropic/models/MODEL:enableModel`, where `{region}` is the provider region (base URL in `mmv1/products/vertexai/product.yaml`). It has no `region` argument.

In the tests below, one call enabled one region. Measured with `claude-sonnet-4-6` in another organization's project that has an agreement with no per-project terms form; access checked with a one-token `rawPredict` call per host:

| Step | global | us-east5 | europe-west1 | europe-west4 |
|---|---|---|---|---|
| Before the call | 404 | 404 | 404 | 404 |
| After one call on the us-east5 host (200 `ENABLEMENT_STATE_SUCCEEDED`) | 404 | 200 | 404 | 404 |
| Ten minutes later, before a second call | 200 | 200 | 404 | 404 |
| After a second us-east5 call | 404 | 200 | 404 | 404 |

Ten minutes after the call the console still showed Enable.

Per the generated code, with no provider region or zone the resource fails with "Cannot determine region". More regions need one provider alias and resource block each, because Terraform does not accept `for_each` on a provider. A region that does not serve the model fails the apply.

The global host is no alternative. In the other organization, two global calls for `claude-haiku-4-5` answered `ENABLEMENT_STATE_SUCCEEDED` and left global, us-east5, europe-west1 and us-central1 at 404, and ten minutes later the console still showed Enable. After two more global calls and one call on each of those three regional hosts, global, us-east5 and europe-west1 answered 200 (us-central1: 429 quota) and the console showed "Open in Studio".

### Steps to reproduce

1. Use a project where Anthropic models can be enabled with no terms form (for example a Private Offer); otherwise `enableModel` answers 404 `PUBLISHER_MODEL_NO_ENTITLEMENT`.
2. Pick a model that the console shows with Enable.
3. `terraform apply` with the configuration above.
4. Send a one-token request for the model to the us-east5, europe-west1 and global hosts: `POST https://{LOC}-aiplatform.googleapis.com/v1/projects/PROJECT_ID/locations/{LOC}/publishers/anthropic/models/MODEL:rawPredict` (global host: `aiplatform.googleapis.com`), body `{"anthropic_version":"vertex-2023-10-16","max_tokens":1,"messages":[{"role":"user","content":"hi"}]}` and, with user credentials, the header `x-goog-user-project: QUOTA_PROJECT_ID`.
5. Compare with the table above.

### Important Factoids

* `enableModel` is in the v1beta1 discovery document and not in v1 (checked 2026-12-11), and I found no API that reads the enablement state.
* A regional host that does not serve the model answers 404 with ErrorInfo reason `PUBLISHER_MODEL_NOT_FOUND`. The set of serving regions differs per model.
* `GET https://aiplatform.googleapis.com/v1beta1/projects/PROJECT_ID/locations` lists the Vertex AI locations and needs `aiplatform.locations.list`.
* Workaround (per-region, from Terraform): WORKAROUND_URL (owner decision: the workaround repository is private; publish it, replace this link, or drop the line)
* Proposed fix: optional `region`, `regions` and `all_regions` arguments; a pull request to GoogleCloudPlatform/magic-modules follows.

### References

* GoogleCloudPlatform/magic-modules#18036 (adds the resource)
* Possibly related: #30634 (`google_vertex_ai_endpoint_iam_*` ignores `location`)
* Possibly related: #30741 (asks for the deprecated `service` request field)
