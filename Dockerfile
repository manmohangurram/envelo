# syntax=docker/dockerfile:1.4
# One container: the Go server serves both the JSON API and the built Vite app.
# The database driver is pure Go, so CGO stays off and the cross-compile needs no
# toolchain: arm64 is one GOARCH value, not a whole sysroot.

FROM --platform=$BUILDPLATFORM node:22-alpine AS frontend
WORKDIR /app/frontend
COPY frontend/package.json frontend/package-lock.json ./
RUN --mount=type=cache,target=/root/.npm npm ci
COPY frontend/ ./
# Same-origin: the browser calls the API on whatever host served the page.
RUN npm run build

FROM --platform=$BUILDPLATFORM golang:1.27-bookworm AS builder
ARG TARGETARCH
ARG VERSION=dev
ENV CGO_ENABLED=0
WORKDIR /app
# Dependencies first: this layer only moves when go.mod/go.sum do.
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download
COPY . .
# VERSION is the git tag the release was built from (v1.2.3); the footer and
# /api/health read it through internal/version.
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    GOOS=linux GOARCH=${TARGETARCH} go build -trimpath \
    -ldflags="-s -w -X github.com/mohan9182/envelo/internal/version.Version=${VERSION}" \
    -o /app/envelo ./cmd/envelo

FROM debian:trixie-slim AS runtime
# ca-certificates for IMAP TLS; tzdata so timestamps are never at the mercy of the host.
RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates tzdata \
    && rm -rf /var/lib/apt/lists/*
WORKDIR /app
COPY --from=builder /app/envelo /usr/local/bin/envelo
COPY --from=frontend /app/frontend/dist ./frontend/dist

ENV ENVELO_ADDR=0.0.0.0:8080 \
    ENVELO_DATA_DIR=/data \
    ENVELO_STATIC_DIR=/app/frontend/dist
VOLUME ["/data"]
EXPOSE 8080
ENTRYPOINT ["envelo"]
