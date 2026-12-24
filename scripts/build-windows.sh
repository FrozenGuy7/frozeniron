#!/usr/bin/env bash
# Native Windows build, no Docker. Run from Git Bash or an MSYS2 shell.
#
# Requirements:
#   - MSYS2 with: mingw-w64-ucrt-x86_64-gcc mingw-w64-ucrt-x86_64-cmake mingw-w64-ucrt-x86_64-ninja
#   - Go >= 1.24.5 (on PATH, or set GO_BIN_DIR, or unpacked to %LOCALAPPDATA%\Programs\go)
#   - git
#
# Output (repo root):
#   frozeniron-windows-amd64.exe
#   frozeniron-linux-amd64        (skip with SKIP_LINUX=1)

set -euo pipefail

cd "$(dirname "$0")/.."

MSYS2_ROOT="${MSYS2_ROOT:-/c/msys64}"
if [ -d "$MSYS2_ROOT/ucrt64/bin" ]; then
    export PATH="$MSYS2_ROOT/ucrt64/bin:$PATH"
fi

if [ -n "${GO_BIN_DIR:-}" ]; then
    export PATH="$GO_BIN_DIR:$PATH"
elif ! command -v go >/dev/null 2>&1 && [ -n "${LOCALAPPDATA:-}" ]; then
    export PATH="$(cygpath -u "$LOCALAPPDATA")/Programs/go/bin:$PATH"
fi

for tool in cmake ninja g++ go git; do
    command -v "$tool" >/dev/null 2>&1 || { echo "missing tool: $tool" >&2; exit 1; }
done

# directory name is important, see hook/embed.go
BUILD_DIR=hook/cmake-build-release-docker-mingw15

echo "==> building hook (dinput8.dll)"
cmake --fresh -S hook -B "$BUILD_DIR" -G Ninja \
    -DCMAKE_BUILD_TYPE=Release \
    -DCMAKE_C_COMPILER=gcc \
    -DCMAKE_CXX_COMPILER=g++
cmake --build "$BUILD_DIR"

echo "==> generating mod data"
export CGO_ENABLED=0
GOOS= GOARCH= go generate -v -x

echo "==> building installer"
# shown in the web UI and logs, see util/version.go
LDFLAGS="-w -s -X frozeniron/util.describe=$(git describe --tags --dirty --always)"
GOOS=windows GOARCH=amd64 go build -trimpath -buildvcs=true -ldflags="$LDFLAGS" -o frozeniron-windows-amd64.exe .
if [ "${SKIP_LINUX:-0}" != "1" ]; then
    GOOS=linux GOARCH=amd64 go build -trimpath -buildvcs=true -ldflags="$LDFLAGS" -o frozeniron-linux-amd64 .
fi

echo "==> done"
ls -la frozeniron-*-amd64* "$BUILD_DIR/dinput8.dll"
