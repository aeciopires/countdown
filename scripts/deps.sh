#!/usr/bin/env bash
#
# Check or install the development dependencies of this repository.
#
# Usage:
#   scripts/deps.sh check     # verify OS, base packages, Docker and mise-managed tools
#   scripts/deps.sh install   # install base packages, mise and every tool pinned in mise.toml
#
# Supported platforms:
#   - Ubuntu 22.04, 24.04 and 26.04 (amd64)
#   - macOS (amd64 and arm64) with Homebrew
#
# Docker and Docker Compose are NOT installed by this script (see REQUIREMENTS.md).
# Set SKIP_OS_CHECK=1 to try on an unsupported platform at your own risk.
#
# Compatible with bash 3.2 (default bash on macOS).

set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
MISE_CONFIG="${ROOT_DIR}/mise.toml"

SUPPORTED_UBUNTU_VERSIONS="22.04 24.04 26.04"
UBUNTU_PACKAGES="git make curl wget gpg ca-certificates tar gzip"
MACOS_PACKAGES="git mise"

# Binaries provided by the tools pinned in mise.toml, with the arguments used to print the version.
MISE_BINARIES="go:version golangci-lint:version helm:version_--short helm-docs:--version kubectl:version_--client trivy:--version"

ERRORS=0

# ---------------------------------------------------------------- helpers ---

if [ -t 1 ]; then
  C_RED=$'\033[31m'; C_GREEN=$'\033[32m'; C_YELLOW=$'\033[33m'; C_BLUE=$'\033[34m'; C_RESET=$'\033[0m'
else
  C_RED=""; C_GREEN=""; C_YELLOW=""; C_BLUE=""; C_RESET=""
fi

info() { printf '%s[INFO]%s %s\n' "$C_BLUE" "$C_RESET" "$*"; }
ok()   { printf '%s[ OK ]%s %s\n' "$C_GREEN" "$C_RESET" "$*"; }
warn() { printf '%s[WARN]%s %s\n' "$C_YELLOW" "$C_RESET" "$*" >&2; }
fail() { printf '%s[FAIL]%s %s\n' "$C_RED" "$C_RESET" "$*" >&2; ERRORS=$((ERRORS + 1)); }
die()  { printf '%s[ERROR]%s %s\n' "$C_RED" "$C_RESET" "$*" >&2; exit 1; }

has() { command -v "$1" >/dev/null 2>&1; }

# Makes binaries installed by the official mise installer visible to this script.
add_mise_to_path() {
  for dir in "${HOME}/.local/bin" "/opt/homebrew/bin" "/usr/local/bin"; do
    case ":${PATH}:" in
      *":${dir}:"*) ;;
      *) [ -d "$dir" ] && PATH="${PATH}:${dir}" ;;
    esac
  done
  export PATH
}

# ------------------------------------------------------- platform detection ---

OS=""        # ubuntu | macos
OS_VERSION=""
ARCH=""      # amd64 | arm64

detect_platform() {
  local kernel machine
  kernel="$(uname -s)"
  machine="$(uname -m)"

  case "$machine" in
    x86_64 | amd64) ARCH="amd64" ;;
    arm64 | aarch64) ARCH="arm64" ;;
    *) ARCH="$machine" ;;
  esac

  case "$kernel" in
    Linux)
      if [ -r /etc/os-release ]; then
        # shellcheck disable=SC1091
        . /etc/os-release
        OS="${ID:-linux}"
        OS_VERSION="${VERSION_ID:-unknown}"
      else
        OS="linux"; OS_VERSION="unknown"
      fi
      ;;
    Darwin)
      OS="macos"
      OS_VERSION="$(sw_vers -productVersion 2>/dev/null || echo unknown)"
      ;;
    *)
      OS="$kernel"; OS_VERSION="unknown"
      ;;
  esac
}

# Returns 0 when the current platform is officially supported.
platform_supported() {
  case "$OS" in
    ubuntu)
      [ "$ARCH" = "amd64" ] || return 1
      case " ${SUPPORTED_UBUNTU_VERSIONS} " in
        *" ${OS_VERSION} "*) return 0 ;;
      esac
      return 1
      ;;
    macos)
      [ "$ARCH" = "amd64" ] || [ "$ARCH" = "arm64" ]
      ;;
    *) return 1 ;;
  esac
}

check_platform() {
  detect_platform
  if platform_supported; then
    ok "Platform: ${OS} ${OS_VERSION} (${ARCH})"
    return 0
  fi

  local msg="Unsupported platform: ${OS} ${OS_VERSION} (${ARCH}). Supported: Ubuntu ${SUPPORTED_UBUNTU_VERSIONS// /, } (amd64) and macOS (amd64/arm64)."
  if [ "${SKIP_OS_CHECK:-0}" = "1" ]; then
    warn "$msg Continuing because SKIP_OS_CHECK=1."
    return 0
  fi
  return 1
}

# ------------------------------------------------------------------ check ---

check_command() {
  local name="$1" hint="$2"
  if has "$name"; then
    ok "${name}: $(command -v "$name")"
  else
    fail "${name} not found. ${hint}"
  fi
}

