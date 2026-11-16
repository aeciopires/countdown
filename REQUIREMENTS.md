<!-- TOC -->

- [Supported platforms](#supported-platforms)
- [Quick start](#quick-start)
- [Docker and Docker Compose](#docker-and-docker-compose)
- [mise](#mise)
- [Tools managed by mise](#tools-managed-by-mise)
- [Manual installation](#manual-installation)

<!-- TOC -->

# Supported platforms

| OS | Versions | Architectures |
|----|----------|---------------|
| Ubuntu | 22.04, 24.04, 26.04 | amd64 |
| macOS | with [Homebrew](https://brew.sh) | amd64 (Intel), arm64 (Apple Silicon) |

# Quick start

```bash
# 1. Install Docker and Docker Compose (see below)
# 2. Install everything else
make install-deps
# 3. Activate mise in your shell (once)
echo 'eval "$(mise activate bash)"' >> ~/.bashrc   # zsh: ~/.zshrc
# 4. Open a new terminal and verify
make check-deps
```

`make install-deps` (implemented in [scripts/deps.sh](scripts/deps.sh)):

- **Ubuntu**: installs `git make curl wget gpg ca-certificates tar gzip` with `apt-get`, adds the official signed [mise APT repository](https://mise.jdx.dev/installing-mise.html#apt) and installs `mise`.
- **macOS**: installs `git` and `mise` with Homebrew (Homebrew must already be installed).
- Runs `mise trust` and `mise install` to install the tools pinned in [mise.toml](mise.toml).

`make check-deps` verifies the platform, base packages, Docker (daemon, `buildx`, Compose) and every mise-managed tool, and exits with an error if anything is missing.

Set `SKIP_OS_CHECK=1` to try on an unsupported platform at your own risk.

# Docker and Docker Compose

Docker is **not** installed by `make install-deps`.

Ubuntu:

```bash
curl -fsSL https://get.docker.com -o get-docker.sh
sudo sh get-docker.sh
# Using docker without sudo (log out and in again afterwards)
sudo usermod -aG docker $USER
```

The script installs Docker Engine, the `buildx` plugin and the Docker Compose plugin (`docker compose`).

macOS: install [Docker Desktop](https://docs.docker.com/desktop/setup/install/mac-install/) (includes `buildx` and Compose).

References:

- https://docs.docker.com/engine/install/
- https://docs.docker.com/engine/install/linux-postinstall/
- https://docs.docker.com/compose/install/
- http://blog.aeciopires.com/primeiros-passos-com-docker

# mise

[mise](https://mise.jdx.dev) installs and switches tool versions per project (it replaces `asdf`). When you `cd` into this repository, the versions from `mise.toml` are activated automatically.

Useful commands:

```bash
mise ls --current      # tools and versions used in this directory
mise install           # install what is missing
mise latest helm       # latest available version of a tool
mise upgrade --bump    # upgrade tools and update mise.toml
mise self-update       # update mise itself (if not installed via apt/brew)
```

Documentation: https://mise.jdx.dev/getting-started.html

# Tools managed by mise

| Tool | Used for |
|------|----------|
| `go` | Building and testing the app |
| `golangci-lint` | Go linter (`make app-lint`) |
| `helm` (v4) | Linting, rendering and installing the chart. **Helm 3 is not supported** |
| `helm-docs` | Generating `helm-chart/README.md` from `values.yaml` |
| `kubectl` | Interacting with Kubernetes clusters |
| `trivy` | Scanning the Docker image for vulnerabilities |

The exact versions live in [mise.toml](mise.toml). When updating Go, also update `app/go.mod` and `GO_VERSION` in `app/Dockerfile`.

# Manual installation

If you prefer not to use `make install-deps`, install mise following https://mise.jdx.dev/installing-mise.html and run from the repository root:

```bash
mise trust
mise install
```
