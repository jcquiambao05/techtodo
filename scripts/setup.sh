#!/usr/bin/env bash
# Prepares a Linux machine for TechTodo development.
# Installs Go for the current user only. Does not use sudo.
# Checks Node.js and Docker, but does not install or change them.
# Safe to run more than once.
set -euo pipefail

GO_VERSION="1.27.5"
GO_SHA256_AMD64="174b28eaedab04ef98bf14ee72d24122d14f66fcde618c76028b61d9f88fff91"
GO_SHA256_ARM64="6646f0fca41f88090aef3ebbfc2b93a80b33c329f16f8a140302809eea0ebbdb"
NODE_MIN_MAJOR=22

INSTALL_ROOT="$HOME/.local/share/go"
BIN_DIR="$HOME/.local/bin"
GO_DIR="$INSTALL_ROOT/go$GO_VERSION"

problems=0
ok()   { printf '  ok       %s\n' "$1"; }
bad()  { printf '  problem  %s\n' "$1"; problems=$((problems + 1)); }
die()  { printf 'error: %s\n' "$1" >&2; exit 1; }

install_go() {
  local arch sha archive tmp tool

  if [ -x "$GO_DIR/bin/go" ]; then
    ok "Go $GO_VERSION is already installed"
  else
    case "$(uname -m)" in
      x86_64)  arch=amd64; sha=$GO_SHA256_AMD64 ;;
      aarch64) arch=arm64; sha=$GO_SHA256_ARM64 ;;
      *) die "unsupported processor: $(uname -m)" ;;
    esac
    archive="go$GO_VERSION.linux-$arch.tar.gz"

    mkdir -p "$INSTALL_ROOT"
    # Unpack next to the final location, so the last step is a simple rename.
    tmp="$(mktemp -d "$INSTALL_ROOT/.install.XXXXXX")"
    # shellcheck disable=SC2064
    trap "rm -rf '$tmp'" EXIT

    echo "  downloading $archive"
    curl -fsSL --retry 3 -o "$tmp/$archive" "https://go.dev/dl/$archive"
    echo "$sha  $tmp/$archive" | sha256sum --check --quiet \
      || die "checksum does not match, nothing was installed"
    tar -xzf "$tmp/$archive" -C "$tmp"
    mv "$tmp/go" "$GO_DIR"
    ok "installed Go $GO_VERSION in $GO_DIR"
  fi

  mkdir -p "$BIN_DIR"
  for tool in go gofmt; do
    if [ -e "$BIN_DIR/$tool" ] && [ ! -L "$BIN_DIR/$tool" ]; then
      die "$BIN_DIR/$tool exists and is not a link, move it first"
    fi
    ln -sfn "$GO_DIR/bin/$tool" "$BIN_DIR/$tool"
  done
}

check_go_on_path() {
  local found
  found="$(command -v go || true)"
  if [ -z "$found" ]; then
    bad "$BIN_DIR is not on your PATH. Add it in ~/.profile, then log in again"
  elif [ "$(readlink -f "$found")" != "$(readlink -f "$GO_DIR/bin/go")" ]; then
    bad "another Go is used first: $found"
  else
    ok "$(go version)"
  fi
}

check_node() {
  local version major
  if ! command -v node >/dev/null || ! command -v npm >/dev/null; then
    bad "Node.js or npm is missing. Version $NODE_MIN_MAJOR or newer is needed"
    return
  fi
  version="$(node --version)"
  major="${version#v}"
  major="${major%%.*}"
  if [ "$major" -ge "$NODE_MIN_MAJOR" ]; then
    ok "Node.js $version"
  else
    bad "Node.js $version is too old. Version $NODE_MIN_MAJOR or newer is needed"
  fi
}

check_docker() {
  if ! command -v docker >/dev/null; then
    bad "Docker is missing"
  elif ! docker info >/dev/null 2>&1; then
    bad "Docker is installed, but this user cannot reach it"
  else
    ok "Docker $(docker version --format '{{.Server.Version}}')"
  fi
}

[ "$(uname -s)" = Linux ] || die "this script supports Linux only"
[ "$(id -u)" -ne 0 ] || die "run this script as your normal user, not as root"
for tool in curl tar sha256sum; do
  command -v "$tool" >/dev/null || die "$tool is missing"
done

echo "Go"
install_go
check_go_on_path
echo "Node.js"
check_node
echo "Docker"
check_docker

echo
if [ "$problems" -eq 0 ]; then
  echo "Ready."
else
  echo "$problems problem(s) found. Fix them and run this script again."
  exit 1
fi
