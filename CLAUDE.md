# metatags

An HTTP server that extracts the title and social preview image
from any web page and exposes them as simple endpoints.

See [README.md](README.md) for full documentation.

## Tech stack

- Go 1.26 (standard library)
- `golang.org/x/net/html` for streaming HTML parsing
- Air (`go tool air`) for hot reload during development

## Build & run

```bash
make run    # run the server (PORT env, default 8080)
make dev    # run with hot reload
make check  # vet, lint, and test
make build  # build the production binary
```

## Modules

Single `main` package at the repo root:

- `main.go` — server wiring, logging middleware, graceful shutdown.
- `handlers.go` — routing and HTTP handlers.
- `extract.go` — upstream fetch and HTML metadata parsing.

## Agents

Use the following agents (from the
[skillbox](https://github.com/alexandreroman/skillbox)
plugin) for all code tasks:

- **code-writer** — for ANY task that writes, modifies, or
  refactors code. This includes one-line fixes, import changes,
  visibility tweaks, and adding assertions. Never use the Edit or
  Write tools directly on source files — always delegate to this
  agent.
- **code-reviewer** — for read-only code review before merging or
  when investigating issues.

## Memory

At the start of every conversation, read
`.claude/project-memory/MEMORY.md` to load project context from
previous conversations.

Use the **project-memory** skill (from the
[skillbox](https://github.com/alexandreroman/skillbox) plugin)
proactively to persist project decisions, references, and corrective
feedback across conversations. Never use the built-in auto-memory
system for project context — it is local and not shared with the
team.

## Conventions

- Line length: 80 columns for Markdown, 120 for code.
- Keep the implementation minimal — avoid adding dependencies; the
  standard library plus `golang.org/x/net/html` should cover most
  needs.
- The `extract.go` parser is split into a pure, network-free
  function (`parseMetaTags`) and the IO wrapper (`fetchMetaTags`);
  keep parsing logic testable without network access.
- The server fetches arbitrary user-supplied URLs. SSRF is mitigated
  in `extract.go` by a `net.Dialer.Control` hook that rejects
  connections to loopback, private, link-local, multicast, and
  unspecified addresses (checked at dial time, so redirects are
  covered too); blocked targets return `400`. Keep this guard in
  place when changing the HTTP client.
