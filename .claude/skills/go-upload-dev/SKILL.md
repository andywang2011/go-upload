---
name: go-upload-dev
description: >-
  Modify, extend, or fix the go-upload library (unified object storage: OSS/COS/
  S3/Azure, multipart, signed URLs, osscred/coscred). Use when the user asks to
  change go-upload itself — add a provider, fix multipart/url logic — or a
  defect is found. Not for writing demo upload handlers.
---

# Working on the go-upload library

[CLAUDE.md](../../../CLAUDE.md) is the single source of truth; the
contributor rules are in [CONTRIBUTING.md](../../../CONTRIBUTING.md).

## Hard rules

- The `Storage` interface's method set and the multipart semantics are a contract with the caller: a change is breaking → CHANGELOG plus a major version. A new provider is a minor version.
- Provider SDK details stay behind `backend_iface` and never leak into the public API.
- No viper, no environment reads, no Fatal, no singletons. HTTPS only. Credentials never reach a log or an error.
- Ask the maintainer to tag; do not touch the application side's `go.mod`.

## Procedure

1. Read [doc.go](../../../doc.go) and `go doc .`; work out which providers are affected.
2. Implement, with tests injecting the in-memory fake backend: CRUD, multipart, cancellation, and signed URLs. A new provider gets a `*_test` in the same pattern.
3. Keep `doc.go`, `example_test.go`, `CHANGELOG.md` and the README's subpackage list in step.
4. Run `go build ./... && go test ./...`.
5. Ask the maintainer to tag.

## Done checklist

- [ ] The public API leaks no provider detail
- [ ] The fake backend covers the new behaviour
- [ ] CHANGELOG and examples are in step, and a tag has been requested
