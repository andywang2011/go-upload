# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.7.1] - 2026-12-16

### Documentation

- `README.md` carries the standard badge row (pkg.go.dev, the `test` workflow, the licence), so the published repository states its build and licence status up front.
- The `Examples` section now states where runnable examples are, rather than asking the reader to go looking in the test files.
- The AI agent-context files (`CLAUDE.md` / `AGENTS.md`, `.claude/skills/*/SKILL.md`, `.cursor/rules/*.mdc`) are now in English, so a consumer's coding agent can read the architecture rules it is expected to follow. `scripts/check_no_han.py` no longer exempts them, and now also covers `.mdc` and `.sql`, so this cannot regress.
- Agent-context files (`CLAUDE.md` / `AGENTS.md`, `.claude/skills/*/SKILL.md`, `.cursor/rules/*.mdc`) no longer link to monorepo files that are not published with this repository; those references are now plain text. The `.cursor/rules` glob matches this repository's own files instead of a path that only exists in the monorepo.
- Added the missing English godoc on `COSConfig.String`, `AWSConfig.String`, `AzureConfig.String`, `Config.String`, `aliyun/osscred.ServiceError.Error` and `tencent/coscred.Config.String`, so every exported identifier in this module is documented on pkg.go.dev.

## [0.7.0] - 2026-12-15

Driver modules: `aliyun/v0.4.0`, `aws/v0.2.1`, `azure/v0.2.1`, `tencent/v0.3.1` (released right after this tag, requiring go-upload v0.7.0).

### Added

- `AliyunConfig.Region` (settings key `region`): the OSS region for V4 signing. Optional for standard endpoints (`oss-<region>[-internal].aliyuncs.com`), required for custom domains and accelerate endpoints.

### Changed

- **`aliyun`: migrated from the legacy `github.com/aliyun/aliyun-oss-go-sdk` (maintenance only) to the official OSS SDK v2 `github.com/aliyun/alibabacloud-oss-go-sdk-v2` v1.6.2.** Every call now takes the request context natively; signing stays V4, now scoped to the configured region. `Storage` behaviour is unchanged for standard endpoints. Release the root module first: `aliyun` needs the new `AliyunConfig.Region` field.
- `aliyun`: a multipart upload whose Complete fails is now aborted (the uploaded parts were left behind and billed); ranged reads send `x-oss-range-behavior: standard`, so an unsatisfiable range is an error instead of the whole object; "not found" is detected from the OSS error (HTTP 404 / `NoSuchKey`) instead of matching "404" anywhere in the error text.
- Provider SDKs refreshed (each provider is its own module): `aws` — `aws-sdk-go-v2` v1.50.0, `config` v1.34.0, `credentials` v1.22.0, `service/s3` v1.119.0; `azure` — `azcore` v1.24.1, `azblob` v1.8.4; `tencent` — `cos-go-sdk-v5` v0.7.77. No API change.

## [0.6.0] - 2026-12-14

### Changed

- Internal layout only, no API change: every interface now lives in its own `*_iface.go` per module (root and each provider package); `AsUploader` moved to `uploader.go` and `PublicURLFromHost` to `url.go`; the in-memory fake backend (`fake_backend.go`, which was compiled into the library although only tests used it) is now `memory_backend_test.go`; test files are named after the source file they cover and carry no audit-id prefixes.

### Security

- Endpoint overrides (`Aliyun.Endpoint`, `Tencent/Wechat.BaseURL`, `AWS.Endpoint`, `Azure.Endpoint`) are normalized in `Config.Validate`: a bare host gets `https://` (the Aliyun OSS SDK otherwise assumes plain http for it), and plain http is refused unless the host is loopback (local MinIO, Azurite). Invalid ones wrap `ErrInvalidConfig`. **Behaviour change.**
- `Config`, `AliyunConfig`, `COSConfig`, `AWSConfig`, `AzureConfig` and `ftp.Config` implement `String`, `GoString` and `LogValue`: no secret key, session token or password in `%v`, `%+v`, `%#v` or slog JSON.
- `Storage.List` applies the same path-traversal check to `prefix` as the other operations.

## [0.5.1] - 2026-12-13

### Added

- Fuzz tests for `RejectPathTraversal` and `CheckCredentialKey`.

## [0.5.0] - 2026-12-12

### Security

- Security: `azure` module upgrades `golang.org/x/net` to v0.64.0 (and `x/sys`, `x/text`), fixing a vulnerability reachable through `idna.Profile.ToASCII`.

### Changed

- `upload.UploadParts` is renamed `upload.Parts` (the old name stuttered). Drivers must call the new name.
- `ftp.Download` creates missing local directories with mode 0750 instead of 0755.
- `ftp.Download` now returns the error from closing the written file instead of discarding it.
- Fixed: S3 list `MaxKeys` and part numbers are clamped to the int32 range instead of wrapping.

## [0.4.0] - 2026-12-12

### Changed (BREAKING)

- Import path moves so the root module carries no cloud SDK: `github.com/andywang2011/go-upload/osscred` is now `github.com/andywang2011/go-upload/aliyun/osscred`, and `.../coscred` is now `.../tencent/coscred` (the Tencent STS SDK moved from the root `go.mod` to the `tencent` module).
- The FTP client from the former go-ftp repository (now deprecated) lives here as the nested module `github.com/andywang2011/go-upload/ftp`; import path `github.com/andywang2011/go-ftp` becomes `github.com/andywang2011/go-upload/ftp`. APIs are unchanged.
- `osscred` signs the STS request with `github.com/andywang2011/go-aliyun/signer` (`SignRPC`); an empty AccessKey secret is rejected.

