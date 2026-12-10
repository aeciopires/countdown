# syntax=docker/dockerfile:1

# Keep in sync with ../mise.toml and go.mod
ARG GO_VERSION=1.27.5
ARG ALPINE_VERSION=3.25

#---------------------------------- Builder stage
FROM --platform=$BUILDPLATFORM golang:${GO_VERSION}-alpine${ALPINE_VERSION} AS builder

WORKDIR /src

# Set automatically by docker buildx for multi-arch builds
ARG TARGETOS
ARG TARGETARCH
ARG TARGETVARIANT
# Application version embedded in the binary (shown in logs, traces and countdown_build_info)
ARG VERSION=dev

# Download dependencies first so this layer is cached while go.mod/go.sum don't change
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod \
    go mod download

COPY *.go ./
COPY static/ ./static/

# GOARM must follow the target variant (v6/v7), otherwise linux/arm/v6 would get an ARMv7 binary
RUN --mount=type=cache,target=/root/.cache/go-build \
    --mount=type=cache,target=/go/pkg/mod \
    if [ "$TARGETARCH" = "arm" ] && [ -n "$TARGETVARIANT" ]; then export GOARM="${TARGETVARIANT#v}"; fi; \
    CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH \
    go build -trimpath -ldflags="-s -w -X main.version=${VERSION}" -o /out/countdown .

#---------------------------------- Final stage
# Image base https://hub.docker.com/_/scratch
FROM scratch

# Passed by the Makefile and by docker compose (VERSION file in the repository root)
ARG VERSION=dev

LABEL org.opencontainers.image.title="countdown" \
      org.opencontainers.image.description="A simple stateless web application written in Golang that simulates a countdown timer" \
      org.opencontainers.image.authors="Aécio Pires" \
      org.opencontainers.image.source="https://github.com/aeciopires/countdown" \
      org.opencontainers.image.version="${VERSION}" \
      org.opencontainers.image.licenses="GPL-3.0"

# The frontend is embedded in the binary (go:embed), so only the binary is needed
COPY --from=builder /out/countdown /countdown

# Run as an unprivileged user (nobody)
USER 65534:65534

EXPOSE 8080

ENTRYPOINT ["/countdown"]
