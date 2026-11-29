# stockroom

A small stock-keeping HTTP service. It keeps items in warehouses, in memory.

Run it with `go run ./cmd/stockroom -config config/stockroom.json`.
Run the tests with `go test ./...`.

The default warehouse is created at start-up from `default_warehouse` in the
config file. Set `STOCKROOM_DEFAULT_WAREHOUSE` to override it.

See `docs/API.md` for the endpoints.
