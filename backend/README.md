# Pixodus backend

JSON API for the Pixodus iPhone app, built with [Laravel for Go](https://laravel.com/go/docs) (`go.laravel.com` v0.4.0, beta).

## Run locally

Needs Go 1.27+. Local development uses SQLite; production targets PostgreSQL.

```sh
cp .env.example .env
go run . key:generate   # if APP_KEY is empty
go run . migrate
go run . db:seed        # creates test@example.com / password
go run . serve
```

`laravel dev` also works and starts a queue worker alongside the server.

## API

| Endpoint | Auth | Purpose |
|---|---|---|
| `POST /api/tokens` | none | Sign in with `email`, `password`, `device_name`; returns a `pxd_` bearer token |
| `DELETE /api/tokens/current` | token | Sign out this device |
| `POST /api/photos/check` | token | Send `sha256` (up to 1,000 lowercase hex hashes); returns the ones already stored |

## Test

```sh
go test ./...
```
