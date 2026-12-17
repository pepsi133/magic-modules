Self-review against the [review checklist](https://googlecloudplatform.github.io/magic-modules/code-review/review-pr/):

Done
- Issue: hashicorp/terraform-provider-google#ISSUE_ID ("Fixes" in the body).
- Beta only (`min_version: beta`). No breaking change: new optional or computed fields, and a state upgrader for states of earlier versions.
- Unit tests (20 tests, 18 subtests, fake API) and the CI steps on `main`: see Verified in the PR body.
- Docs generated from the YAML (three modes, partner-model notes, two samples); release note in the template format.
- Acceptance tests `_basic`, `_region`, `_regions` and `_allRegions` pass live against project B (see the PR body); not run in CI or VCR.

Not done
- No import step: the resource has no import.
- `all_regions` success for a partner model was not run (see the PR body); redacted logs of the manual runs: LOGS_URL
