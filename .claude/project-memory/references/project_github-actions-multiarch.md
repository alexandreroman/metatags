---
name: "CI multi-arch strategy uses native runners"
description: "GitHub Actions builds multi-arch images via native runners, not cross-compilation"
type: project
---

# CI multi-arch strategy uses native runners

The GitHub Actions workflow builds the multi-arch container
image (`linux/amd64` + `linux/arm64`) using a **native-runner
matrix** (`ubuntu-24.04` + `ubuntu-24.04-arm`) with push-by-digest
and a `docker buildx imagetools create` merge job. The image is
published to `ghcr.io/alexandreroman/metatags`.

The `docker-build` and `docker-merge` jobs run **only on `push` to
`main`** (`if: github.event_name == 'push'`); pull requests run only
the `check` and `build` jobs and never build or publish the image.
This was a deliberate least-privilege choice: `packages: write` is
never granted on PR runs. The trade-off is that Dockerfile
regressions are not caught until a push to `main`.

**Why:** this follows the skillbox `general-rules/github-actions.md`
convention. It was deliberately chosen over cross-compilation,
even though cross-compilation is technically optimal for this
pure-Go (`CGO_ENABLED=0`) binary — the team convention takes
precedence.

**How to apply:** keep the native-runner matrix + digest-merge
pattern when editing the Docker jobs; do NOT switch to a
single-job cross-compilation build or QEMU emulation without
explicit confirmation. Trivy scanning and provenance/SBOM
attestations are intentionally out of scope.
