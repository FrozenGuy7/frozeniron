#!/usr/bin/env bash
# Syntax-checks the mod's Lua scripts with Lua 5.1, the version the game embeds.
# Catches typos that would otherwise only show up in-game as a broken mission.
#
# Requires luac5.1 (MSYS2: mingw-w64-ucrt-x86_64-lua51). Set LUAC to use another binary.

set -euo pipefail

cd "$(dirname "$0")/.."

MSYS2_ROOT="${MSYS2_ROOT:-/c/msys64}"
if [ -d "$MSYS2_ROOT/ucrt64/bin" ]; then
    export PATH="$MSYS2_ROOT/ucrt64/bin:$PATH"
fi

LUAC="${LUAC:-luac5.1}"
command -v "$LUAC" >/dev/null 2>&1 || { echo "missing tool: $LUAC" >&2; exit 1; }

mapfile -d '' files < <(find moddata -name '*.lua' -print0 | sort -z)
[ "${#files[@]}" -gt 0 ] || { echo "no Lua files found under moddata" >&2; exit 1; }

# -p: parse only, write no output file
"$LUAC" -p "${files[@]}"
echo "lua: ${#files[@]} files parse"
