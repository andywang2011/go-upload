# go-upload AI development context

> Single source of truth. `AGENTS.md` is a symlink to this file.
> This repository is self-contained: every rule that binds a change to it is in
> this file, in [CONTRIBUTING.md](CONTRIBUTING.md) and in [doc.go](doc.go). The
> monorepo this library is developed in holds a wider authoring standard and a
> module index, but neither is published here and nothing here depends on them.

## Scope

- Standalone module `github.com/andywang2011/go-upload`: **a unified object-storage interface** covering upload, download, list, delete and multipart.
- Depends on no other go-*. Consumers: the demo APIs, for `tencentyun.cos` and `aliyun.oss` uploads. `git tag` and the CHANGELOG are authoritative for versions.

## Commands

```bash
go build ./... && go test ./...
go doc .
```

## API overview (see doc.go / README for detail)

| Entry point | Notes |
|---|---|
| `NewStorage(ctx, cfg)` (`factory.go`) | Builds the unified `Storage` interface for the configured provider |
| Providers | Each is its own nested module, registered by blank import: `aliyun/`, `tencent/` (which includes WeChat), `aws/`, `azure/`. The root package pulls in no storage SDK |
| `aliyun/osscred` / `tencent/coscred` | STS credential helpers, shipped with their cloud's driver module. Signing uses `go-alibaba/aliyun/signer`; key validation uses the root package's `CheckCredentialKey` |
| `ftp/` (nested module) | The FTP/FTPS client, formerly go-ftp |
| `multipart.go` | Multipart upload, with cancellation |
| `*_iface.go` | One interface file per module: `storage_iface.go` (Storage), `backend_iface.go` (Backend), `uploader_iface.go` (Uploader). Each provider subpackage follows the same pattern (`oss_iface.go`, `aws_iface.go`, `cos_iface.go`, `blob_iface.go`; ftp has `client_iface.go`, `upload_iface.go`, `download_iface.go`, `list_iface.go`) |
| `memory_backend_test.go` | An in-memory fake Backend, for tests only; it is no longer shipped with the library |

Convention: reuse one `Storage` per process and `Close` it on exit. Business unit tests inject the in-memory fake, as in `memory_backend_test.go`.

Test file naming: `<source>_test.go`; a themed set for one source file is `<source>_<topic>_test.go`, for example `storage_upload_limit_test.go`. Shared fixtures live in `helpers_test.go`, and `TestMain` goes in `main_test.go`. Test function names carry no audit-id prefix.

## Design constraints (doc.go is the source of truth)

- The caller injects `Config` with the provider's credentials, endpoint and bucket. No viper, no environment reads, no `Fatal`, no singletons.
- `Storage` is an interface, and provider SDK details never leak into the public API — `backend_iface` isolates them.
- Secure defaults: HTTPS endpoints; credentials never reach a log or an error; a signed URL takes an expiry parameter.

## Rules for changing this library

- **Multi-package library**: the README lists each subpackage as a one-line link, and the API documentation lives in each provider file's `doc.go`.
- A change to the `Storage` interface's method set or to the multipart semantics is breaking → CHANGELOG plus a major version. A new provider is a minor version.
- A behaviour change goes in the CHANGELOG, then ask the maintainer to tag. Do not touch the application side's `go.mod` and do not add a `replace`.
- Tests: inject the in-memory fake to cover CRUD, multipart, cancellation and signed URLs. Never depend on a real cloud.

## Document index

[doc.go](doc.go) · [README.md](README.md) · [CHANGELOG.md](CHANGELOG.md) · example_test.go · [CONTRIBUTING.md](CONTRIBUTING.md)
