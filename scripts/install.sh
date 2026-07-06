#!/usr/bin/env bash
set -euo pipefail

# One-click installer for envsentinel + browser detector.
# Usage:
#   ./scripts/install.sh
#
# This script:
#   1. Verifies Go, Node, and npm are available
#   2. Installs the envsentinel Go CLI via go install
#   3. Installs browser-detector npm dependencies
#   4. Installs Playwright Chromium browser

REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"

log() { echo "[envsentinel] $*"; }
warn() { echo "[envsentinel] WARNING: $*" >&2; }
error() { echo "[envsentinel] ERROR: $*" >&2; exit 1; }

check_command() {
  if ! command -v "$1" >/dev/null 2>&1; then
    error "$1 is required but not found in PATH"
  fi
}

main() {
  log "Starting envsentinel setup..."

  check_command go
  check_command node
  check_command npm

  log "Installing envsentinel CLI (Go)..."
  (cd "$REPO_ROOT" && go install ./cmd/envsentinel)

  if command -v envsentinel >/dev/null 2>&1; then
    log "envsentinel installed at: $(command -v envsentinel)"
    log "Version: $(envsentinel --version)"
  else
    warn "envsentinel was built but is not in your PATH."
    warn "Go install path: $(go env GOPATH)/bin"
    warn "Add 'export PATH=\"\$PATH:$(go env GOPATH)/bin\"' to your shell profile if needed."
  fi

  log "Installing browser-detector dependencies (npm)..."
  (
    cd "$REPO_ROOT/web/browser-detector"
    npm install
  )

  log "Installing Playwright Chromium browser (this may take a while)..."
  (
    cd "$REPO_ROOT/web/browser-detector"
    npx playwright install chromium
  )

  log "Setup complete."
  log ""
  log "Run a full check:"
  log "  cd $REPO_ROOT"
  log "  make check"
  log ""
  log "Or directly:"
  log "  envsentinel analyse --browser --verbose"
}

main "$@"
