<!-- Title: Conventional Commits, e.g. "fix(installer): exit the second instance". It becomes the commit on master. -->

## What and why



Closes #

## How it was tested

<!-- Delete what doesn't apply. -->

- [ ] Builds (`./scripts/build-windows.sh` or CI)
- [ ] In game, two players. Game version: ___ · Roles: host / client · Missions: ___
- [ ] Not tested in game yet (the issue keeps the `needs game test` label)

## Checklist

- [ ] `CHANGELOG.md` has a line under `Unreleased` (if players or modders would notice the change)
- [ ] Docs updated (`webui/docs/docs.md`, `docs/`) if behavior or setup changed
- [ ] No game files (executables, archives, extracted vanilla scripts, Ghidra databases)
- [ ] Breaking change to saves, protocol or config is marked with `!` in the title and explained
