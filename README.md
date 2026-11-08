# demo-rpc-proto

Protocol contracts for `demo-rpc-server` and callers (`demo-app-api` / `demo-mcp-client`).

Module: `github.com/andywang2011/demo-rpc-proto`

## Compatibility Rules

- Keep existing field numbers unchanged.
- Add new fields only with new field numbers.
- Avoid removing fields that are already in use.
- Monetary amounts use `int64` fen (smallest currency unit).

## Modules（demo，每模块最多 2 个 RPC）

| 目录 | Service | RPC |
|------|---------|-----|
| `product/` | `ProductService` | `GetProduct`、`ListProducts` |
| `order/` | `OrderService` | `CreateOrder`、`GetOrder` |
| `chat/` | `FriendService` | `List`、`Add` |

## Generate

```bash
export PATH="$PATH:$(go env GOPATH)/bin"
protoc --go_out=. --go_opt=paths=source_relative \
  --go-grpc_out=. --go-grpc_opt=paths=source_relative \
  -I . \
  order/*.proto product/*.proto chat/*.proto
```

Consumers depend on this module (local workspace `replace` to `./demo-rpc-proto`).
