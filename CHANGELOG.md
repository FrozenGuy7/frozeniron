Changelog
===

All notable changes to this project are listed here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and versions follow
[Semantic Versioning](https://semver.org/).

Versions up to 0.6.0 were released as dynamite by unknown321; see
[dynamite's releases](https://github.com/unknown321/dynamite/releases).

## [Unreleased]

### Added

- Game version 1.0.15.4 (the June 2026 update): the hook detects the game version at startup and uses the matching
  addresses, and shows an error instead of crashing on an unknown version. Port by bimmylarter, checked independently
  with `tools/addressport/crosscheck.py`. Not yet tested in-game.
- The installer accepts the 1.0.15.4 `00.dat`, and replaces a `00.dat.vendor` left over from an older game version.
- Roadmap to 1.0 in `docs/ROADMAP.md`.
- Native Windows build without Docker: `scripts/build-windows.sh`.
- CI build on every push and pull request; tagged builds create a draft GitHub release.
- CI checks the Lua syntax of every mod script (`scripts/check-lua.sh`) and runs the Go tests.
- Ghidra scripts in `tools/ghidra`: name the mod's functions and patch sites in either game version, analyze
  `mgsvtpp.exe` headless without running out of memory, pack an analyzed program to put both versions in one
  project, run Version Tracking from 1.0.15.3 to 1.0.15.4 headless, and check the 1.0.15.4 address table against it.
- Contribution guide, changelog, issue and pull request templates.
- For testing on one PC: with an instance id (`DYNAMITE_INSTANCE` or `dynamite/instance.txt`), a second copy of the
  game keeps running instead of exiting at startup. Without an id nothing changes. From JustSomeSir's fork, with a
  unit test.
- The mission scripts keep working without the DLL: when it is missing or has turned itself off, `Tpp.lua` puts in a
  `Dynamite` table whose functions report "no co-op session", so the game plays as single-player. CI tests the stub
  against every `Dynamite` function the scripts call.

### Changed

- Co-op needs a save that has finished Missions 1 and 2; on a brand-new save the players can't connect. The web UI and
  the docs now say so, and a co-op mission started on such a save shows a reminder in the game's log.

- The hook checks every patch site before it changes anything, and only then installs its hooks and writes the
  patches. Besides the PE timestamp it compares a hash of the exe's PE headers, so a rebuilt or repacked exe with the
  same timestamp counts as unknown.

- Renamed to frozeniron: installer binaries (`frozeniron-windows-amd64.exe`, `frozeniron-linux-amd64`), web UI,
  log banner, and the update check and links, which now point at this repository. The settings folder (`dynamite/`),
  the co-op save files (`DYNAMITE_*`) and the log file keep their names, so existing settings and saves are still
  found.

### Removed

- The in-game donation popup shown every 3 missions, with the mission counter that timed it (`dynamite/missions.txt`
  is no longer written; an existing one can be deleted).
- The installer's Donate page, its menu link and the footer's donation badge. The footer credits dynamite instead.
- The unused `patch` package, an early approach that patched `mgsvtpp.exe` on disk. Its notes on code caves and on
  patches that break the game stay in git history (commit `3b06136`).

### Fixed

- Line endings: every file is checked out with LF on every OS, so Windows builds pack the same Lua scripts as
  Linux builds.
- Installing a second time without restarting the installer failed with `failed to delete from ...s10020_area02.fpkd: `.
  The first install deleted from the built-in list of files to remove and left it empty; the list is no longer
  changed.
- On Linux, when `xdg-open` can't open the web UI (as on a Steam Deck), the installer tries `gio`,
  `sensible-browser`, `x-www-browser` and Steam's own browser, and otherwise says which address to open.
- When Windows reserves the web UI's port (8070 can fall in a range kept for Hyper-V or WinNAT, giving "forbidden by
  its access permissions"), the installer uses a free port for that session and opens it, and says how to free the
  port. The local master server, whose port the DLL has built in, now says why it can't start instead of failing
  quietly.
- A custom master server URL longer than the game's string has room for overwrote the data after it. The web UI now
  refuses URLs over 55 characters, and the hook checks the limit for the running game version.
- The installer found Steam accounts only under `C:\Program Files (x86)\Steam`. It now also looks in the Steam
  directory the game is installed in, where the registry says Steam is, and the usual Linux, Steam Deck and Flatpak
  directories.
- Shared enemy markers sometimes went missing: the hook dropped every packet that arrived after a newer one, and
  markers are sent in bursts over an unreliable channel. It now remembers the last 64 packet numbers, so late packets
  are still used once while duplicates and very old ones are dropped. Late pings, sight markers and emblems are
  applied; other late messages are still dropped so they can't overwrite newer state. A client accepted through the
  blacklist path now starts with fresh receive state, as on the other paths. From illegalcheese84's fork.
- Fixes from a code audit of the netcode and hook. A var sync packet could write past the end of a game variable's
  array; the range is now checked against the local variable. Messages with missing optional fields no longer read a
  null pointer, var handles get all 16 bytes the game writes, and the emblem code no longer frees memory it doesn't
  own. Enemy targeting ran on its own thread and called game functions from there; it now runs from the game's
  player update. From danielnoam's fork.
- Builds from an untagged commit showed a release number they weren't (`v0.6.1` in the installer, `v0.6.0` in the
  DLL log). Both now show `git describe` output such as `v0.6.0-13-gbdb8b38`, and the exact tag for a release.
- The update check compared versions as strings, so `v0.10.0` would have counted as older than `v0.9.0`. It now
  compares version numbers and picks the newest release tag.
- Enemies switched targets back and forth when both players were about as close to soldiers. They now keep their
  target unless the other player is more than 5 m closer. From illegalcheese84's fork, with a unit test.
- The game no longer exits when the hook can't start. A config error, a patch site that doesn't match, a hook that
  can't be installed or a master server URL that's too long now turns co-op off with one message, undoes what was
  already changed, and lets the game run. Before, a failed patch left the patches before it applied.
- Packets from the partner are checked before any handler runs. The flatbuffers verifier alone let through missing
  fields, unknown message types and Quiet payloads shorter than the 176 bytes the handlers copy, which could crash the
  game or read past the packet; it also checked the whole receive buffer instead of the bytes received. Too-small
  packets are rejected too. From JustSomeSir's fork, with host-side unit tests (ASan and UBSan) that CI runs on Linux.
- Blacklist and whitelist entries: a note with `(` or `)` stopped the web UI from opening, and a note with `#` or `;`
  made the ini writer quote the whole list, so the hook skipped the first entry and the first blacklisted player
  could join. Notes are cleaned on save, the hook strips quotes and spaces around entries, Steam profile URLs that
  don't resolve are refused instead of saved as ID 0, and empty rows are skipped. From illegalcheese84's fork, with
  Go tests.
- A second installer instance no longer opens the web UI in the browser. It binds the web UI port before the health
  check starts, so when the port is taken it prints the error and exits instead of polling the first instance.

[Unreleased]: https://github.com/FrozenGuy7/frozeniron/compare/v0.6.0...HEAD
