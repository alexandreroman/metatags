---
name: "CI triggers GitOps deploy via rpilab dispatch"
description: "trigger-gitops job dispatches gitops.yaml in alexandreroman/rpilab after the image is published"
type: project
---

# CI triggers GitOps deploy via rpilab dispatch

Deployment is GitOps-based. The `trigger-gitops` job in
`.github/workflows/ci.yml` dispatches the `gitops.yaml` workflow in
`alexandreroman/rpilab` (ref `main`) via the GitHub REST API
(`POST /repos/.../actions/workflows/gitops.yaml/dispatches`). It
`needs: docker-merge`, is gated `if: github.event_name == 'push'`,
and authenticates with the `GITOPS_TOKEN` repo secret (a PAT with
workflow-dispatch rights on rpilab), not the workflow `GITHUB_TOKEN`.

**Why:** Deployment must fire only after the multi-arch image is
actually pushed to `ghcr.io/alexandreroman/metatags` (which happens in
`docker-merge`), and never from pull requests. The dispatch crosses
into another repo, so it needs a dedicated cross-repo token rather than
the default workflow token. The pattern is modeled on
`alexandreroman/snaike` `release.yml`, but chained off `docker-merge`
instead of `build` because this is a main-branch CI workflow rather
than a tag release.

**How to apply:** When changing the deploy flow, keep
`needs: docker-merge` and the push-only guard. The `GITOPS_TOKEN`
secret must exist in the metatags repo (Settings → Secrets and
variables → Actions) or the dispatch fails with 401/404. Relates to
[[CI multi-arch strategy uses native runners]].
