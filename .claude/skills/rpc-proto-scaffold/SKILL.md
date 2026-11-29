---
name: rpc-proto-scaffold
description: >-
  Scaffolds demo-rpc-proto protocol changes: add a new proto domain/service or
  extend an existing one (new RPC / fields) under compatibility rules, then
  regenerate Go code. Use when the user pastes 新增 RPC、新协议、新域、加字段、
  rpc-proto 脚手架, or asks to define gRPC contracts for demo-rpc-server.
---

# RPC Proto 脚手架

在 `demo-rpc-proto` 下新增/扩展协议并重新生成。事实以 [CLAUDE.md](../../../CLAUDE.md) 为单一事实源。

## Hard rules

- 兼容性红线：字段号只增不改不删；service/RPC 名不改；金额 `int64` 分；中文注释。
- `*.pb.go` / `*_grpc.pb.go` 生成代码禁手改。
- 每模块最多 2 个 RPC（demo 约束）。

## 流程

1. **新域**：建 `<域>/<域>.proto`：

```protobuf
syntax = "proto3";

package <域>; // 与目录同名

option go_package = "github.com/andywang2011/demo-rpc-proto/<域>;<域>";

// XxxService ...（用途说明）
service XxxService {
  // ActionOne ...
  rpc ActionOne (ActionOneReq) returns (ActionOneResp);
}

message ActionOneReq {
  int64 id = 1; // 主键（中文注释）
}
```

2. **扩展现有域**：只追加新字段号 / 新 RPC，不动已有定义。
3. **生成**：

```bash
export PATH="$PATH:$(go env GOPATH)/bin"
protoc --go_out=. --go_opt=paths=source_relative \
  --go-grpc_out=. --go-grpc_opt=paths=source_relative \
  -I . <域>/*.proto   # 或全量 order/*.proto product/*.proto chat/*.proto
go build ./...
```

4. **收尾**：改了对外行为 → 更新 CHANGELOG（如有）并提醒人打 tag 发版；提示消费方（demo-rpc-server 服务端实现、demo-app-api grpcclient）由人升级后适配。

## Done checklist

- [ ] 兼容规则逐条核对（无改号/删字段/改名）
- [ ] protoc 已重生成，`go build ./...` 通过
- [ ] 已提醒打 tag；已列出受影响消费方
