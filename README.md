# demo-rpc-proto

Protocol contracts for `demo-rpc-server` and `demo-mcp-client`.

Module: `github.com/andywang2011/demo-rpc-proto`

## Compatibility Rules

- Keep existing field numbers unchanged.
- Add new fields only with new field numbers.
- Avoid removing fields that are already in use.
- Monetary amounts use `int64` fen (smallest currency unit).

## Modules

- `chat/` friend list RPC contracts
- `order/` order create and order list contracts (idempotency_key on create)
- `product/` product and SKU detail/list contracts
- `refund/` refund apply, query, list, and cancel contracts

## Generate

```bash
export PATH="$PATH:$(go env GOPATH)/bin"
protoc --go_out=. --go_opt=paths=source_relative \
  --go-grpc_out=. --go-grpc_opt=paths=source_relative \
  -I . \
  order/*.proto product/*.proto chat/*.proto refund/*.proto
```

Consumers depend on this module (local workspace `replace` to `./demo-rpc-proto`).
