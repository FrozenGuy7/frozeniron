Changelog
===

All notable changes to this project are listed here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and versions follow
[Semantic Versioning](https://semver.org/).

Versions up to 0.6.0 were released as dynamite by unknown321; see
[dynamite's releases](https://github.com/unknown321/dynamite/releases).

## [Unreleased]

### Added

- Roadmap to 1.0 in `docs/ROADMAP.md`.
- Native Windows build without Docker: `scripts/build-windows.sh`.
- CI build on every push and pull request; tagged builds create a draft GitHub release.
- Contribution guide, changelog, issue and pull request templates.

### Changed

- Renamed to frozeniron: installer binaries (`frozeniron-windows-amd64.exe`, `frozeniron-linux-amd64`), web UI,
  log banner, and the update check and links, which now point at this repository. The settings folder (`dynamite/`),
  the co-op save files (`DYNAMITE_*`) and the log file keep their names, so existing settings and saves are still
  found.

### Removed

- The in-game donation popup shown every 3 missions, with the mission counter that timed it (`dynamite/missions.txt`
  is no longer written; an existing one can be deleted).
- The installer's Donate page, its menu link and the footer's donation badge. The footer credits dynamite instead.

### Fixed

- Line endings: every file is checked out with LF on every OS, so Windows builds pack the same Lua scripts as
  Linux builds.
- A second installer instance no longer opens the web UI in the browser. It binds the web UI port before the health
  check starts, so when the port is taken it prints the error and exits instead of polling the first instance.

[Unreleased]: https://github.com/FrozenGuy7/frozeniron/compare/v0.6.0...HEAD
