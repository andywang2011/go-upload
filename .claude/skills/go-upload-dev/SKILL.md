---
name: go-upload-dev
description: >-
  Modify, extend, or fix the go-upload library (unified object storage: OSS/COS/
  S3/Azure, multipart, signed URLs, osscred/coscred). Use when the user asks to
  change go-upload itself — add a provider, fix multipart/url logic — or a
  defect is found. Not for writing demo upload handlers.
---

# go-upload 库开发

事实以 [CLAUDE.md](../../../CLAUDE.md) 为单一事实源；通用规范见 [docs/GO_LIBS.md](../../../../docs/GO_LIBS.md)。

## Hard rules

- `Storage` 接口方法集与分片语义 = 调用方契约，变更 = 破坏性 → CHANGELOG + major；新增 provider 走 minor。
- provider SDK 细节经 `backend_iface` 隔离，不外泄到公共 API。
- 无 viper/env/Fatal/单例；HTTPS；凭证禁入日志/错误。
- 提醒人打 tag；不碰应用侧 go.mod。

## 流程

1. 读 [doc.go](../../../doc.go) + `go doc .`；确定影响 provider。
2. 实现 + 测试（fake_backend 注入：CRUD/分片/cancel/签名 URL；新 provider 加 *_test 同模式）。
3. 同步 doc.go / example_test.go / CHANGELOG.md / README 子包列表。
4. `go build ./... && go test ./...`。
5. 提醒打 tag。

## Done checklist

- [ ] 公共 API 未泄漏 provider 细节
- [ ] fake_backend 覆盖新行为
- [ ] CHANGELOG / example 已同步；已提醒打 tag
