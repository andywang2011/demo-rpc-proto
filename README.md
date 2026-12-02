# demo-rpc-proto

Protocol contracts for `demo-rpc-server` and callers (`demo-app-api`).

Module: `github.com/andywang2011/demo-rpc-proto`

## Compatibility Rules

- Keep existing field numbers unchanged.
- Add new fields only with new field numbers.
- Avoid removing fields that are already in use.
- Monetary amounts use `int64` fen (smallest currency unit).

## Layout

| Path | Package | Status |
|------|---------|--------|
| `product/product.proto` | `product` | Legacy (still used by demo-rpc-server / demo-app-api) |
| `order/order.proto` | `order` | Legacy |
| `chat/friend.proto` | `chat` | Legacy |
| `product/v1/product.proto` | `product.v1` | **Future** — `go_package` → `.../product/v1;productv1` |
| `order/v1/order.proto` | `order.v1` | **Future** — `go_package` → `.../order/v1;orderv1` |
| `chat/v1/friend.proto` | `chat.v1` | **Future** — `go_package` → `.../chat/v1;chatv1` |

Callers should migrate to `*/v1` packages when regenerating and cutting a new module tag.
Until then, legacy packages remain the compile path for demo apps.

## Modules（demo，每模块最多 2 个 RPC）

| 目录 | Service | RPC |
|------|---------|-----|
| `product/` / `product/v1/` | `ProductService` | `GetProduct`、`ListProducts` |
| `order/` / `order/v1/` | `OrderService` | `CreateOrder`、`GetOrder` |
| `chat/` / `chat/v1/` | `FriendService` | `List` |

## Generate (buf)

Requires [buf](https://buf.build/docs/installation) plus `protoc-gen-go` and `protoc-gen-go-grpc` on `PATH`.

```bash
export PATH="$PATH:$(go env GOPATH)/bin"
cd demo-rpc-proto
buf lint
buf generate
```

`buf.yaml` uses **STANDARD** lint and **FILE** breaking. Legacy unversioned `.proto` files are ignored so lint focuses on `*/v1`.

## Generate (protoc, legacy)

```bash
export PATH="$PATH:$(go env GOPATH)/bin"
protoc --go_out=. --go_opt=paths=source_relative \
  --go-grpc_out=. --go-grpc_opt=paths=source_relative \
  -I . \
  order/*.proto product/*.proto chat/*.proto \
  order/v1/*.proto product/v1/*.proto chat/v1/*.proto
```

Consumers depend on this module (local workspace via root `go.work`).
