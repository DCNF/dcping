# dcping

A command line Direct Connect hub pinger for the NMDC and ADC protocols, published as static binaries for Linux, Windows and macOS.

`dcping` was extracted from the pinger subsystem of [`direct-connect/go-dcpp`](https://github.com/direct-connect/go-dcpp) so it can be maintained, modernized and released independently. See [`NOTICE`](NOTICE) and [`docs/adr/0001-extraction.md`](docs/adr/0001-extraction.md).

## Features

- `probe`: detect the protocol of a hub (`dchub://`, `adc://`, `adcs://`, `nmdcs://`).
- `ping`: fetch hub stats (name, description, encoding, software, users, share, key prints, failover) as JSON, XML or `xml-line`.
- `addrs`: list hub addresses from a `.xml.bz2` hub list.
- `version`: print version, commit, build date and Go runtime.
- Hublist-compatible `--out=xml-line` output (see [Exit codes](#exit-codes)).
- Statically linked cross-platform binaries (`CGO_ENABLED=0`): linux/windows/darwin × amd64/arm64.

## Installation

### Prebuilt binaries (recommended)

Download the archive for your platform from the [latest release](https://github.com/DCNF/dcping/releases/latest), then verify it:

```bash
# Linux/macOS example
sha256sum -c checksums.txt
tar -xzf dcping_<version>_<os>_<arch>.tar.gz
./dcping version

# Optional: verify build provenance
gh attestation verify dcping_<version>_<os>_<arch>.tar.gz --repo DCNF/dcping
```

### `go install`

```bash
go install github.com/DCNF/dcping/cmd/dcping@latest
```

Requires Go 1.26 or newer.

### From source

```bash
git clone https://github.com/DCNF/dcping.git
cd dcping
go build ./cmd/dcping
```

## Usage

```bash
# Detect the protocol and canonical address
$ dcping probe example.org
dchub://example.org:411

# Ping a hub (JSON by default)
$ dcping ping adcs://example.org:411
{"name":"Example Hub","desc":"Hub description","addr":["adcs://example.org:411"],"encoding":"utf-8","soft":{"name":"test-hub","vers":"1.0","ext":["BASE","TIGR","PING"]},"users":123,"files":2356,"share":115350897664}

# Hublist-style XML line
$ dcping ping --out=xml-line adcs://example.org:411
<Hub Name="Example Hub" Address="adcs://example.org:411" Encoding="UTF-8" Users="123" Shared="115350897664" Software="test-hub" Status="Online"></Hub>

# Ping multiple addresses in parallel
$ dcping ping --out=xml-line -n 8 --timeout=10s adc://a.example:411 adc://b.example:411
```

Run `dcping <command> --help` for the full flag list. The flags and output schemas are kept compatible with the original `dcping` from go-dcpp.

### Timeouts

`--timeout` (`-t`) is applied per address to the whole ping operation (dial, optional TLS handshake, protocol exchange and reads) through a context deadline. Defaults: `5s` for `ping`, `3s` for `probe`. `--encoding` (`-e`) sets the NMDC fallback encoding (for example `cp1251`); encoding is otherwise negotiated from the hub `HubINFO`.

### Client identity

In NMDC, the pinger advertises itself in `$MyINFO` as `dcping <version>`. ADC pings announce the standard base features and no personal data.

## Exit codes

`dcping ping` uses three exit codes (see [`cmd/dcping/main.go`](cmd/dcping/main.go) and [`cmd/dcping/status.go`](cmd/dcping/status.go)):

| Code | Meaning |
| ---- | ------- |
| `0` | Every requested address answered `Status=Online`. |
| `2` | At least one address returned a protocol-level error from the hub (`Status=Error` with a non-zero `ErrCode`, e.g. `226` registered users only, `230` banned), and no address failed at the transport/protocol level. |
| `1` | At least one address is `Offline` (DNS, TCP, TLS handshake, timeout, EOF before an application answer) or failed with a protocol error without an `ErrCode`; also invalid usage and output write errors. |

Precedence with multiple addresses: `1 > 2 > 0`.

This is compatible with Hublist's dcping adapter: it parses the XML line whenever dcping wrote one (independently of the exit code) and drops hubs answering `Status=Error` + `ErrCode=226`. Older Hublist versions that treat any non-zero exit code as `Offline` keep working: a `2` is treated as offline, exactly as before this change, while offline/transport failures still exit `1`.

## Known limitations

- Localized NMDC ban messages (for example Russian range-ban notices, upstream issue #118) are not always recognized as bans; they surface as a generic connection error.
- An `nmdcs://` or `adcs://` address whose hub does not actually speak TLS is reported as a protocol error, not `Offline` (upstream issue #121).
- Certificate expiry is not checked (`InsecureSkipVerify` is used), see upstream issue #104.
- `XML` output does not expose a dedicated `Redirect` field; redirects are represented through `Address`/`Failover` (upstream issue #93).

## Development

```bash
go test ./...          # offline unit + end-to-end tests (fake hubs on loopback)
go test -race ./...
go test -tags integration ./...   # network tests against public hubs
go vet ./...
```

See [`CONTRIBUTING.md`](CONTRIBUTING.md) for the upstream sync procedure and release process.

## License

BSD 3-Clause. See [`LICENSE`](LICENSE) and [`NOTICE`](NOTICE). Original code Copyright (c) 2019, Direct Connect.
