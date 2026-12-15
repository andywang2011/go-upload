# go-upload AI 开发上下文

> 单一事实源（中文）。`AGENTS.md` 是指向本文件的符号链接。
> monorepo 规则见 [../AGENTS.md](../AGENTS.md)；建库/发布规范见 [../docs/GO_LIBS.md](../docs/GO_LIBS.md)；职责索引见 [../GO_MODULES.md](../GO_MODULES.md)。

## 定位

- 独立 module `github.com/andywang2011/go-upload`：**对象存储统一接口**（上传/下载/列举/删除/分片）。
- 不依赖其他 go-*；消费方：demo API（`tencentyun.cos` / `aliyun.oss` 上传）。版本以 `git tag` / CHANGELOG 为准。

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
| `*_iface.go` | 每个模块一个接口文件：`storage_iface.go`（Storage）、`backend_iface.go`（Backend）、`uploader_iface.go`（Uploader）；各 provider 子包同理（`oss_iface.go`、`aws_iface.go`、`cos_iface.go`、`blob_iface.go`；ftp 的 `client_iface.go`/`upload_iface.go`/`download_iface.go`/`list_iface.go`） |
| `memory_backend_test.go` | 内存 fake Backend，仅测试使用（不再随库发布） |

约定：进程内复用一个 `Storage`，退出 `Close`；业务单测注入内存 fake（见 `memory_backend_test.go`）。

测试文件命名：`<被测源文件>_test.go`；同一源文件的专题测试用 `<源文件>_<主题>_test.go`（如 `storage_upload_limit_test.go`）；共用夹具 `helpers_test.go`；`main_test.go` 放 TestMain。测试函数不带审计编号前缀。

## 设计约束（doc.go 为事实源）

- 调用方注入 `Config`（provider 凭证/endpoint/bucket）；无 viper / 不读环境变量 / 无 `Fatal` / 无单例。
- `Storage` 为接口；provider SDK 细节不外泄（backend_iface 隔离）。
- Secure defaults：HTTPS 端点；凭证禁入日志/错误；URL 签名有有效期参数。

## 改库规则

- **多子包库**：README 只列子包一行链接，API 写各 provider 文件 doc.go。
- `Storage` 接口方法集 / 分片语义变更 = 破坏性 → CHANGELOG + major；新增 provider 走 minor。
- 行为变更 → CHANGELOG + 提醒人打 tag；不碰应用侧 go.mod、不加 replace。
- 测试：内存 fake 注入覆盖 CRUD/分片/cancel/URL 签名；不依赖真实云。

## 文档索引

[doc.go](doc.go) · [README.md](README.md) · [CHANGELOG.md](CHANGELOG.md) · example_test.go · [../docs/GO_LIBS.md](../docs/GO_LIBS.md)
