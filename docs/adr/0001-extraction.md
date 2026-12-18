# ADR 0001 — Extract `dcping` into a standalone module

- Status: accepted
- Date: 2026-12

## Context

`dcping` lived in [`direct-connect/go-dcpp`](https://github.com/direct-connect/go-dcpp) as `cmd/dcping`. The upstream repository is largely dormant (last release v0.26.0 in 2020, sporadic commits since), its `go.mod` pulled a large hub-only dependency graph, and it had no release binaries. The `hublist.py` project depends on `dcping` for hub verification, so its long-term health matters.

A fork (`Kcchouette/go-dcpp`) with a `modernize-go-1.25` branch already existed, but the module path remained `github.com/direct-connect/go-dcpp`, which prevents `go install` from the fork and mixes hub and pinger lifecycles.

## Decision

Extract the pinger subsystem into this standalone module, `github.com/DCNF/dcping`, copying the minimal file set and keeping the upstream directory layout unchanged:

- `cmd/dcping/`, `ping.go`, `probe.go`, `adc/`, `nmdc/`, `hublist/`, `version/`
- dependencies limited to `github.com/direct-connect/go-dc`, `github.com/spf13/cobra` and `golang.org/x/text`
- the fork `Kcchouette/go-dcpp` is kept untouched for upstream pull requests (module path unchanged), but is no longer a dependency of `dcping`

## Alternatives considered

1. **Keep `dcping` inside the go-dcpp fork.** Keeps the ~40-module hub dependency graph, requires import rewrites for `go install`, and ties the pinger release cadence to the hub.
2. **Dedicated repo depending on the fork via `replace`.** `go install pkg@version` ignores `replace` directives of the target module, so distribution stays broken; and it still depends on fork state.
3. **Rewrite the pinger from scratch.** The NMDC/ADC handshakes are subtle; forking ~1.7k lines of BSD-3 code with attribution is cheaper and safer.

## Consequences

- Positive: 3 direct dependencies, `go install` works, semantic versioning and static binaries are straightforward, `govulncheck` covers a tiny surface, CI can run entirely on loopback fake hubs.
- Negative: upstream fixes to the copied files must be ported manually. Mitigations: layout kept identical (cherry-picks apply with only import-line conflicts), a scheduled `upstream-watch` workflow opens/updates a tracking issue, and `CONTRIBUTING.md` documents the porting procedure.
- The upstream code is BSD 3-Clause with no per-file headers; `LICENSE` is copied and `NOTICE` records the origin, base commit and non-endorsement.

## Upstream scenarios

- **Upstream stays dormant**: this repository is the reference implementation for `dcping`; protocol fixes land here and may be offered upstream as PRs when relevant.
- **Upstream revives or merges pinger fixes**: port them with the cherry-pick procedure. If upstream ever ships a maintained `dcping` module, this repository can be archived and consumers pointed back.

## Public API policy

The module root package stays `package dc` (`Ping`, `Probe`, `HubInfo`, ...). `HubInfo` JSON fields, CLI flags, XML/`xml-line` attributes and exit codes are treated as a stable contract for versions within the same major line; breaking changes require a major version bump and a Hublist compatibility note.
