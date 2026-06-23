# Project Memory

> When a new decision **contradicts** an existing
> memory note, do NOT silently override it.
> Instead: surface the conflict, quote the
> existing memory, explain how the new decision
> differs, and ask for explicit confirmation
> before updating. **Do NOT take any action** —
> no tool calls, no file writes — until confirmed.

- [CI multi-arch strategy uses native runners](references/project_github-actions-multiarch.md) — native-runner matrix + digest merge, chosen over cross-compilation per skillbox convention.
- [CI triggers GitOps deploy via rpilab dispatch](references/project_gitops-deploy-trigger.md) — trigger-gitops job dispatches gitops.yaml in alexandreroman/rpilab after docker-merge, push-only, via GITOPS_TOKEN.
