# demo-rpc-proto

gRPC contract between `demo-rpc-server` and its callers.

Module: `github.com/andywang2011/demo-rpc-proto`

| Package | Service | RPCs |
|---------|---------|------|
| `product/v1` | `ProductService` | `GetProduct`, `ListProducts` |
| `order/v1` | `OrderService` | `CreateOrder`, `GetOrder` |
| `chat/v1` | `FriendService` | `ListFriends` |

It is delivered together with the service (demo-rpc-server), which implements it. To give
both repositories your own module paths and names, run the rename tool from the service
repository: `go run ./scripts/rename ...` (see its `docs/GETTING_STARTED.md`). It also
regenerates the code here.

## Use

```go
import orderv1 "github.com/andywang2011/demo-rpc-proto/order/v1"

client := orderv1.NewOrderServiceClient(conn)
resp, err := client.CreateOrder(ctx, &orderv1.CreateOrderRequest{
	RequestId: uuid.NewString(), // reuse when retrying the same order
	ProductId: 1,
	Quantity:  2,
})
```

The end user is not a request field: the calling service sends a signed user assertion
(see demo-rpc-server `docs/CONFIGURATION.md`, "Calling services").

## Develop

Only Go is required; buf and the code generators run at pinned versions via `go run`.

```bash
make generate   # regenerate *.pb.go
make check      # lint, format, generated code current, build, contract tests
make breaking   # compatibility against the last release tag
```

Conventions (naming, validation, pagination, idempotency, personal data, evolution) are in
[CLAUDE.md](CLAUDE.md).

## Compatibility

Within `v1` fields and RPCs are only added; removed fields are `reserved`. Incompatible changes
go to a new version package served alongside `v1`. Releases are listed in [CHANGELOG.md](CHANGELOG.md).

## License

Commercial software, licensed together with the service: see [LICENSE](LICENSE).
