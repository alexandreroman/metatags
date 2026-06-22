# syntax=docker/dockerfile:1.7

# — build —
FROM golang:1.26-alpine AS build
WORKDIR /src

COPY go.mod go.sum ./
RUN --mount=type=cache,id=gomod,target=/go/pkg/mod \
    go mod download

COPY . .
RUN --mount=type=cache,id=gomod,target=/go/pkg/mod \
    --mount=type=cache,id=gobuild,target=/root/.cache/go-build \
    CGO_ENABLED=0 go build \
        -trimpath -ldflags="-s -w" \
        -o /out/metatags .

# — runtime —
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/metatags /metatags
USER nonroot:nonroot
EXPOSE 8080
ENTRYPOINT ["/metatags"]
