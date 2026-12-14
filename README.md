# jaws

> Inspect, decode and verify JWTs from your terminal. Offline by default.

[![CI](https://github.com/MarcosVOS/jaws/actions/workflows/ci.yml/badge.svg)](https://github.com/MarcosVOS/jaws/actions/workflows/ci.yml)
[![Go Report Card](https://goreportcard.com/badge/github.com/MarcosVOS/jaws)](https://goreportcard.com/report/github.com/MarcosVOS/jaws)
[![Go 1.26+](https://img.shields.io/badge/go-1.26%2B-00ADD8)](go.mod)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue)](LICENSE)

<!-- Uncomment once docs/demo.gif is committed. Recorded from docs/demo.tape with
     charmbracelet/vhs, so the GIF is reproducible and regenerable in CI.
![jaws inspecting a token](docs/demo.gif)
-->

Debugging a JWT usually means pasting it into a website. In SSO work that token is a
live credential for a real corporate identity provider, and pasting it hands it to a
third party you never audited. Even when the page promises client-side decoding, you
are trusting JavaScript you cannot read, over a connection you do not control, in a
browser that may have extensions installed.

`jaws` does the same job on your machine. It has no third-party dependencies, and it
opens no socket unless you explicitly pass a flag that needs one.

## Status

`v0.x`, in active development. The command surface below is the design contract, not
a description of today's binary. What is wired right now:

| Command           | State       | Notes                                              |
| ----------------- | ----------- | -------------------------------------------------- |
| `jaws --version`  | works       | Resolves from build info; `-dirty` when uncommitted |
| `jaws decode`     | in progress | Hand-written parser, tolerant of malformed input    |
| `jaws inspect`    | designed    | Human view: claims explained, relative expiry       |
| `jaws verify`     | designed    | Signature check against a local key                 |
| `jaws exp`        | designed    | Exit status only, for scripts and CI                |

The exit-code contract and the testable-`run` structure are in place and covered by
tests; the decoder is the current unit of work.

## Install

Requires Go 1.26 or newer.

```sh
go install github.com/MarcosVOS/jaws/cmd/jaws@latest
```

Or build from a clone:

```sh
git clone https://github.com/MarcosVOS/jaws && cd jaws
make build          # ./bin/jaws
```

## Usage

```sh
# Decode header and payload. No verification, no network.
jaws decode <token>

# Human-readable view: claims explained, relative expiry, colour when on a TTY
jaws inspect <token>

# Verify the signature against a local public key
jaws verify <token> --key public.pem

# Exit non-zero if expired — for scripts and CI
jaws exp <token> && echo "still valid"

# Reads stdin when no token argument is given
cat token.txt | jaws inspect
```

Output is human-formatted when stdout is a TTY and machine-readable when piped.
Override with `--format json|yaml|table`.

### Exit codes

| Code | Meaning                                                        |
| ---- | -------------------------------------------------------------- |
| `0`  | Success — token parsed, and valid if validation was requested   |
| `1`  | Token invalid, expired, or signature verification failed        |
| `2`  | Usage error — bad flags, unreadable key, malformed invocation   |

Separating `1` from `2` lets a script tell "the token is bad" apart from "you called
me wrong". The two are different failures and callers need to branch on them.

## Security model

**What `jaws` does**

- Parses and renders tokens entirely in-process.
- Ships with zero third-party dependencies — the only supply chain is the Go standard
  library. Verified in CI: `go mod tidy` must produce no diff.
- Makes no network call unless `--jwks-url` is passed.
- Never writes a token to disk, temp file, or log.
- Reports `alg: none` and other suspicious headers loudly instead of accepting them
  quietly.

**What `jaws` does not do**

- It does not mint or sign tokens. Credential generation inside a debugging tool is a
  footgun; that belongs in a separate, deliberate tool.
- It does not manage, store, or fetch keys on your behalf.
- It does not protect you from a token that was already pasted somewhere else, or from
  a compromised machine. The guarantee is "this tool does not move your token", not
  "your token is safe".
- Decoding is not verification. `decode` and `inspect` report what a token *claims*;
  only `verify` tells you whether to believe it.

## Design decisions

Recorded as ADRs in [`docs/adr/`](docs/adr/).

| ADR  | Decision                              | Trade-off accepted                                  |
| ---- | ------------------------------------- | --------------------------------------------------- |
| 0001 | Offline by default, network opt-in    | No JWKS convenience without an explicit flag         |
| 0002 | Hand-written decoder, library crypto  | More parsing code to own and fuzz                    |
| 0003 | Exit-code contract (`0`/`1`/`2`)      | Locked early; breaking it means a major version      |
| 0004 | Stdlib `flag` over a CLI framework    | No generated completions or nested subcommand sugar  |

Two of those are worth stating here, because they are the ones a reviewer will
question first.

**The decoder is hand-written on purpose.** JWT libraries reject malformed tokens —
correct behaviour for a library, useless for an inspection tool, because a malformed
token is exactly when you reach for one. Signature verification uses vetted standard
library crypto; only the parsing is ours, and it is the part under fuzz.

**`main` holds no logic.** The entry point is `run(args []string, stdout, stderr
io.Writer)
