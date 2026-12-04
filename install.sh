#!/usr/bin/env bash
#
# conn installer for Linux, macOS and Windows POSIX shells
# (MobaXterm, Git Bash, Cygwin, MSYS2).
#
#   curl -fsSL https://raw.githubusercontent.com/Naveen-M99/conn/main/install.sh | bash
#
# Environment overrides:
#   CONN_INSTALL_DIR=/opt/bin   install somewhere specific
#   CONN_VERSION=v1.1.0         install a specific release instead of latest
#
set -euo pipefail

REPO="Naveen-M99/conn"
VERSION="${CONN_VERSION:-latest}"

say()  { printf '%s\n' "$*"; }
step() { printf '==> %s\n' "$*"; }
die()  { printf 'Error: %s\n' "$*" >&2; exit 1; }

# --------------------------------------------------------------------------
# 1. Detect the operating system
#
# MobaXterm, Cygwin, Git Bash and MSYS2 are POSIX shells running on Windows:
# they can only execute native Windows (PE) binaries, and those must be named
# with a .exe suffix. uname -s is what tells them apart from real Linux.
# --------------------------------------------------------------------------
step "Detecting platform..."
OS="$(uname -s 2>/dev/null || echo unknown)"

case "$OS" in
  Linux*)
    BIN_OS="linux";   EXT="";     BINARY_NAME="conn" ;;
  Darwin*)
    BIN_OS="darwin";  EXT="";     BINARY_NAME="conn" ;;
  CYGWIN*|MINGW*|MSYS*|Windows_NT*)
    BIN_OS="windows"; EXT=".exe"; BINARY_NAME="conn.exe" ;;
  *)
    die "Unsupported OS: ${OS}. Build from source with: go install github.com/${REPO}/cmd/conn@latest" ;;
esac

# --------------------------------------------------------------------------
# 2. Detect the CPU architecture
# --------------------------------------------------------------------------
ARCH="$(uname -m 2>/dev/null || echo unknown)"

case "$ARCH" in
  x86_64|amd64)        BIN_ARCH="amd64" ;;
  i386|i686|x86)       BIN_ARCH="386" ;;
  aarch64|arm64)       BIN_ARCH="arm64" ;;
  *) die "Unsupported architecture: ${ARCH}" ;;
esac

case "${BIN_OS}/${BIN_ARCH}" in
  linux/amd64|linux/386|linux/arm64|windows/amd64|windows/386|darwin/amd64|darwin/arm64) ;;
  *) die "No prebuilt binary for ${BIN_OS}/${BIN_ARCH}. Build from source with: go install github.com/${REPO}/cmd/conn@latest" ;;
esac

say "    platform: ${BIN_OS}/${BIN_ARCH} (uname: ${OS} ${ARCH})"

ASSET="conn-${BIN_OS}-${BIN_ARCH}${EXT}"
if [ "$VERSION" = "latest" ]; then
  DOWNLOAD_URL="https://github.com/${REPO}/releases/latest/download/${ASSET}"
else
  DOWNLOAD_URL="https://github.com/${REPO}/releases/download/${VERSION}/${ASSET}"
fi

# --------------------------------------------------------------------------
# 3. Choose the install directory
#
# Windows shells have no sudo and no /usr/local/bin worth writing to, so they
# always install into the user's ~/.local/bin.
# --------------------------------------------------------------------------
SUDO=""
if [ -n "${CONN_INSTALL_DIR:-}" ]; then
  TARGET_DIR="$CONN_INSTALL_DIR"
elif [ "$BIN_OS" = "windows" ]; then
  TARGET_DIR="${HOME}/.local/bin"
elif [ "$(id -u)" -eq 0 ]; then
  TARGET_DIR="/usr/local/bin"
elif command -v sudo >/dev/null 2>&1 && sudo -v >/dev/null 2>&1; then
  TARGET_DIR="/usr/local/bin"
  SUDO="sudo"
else
  TARGET_DIR="${HOME}/.local/bin"
fi

$SUDO mkdir -p "$TARGET_DIR" || die "Cannot create ${TARGET_DIR}"
TARGET_PATH="${TARGET_DIR}/${BINARY_NAME}"

