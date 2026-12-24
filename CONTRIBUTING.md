Contributing
===

frozeniron continues [dynamite](https://github.com/unknown321/dynamite) by unknown321: two-player co-op for Metal
Gear Solid V: The Phantom Pain. The plan is in [docs/ROADMAP.md](docs/ROADMAP.md). Work is tracked in
[issues](https://github.com/FrozenGuy7/frozeniron/issues), with one
[milestone](https://github.com/FrozenGuy7/frozeniron/milestones) per roadmap phase.

<!-- TOC -->
* [Workflow](#workflow)
* [Commit messages and PR titles](#commit-messages-and-pr-titles)
* [Labels](#labels)
* [Versioning and releases](#versioning-and-releases)
* [Building](#building)
* [Testing](#testing)
* [Reverse engineering rules](#reverse-engineering-rules)
* [Code style](#code-style)
* [License](#license)
<!-- TOC -->

## Workflow

1. Start from an issue. A small fix can go straight to a pull request; say why in its description.
2. Branch from `master` as `<type>/<issue>-<short-name>`, for example `fix/8-port-in-use` or `feat/9-protocol-v2`.
3. Open the pull request early; a draft is fine. Fill in the template and link the issue with `Closes #N`.
4. CI must pass. `master` only accepts pull requests: no direct pushes, no force pushes.
5. Pull requests are squash-merged. The PR title becomes the commit on `master`, so it follows the format below.

## Commit messages and PR titles

[Conventional Commits](https://www.conventionalcommits.org/): `type(scope): summary`, in the imperative, no full stop.

| Type       | Use for                                   |
|------------|-------------------------------------------|
| `feat`     | New behavior players or modders can see   |
| `fix`      | A bug fix                                 |
| `perf`     | Faster or lighter, same behavior          |
| `refactor` | Code change with no behavior change       |
| `test`     | Tests only                                |
| `docs`     | Documentation only                        |
| `build`    | Build scripts, toolchain, dependencies    |
| `ci`       | GitHub Actions                            |
| `chore`    | Anything else (repo housekeeping, release) |

The scope is optional and matches the `area:` labels: `hook`, `re`, `netcode`, `sync`, `lua`, `installer`, `ci`.

A change that breaks saves, the network protocol or the config format gets a `!` after the type, plus a
`BREAKING CHANGE:` line in the body that says what players must do.

```
fix(installer): exit the second instance instead of waiting forever
feat(netcode)!: protocol v2 with reliable and unreliable channels
```

## Labels

| Label                | Meaning                                                      |
|----------------------|--------------------------------------------------------------|
| `bug`, `enhancement` | What kind of issue it is                                     |
| `crash`              | The game crashes or hangs                                    |
| `area: …`            | Which part of the code: hook, re, netcode, sync, lua, installer, ci |
| `priority: …`        | `critical` blocks playing or releasing; `high` belongs in the current milestone; `low` is nice to have |
| `status: blocked`    | Waiting on another issue or something outside the project    |
| `status: needs repro`| Needs steps or logs before anyone can work on it             |
| `needs game test`    | Must pass a two-player session before the issue is closed    |
| `upstream`           | Carried over from the dynamite tracker                       |

## Versioning and releases

[Semantic Versioning](https://semver.org/), with tags `vMAJOR.MINOR.PATCH` on `master`. dynamite's last release
was v0.6.0, and this project continues from there:

- Before 1.0, each roadmap phase that ships is a minor release (Phase 0 is v0.7.0). Fixes in between are patch
  releases. Phase 6 is v1.0.0.
- The network protocol has its own version, separate from the mod's. Bump it on any change to what goes over the
  wire; peers with different protocol versions refuse to connect.
- Version strings come from Git tags (the installer from Go's build stamp, the DLL from
  `hook/GenerateVersion.cmake`), so build from a clone that has the tags (`git fetch --tags`).
- Every pull request with a user-visible change adds a line under `Unreleased` in [CHANGELOG.md](CHANGELOG.md).

Making a release:

1. Open a pull request titled `chore(release): vX.Y.Z` that moves the `Unreleased` entries into a new
   `## [X.Y.Z] - YYYY-MM-DD` section.
2. After it is merged, tag the merge commit: `git tag -a vX.Y.Z -m vX.Y.Z && git push origin vX.Y.Z`.
3. CI builds the tag and creates a **draft** GitHub release with the binaries, `SHA256SUMS` and that changelog
   section.
4. Test the draft's binaries in a two-player session, then publish the release.

## Building

See [docs/BUILD.md](docs/BUILD.md). On Windows the short version is `./scripts/build-windows.sh` from Git Bash or
MSYS2, with MSYS2 UCRT64 (`gcc`, `cmake`, `ninja`) and Go installed.

## Testing

CI builds every pull request, but nothing tests the game automatically. A change that touches gameplay is tested in a
two-player session before merging; if that can't happen yet, the issue gets `needs game test` and stays open.

In the pull request, say which game version you tested on, which roles (host, client or both), which missions, and
what happened. When something goes wrong, collect `<game folder>/dynamite/dynamite.log.txt` from both players.

The game exits at startup when another copy is already running. For testing on one PC, give each copy an instance
id: set `DYNAMITE_INSTANCE` (letters, digits, `-` and `_`, up to 16) in its environment, or put the id on the first
line of `<game folder>/dynamite/instance.txt`. The hook then renames that copy's single-instance mutex, so the second
copy keeps running. Copies in one game folder share `dynamite.log.txt` and `instance.txt`, so give each copy its own
folder. To connect to each other, the copies most likely need different Steam accounts. Without an id, nothing
changes.

## Reverse engineering rules

- Never commit or upload game files: executables, `00.dat` and other archives, extracted vanilla scripts, or Ghidra
  databases. Addresses, hashes, signatures and the mod's own modified scripts are fine.
- New addresses go in the per-version address table with the function's name. Byte patches list the bytes they
  expect to find.
- Ghidra scripts live in `tools/ghidra/`.

## Code style

- C++: `clang-format` with [hook/.clang-format](hook/.clang-format).
- Go: `gofmt`, and `go vet ./...` and `go test ./...` stay clean.
- Lua: the mission scripts are modified copies of the game's own scripts. Keep each change against the original small
  and in one place, and don't reformat lines you didn't change. `scripts/check-lua.sh` must pass (see
  [docs/BUILD.md](docs/BUILD.md#checks)).
- [.editorconfig](.editorconfig) sets line endings and indentation; [.gitattributes](.gitattributes) keeps every file
  LF on every OS.

## License

GPLv3 with the Commons Clause, inherited from dynamite (see [LICENSE](LICENSE)). Contributions are accepted under the
same license. The software can't be sold.
