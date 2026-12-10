# 6. Container image

[⬅ Observability](05-observability.md) · [Index](README.md) · [Next: Kubernetes and Helm ➡](07-kubernetes-helm.md)

The image is built by [`app/Dockerfile`](../app/Dockerfile) and published as `aeciopires/countdown:<VERSION>`.

## Multi-stage build

```mermaid
flowchart LR
    subgraph S1["Stage 1: builder (golang:1.27-alpine, ~300 MB)"]
        a[go.mod + go.sum] --> b[go mod download]
        b --> c[main.go + static/]
        c --> d[go build<br/>CGO_ENABLED=0]
    end
    subgraph S2["Stage 2: final (scratch, ~10 MB)"]
        e["/countdown binary"]
    end
    d -- "COPY --from=builder" --> e
```

> 🍞 **Analogy — a bakery**
>
> Stage 1 is the **kitchen**: ovens, flour, mixers (the Go compiler and tools). Stage 2 is the **shop window**: only the bread. Customers don't need the oven, so we don't ship it. The result is a much **smaller** and **safer** image (nothing to attack: no shell, no package manager).

### Details worth knowing

- **`FROM scratch`** — an empty image. It works because the binary is **static** (`CGO_ENABLED=0`) and the website is embedded in it. If you ever add something that needs TLS certificates or timezone data, you will have to copy them in (or switch to `gcr.io/distroless/static`).
- **Dependency caching** — `go.mod`/`go.sum` are copied and downloaded **before** the source code. Changing `main.go` doesn't re-download modules.
- **Non-root** — `USER 65534:65534` (the `nobody` user). If someone breaks into the app, they are not root inside the container.
- **OCI labels** — standard metadata (`org.opencontainers.image.version`, `source`, `licenses`...).

## Multi-architecture

`make image` builds for `linux/amd64`, `linux/arm/v6`, `linux/arm/v7` and `linux/arm64` in one go with `docker buildx`.

```mermaid
flowchart TB
    bx[docker buildx build] --> amd64[linux/amd64<br/>PCs, cloud]
    bx --> arm64[linux/arm64<br/>Apple Silicon, Graviton, Pi 4/5]
    bx --> armv7[linux/arm/v7<br/>Pi 2/3]
    bx --> armv6[linux/arm/v6<br/>Pi Zero / Pi 1]
    amd64 & arm64 & armv7 & armv6 --> manifest[(One tag:<br/>aeciopires/countdown:1.2.0)]
```

The builder runs on your machine's architecture (`--platform=$BUILDPLATFORM`) and **cross-compiles** using `GOOS`/`GOARCH`. This is much faster than emulating ARM.

> ⚠️ **Bug fixed:** for `arm/v6`, Go also needs `GOARM=6`. The old Dockerfile didn't set it, so the "v6" image actually contained an ARMv7 binary that crashes on a Raspberry Pi Zero. The Dockerfile now derives `GOARM` from `TARGETVARIANT`.

When you `docker pull`, Docker picks the right variant automatically — like a shoe store that has one model in many sizes.

## Security scanning

After pushing, `make image` runs **Trivy** (`make scan`) to look for known vulnerabilities (CVEs) in the image.

## Useful commands

```bash
cd app
make image-local    # build only for your machine and load into Docker
make up             # run it on http://localhost:8080
make logs           # follow logs
make down           # stop it
make image          # build + push all architectures + scan (needs Docker Hub login)
```
