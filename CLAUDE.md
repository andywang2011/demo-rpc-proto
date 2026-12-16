# demo-rpc-proto: AI context

> Single source of truth for AI tools; `AGENTS.md` links here. This repository is
> self-contained: it depends on no document outside its own checkout.
> This is a **published module**: consumers depend on a release tag; `go.work` is for local work only.

## What it is

The gRPC contract between `demo-rpc-server` (implements it) and its callers (`demo-app-api`).
Module `github.com/andywang2011/demo-rpc-proto`. One directory per domain and version:

| File | Package | Service: RPCs |
|------|---------|---------------|
| `product/v1/product.proto` | `product.v1` / Go `productv1` | `ProductService`: `GetProduct`, `ListProducts` |
| `order/v1/order.proto` | `order.v1` / Go `orderv1` | `OrderService`: `CreateOrder`, `GetOrder` |
| `chat/v1/friend.proto` | `chat.v1` / Go `chatv1` | `FriendService`: `ListFriends` |

The demo keeps each service small on purpose; a real service has as many RPCs as it needs.

## Commands

Only Go is needed: buf and the plugins run through `go run` at pinned versions.

```bash
make generate   # .proto -> *.pb.go (buf generate)
make format     # buf format -w
make check      # gate: lint + format + generated code current + build + contract tests
make breaking   # against the last release tag; run before every release
make deps       # refresh buf.lock (protovalidate)
```

`*.pb.go` and `*_grpc.pb.go` are generated: never edit them. `go_package` is set by buf managed
mode (`buf.gen.yaml`), not in the files; to rename the Go module change `go_package_prefix` there.

## Writing a contract (rules `make check` enforces or reviewers check)

- **Names** (buf STANDARD lint, Google AIPs): `package <domain>.v1`; RPC `VerbNoun`; messages
  `<Rpc>Request` / `<Rpc>Response`, each used by one RPC; the resource in its own message
  (`Order`), returned as a field (`GetOrderResponse.order`). Fields `lower_snake_case`.
- **Identity**: never put the current user in a request (`user_id`, `customer_id`). The server takes
  it from the caller's signed user assertion. IDs of *other* resources are fine.
- **Validation**: every request field gets a `buf.validate` rule (ids `> 0`, lengths, enums, `uuid`);
  optional fields add `ignore = IGNORE_IF_ZERO_VALUE`. The server rejects invalid requests with
  `INVALID_ARGUMENT` before the handler runs. Add a case to `internal/contract/contract_test.go`.
- **Lists**: `page_size` (0 = default, max 100) + `page_token` (opaque, max 512 bytes) in;
  `repeated <resource>` + `next_page_token` (empty on the last page) out. No page numbers, no total.
- **Creates / side effects**: `string request_id` (UUID, required). Retrying with the same id
  returns the first result. Mark the RPC `option idempotency_level = IDEMPOTENT;` reads
  `NO_SIDE_EFFECTS`.
- **Personal data** (names, emails, phone numbers, addresses, customer ids): `[debug_redact = true]`.
  Go's protobuf runtime does not hide these on print; demo-rpc-server strips them from logs by this
  option, and the contract test lists them.
- **Money**: `int64` in the smallest currency unit (cents). **Time**: `google.protobuf.Timestamp`.
  **Language**: `language_code`, BCP 47 (`en`, `es-ES`).
- **Comments**: English, on every service, RPC, message and field; say what NOT_FOUND etc. mean.

## Evolving a contract

- Within `v1`: only add. Never change a field number, type or name; never reuse a number. To
  remove a field: `reserved <number>; reserved "<name>";`. Mark replaced items `deprecated = true`.
- An incompatible change goes to a new package (`order/v2/`) served next to `v1` until callers move.
- `make breaking` must pass before tagging. After a change, update [CHANGELOG.md](CHANGELOG.md),
  tell the human to tag a release, and list the consumers to update (they bump the version
  themselves: never edit their go.mod or add `replace`).

## Consumers

- Server: [../demo-rpc-server](../demo-rpc-server) (controllers implement `<Service>Server`).
- Caller: [../demo-app-api](../demo-app-api) (`pkg/grpcclient`, `repository/rpc`).