# --------------------------------------------------------------------------
# 4. Download to a temporary file first, so a failed download cannot leave a
#    half-written binary in place.
# --------------------------------------------------------------------------
TMP_DIR="$(mktemp -d 2>/dev/null || mktemp -d -t conn)"
trap 'rm -rf "$TMP_DIR"' EXIT
TMP_FILE="${TMP_DIR}/${BINARY_NAME}"

step "Downloading ${ASSET} (${VERSION})..."
if command -v curl >/dev/null 2>&1; then
  curl -fsSL "$DOWNLOAD_URL" -o "$TMP_FILE" \
    || die "Download failed: ${DOWNLOAD_URL}"
elif command -v wget >/dev/null 2>&1; then
  wget -qO "$TMP_FILE" "$DOWNLOAD_URL" \
    || die "Download failed: ${DOWNLOAD_URL}"
else
  die "Neither curl nor wget is available."
fi

[ -s "$TMP_FILE" ] || die "Downloaded file is empty: ${DOWNLOAD_URL}"
chmod +x "$TMP_FILE"

# --------------------------------------------------------------------------
# 5. Install
#
# On Windows, remove any old extension-less 'conn' first: a leftover Linux ELF
# binary from an earlier install would otherwise shadow conn.exe on PATH.
# Note that Cygwin-style shells treat 'conn' and 'conn.exe' as the same file,
# so this also clears the previous install.
# --------------------------------------------------------------------------
step "Installing to ${TARGET_PATH}..."
if [ "$BIN_OS" = "windows" ] && [ -e "${TARGET_DIR}/conn" ]; then
  $SUDO rm -f "${TARGET_DIR}/conn" || true
fi
$SUDO rm -f "$TARGET_PATH" || true
$SUDO cp -f "$TMP_FILE" "$TARGET_PATH" || die "Failed to install into ${TARGET_DIR}"

# chmod must run on the installed file, not just the temporary one. On NTFS a
# file inherits the folder's Windows permissions, which can lack Execute and
# cause "Permission denied" even though ls shows -rwxr-xr-x.
$SUDO chmod +x "$TARGET_PATH" || die "Failed to make ${TARGET_PATH} executable"

# Drop any cached path for an older 'conn' in this shell.
hash -r 2>/dev/null || true

# --------------------------------------------------------------------------
# 6. Verify
# --------------------------------------------------------------------------
step "Verifying..."
if OUTPUT="$("$TARGET_PATH" -version 2>&1)"; then
  say "    ${OUTPUT}"
else
  say ""
  say "The installed binary could not be executed:"
  say "  file:   ${TARGET_PATH}"
  if command -v file >/dev/null 2>&1; then
    say "  type:   $(file -b "$TARGET_PATH" 2>/dev/null || echo unknown)"
  fi
  say "  error:  ${OUTPUT}"
  say ""
  say "On Windows shells (MobaXterm, Git Bash, Cygwin, MSYS2) try:"
  say "  chmod +x ${TARGET_PATH} && hash -r"
  die "Verification failed."
fi

# --------------------------------------------------------------------------
# 7. PATH advice
# --------------------------------------------------------------------------
case ":${PATH}:" in
  *":${TARGET_DIR}:"*)
    ;;
  *)
    say ""
    say "Note: ${TARGET_DIR} is not in your PATH. Add it with:"
    say "  echo 'export PATH=\"${TARGET_DIR}:\$PATH\"' >> ~/.bashrc && source ~/.bashrc"
    ;;
esac

RESOLVED="$(command -v conn 2>/dev/null || true)"
if [ -n "$RESOLVED" ] && [ "$RESOLVED" != "$TARGET_PATH" ] && [ "$RESOLVED" != "${TARGET_DIR}/conn" ]; then
  say ""
  say "Note: 'conn' currently resolves to ${RESOLVED}."
  say "Run 'hash -r' (or open a new shell) if that is an older install."
fi

say ""
step "Installed ${BINARY_NAME} to ${TARGET_PATH}"
say "Run 'conn --help' to get started."
