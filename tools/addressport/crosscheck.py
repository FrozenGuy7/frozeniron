#!/usr/bin/env python3
"""Independent check of a ported address table and patch table.

Compares every function in OLD_TABLE with its counterpart in NEW_TABLE on four signals:

  body     instruction similarity of the two function bodies (normalized objdump disassembly:
           addresses removed, struct offsets and small immediates kept)
  layout   the function's position in the original code layout (itself, or the jmp stub that
           leads to it) must drift like its neighbours' positions do
  calls    number of direct call sites, through the stub too, must match
  refs     number of 8-byte pointers to it in the data sections (vtables) must match

A function passes when refs match and at least two of body (>= 0.90), layout and calls agree.
Calls may differ by 3% on functions with 20 or more callers, since the rebuild inlines a little
differently; the layout carries entries whose body is obfuscated in one of the builds. With --patches it also checks every
ByVersion(old, new) patch site: the expected bytes at both addresses, and the instructions
that follow them.

Uses objdump (MSYS2: mingw-w64-ucrt-x86_64-binutils), not capstone, so it doesn't share code
with the scripts that produced the port. Needs both game executables; never commit them.

usage: crosscheck.py OLD_EXE NEW_EXE OLD_TABLE NEW_TABLE [--patches dynamitePatches.cpp]
"""
import argparse
import difflib
import re
import shutil
import statistics
import struct
import subprocess
import sys
from concurrent.futures import ThreadPoolExecutor

ENTRY = re.compile(r'^\s*\{"([A-Za-z0-9_:]+)",\s*0x([0-9a-fA-F]+)\}')
EXECUTE = 0x20000000
RET = ("ret", "repz ret", "rep ret", "bnd ret")


class Image:
    def __init__(self, path):
        self.path = path
        b = open(path, "rb").read()
        pe = struct.unpack_from("<I", b, 0x3C)[0]
        count = struct.unpack_from("<H", b, pe + 6)[0]
        opt = struct.unpack_from("<H", b, pe + 20)[0]
        base = struct.unpack_from("<Q", b, pe + 48)[0]
        self.sections = []  # (va, data, executable)
        for i in range(count):
            _, _, va, size, raw = struct.unpack_from("<8sIIII", b, pe + 24 + opt + 40 * i)
            flags = struct.unpack_from("<I", b, pe + 24 + opt + 40 * i + 36)[0]
            self.sections.append((base + va, b[raw:raw + size], bool(flags & EXECUTE)))
        code = sorted((va, len(d)) for va, d, x in self.sections if x)
        self.layout_end = code[0][0] + code[0][1]  # end of the first code section: the original layout
        self.calls, self.jmps = {}, {}
        for va, d, x in self.sections:
            if not x:
                continue
            for m in re.finditer(b"[\xe8\xe9]", d):
                i = m.start()
                if i + 5 > len(d):
                    break
                target = va + i + 5 + struct.unpack_from("<i", d, i + 1)[0]
                if d[i] == 0xE8:
                    self.calls[target] = self.calls.get(target, 0) + 1
                else:
                    self.jmps.setdefault(target, []).append(va + i)

    def read(self, va, size):
        for sva, d, _ in self.sections:
            if sva <= va < sva + len(d):
                return d[va - sva:va - sva + size]
        return b""

    def refs(self, va):
        p = struct.pack("<Q", va)
        return sum(d.count(p) for _, d, x in self.sections if not x)

    def layout(self, fn):
        """Position in the original layout: fn, or the single 16-byte aligned stub jumping to it."""
        if fn < self.layout_end:
            return fn
        stubs = [j for j in self.jmps.get(fn, []) if j < self.layout_end and j % 16 == 0]
        return stubs[0] if len(stubs) == 1 else None


