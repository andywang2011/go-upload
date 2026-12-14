# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.2.0] - 2026-12-14

### Changed (BREAKING)

- Moved into the go-upload repository as the nested module `github.com/andywang2011/go-upload/ftp` (the former go-ftp repository is deprecated). Import path: `github.com/andywang2011/go-ftp` becomes `github.com/andywang2011/go-upload/ftp`; APIs are unchanged.

### Removed

- The nested `examples` modules (ported to `ExampleClient_Upload` and `ExampleClient_Download`), `CODE_OF_CONDUCT.md` and `CONTRIBUTING.md`.
- Test files named after review ids (`s119_`, `s120_`) were renamed to describe what they test.

## [0.3.0] - 2026-12-11

### Added

- S-119: `Config.TLSImplicit` for implicit FTPS (port 990 by default).

### Security

- Minimum Go version is now 1.27.4 (GO-2026-6859, `net/http` `MaxBytesReader` crash).
- S-050: `List`, `ListEach`, `ListIter` and `WalkEach` now reject `..` like uploads and downloads.
  All remote paths also reject percent encoded `..` (`%2e%2e`, double encoding included) and control
  characters. Absolute paths are still allowed; confine the account with a server-side chroot.
- S-119: explicit FTPS. New `Config.TLSEnable` (AUTH TLS, then PBSZ 0 / PROT P so data connections are TLS),
  `TLSCA` (optional PEM root CA), `TLSServerName` (default `Host`). The server certificate is always verified.
- S-119: plain FTP now needs `Config.AllowCleartext: true`. Without TLS and without it, `Validate`/`NewClient`
  return `ErrCleartextNotAllowed` and nothing is dialed (**behavior change**: existing callers must opt in
  or enable TLS).

### Fixed

- S-120: `Config.Timeout` now bounds the 220 banner, every control command and each data-connection read/write
  (deadline refreshed before each I/O), not just the TCP dial. A silent server no longer blocks `NewClient`.
- S-120: `List`, `ListEach`, `ListIter`, `WalkEach`, `Upload*` and `Download*` abort when the context ends: the
  control and data connections are closed so a blocked LIST/STOR/RETR returns `ctx.Err()` (wrapping the I/O
  error). The client must not be reused after such an error; create a new one.

## [0.2.2] - 2026-11-30


### Security

- Upload/download reject remote paths containing `..` (`ErrInvalidRemotePath`).
- Documented that the client is cleartext FTP only; production must use FTPS termination / VPN (implicit TLS not implemented).


## [0.2.1] - 2026-11-29

### Added

- AI agent scaffolding (CLAUDE.md, AGENTS.md, .claude skill, .agents, .cursor rule).

## [0.2.0] - 2026-11-07

### Breaking

- See repository diff for API changes in this release (secure defaults, renamed packages where applicable, context-aware constructors).

### Security

- Hardened defaults: TLS, timeouts, body limits, PII redaction where logging applies.

### Fixed

- Bug fixes from the v0.2.0 hardening pass.

### Changed

- CI uses go-version-file; added race, staticcheck, govulncheck, golangci-lint (gosec).


All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [0.1.0] - 2026-11-07

### Added

- FTP client with streaming upload/download, resume helpers, and large-directory listing APIs.
- Examples under `examples/basic` and `examples/resume`.
