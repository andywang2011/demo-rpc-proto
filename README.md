# rpc-proto

Protocol contracts for `rpc-server` and `mcp-client`.

## Compatibility Rules

- Keep existing field numbers unchanged.
- Add new fields only with new field numbers.
- Avoid removing fields that are already in use.

## Modules

- `chat/` friend related RPC contracts.
- `order/` order create and order list contracts.
- `product/` product detail and list contracts.
- `refund/` order refund apply, query, list, and cancel contracts.