def disasm(objdump, exe, va, size):
    r = subprocess.run([objdump, "-d", "--no-show-raw-insn", "-M", "intel", f"--start-address={va:#x}",
                        f"--stop-address={va + size:#x}", exe], capture_output=True, text=True)
    for line in r.stdout.splitlines():
        m = re.match(r"^\s*([0-9a-f]+):\s+(.*)$", line)
        if m:
            s = re.sub(r"<[^>]*>", "", m.group(2).split("#")[0]).strip()
            yield int(m.group(1), 16), re.sub(r"^(rex(\.[WRXB]+)?\s+)+", "", s)


def norm(s):
    return re.sub(r"\s+", " ", re.sub(r"0x[0-9a-f]{5,}", "A", s)).strip()


def body(objdump, exe, va, limit=120, depth=0):
    """Normalized instructions from va to the function's end (a ret, jmp or int3 past every forward branch)."""
    ins, reach = [], va
    for here, s in disasm(objdump, exe, va, 0x600):
        if s.startswith(("(bad)", ".byte")) or re.fullmatch(r"rex(\.[WRXB]+)?", s):
            break
        if s == "int3":
            if here >= reach:
                break
            continue
        t = re.match(r"^j\w+\s+0x([0-9a-f]+)$", s)
        if t and not ins and s.startswith("jmp") and depth < 3:
            return body(objdump, exe, int(t.group(1), 16), limit, depth + 1)  # follow a stub
        if t and not s.startswith("jmp"):
            reach = max(reach, int(t.group(1), 16))
        ins.append(norm(s))
        if len(ins) >= limit or ((s.startswith(RET) or s.startswith("jmp")) and here >= reach):
            break
    return ins


def table(path):
    out = {}
    for line in open(path, encoding="utf-8"):
        m = ENTRY.match(line)
        if m:
            out.setdefault(m.group(1), int(m.group(2), 16))
    return out


def check_functions(args, old, new):
    ot, nt = table(args.old_table), table(args.new_table)
    names = sorted(set(ot) & set(nt))
    missing = sorted(set(ot) - set(nt))
    print(f"functions: {len(ot)} old, {len(nt)} new, {len(names)} in both; not ported: {', '.join(missing) or '-'}")

    def one(name):
        a, b = body(args.objdump, args.old_exe, ot[name]), body(args.objdump, args.new_exe, nt[name])
        return name, difflib.SequenceMatcher(None, a, b, autojunk=False).ratio()

    with ThreadPoolExecutor(12) as ex:
        sim = dict(ex.map(one, names))

    rows = []
    for name in names:
        oa, na = ot[name], nt[name]
        ol, nl = old.layout(oa), new.layout(na)
        stub_o = [ol] if ol not in (None, oa) else []
        stub_n = [nl] if nl not in (None, na) else []
        calls = (sum(old.calls.get(x, 0) for x in [oa] + stub_o), sum(new.calls.get(x, 0) for x in [na] + stub_n))
        refs = (sum(old.refs(x) for x in [oa] + stub_o), sum(new.refs(x) for x in [na] + stub_n))
        delta = ol - nl if ol is not None and nl is not None else None
        rows.append([name, oa, na, nl or na, delta, sim[name], calls, refs])

    rows.sort(key=lambda r: r[3])
    failed = 0
    for i, r in enumerate(rows):
        name, oa, na, _, delta, s, calls, refs = r
        near = [x[4] for x in rows[max(0, i - 4):i] + rows[i + 1:i + 5] if x[4] is not None]
        aligned = delta is not None and len(near) >= 2 and abs(delta - statistics.median(near)) <= 0x1000
        # rebuilt code inlines a little differently: allow 3% on functions with many callers
        calls_ok = calls[0] == calls[1] or (min(calls) >= 20 and abs(calls[0] - calls[1]) <= 0.03 * max(calls))
        ok = refs[0] == refs[1] and (s >= 0.9) + aligned + calls_ok >= 2
        failed += not ok
        if not ok or s < 0.9 or not calls_ok or args.verbose:
            print(f"  {'ok   ' if ok else 'CHECK'} {name}: {oa:#x} -> {na:#x} body {s:.2f}"
                  f" layout {'aligned' if aligned else 'off'} calls {calls[0]}/{calls[1]} refs {refs[0]}/{refs[1]}")
    identical = sum(r[5] == 1 for r in rows)
    similar = sum(r[5] >= 0.9 for r in rows)
    print(f"functions: {len(rows) - failed} pass ({identical} identical bodies, {similar} at >= 0.90), {failed} to check")
    return failed


