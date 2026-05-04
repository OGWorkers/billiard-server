# Manual Migrations

Backend now uses manual migrations (no auto-migration on server start).

## Environment

Set database DSN via environment:

```env
DATABASE_DSN=host=localhost user=postgres password=admin dbname=billiardb port=5432 sslmode=disable
```

## Commands

Run full migration flow:

```bash
go run ./cmd/migrate up
```

Run only schema migration:

```bash
go run ./cmd/migrate schema
```

Run only data migration scripts:

```bash
go run ./cmd/migrate data
```

Run only seed:

```bash
go run ./cmd/migrate seed
```

## Deploy order

1. Export production env vars (`DATABASE_DSN`, `JWT_SECRET`, etc.).
2. Run migrations manually: `go run ./cmd/migrate up`.
3. Start API server: `go run ./cmd/server`.

## Notes

- `cmd/server` no longer executes migrations automatically.
- If migrations fail, server should not be started until issue is fixed.
