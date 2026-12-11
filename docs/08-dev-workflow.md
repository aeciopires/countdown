# 8. Development workflow

[⬅ Kubernetes and Helm](07-kubernetes-helm.md) · [Index](README.md) · [Next: Observability stack ➡](09-observability-stack.md)

## Supported platforms

| OS | Versions | Architectures |
|----|----------|---------------|
| Ubuntu | 22.04, 24.04, 26.04 | amd64 |
| macOS | current releases (with [Homebrew](https://brew.sh)) | amd64 (Intel), arm64 (Apple Silicon) |

**Docker** and **Docker Compose** are installed separately (see [REQUIREMENTS.md](../REQUIREMENTS.md)).

## mise: one file for all tool versions

[`mise.toml`](../mise.toml) lists the **exact versions** of Go, golangci-lint, Helm, helm-docs, kubectl and Trivy.

> 🧰 **Analogy — a shared toolbox**
>
> Without mise, each developer brings their own screwdriver of a random size and things "work on my machine" only. With mise, everyone opens the same toolbox, with the same tools, in the same sizes. When you `cd` into the project, mise hands you the right versions automatically.

## Check and install dependencies

```bash
make check-deps     # verifies everything, prints OK/FAIL per item, exits 1 if something is missing
make install-deps   # installs what's missing, then runs "mise install"
```

```mermaid
flowchart TD
    start([make install-deps]) --> os{Which OS?}
    os -- "Ubuntu 22.04/24.04/26.04 amd64" --> apt[apt-get install git make curl...<br/>+ mise from its signed APT repo]
    os -- "macOS amd64/arm64" --> brew{Homebrew installed?}
    brew -- yes --> bi[brew install git mise]
    brew -- no --> err1([Error: install Homebrew first])
    os -- other --> err2([Error: unsupported<br/>SKIP_OS_CHECK=1 to force])
    apt --> mi[mise trust + mise install]
    bi --> mi
    mi --> dk{docker present?}
    dk -- no --> warn[Warn: install Docker separately]
    dk -- yes --> done([Done ✅])
    warn --> done
```

After installing, activate mise in your shell once:

```bash
echo 'eval "$(mise activate bash)"' >> ~/.bashrc   # or zsh: ~/.zshrc
```

> The Makefiles call tools through `mise exec --`, so they use the pinned versions **even if your shell isn't activated**.

## Everyday commands

From the repository root (`make help` lists everything):

| Command | What it does |
|---------|--------------|
| `make app-run` | Build and run the app on http://localhost:8080 |
| `make app-test` | Run Go tests with the race detector |
| `make app-lint` | `go vet` + `golangci-lint` |
| `make chart-lint` | `helm lint --strict` (default values and all optional features) |
| `make chart-template` | Render the chart locally |
| `make chart-docs` | Regenerate `helm-chart/README.md` |
| `make obs-up` / `make obs-down` | Start/stop Grafana + Prometheus + Loki + Tempo + Jaeger + the app ([guide](09-observability-stack.md)) |
| `make obs-versions` | Latest released versions of the stack images |

Inside `app/`: `make build`, `make update-deps`, `make image-local`, `make up`, `make down`, `make image`...

## Go code: Modern Go Guidelines

Every change to Go code (including tests) follows the [Modern Go Guidelines](https://github.com/JetBrains/go-modern-guidelines) for the Go version in `app/go.mod`. See [How to apply the guidelines](03-backend-go.md#how-to-apply-the-guidelines).

## The development loop

```mermaid
flowchart LR
    guide[Modern Go Guidelines<br/>list / explain] --> edit[Edit code]
    edit --> test[make app-test]
    test --> lint[make app-lint]
    lint --> run[make app-run<br/>try in browser<br/>light + dark, keyboard only]
    run --> ok{Good?}
    ok -- no --> edit
    ok -- yes --> chlog[Update app/CHANGELOG.md]
    chlog --> pr[Commit + Pull Request]
```

## Releasing

> **Analogy – the price tag of a shop.** The price is written once, in the system of the shop. The shelf label, the receipt and the website read it from there. Nobody writes the price by hand in each place, so they never disagree.

The app version lives in a single file: [VERSION](../VERSION), in the repository root (plain `X.Y.Z`, without the `v` prefix). Everything else reads it:

```mermaid
flowchart TD
    V["VERSION<br/>(X.Y.Z)"] --> M["app/Makefile<br/>binary -ldflags, image tag"]
    M --> D["app/Dockerfile<br/>label org.opencontainers.image.version"]
    V --> O["observability/docker-compose.yml<br/>COUNTDOWN_VERSION (make obs-up)"]
    V -- "make set-version" --> H["helm-chart/Chart.yaml → appVersion<br/>(values.yaml image.tag stays empty)"]
    V -- "make set-version" --> DOC["README.md and docs/06-container.md<br/>image tag in the examples"]
    V -. "make check-version" .-> CK{"everything<br/>matches?"}
```

1. `make set-version NEW_VERSION=X.Y.Z` — writes `VERSION`, `appVersion` in [`helm-chart/Chart.yaml`](../helm-chart/Chart.yaml) and the image tag in the docs.
2. Add the `# vX.Y.Z` section to [`app/CHANGELOG.md`](../app/CHANGELOG.md).
3. Bump `version` in [`helm-chart/Chart.yaml`](../helm-chart/Chart.yaml) if the chart changed (the chart version is not the app version), then `make chart-docs`.
4. `make app-lint app-test chart-lint chart-test` — `chart-lint` and `chart-test` run `make check-version`.
5. After the merge: `make app-image` — builds, pushes `:<VERSION>` and `:latest`, scans with Trivy.

`make check-version` fails when `Chart.yaml` `appVersion`, the empty `image.tag`, the CHANGELOG section or the image tag in the docs disagree with `VERSION`. Running `docker compose` directly in `observability/` (without `make obs-up`) builds the binary with version `dev`, because Docker Compose cannot read the `VERSION` file.

## Updating tool versions

1. Find the latest versions: `mise latest go`, `mise latest helm`, ...
2. Edit `mise.toml`, then `mise install`.
3. If Go changed, also update `go` in `app/go.mod` and `GO_VERSION` in `app/Dockerfile`.
4. Update Go modules: `cd app && make update-deps && make test`.