def check_patches(args, old, new):
    src = open(args.patches, encoding="utf-8").read()
    failed = 0
    sites = [c for c in src.split("ByVersion(")[1:] if re.match(r"0x[0-9a-fA-F]+,", c)]
    for chunk in sites:
        m = re.match(r"(0x[0-9a-fA-F]+),\s*(0x[0-9a-fA-F]+)\)(.*)", chunk, re.S)
        if m is None:
            continue
        oa, na, rest = int(m.group(1), 16), int(m.group(2), 16), m.group(3)
        rest = re.split(r"\n\s*\},?\s*\n\s*\{", rest, maxsplit=1)[0]
        d = re.search(r'\.description\s*=\s*"([^"]*)', rest)
        e = re.search(r"\.expected\s*=\s*(.*?)\.patch", rest, re.S)
        is_url = e is None or "{" not in e.group(1)
        if is_url:  # the master server URL: its expected bytes are a variable built above
            e_old = e_new = list(b"https://mgstpp-game.konamionline.com/tppstm/gate\0")
        else:
            text = re.sub(r"//[^\n]*", "", e.group(1))
            vectors = [[int(x, 16) for x in re.findall(r"0x([0-9a-fA-F]+)", v)] for v in re.findall(r"\{([^}]*)\}", text)]
            # "v == V1_0_15_4 ? {new} : {old}", or one vector for both
            e_new, e_old = (vectors[0], vectors[1]) if len(vectors) == 2 else (vectors[0], vectors[0])
        bytes_ok = list(old.read(oa, len(e_old))) == e_old and list(new.read(na, len(e_new))) == e_new
        ctx_o = [norm(s) for _, s in disasm(args.objdump, args.old_exe, oa, 48)][:6]
        ctx_n = [norm(s) for _, s in disasm(args.objdump, args.new_exe, na, 48)][:6]
        n = next((i for i, s in enumerate(ctx_o) if s.startswith(RET)), len(ctx_o))  # stop at the function's end
        ctx_ok = is_url or ctx_o[:n + 1] == ctx_n[:n + 1]
        failed += not (bytes_ok and ctx_ok)
        if not (bytes_ok and ctx_ok) or args.verbose:
            print(f"  {'ok   ' if bytes_ok and ctx_ok else 'CHECK'} {oa:#x} -> {na:#x} bytes {'ok' if bytes_ok else 'DIFFER'}"
                  f" context {'ok' if ctx_ok else 'DIFFERS'}: {(d.group(1) if d else '?')[:70]}")
    print(f"patches: {len(sites) - failed} of {len(sites)} sites pass")
    return failed


def main():
    p = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    p.add_argument("old_exe")
    p.add_argument("new_exe")
    p.add_argument("old_table")
    p.add_argument("new_table")
    p.add_argument("--patches", help="dynamitePatches.cpp with ByVersion(old, new) addresses")
    p.add_argument("--objdump", default=shutil.which("objdump") or r"C:\msys64\ucrt64\bin\objdump.exe")
    p.add_argument("-v", "--verbose", action="store_true", help="print every entry, not only the doubtful ones")
    args = p.parse_args()

    old, new = Image(args.old_exe), Image(args.new_exe)
    failed = check_functions(args, old, new)
    if args.patches:
        failed += check_patches(args, old, new)
    sys.exit(1 if failed else 0)


if __name__ == "__main__":
    main()