check_docker() {
  if ! has docker; then
    fail "docker not found. Install it separately: https://docs.docker.com/engine/install/"
    return
  fi
  ok "docker: $(docker --version 2>/dev/null)"

  if docker info >/dev/null 2>&1; then
    ok "docker daemon is reachable"
  else
    warn "docker daemon is not reachable (is it running? is your user in the 'docker' group?)"
  fi

  if docker buildx version >/dev/null 2>&1; then
    ok "docker buildx: $(docker buildx version 2>/dev/null | head -n1)"
  else
    fail "docker buildx not found (required by 'make image'). https://docs.docker.com/build/install-buildx/"
  fi

  if docker compose version >/dev/null 2>&1; then
    ok "docker compose: $(docker compose version --short 2>/dev/null)"
  elif has docker-compose; then
    ok "docker-compose: $(docker-compose version --short 2>/dev/null)"
  else
    fail "docker compose not found. Install it separately: https://docs.docker.com/compose/install/"
  fi
}

check_mise_tools() {
  if ! has mise; then
    fail "mise not found. Run 'make install-deps' or see https://mise.jdx.dev/getting-started.html"
    return
  fi
  ok "mise: $(mise --version 2>/dev/null)"

  local missing
  missing="$(cd "$ROOT_DIR" && mise ls --current --missing 2>/dev/null || true)"
  if [ -n "$missing" ]; then
    fail "Tools pinned in mise.toml are not installed (run 'make install-deps'):"
    printf '%s\n' "$missing" >&2
  fi

  local entry bin args output
  for entry in $MISE_BINARIES; do
    bin="${entry%%:*}"
    args="${entry#*:}"
    # shellcheck disable=SC2086
    if output="$(cd "$ROOT_DIR" && mise exec -- "$bin" ${args//_/ } 2>/dev/null | head -n1)" && [ -n "$output" ]; then
      ok "${bin}: ${output}"
    else
      fail "${bin} is not available through mise (run 'make install-deps')"
    fi
  done
}

cmd_check() {
  add_mise_to_path
  info "Checking platform..."
  check_platform || fail "Unsupported platform: ${OS} ${OS_VERSION} (${ARCH}). Set SKIP_OS_CHECK=1 to ignore."

  info "Checking base packages..."
  check_command git "Run 'make install-deps'."
  check_command make "Run 'make install-deps'."
  check_command curl "Run 'make install-deps'."

  info "Checking Docker (installed separately)..."
  check_docker

  info "Checking tools managed by mise (${MISE_CONFIG})..."
  check_mise_tools

  echo
  if [ "$ERRORS" -gt 0 ]; then
    die "${ERRORS} problem(s) found."
  fi
  ok "All dependencies are installed."
}

# ---------------------------------------------------------------- install ---

sudo_cmd() {
  if [ "$(id -u)" -eq 0 ]; then
    "$@"
  elif has sudo; then
    sudo "$@"
  else
    die "This step needs root privileges and 'sudo' is not available: $*"
  fi
}

install_ubuntu() {
  info "Installing base packages with apt: ${UBUNTU_PACKAGES}"
  sudo_cmd apt-get update -y
  # shellcheck disable=SC2086
  sudo_cmd env DEBIAN_FRONTEND=noninteractive apt-get install -y --no-install-recommends $UBUNTU_PACKAGES

  if has mise; then
    ok "mise already installed: $(mise --version)"
    return
  fi

  # Official mise APT repository: https://mise.jdx.dev/installing-mise.html#apt
  info "Adding the mise APT repository and installing mise..."
  sudo_cmd install -dm 755 /etc/apt/keyrings
  curl -fsSL https://mise.jdx.dev/gpg-key.pub | gpg --dearmor | sudo_cmd tee /etc/apt/keyrings/mise-archive-keyring.gpg >/dev/null
  echo "deb [signed-by=/etc/apt/keyrings/mise-archive-keyring.gpg arch=amd64] https://mise.jdx.dev/deb stable main" |
    sudo_cmd tee /etc/apt/sources.list.d/mise.list >/dev/null
  sudo_cmd apt-get update -y
  sudo_cmd apt-get install -y mise
}

install_macos() {
  if ! has brew; then
    die "Homebrew is required on macOS. Install it from https://brew.sh and run 'make install-deps' again."
  fi
  info "Installing packages with Homebrew: ${MACOS_PACKAGES}"
  # shellcheck disable=SC2086
  brew install $MACOS_PACKAGES
}

cmd_install() {
  add_mise_to_path
  if ! check_platform; then
    die "Unsupported platform: ${OS} ${OS_VERSION} (${ARCH}). Set SKIP_OS_CHECK=1 to try anyway."
  fi

  case "$OS" in
    ubuntu) install_ubuntu ;;
    macos) install_macos ;;
    *)
      has mise || die "Install mise manually (https://mise.jdx.dev/getting-started.html) and run again."
      ;;
  esac

  has mise || die "mise was not found in PATH after installation."

  info "Installing tools pinned in mise.toml..."
  (cd "$ROOT_DIR" && mise trust "$MISE_CONFIG" && mise install)

  if ! has docker; then
    warn "Docker is not installed. Install Docker and Docker Compose separately (see REQUIREMENTS.md)."
  fi

  echo
  ok "Dependencies installed."
  info "Activate mise in your shell so the pinned tools are used automatically:"
  info "  bash: echo 'eval \"\$(mise activate bash)\"' >> ~/.bashrc"
  info "  zsh:  echo 'eval \"\$(mise activate zsh)\"' >> ~/.zshrc"
  info "Then open a new terminal and run 'make check-deps'."
}

# ------------------------------------------------------------------- main ---

usage() {
  sed -n '3,16p' "${BASH_SOURCE[0]}" | sed 's/^# \{0,1\}//'
}

case "${1:-}" in
  check) cmd_check ;;
  install) cmd_install ;;
  -h | --help | help) usage ;;
  *) usage; exit 2 ;;
esac
