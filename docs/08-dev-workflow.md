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

## The development loop

```mermaid
flowchart LR
    edit[Edit code] --> test[make app-test]
    test --> lint[make app-lint]
    lint --> run[make app-run<br/>try in browser]
    run --> ok{Good?}
    ok -- no --> edit
    ok -- yes --> chlog[Update app/CHANGELOG.md]
    chlog --> pr[Commit + Pull Request]
```

## Releasing

1. Bump `VERSION` in [`app/Makefile`](../app/Makefile) and add an entry to [`app/CHANGELOG.md`](../app/CHANGELOG.md).
2. `cd app && make image` — builds, pushes `:<VERSION>` and `:latest`, scans with Trivy.
3. Bump `version`/`appVersion` in [`helm-chart/Chart.yaml`](../helm-chart/Chart.yaml) and `image.tag` in [`helm-chart/values.yaml`](../helm-chart/values.yaml).
4. `make chart-lint chart-docs`.

## Updating tool versions

1. Find the latest versions: `mise latest go`, `mise latest helm`, ...
2. Edit `mise.toml`, then `mise install`.
3. If Go changed, also update `go` in `app/go.mod` and `GO_VERSION` in `app/Dockerfile`.
4. Update Go modules: `cd app && make update-deps && make test`.
