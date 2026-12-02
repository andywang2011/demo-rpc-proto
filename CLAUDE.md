# demo-rpc-proto AI 开发上下文

> 单一事实源（中文）。`AGENTS.md` 是指向本文件的符号链接，Claude / Cursor / Trae 共用。
> monorepo 规则（go.work、go-* 发布规则、工作规则）见 [../AGENTS.md](../AGENTS.md)；本模块是**已发布的协议库**（同 go-* 规则），应用侧依赖已发布版本，go.work 仅本地联调。

## 1. 项目定位

- gRPC 协议契约库，module `github.com/andywang2011/demo-rpc-proto`，是 `demo-rpc-server`（服务端实现）与 `demo-app-api`（出站客户端）的唯一接口事实源。
- 纯协议定义：每目录一域 = `<域>.proto` + 生成的 `<域>.pb.go`、`<域>_grpc.pb.go`。无 main、无 Makefile、无测试。
- **双轨：** 遗留包 `product` / `order` / `chat` 仍被 demo 应用引用；未来路径为 `product/v1`、`order/v1`、`chat/v1`（`package *.v1`，`go_package` → `.../<域>/v1;<域>v1`）。`buf.yaml`（STANDARD lint / FILE breaking）+ `buf.gen.yaml`；遗留 proto 在 buf 中 ignore。
- demo 模块（每模块最多 2 个 RPC）：`product/ProductService`（GetProduct、ListProducts）、`order/OrderService`（CreateOrder、GetOrder）、`chat/FriendService`（List）。

## 2. 兼容性规则（红线）

- **已有字段号永不改**；新字段只用新字段号；在用字段不删除（可标注 deprecated 保留）。
- RPC 名、service 名不改；新增 RPC 只追加。
- 金额一律 `int64` 分（最小货币单位）；注释用中文说明字段含义。
- **`*.pb.go` / `*_grpc.pb.go` 是生成代码，禁手改**（根 AGENTS.md 规则）。

## 3. Commands

```bash
# 推荐：buf（需 buf + protoc-gen-go + protoc-gen-go-grpc）
export PATH="$PATH:$(go env GOPATH)/bin"
buf lint && buf generate

# 或 protoc（含 v1）
protoc --go_out=. --go_opt=paths=source_relative \
  --go-grpc_out=. --go-grpc_opt=paths=source_relative \
  -I . \
  order/*.proto product/*.proto chat/*.proto \
  order/v1/*.proto product/v1/*.proto chat/v1/*.proto

go build ./...   # 编译校验
```

- 遗留：`option go_package = "github.com/andywang2011/demo-rpc-proto/<域>;<域>"`。
- v1：`option go_package = "github.com/andywang2011/demo-rpc-proto/<域>/v1;<域>v1"`。
- 消费方依赖已发布 tag；本地联调用 go.work，**不加 replace、不改应用侧 go.mod**（本次未改 demo 应用 import）。

## 4. 新增 / 修改流程

1. 新域：建 `<域>/<域>.proto`（`syntax = "proto3"`；package 与目录同名；go_package 按上述模板；service 注释写明用途与每 RPC 职责）。
2. 新 RPC/字段：在现有 proto 内追加（遵守 §2 兼容规则）。
3. protoc 重新生成 → `go build ./...`。
4. 改了对外行为：同步更新本模块 CHANGELOG.md（如有），提醒人打 tag 发版；应用侧（demo-rpc-server / demo-app-api）由人升级版本后适配。

## 5. 消费方

- 服务端实现：demo-rpc-server（`order`/`product`/`chat` service 实现 + token/mTLS 鉴权）。
- 出站客户端：demo-app-api（`rpc.*` 配置，grpcclient 封装，默认关闭）。
