Roadmap: dynamite 1.0
====

Plan for taking dynamite from upstream v0.6.0 (unmaintained) to a finished co-op mod with host-authoritative world
synchronization. Written 2026-12-23 against upstream commit `a701147`.

Tasks are tracked as [issues](https://github.com/FrozenGuy7/frozeniron/issues), with one
[milestone](https://github.com/FrozenGuy7/frozeniron/milestones) per phase. Issue numbers written as `#NNN` in this
file refer to [dynamite's tracker](https://github.com/unknown321/dynamite/issues), not this repository's.

<!-- TOC -->
* [Where things stand](#where-things-stand)
* [How the mod works today](#how-the-mod-works-today)
* [Principles](#principles)
* [Phase 0: revive on the current game build](#phase-0-revive-on-the-current-game-build)
* [Phase 1: netcode foundation](#phase-1-netcode-foundation)
* [Phase 2: world state replication](#phase-2-world-state-replication)
* [Phase 3: mission coverage](#phase-3-mission-coverage)
* [Phase 4: free roam and side ops](#phase-4-free-roam-and-side-ops)
* [Phase 5: player experience](#phase-5-player-experience)
* [Phase 6: release 1.0](#phase-6-release-10)
* [Stretch goals](#stretch-goals)
* [Prerequisites](#prerequisites)
* [Risks](#risks)
<!-- TOC -->

## Where things stand

- **Upstream:** last release v0.6.0 (2025-10-31). The README now says the project is no longer maintained (issue #126).
- **License:** GPLv3 with the Commons Clause. A fork can modify and redistribute, but must keep the license and
  Commons Clause notice, publish its source, and must not sell the mod or paid services built on it. Keep credit to
  unknown321.
- **Broken on the live game.** Steam pushed `mgsvtpp.exe` 1.0.15.4 and a new `master/0/00.dat` on 2026-06-09.
  Two things break:
  - The hook hardcodes 202 function addresses, plus 130 commented-out ones
    (`hook/src/mgsvtpp_addresses_1_0_15_3_en.h`), 25 byte patches
    (`hook/src/dynamitePatches.cpp`) and the master server URL string address, all for 1.0.15.3.
  - The installer accepts exactly one `00.dat` MD5 (`2779dcc7...`), so fresh installs fail with
    "00.dat is not valid" (#136, #137, #138, #140, #141). The only workaround today is downgrading through a Steam depot.
- **Builds:** the Docker build and a native Windows build both work (`scripts/build-windows.sh`, MSYS2 UCRT64
  GCC 16 + CMake + Ninja, Go ≥ 1.24.5). CI is in `.github/workflows/build.yml`.

## How the mod works today

| Part        | What it does                                                                                                                                                                                                                                                                                                                          |
|-------------|---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| Installer   | Go, single binary. Backs up `00.dat`, unpacks it, swaps in modified Lua, repacks; copies saves to `DYNAMITE_*`; writes `dinput8.dll`; runs a local [fuse](https://github.com/unknown321/fuse) master server; web UI for config.                                                                                                       |
| Hook        | C++ `dinput8.dll` proxy, MinHook. Starts a FOB (online invasion) session inside story missions: host is "offense", client is "defense". 45 hooks plus 25 byte patches remove FOB-only checks. Enemies target the nearest player (background thread, every 500 ms). Exposes `Dynamite.*` to Lua.                       |
| Lua         | Modified system scripts (`moddata/standalone`) and 35 mission sequence scripts call `Dynamite.*` for session start/stop, markers and enemy targeting.                                                                                                                                                                                |
| Game sync   | The game's own FOB netcode syncs players, soldier AI commands (host drives, client follows), damage and some vars.                                                                                                                                                                                                                  |
| Side channel| `DynamiteSyncImpl`: flatbuffers messages with a `DYNAMITE` header sent over the game's Steam UDP socket. Carries user markers, enemy marks, emblems, svar requests (soldier fova/random seeds) and Boss Quiet AI/damage.                                                                                                             |

Known weak spots in the side channel, which every sync feature below depends on:

- No reliability: one unacknowledged UDP datagram per message, and anything that arrives out of order is dropped.
- 1 KB message cap with no fragmentation, so large svar arrays (per-soldier tables) cannot be sent.
- Handlers run on the network receive thread and call game functions directly. The nearest-player thread also
  calls game functions off the main thread. Both are likely sources of random crashes (for example #62).
- Shared state (`syncStatus`, `incomingBossQuietDamage`) is read and written from several threads without locking.
- No handshake: mod version, game build and mission are never compared between peers.
- Two players are hardcoded (member index 0/1).

## Principles

1. **Host-authoritative.** The host owns world state. Clients send requests (damage, interactions, pickups); the host
   resolves them and broadcasts the result.
2. **Reuse the game's sync where it exists.** FOB netcode already handles players and soldier AI. Add side-channel
   sync only where the game has none.
3. **Survive game updates.** Every address and patch carries a byte signature, so the next Konami patch costs hours
   instead of weeks.
4. **Small, readable Lua diffs** against vanilla scripts (upstream rule; keeps rebases cheap).
5. **Every phase ends with a two-player test pass** on real hardware, with logs from both sides.

## Phase 0: revive on the current game build

Goal: v0.7.0, matching v0.6.0 features on 1.0.15.4.

| #   | Task                                                                                                                                                                                                                                                                                                   |
|-----|--------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| 0.1 | Fork on GitHub, push, enable CI, set up issue labels and milestones (one per phase). Move still-relevant upstream issues across. Delete dead code (`patch/`, which nothing imports anymore).                                                                                                             |
| 0.2 | Collect binaries: 1.0.15.3 (depot 287701, manifest `2518831260221836800`) and 1.0.15.4 (current Steam), each with `mgsvtpp.exe` and `master/0/00.dat`. Import both exes into one Ghidra project.                                                                                                    |
| 0.3 | Port addresses: run Ghidra Version Tracking from 1.0.15.3 to 1.0.15.4. Produce `mgsvtpp_addresses_1_0_15_4_en.h`. Re-check every patch's `expected` bytes and the master server URL string location.                                                                                              |
| 0.4 | Version guard: at startup, identify the exe (PE timestamp + hash). If it is unknown, show "unsupported game version, dynamite disabled" and install no hooks, instead of crashing or exiting.                                                                                                       |
| 0.5 | Signature scanning: generate an AOB signature for every function and patch site (Ghidra script), resolve them at startup, cache results keyed by exe hash. Keep the static tables as a fallback.                                                                                                     |
| 0.6 | Rebase Lua: extract vanilla Lua from both `00.dat` versions, diff vanilla against vanilla, then three-way merge the mod changes. The installer gets a table of known `00.dat` checksums, each mapped to its script set.                                                                               |
| 0.7 | Installer bugs: second instance not exiting (#102), repeated reinstall (#76), Steam account detection (#92), brand-new save warning (#108), browser not opening (#127), port in use (#133). Point the update check at the fork's releases.                                                          |

Done when: Mission 5 can be played start to finish as host and as client on 1.0.15.4, and the installer works on a
freshly verified game.

## Phase 1: netcode foundation

Everything in Phase 2 runs on this layer, so it comes first.

| #   | Task                                                                                                                                                                                                                                                   |
|-----|--------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| 1.1 | Protocol v2 header: protocol version, channel, sequence, ack bitfield. Two channels: **reliable-ordered** (events, RPCs, initial snapshot; resend on timeout) and **unreliable-sequenced** (state snapshots; newest wins). Fragment and reassemble anything over one datagram.                  |
| 1.2 | Handshake on connect: mod version, game build, mission code, difficulty flags. On mismatch, refuse with a readable in-game message.                                                                                                                                                            |
| 1.3 | Threading: the receive hook only enqueues. All handlers, and the nearest-player logic, run on the game thread from one per-frame hook. Sends are batched and flushed once per frame.                                                                                                         |
| 1.4 | Peer model: N peers keyed by session member index, not hardcoded 0/1 (prepares for more than 2 players).                                                                                                                                                                                       |
| 1.5 | Script var sync v2: chunked arrays (the schema already has `array_start`), a full svar/gvar snapshot when a player joins, then dirty tracking through the `SetVarValue` hook for continuous updates. Replaces the polling `WaitForSync` thread.                                                |
| 1.6 | Diagnostics: in-game net stats (RTT, loss, bytes/s), packet capture to file, a desync detector (periodic hash of key state compared between peers, logged on mismatch).                                                                                                                      |
| 1.7 | Tests: game-independent C++ unit tests for the codec, reliability, fragmentation and reordering, plus a loss/latency simulator. Run them in CI.                                                                                                                                              |

Done when: a 2-hour session with 20% simulated packet loss shows no marker or svar desync and no new crashes.

## Phase 2: world state replication

Framework first: a replicated entity registry keyed by GameObject ID (type ranges via `GetTypeRange`), per-type
serializers, a priority/bandwidth scheduler (near players and recently changed first), client-side interpolation
and correction, and client-to-host request RPCs.

Then each system, in order of gameplay impact. Issue numbers are upstream's.

| #    | System           | Scope                                                                                                                                                                                                                       |
|------|------------------|-----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| 2.1  | Soldiers         | Position/rotation correction (#112), appearance/fova (#113), life state (sleep/faint/dead), being carried, CP alert phase and radio, revenge loadouts (#36), commanders stuck at spawn (#40), stun arm (#99).               |
| 2.2  | Players          | Avatar visible in non-FOB maps (#109, #59), carry animation (#29), hiding in toilets/dumpsters (#31), walker gear (#116, #130, #21), weapon pickup (#87), loadout drops (#45), intel scan warp (#54), delivery points (#63), fultoning a partner fails the mission. |
| 2.3  | Mission state    | Main and secondary objectives (#117, #115, #118), outpost captured (#98), prisoners and kids (#95), Code Talker (#15), interrogations (#25, #83), checkpoint restart (infinite loading).                                    |
| 2.4  | Vehicles         | A second vehicle instance per player (same root cause as the player rendering fix), driver and passenger seats, position authority (#35, #47, #42, #19, #128), enemy convoys.                                               |
| 2.5  | Gimmicks         | Call the game's existing (unused) gimmick sync. Lights and generators (#79), container fulton (#94), destructibles, doors.                                                                                                  |
| 2.6  | Environment      | Weather and time of day (#69), artillery and support strikes, sandstorms.                                                                                                                                                  |
| 2.7  | Animals          | Positions and states; harden the existing crash workaround.                                                                                                                                                                 |
| 2.8  | Bosses           | Finish Quiet (#122). Skulls (#55, #41), Sahelanthropus, the Man on Fire.                                                                                                                       |
| 2.9  | Buddies, support | D-Horse position, D-Dog (#90), Quiet, D-Walker visible to the partner (#43); support helicopter and supply drops visible.                                                                                               |

Done, per system: the desync detector stays clean for that system across the test missions listed for it.

## Phase 3: mission coverage

- A mission matrix (prologue plus 50 missions) with a short scripted test per mission: start, key beats, finish,
  both roles.
- Enable the "?" missions: 16, 28, 29, 30, 31, 35, 41, 45.
- Enable the variant missions (Extreme, Subsistence, Total Stealth: 33, 34, 36, 37, 39, 40, 42, 44, 47, 48, 49, 50).
  They reuse the base mission scripts, so this is mostly flags and failure conditions.
- Evaluate the heavily scripted ones (Prologue, 2, 22, 46). They may stay single-player.
- Fix the per-mission crashes from the tracker (#16, #78, #103, #124, #3).

Done when: every enabled mission can be finished by both players, with no known crash.

## Phase 4: free roam and side ops

Free roam in Afghanistan and Africa (#58), then side ops. Mother Base co-op is a stretch goal.

## Phase 5: player experience

- Join through a Steam invite or the friends list (#123) instead of the Master+Up key sequence and manual SteamID.
- Automatic reconnect after a drop; a clear session status in game.
- Partner HUD: an off-screen indicator for the partner marker.
- Crash reporter: a minidump plus logs from both sides, zipped for an issue report.
- Decide what to do with the donation popup (it points to upstream's Boosty).

## Phase 6: release 1.0

- User docs, mission list and compatibility notes updated.
- Linux and Steam Deck (Proton) validation.
- A release checklist, a changelog, and GitHub releases built by CI.

## Stretch goals

- More than 2 players (FOX sessions support up to 16; upstream's first attempt failed to start; its code is on the
  `three` branch, commit b671856).
- Compatibility with other mods: document conflicts, maybe a load-order story with Infinite Heaven.

## Prerequisites

- MGSV:TPP (Steam, non-JP) installed on the development PC, plus the 1.0.15.3 depot for porting.
- A second PC and a second Steam account that owns the game (or a regular test partner). Co-op cannot be tested
  with a single copy.
- Ghidra 12.2 with JDK 25 (Ghidra 12 no longer runs on JDK 21). The community debug build that upstream used for
  function names helps a lot; ask in Modders' Heaven Discord.
- Toolchain: MSYS2 UCRT64 (`gcc`, `cmake`, `ninja`), Go ≥ 1.24.5, git.

## Risks

- **Open-ended reverse engineering.** Some features (vehicle instances, >2 players) may turn out to be infeasible.
  Each Phase 2 system gets a time box and an explicit "ship without it" fallback.
- **More game updates.** Mitigated by signature scanning (0.5) and the version guard (0.4).
- **Online bans.** Co-op results go only to the bundled local fuse server, never to Konami's.
  Keep the existing patches that suppress result uploads.
- **Bandwidth over Steam relay.** The scheduler must hold a byte budget. Measure before adding systems.
- **Lua rebases per game version.** Small diffs and the three-way merge flow (0.6) keep this mechanical.
