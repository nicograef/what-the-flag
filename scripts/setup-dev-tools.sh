#!/usr/bin/env bash
# setup-dev-tools.sh – install project-specific dev tools (idempotent)
#
# Called by devcontainer.json postCreateCommand, or run manually.
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"

RED='\033[0;31m'
GREEN='\033[0;32m'
NC='\033[0m'

info()  { printf "${GREEN}[INFO]${NC}  %s\n" "$1"; }
fatal() { printf "${RED}[ERROR]${NC} %s\n" "$1" >&2; exit 1; }

ensure_cmd() {
  local cmd="$1"
  local hint="$2"
  if ! command -v "$cmd" >/dev/null 2>&1; then
    fatal "Missing required command '$cmd'. $hint"
  fi
}

info "Project root: $PROJECT_ROOT"
cd "$PROJECT_ROOT"

# >>> stack: go
ensure_cmd go "Install Go (see .devcontainer/devcontainer.json features)."

GO_BIN_PATH="$(go env GOPATH)/bin"
export PATH="$GO_BIN_PATH:$PATH"

# CI's golangci-lint action reads GOLANGCI_LINT_VERSION from this file and installs the same prebuilt binary.
# The digests are the release's checksums.txt entries; update them together with the version.
GOLANGCI_LINT_VERSION="v2.16.0"
GOLANGCI_LINT_SHA256_AMD64="9bb2f6f4a1d527a30f4dbf185efcb6435e86578f3bef62eb0a476467ca15e758"
GOLANGCI_LINT_SHA256_ARM64="528fd13315d32c624407cbd1f8e0193cbb469c3911ff5c998fbc5a40091e1066"

info "Ensuring golangci-lint ($GOLANGCI_LINT_VERSION)..."
if [ "v$(golangci-lint version --short 2>/dev/null | sed 's/^v//')" = "$GOLANGCI_LINT_VERSION" ]; then
  info "golangci-lint already installed: $GOLANGCI_LINT_VERSION"
else
  case "$(uname -m)" in
    x86_64) lint_arch=amd64 lint_sha="$GOLANGCI_LINT_SHA256_AMD64" ;;
    aarch64 | arm64) lint_arch=arm64 lint_sha="$GOLANGCI_LINT_SHA256_ARM64" ;;
    *) fatal "No golangci-lint digest for $(uname -m)." ;;
  esac
  lint_dir="golangci-lint-${GOLANGCI_LINT_VERSION#v}-linux-$lint_arch"
  lint_tmp="$(mktemp -d)"
  curl -fsSLo "$lint_tmp/lint.tar.gz" \
    "https://github.com/golangci/golangci-lint/releases/download/$GOLANGCI_LINT_VERSION/$lint_dir.tar.gz"
  echo "$lint_sha  $lint_tmp/lint.tar.gz" | sha256sum -c -
  tar -xzf "$lint_tmp/lint.tar.gz" -C "$lint_tmp"
  mkdir -p "$GO_BIN_PATH" && install -m 755 "$lint_tmp/$lint_dir/golangci-lint" "$GO_BIN_PATH/golangci-lint"
  rm -rf "${lint_tmp:?}"
  hash -r
fi

# goimports, sqlc, govulncheck and deadcode are go.mod tools, pinned in go.mod and run through `go tool`.

echo "  go:             $(go version)"
echo "  golangci-lint:  $(golangci-lint --version | head -n 1)"
# <<< stack: go

# >>> stack: frontend
ensure_cmd node "Install Node (see .devcontainer/devcontainer.json features)."

# npm installs the packageManager pin CI runs; Node 25 and later ship without Corepack.
PNPM_SPEC="$(cd "$PROJECT_ROOT/frontend" && node -p "require('./package.json').packageManager.split('+')[0]")"
info "Ensuring $PNPM_SPEC..."
if [ "pnpm@$(pnpm --version 2>/dev/null)" = "$PNPM_SPEC" ]; then
  info "pnpm already installed: $PNPM_SPEC"
else
  npm install -g "$PNPM_SPEC"
  hash -r
fi

# --frozen-lockfile: the lockfile is the contract; a setup never rewrites it.
info "Installing frontend dependencies..."
(cd "$PROJECT_ROOT/frontend" && pnpm install --frozen-lockfile)

echo "  node:           $(node --version)"
echo "  pnpm:           $(pnpm --version)"
# <<< stack: frontend

info "Setup complete. Next step: make check"
