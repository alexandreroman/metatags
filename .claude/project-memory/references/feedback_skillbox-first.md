---
name: "Consult skillbox skills first, proactively"
description: "Use skillbox rules as the primary source during design, before external research"
type: feedback
---

# Consult skillbox skills first, proactively

Invoke the relevant skillbox skills (`general-rules`, `go-rules`,
`project-memory`, `code-writer`, `code-reviewer`) **at the start of a
task and without being prompted** — not only after the user asks.
During design and "best practices" research, skillbox rules are the
**primary** source; treat them as authoritative project convention.

**Why:** `CLAUDE.md` mandates skillbox for all code tasks and makes
its conventions take precedence. In this session the assistant ran
context7 + web search for multi-arch CI "best practices" before
reading `general-rules/github-actions.md`, and recommended single-job
cross-compilation — which directly contradicted the skillbox-mandated
native-runner approach. The user had to course-correct, costing a
decision round-trip.

**How to apply:** Source order for code/infra tasks is
(1) skillbox rules → (2) context7 for current API/tool *versions* →
(3) web for anything left. Read the relevant skillbox reference files
during the design phase, not just when writing or reviewing code.
Invoke `project-memory` early to load and persist decisions.
See [[project_github-actions-multiarch.md]].
