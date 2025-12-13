FROM --platform=$BUILDPLATFORM golang:1.25-alpine AS builder
# Builder stage

WORKDIR /app

# REQUIRED for multi-arch builds
ARG TARGETOS
ARG TARGETARCH

COPY . .

RUN go mod download

RUN --mount=type=cache,target=/root/.cache/go-build \
    --mount=type=cache,target=/go/pkg \
    CGO_ENABLED=0 \
    GOOS=$TARGETOS \
    GOARCH=$TARGETARCH \
    go build -o /out/countdown main.go

#----------------------------------    

FROM scratch
# Image base https://hub.docker.com/_/scratch

# About image
LABEL maintainer="Aécio Pires" \
      date_create="12/13/2025" \
      version="1.0.0" \
      description="A simple stateless web application written in Golang that simulates a countdown timer" \
      licensce="GPL-3.0"

WORKDIR /app

# Copy files to image
COPY --from=builder /out/countdown /app/countdown
COPY static/ /app/static

# Exposing port of application
EXPOSE 8000

CMD ["./countdown"]

