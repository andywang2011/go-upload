# go-upload AI 开发上下文

> 单一事实源（中文）。`AGENTS.md` 是指向本文件的符号链接。
> monorepo 规则见 [../AGENTS.md](../AGENTS.md)；建库/发布规范见 [../docs/GO_LIBS.md](../docs/GO_LIBS.md)；职责索引见 [../GO_MODULES.md](../GO_MODULES.md)。

## 定位

- 独立 module `github.com/andywang2011/go-upload`：**对象存储统一接口**（上传/下载/列举/删除/分片）。
- 不依赖其他 go-*；消费方：demo API（`tencentyun.cos` / `aliyun.oss` 上传）。已发布 v0.2.0。

## Commands

```bash
go build ./... && go test ./...
go doc .
```

## API 概览（详见 doc.go / README）

| 入口 | 说明 |
|---|---|
| `NewStorage(ctx, cfg)`（factory.go） | 按 provider 构造统一 `Storage` 接口 |
| Providers | 各为独立子模块并经 blank import 注册：`aliyun/`、`tencent/`（含 WeChat）、`aws/`、`azure/`；根包不引任何存储 SDK |
| `aliyun/osscred` / `tencent/coscred` | STS 凭证辅助（随各云 driver module；签名用 go-alibaba/aliyun/signer；key 校验用根包 `CheckCredentialKey`） |
| `ftp/`（嵌套 module） | FTP/FTPS 客户端（原 go-ftp） |
| `multipart.go` | 分片上传（支持 cancel） |
| `backend_iface.go` / `fake_backend.go` | 后端接口与内存 fake（单测用） |

约定：进程内复用一个 `Storage`，退出 `Close`；`fake_backend_test` 模式 = 业务单测注入 fake。

## 设计约束（doc.go 为事实源）

- 调用方注入 `Config`（provider 凭证/endpoint/bucket）；无 viper / 不读环境变量 / 无 `Fatal` / 无单例。
- `Storage` 为接口；provider SDK 细节不外泄（backend_iface 隔离）。
- Secure defaults：HTTPS 端点；凭证禁入日志/错误；URL 签名有有效期参数。

## 改库规则

- **多子包库**：README 只列子包一行链接，API 写各 provider 文件 doc.go。
- `Storage` 接口方法集 / 分片语义变更 = 破坏性 → CHANGELOG + major；新增 provider 走 minor。
- 行为变更 → CHANGELOG + 提醒人打 tag；不碰应用侧 go.mod、不加 replace。
- 测试：fake_backend 注入覆盖 CRUD/分片/cancel/URL 签名；不依赖真实云。

## 文档索引

[doc.go](doc.go) · [README.md](README.md) · [CHANGELOG.md](CHANGELOG.md) · example_test.go · [../docs/GO_LIBS.md](../docs/GO_LIBS.md)
