# Contributing

Thanks for considering a contribution to `dcping`!

## Development setup

- Go 1.26 or newer (`go.mod` directive).
- No cgo is required; all builds use `CGO_ENABLED=0`.

```bash
git clone https://github.com/DCNF/dcping.git
cd dcping
go test ./...
go test -race ./...
go vet ./...
```

The default test suite is fully offline: it uses table-driven unit tests, golden XML output and fake ADC hubs listening on loopback. Network tests against public hubs are gated behind a build tag:

```bash
go test -tags integration ./...
```

## Repository layout

This repository mirrors the pinger-related layout of `direct-connect/go-dcpp` on purpose (to keep upstream patches easy to cherry-pick):

- `ping.go`, `probe.go`: `package dc`, public API (`Ping`, `Probe`, `HubInfo`).
- `adc/`, `nmdc/`: pinger-side protocol clients (the protocol types themselves come from `github.com/direct-connect/go-dc`).
- `hublist/`: `Hub` XML model, `XMLListWriter` (`--out=xml*`) and `DecodeBZip2` (`addrs`).
- `version/`: build version, injected with `-ldflags -X`.
- `cmd/dcping/`: CLI, status classification and exit-code contract.

`package dc` is the module root package and is considered public API: `HubInfo`'s JSON schema, flag names and the XML/`xml-line` schemas must remain backward compatible.

## Upstream sync

`dcping` is an extraction (copy-fork) of the pinger part of [`direct-connect/go-dcpp`](https://github.com/direct-connect/go-dcpp). Fixes made upstream to these paths are not merged automatically; a scheduled workflow (`.github/workflows/upstream-watch.yml`) tracks changes and maintains an "Upstream pinger sync" issue.

To port an upstream change:

```bash
git remote add upstream https://github.com/direct-connect/go-dcpp.git
git fetch upstream
git log upstream/master -- ping.go probe.go adc nmdc hublist cmd/dcping version
git cherry-pick <sha>
# adapt imports if needed:
#   github.com/direct-connect/go-dcpp/... -> github.com/DCNF/dcping/...
```

Relevant paths: `ping.go`, `probe.go`, `adc/`, `nmdc/`, `hublist/`, `version/`, `cmd/dcping/`.
The upstream protocol library is [`direct-connect/go-dc`](https://github.com/direct-connect/go-dc); bump it with `go get github.com/direct-connect/go-dc@vX.Y.Z && go mod tidy`.

## Changing the CLI or output schema

Any change to flags, JSON fields, XML attributes or exit codes requires:

1. an update to the README contract tables,
2. a test in `cmd/dcping/` (status/golden/e2e) proving backward compatibility,
3. a note in the PR explaining the effect on Hublist consumers.

## Releases

Maintainers release by pushing a signed/annotated `vX.Y.Z` tag (optional `-rcN` suffix). The release workflow builds six static archives, publishes `checksums.txt`, attestations and a GitHub release. Never reuse or move a published tag.

## License

By contributing, you agree your changes are licensed under the BSD 3-Clause license (see `LICENSE`).
