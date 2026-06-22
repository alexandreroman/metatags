# metatags

Extracts metadata from any web page and serves it over a tiny HTTP
API. Point it at a URL and get back the page title or its social
preview image — useful for building link previews, share cards, or
content pipelines without parsing HTML yourself.

[![License](https://img.shields.io/github/license/alexandreroman/metatags)](LICENSE)

## Features

- **Title endpoint** — returns the `<title>` of any page as plain
  text.
- **Image endpoint** — redirects to the page's social preview image,
  resolved from `twitter:image`, `twitter:image:src`, `og:image`, or
  `<meta name="image">` (in that order).
- **HTTP caching** — successful responses carry a `Cache-Control`
  header so callers know not to refetch immediately.
- **Minimal dependencies** — a single third-party module
  (`golang.org/x/net/html`); everything else is the Go standard
  library.
- **Safe by default** — bounded response reads, request timeouts, a
  descriptive `User-Agent`, and graceful shutdown.

## Prerequisites

- [Go](https://go.dev/dl/) 1.26 or later.

## Getting Started

```bash
git clone https://github.com/alexandreroman/metatags.git
cd metatags
make run
```

The server listens on port `8080` by default. Try it:

```bash
curl "http://localhost:8080/api/v1/title?url=https://example.com"
# Example Domain

curl -i "http://localhost:8080/api/v1/image?url=https://github.com"
# HTTP/1.1 302 Found
# Location: https://...
```

## Container image

Multi-arch images (`linux/amd64`, `linux/arm64`) are published to
GitHub Container Registry on every push to `main`:

```bash
docker run --rm -p 8080:8080 ghcr.io/alexandreroman/metatags:latest
```

The image is built from a distroless static base and runs as a
non-root user. The server listens on `PORT` (default `8080`).

## Usage

All endpoints take the target page as a `url` query parameter.

| Endpoint                  | Description                                 |
| ------------------------- | ------------------------------------------- |
| `GET /api/v1/title?url=…` | Page title as `text/plain`.                 |
| `GET /api/v1/image?url=…` | `302` redirect to the page's preview image. |
| `GET /healthz`            | Liveness check, returns `ok`.               |
| `GET /`                   | Usage summary.                              |

Responses use these status codes:

- `400` — the `url` parameter is missing, is not an absolute
  http/https URL, or resolves to a disallowed host (loopback,
  private, link-local, etc.).
- `404` — no title (or image) was found on the page.
- `502` — the upstream page could not be fetched.

## Configuration

| Variable | Description        | Default |
| -------- | ------------------ | ------- |
| `PORT`   | Server listen port | `8080`  |

## Architecture

A request fetches the target page, streams its HTML through a
tokenizer, and stops as soon as the needed metadata is found (or the
`<head>` closes).

```mermaid
graph TD
    A[Client] -->|GET /api/v1/title or /api/v1/image| B[HTTP server]
    B --> C[Fetch upstream page]
    C --> D[Stream-parse HTML head]
    D -->|title / image| B
    B -->|text or 302 redirect| A
```

## Development

```bash
make dev      # run with hot reload (Air)
make test     # run the test suite
make check    # vet, lint, and test
make build    # build the production binary
```

Run `make help` to list all available targets.

## License

This project is licensed under the Apache-2.0 License — see
[LICENSE](LICENSE) for details.
