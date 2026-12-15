# Changelog

## [Unreleased] (planned v0.3.0)

Breaking: the contract is redesigned before the first launch. Consumers update their imports and
calls in the same step.

### Removed

- Unversioned packages `product`, `order`, `chat`: use `product/v1`, `order/v1`, `chat/v1`.

### Changed (v1)

- Messages renamed `<Rpc>Request` / `<Rpc>Response`; resources returned as a message
  (`GetOrderResponse.order`, `CreateOrderResponse.order`).
- `chat.v1.FriendService.List` renamed `ListFriends`; `Friend.name` → `display_name`.
- `lang` → `language_code` (BCP 47).
- Lists page with `page_size` + `page_token` / `next_page_token`; `page` and `total` removed.
- The current user is no longer a request field (`CreateOrderRequest.customer_id`,
  `ListReq.user_id` removed): the server takes it from the caller's signed user assertion.

### Added

- `CreateOrderRequest.request_id` (UUID, required): retries return the first order.
- protovalidate rules on every request field (`buf.build/bufbuild/protovalidate`).
- `debug_redact` on personal data (`Order.customer_id`, `Friend.display_name`).
- `idempotency_level` on every RPC.
- `make generate | check | breaking`: buf and plugins pinned and run with `go run`; buf managed
  mode sets `go_package`.
- `internal/contract` tests for the validation rules and redaction markers.

## [0.2.1]

- grpc v1.86.0, Go 1.27.5.
