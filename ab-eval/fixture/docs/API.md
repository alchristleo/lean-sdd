# API

All bodies are JSON. Errors are `{"error": "<message>"}`.

## Warehouses

- `GET /warehouses` returns `{"warehouses": [...]}` sorted by code.
- `PUT /warehouses/{code}` with `{"name": "...", "capacity": 100}` creates or replaces a warehouse. The code must match `^[A-Z][A-Z0-9-]{1,15}$`.
- `GET /warehouses/{code}` returns one warehouse, or 404 `warehouse not found`.
- `DELETE /warehouses/{code}` returns 204. It returns 409 while the warehouse still holds items.

## Items

- `POST /items` with `{"id": "...", "name": "...", "warehouse": "MAIN", "qty": 3, "tags": ["a"]}` returns 201. It returns 409 when the warehouse is full and 404 when the warehouse does not exist.
- `GET /items?warehouse=MAIN` lists items, sorted by id. Without the parameter it lists all items.
- `GET /items/{id}` and `DELETE /items/{id}`.

## Reports

- `GET /reports/warehouse-totals` returns `{"totals": [{"warehouse": "MAIN", "items": 2, "units": 7, "capacity": 100}]}`.
