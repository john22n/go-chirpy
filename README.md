# Chirpy

Chirpy is a small Twitter-style JSON API written in Go. Users sign up, log in, and post short messages called chirps. It uses PostgreSQL for storage, JWTs for access tokens, and refresh tokens that the server can revoke.

I built it while working through the [Boot.dev](https://www.boot.dev) "Learn HTTP Servers in Go" course.

## Features

- User accounts with Argon2id-hashed passwords
- JWT access tokens (1 hour) and revocable refresh tokens
- Chirps of up to 140 bytes, with a small profanity filter
- A public feed you can filter by author and sort by creation time
- A "Chirpy Red" membership flag set by a payment webhook from Polka
- A static file server at `/app/` with a hit counter at `/admin/metrics`

See [docs/api.md](docs/api.md) for every endpoint, with request and response examples.

## Why two kinds of tokens?

Chirpy can [verify a signed access token](internal/auth/jwt.go) without looking
up a session in PostgreSQL on every request. The tradeoff is that revoking a
refresh token doesn't invalidate an access token the server already issued.
That token can still work until its one-hour lifetime ends.

When a client [requests a new access token](handle_refresh.go), the
[database query](sql/queries/refresh_tokens.sql) checks both the expiration and
revocation timestamps. Revocation stops the next refresh even if the client
kept a copy of the refresh token.

## Requirements

- Go 1.27.2 or newer
- PostgreSQL 18 or newer for the built-in `uuidv7()` function
- [goose](https://github.com/pressly/goose) to run migrations
- [sqlc](https://sqlc.dev) to regenerate the query code (only when you change SQL)
- [just](https://github.com/casey/just) for the shortcuts in the `justfile` (optional)

## Setup

1. Create a database:

   ```sh
   createdb chirpy
   ```

2. Create a `.env` file in the project root:

   ```sh
   GOOSE_DRIVER=postgres
   GOOSE_DBSTRING=postgres://postgres:postgres@localhost:5432/chirpy?sslmode=disable
   GOOSE_MIGRATION_DIR=sql/schema

   PLATFORM=dev
   SECRET=<a long random string used to sign JWTs>
   POLKA_KEY=<the API key Polka sends with webhooks>
   ```

   Set `GOOSE_DBSTRING` to match your local PostgreSQL credentials. Use a disposable database: with `PLATFORM=dev`, anyone who can reach `POST /admin/reset` can delete every user.

3. Run the migrations:

   ```sh
   just migrate-up
   ```

4. Start the server:

   ```sh
   go run .
   ```

   It listens on `http://localhost:8080`.

## Browse chirps

`GET /api/chirps` lists chirps oldest first by default. Use `sort=desc` for the newest first, or combine it with `author_id` to see one user's latest chirps. Replace the sample UUID with the user's `id`.

```sh
curl 'http://localhost:8080/api/chirps?sort=desc'
curl 'http://localhost:8080/api/chirps?author_id=50746277-23c6-4d85-a890-564c0044c2fb&sort=desc'
```

## Development

Run `go test ./...` without a database or `.env` file. The
[API tests](chirps_test.go) cover malformed author IDs, whole-word filtering
and the 140-byte limit with multibyte text. The [auth tests](internal/auth/)
cover token and password handling. [CI](.github/workflows/ci.yml) runs both
suites on pushes and pull requests.

| Command | What it does |
| --- | --- |
| `go run .` | Start the server |
| `go test ./...` | Run the tests |
| `just migrate-up` | Apply all migrations |
| `just migrate-down` | Roll back the latest migration |
| `just gen` | Regenerate `internal/database` from `sql/queries` with sqlc |
| `just psql` | Open a `psql` shell on the database |

## Project layout

```text
.
├── main.go                 # config, routes, server startup
├── *_handler.go, *.go      # HTTP handlers, one file per feature
├── internal/auth           # password hashing, JWTs, refresh tokens, header parsing
├── internal/database       # sqlc-generated query code (do not edit by hand)
├── sql/schema              # goose migrations
├── sql/queries             # SQL that sqlc turns into Go
└── docs/                   # API reference
```
