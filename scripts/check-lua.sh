#!/usr/bin/env bash
# Syntax-checks the mod's Lua scripts with Lua 5.1, the version the game embeds.
# Catches typos that would otherwise only show up in-game as a broken mission.
# Then runs the Dynamite stub test (scripts/test-dynamite-stub.lua).
#
# Requires luac5.1 and lua5.1 (MSYS2: mingw-w64-ucrt-x86_64-lua51). Set LUAC and LUA to use other binaries.

set -euo pipefail

cd "$(dirname "$0")/.."

MSYS2_ROOT="${MSYS2_ROOT:-/c/msys64}"
if [ -d "$MSYS2_ROOT/ucrt64/bin" ]; then
    export PATH="$MSYS2_ROOT/ucrt64/bin:$PATH"
fi

LUAC="${LUAC:-luac5.1}"
LUA="${LUA:-lua5.1}"
for tool in "$LUAC" "$LUA"; do
    command -v "$tool" >/dev/null 2>&1 || { echo "missing tool: $tool" >&2; exit 1; }
done

mapfile -d '' files < <(find moddata -name '*.lua' -print0 | sort -z)
[ "${#files[@]}" -gt 0 ] || { echo "no Lua files found under moddata" >&2; exit 1; }

# -p: parse only, write no output file
"$LUAC" -p "${files[@]}"
echo "lua: ${#files[@]} files parse"

# names followed by "(": calls, not fields such as Dynamite.Disabled
mapfile -t called < <(grep -rhoE 'Dynamite\.[A-Za-z_]+ *\(' moddata --include='*.lua' | sed -E 's/^Dynamite\.([A-Za-z_]+).*/\1/' | sort -u)
"$LUA" scripts/test-dynamite-stub.lua moddata/standalone/Tpp.lua "${called[@]}"
