# jaws

> Inspect, decode and verify JWTs from your terminal. Offline by default.

[![CI](https://github.com/MarcosVOS/jaws/actions/workflows/ci.yml/badge.svg)](https://github.com/MarcosVOS/jaws/actions)
[![Go Reference](https://pkg.go.dev/badge/github.com/MarcosVOS/jaws.svg)](https://pkg.go.dev/github.com/MarcosVOS/jaws)
[![Go Report Card](https://goreportcard.com/badge/github.com/MarcosVOS/jaws)](https://goreportcard.com/report/github.com/MarcosVOS/jaws)
[![Release](https://img.shields.io/github/v/release/MarcosVOS/jaws)](https://github.com/MarcosVOS/jaws/releases)

<!-- Demo GIF goes here, above the fold. Record with vhs (charmbracelet/vhs)
     so the tape file is committed and the GIF is reproducible. -->

![demo](docs/demo.gif)

**Status:** alpha (`v0.x`) — the command surface may still change.

---

## Why

Debugging a JWT usually means pasting it into a web page. That token is often a
real credential for a real corporate identity provider, and pasting it sends it
to a third party you did not audit. Even when the site promises client-side
decoding, you are trusting JavaScript you cannot see, served over a connection
you do not control, on a machine that may have extensions installed.

`jaws` does the same job locally. It never opens a socket unless you explicitly
pass a flag that requires one.

## Install

```sh
go install github.com/MarcosVOS/jaws/cmd/jaws@latest
```

Or download a binary from [Releases](https://github.com/MarcosVOS/jaws/releases).

<!-- Add Homebrew tap once v1.0.0 ships. -->

## Usage

```sh
# Decode header and payload, no verification
jaws decode <token>

# Human-readable view: claims explained, relative expiry, colour
jaws inspect <token>

# Verify the signature against a local key
jaws verify <token> --key public.pem

# Exit non-zero if expired — useful in scripts and CI
jaws exp <token> && echo "still valid"

# Reads stdin when no token argument is given
cat token.txt | jaws inspect
```

<!-- Paste real terminal output here for at least `inspect`. Showing the
     output is worth more than describing it. -->

### Output formats

Output is human-formatted when stdout is a TTY and machine-readable when it is
piped. Override with `--format`:

| Format        | Flag             |
| ------------- | ---------------- |
| Auto-detected | _(default)_      |
| JSON          | `--format json`  |
| YAML          | `--format yaml`  |
| Table         | `--format table` |

### Exit codes

| Code | Meaning                                                       |
| ---- | ------------------------------------------------------------- |
| `0`  | Success — token parsed, and valid if validation was requested |
| `1`  | Token invalid, expired, or signature verification failed      |
| `2`  | Usage error — bad flags, unreadable key, malformed input      |

Distinguishing `1` from `2` lets scripts tell "the token is bad" apart from
"you called me wrong".

## Security model

What `jaws` does:

- Parses and renders tokens entirely in-process.
- Makes **no network calls** unless `--jwks-url` is passed.
- Never writes tokens to disk, temp files, or logs.
- Reports `alg: none` and other suspicious headers loudly instead of silently
  accepting them.

What `jaws` does not do:

- It does not generate or sign tokens. Minting credentials from a debugging
  tool is a footgun; that belongs in a separate, deliberate tool.
- It does not manage or store keys.
- Decoding is not verification. `decode` and `inspect` tell you what a token
  _claims_; only `verify` tells you whether to believe it.

The no-network guarantee is enforced by a test that fails if `net/http` appears
in the import graph of the decoding package.

## Design decisions

Architecture Decision Records live in [`docs/adr/`](docs/adr/):

| ADR                                             | Decision                              |
| ----------------------------------------------- | ------------------------------------- |
| [0001](docs/adr/0001-offline-by-default.md)     | Offline by default; network is opt-in |
| [0002](docs/adr/0002-hand-written-decoder.md)   | Hand-written decoder, library crypto  |
| [0003](docs/adr/0003-exit-code-contract.md)     | Exit code contract                    |
| [0004](docs/adr/0004-stdlib-flag-over-cobra.md) | stdlib `flag` over a CLI framework    |

The decoder is hand-written on purpose. JWT libraries reject malformed tokens —
correct for a library, useless for an inspection tool, because a malformed
token is exactly when you reach for one. Signature verification uses vetted
crypto libraries; only parsing is ours.

## Non-goals

- **Token generation** — see security model above.
- **JWE (encrypted tokens)** — different problem, different tool.
- **Interactive TUI** — the value here is scriptability.

## Development

```sh
make test        # unit tests with -race
make fuzz        # fuzz the decoder
make lint        # golangci-lint
make golden      # regenerate golden files
make build       # local binary into ./bin
```

The decoder is fuzzed continuously; the seed corpus lives in
`internal/token/testdata/fuzz/`. Rendered output is covered by golden files —
regenerate with `go test ./... -update` after an intentional change.

## Contributing

Issues and pull requests are welcome. For behaviour changes, please open an
issue first so the decision can be captured as an ADR.

## License

MIT — see [LICENSE](LICENSE).