### Added

- `CheckCredentialKey` / `ErrUnsafeCredentialKey` in the root package (replaces the internal `stskey` package) for keys embedded in temporary-credential policies.
- `ExampleStorage_Upload`, `ExampleClient_Upload` and `ExampleClient_Download` (ftp).
- CI matrix over the root and every nested module, run in a local workspace so drivers are tested against this checkout; govulncheck is blocking.

### Removed

- The nested `examples` modules, `CODE_OF_CONDUCT.md` and `CONTRIBUTING.md`.

### Changed

- `go` directive raised to 1.27.5 in every module; opaque test names (`p1_`, `s053_`) replaced.

### Changed

- The `go` directive is now 1.27.5 (fixes GO-2026-7038 and GO-2026-7052 in the standard library).

## [0.3.0] - 2026-12-11

### Fixed

- OSS `Ping` honours the context; the COS client gives up after 60s without response headers (P2 B58).

### Changed (breaking, S-123)

- Cloud drivers moved to their own modules: `go-upload/aliyun`, `go-upload/tencent` (also WeChat), `go-upload/aws`, `go-upload/azure`. The root module no longer links any storage SDK. **Add a blank import for each provider you use**, otherwise `NewStorage` returns `ErrInvalidConfig` naming the missing import. `Config` and the rest of the API are unchanged.
- New driver API: `Backend`, `BackendFactory`, `Register`, `ListOptions`, `UploadParts`, `ValidateRange`, `AbortContext`, `JoinAbortErr`, `DefaultPartSize`, `COSConfig.RegionOrDefault`.
- Added `Config.ApplySettings(get)`: one mapping from setting keys to provider fields. Aliyun credentials are accepted as `access_key_id` / `access_key_secret` as well as `access_keyid` / `access_keysecret` (S-123).
- Tag the root module first, then `aliyun/vX.Y.Z`, `aws/vX.Y.Z`, `azure/vX.Y.Z`, `tencent/vX.Y.Z` after raising their `go-upload` requirement to that tag.

### Documentation

- Multipart cleanup: S3, OSS and COS abort a failed or oversized upload; Azure expires uncommitted blocks itself.

### Changed

- `MultipartConfig.Concurrency` now takes effect for S3, OSS, COS and Azure uploads (S-123); it was ignored and parts went one at a time. With the default of 4, up to 4 x `PartSize` (32 MiB) is buffered per upload. Set it to 1 for the previous behaviour. Ranged downloads are still sequential.

### Security

- `PublicURLFromHost` percent-encodes path segments and returns `""` for traversal keys (SEC-011).
- `RejectPathTraversal` also checks the percent-decoded forms (SEC-012).
- coscred / osscred (S-051): `GetCredential` and `GetPostPolicy` reject `*`, `?`, `..` and control
  characters with `ErrUnsafePath` (**behavior change**: wildcard resources such as `uploads/*` are no
  longer possible). `coscred.Config.DurationSeconds` is capped at 7200.
- osscred (S-052): STS query parameters are built with `url.Values`, so `SessionName` can no longer inject or
  override parameters; `Config.Validate` rejects `SessionName` containing `&`, `=`, whitespace or control
  characters (**behavior change**). Transport errors no longer carry the signed STS URL (AccessKeyId, Signature);
  only the host and cause remain. The STS response body is capped at 1 MiB.
- `WithMaxPutBytes` (S-053) now counts the bytes actually read, so the limit holds when Content-Length is
  unset, zero or wrong (`Upload` and `UploadLarge`); exceeding it returns `ErrObjectTooLarge`. A known
  Content-Length above the limit is still rejected up front.

## [0.2.2] - 2026-11-30

### Added

- `RejectPathTraversal(key)` rejects empty keys, `..` segments, and backslashes; wired into
  Upload/UploadLarge/Download/DownloadLarge/Delete.
- `WithMaxPutBytes(n)` Put option rejects known Content-Length above the limit.

### Changed

- Full driver split into nested modules (oss/cos/s3/azure) is deferred; planned for a later
  release so provider SDKs can be optional dependencies.

## [0.2.0] - 2026-11-07

### Breaking

- See repository diff for API changes in this release (secure defaults, renamed packages where applicable, context-aware constructors).

### Security

- Hardened defaults: TLS, timeouts, body limits, PII redaction where logging applies.

### Fixed

- Bug fixes from the v0.2.0 hardening pass.

### Changed

- CI uses go-version-file; added race, staticcheck, govulncheck, golangci-lint (gosec).

- **BREAKING:** `NewStorage(ctx, cfg)` now takes a context bounding the startup ping/retry.
- `GetRange` validates offset/length and rejects `offset+length` overflow (`ErrInvalidRange`).
- Multipart abort failures are joined into the returned error; abort uses a non-canceled context.
- `osscred`: `json.Marshal` error is returned; `coscred`: `GetCredential` respects `ctx`.
- Retry helper uses `time.NewTimer`, `math/rand/v2`, and honors `ctx` while backing off.

## [0.1.0] - 2026-11-07

### Added

- Unified `Storage` API for Aliyun OSS, Tencent COS, WeChat COS, AWS S3, and Azure Blob
- Multipart upload and download with configurable thresholds
- `coscred` and `osscred` subpackages for temporary client upload credentials
- English README, examples, and package documentation
