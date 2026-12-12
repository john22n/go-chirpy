# Chirpy API reference

All endpoints live under `http://localhost:8080`. Request and response bodies are JSON. Errors return a JSON body with an `error` message.

## Authentication

Most write endpoints need an access token in the `Authorization` header:

```text
Authorization: Bearer <access token>
```

`POST /api/login` returns two tokens:

- `token` is a JWT access token that expires after 1 hour.
- `refresh_token` gets a new access token from `POST /api/refresh` and can be revoked with `POST /api/revoke`. Send it in the same `Bearer` header.

## Endpoints

| Method | Path | Auth | Purpose |
| --- | --- | --- | --- |
| GET | `/api/healthz` | none | Health check |
| POST | `/api/users` | none | Create a user |
| PUT | `/api/users` | access token | Change your email and password |
| POST | `/api/login` | none | Log in and get tokens |
| POST | `/api/refresh` | refresh token | Get a new access token |
| POST | `/api/revoke` | refresh token | Revoke a refresh token |
| POST | `/api/chirps` | access token | Create a chirp |
| GET | `/api/chirps` | none | List chirps |
| GET | `/api/chirps/{chirpID}` | none | Get one chirp |
| DELETE | `/api/chirps/{chirpID}` | access token | Delete your own chirp |
| POST | `/api/polka/webhooks` | Polka API key | Upgrade a user to Chirpy Red |
| GET | `/admin/metrics` | none | Show file server hit count |
| POST | `/admin/reset` | none | Reset hits and delete all users (see [warning](#reset)) |
| GET | `/app/` | none | Serve static files |

## Users

### Create a user

`POST /api/users`

```json
{ "email": "lane@example.com", "password": "04234" }
```

Returns `201 Created`:

```json
{
  "id": "50746277-23c6-4d85-a890-564c0044c2fb",
  "created_at": "2026-12-12T10:00:00Z",
  "updated_at": "2026-12-12T10:00:00Z",
  "email": "lane@example.com",
  "is_chirpy_red": false
}
```

### Update your user

`PUT /api/users` with an access token. Send both fields; the server replaces both.

```json
{ "email": "new@example.com", "password": "new-password" }
```

Returns `200 OK` with the updated user, in the same shape as above. A missing or invalid token returns `401`.

### Log in

`POST /api/login`

```json
{ "email": "lane@example.com", "password": "04234" }
```

Returns `200 OK` with the user plus both tokens:

```json
{
  "id": "50746277-23c6-4d85-a890-564c0044c2fb",
  "created_at": "2026-12-12T10:00:00Z",
  "updated_at": "2026-12-12T10:00:00Z",
  "email": "lane@example.com",
  "is_chirpy_red": false,
  "token": "<jwt>",
  "refresh_token": "<refresh token>"
}
```

A wrong password returns `401`.

### Refresh an access token

`POST /api/refresh` with `Authorization: Bearer <refresh token>` and no body.

Returns `200 OK`:

```json
{ "token": "<new jwt>" }
```

A revoked, expired, or unknown refresh token returns `401`.

### Revoke a refresh token

`POST /api/revoke` with `Authorization: Bearer <refresh token>` and no body. Returns `204 No Content`.

## Chirps

A chirp looks like this:

```json
{
  "id": "94b7e44c-3604-42e3-bef7-ebfcc3efff8f",
  "created_at": "2026-12-12T10:05:00Z",
  "updated_at": "2026-12-12T10:05:00Z",
  "body": "Hello, world!",
  "user_id": "50746277-23c6-4d85-a890-564c0044c2fb"
}
```

### Create a chirp

`POST /api/chirps` with an access token. The author comes from the token.

```json
{ "body": "Hello, world!" }
```

Returns `201 Created` with the chirp. A body longer than 140 UTF-8 bytes returns `400`. The words "kerfuffle", "sharbert", and "fornax" are replaced with `****`, ignoring case.

### List chirps

`GET /api/chirps` returns a JSON array of chirps, or `[]` if none match. You can combine both query parameters:

| Parameter | Behavior |
| --- | --- |
| `author_id` | Limit results to one user's UUID. An invalid UUID returns `400`. Omit it or leave it empty for all authors. |
| `sort` | `desc` lists newest first by `created_at`. `asc`, omitted, and unrecognized values list oldest first. |

For example, `GET /api/chirps?author_id=50746277-23c6-4d85-a890-564c0044c2fb&sort=desc` lists that author's chirps newest first.

### Get one chirp

`GET /api/chirps/{chirpID}` returns the chirp, or `404` if it does not exist.

### Delete a chirp

`DELETE /api/chirps/{chirpID}` with an access token. Returns `204 No Content`.

Deleting someone else's chirp returns `403`, and a chirp that does not exist returns `404`.

## Webhooks

### Polka

`POST /api/polka/webhooks` with `Authorization: ApiKey <POLKA_KEY>`.

```json
{
  "event": "user.upgraded",
  "data": { "user_id": "50746277-23c6-4d85-a890-564c0044c2fb" }
}
```

For `user.upgraded`, the server sets the user's `is_chirpy_red` to `true` and returns `204`, or `404` if the user does not exist. Any other event returns `204` and changes nothing. A missing or wrong key returns `401`.

## Admin

### Metrics

`GET /admin/metrics` shows how many requests `/app/` has served since the server started.

### Reset

**Use only with a disposable database.** With `PLATFORM=dev`, `POST /admin/reset` resets the hit count and deletes all users, their chirps, and their refresh tokens. Any other platform returns `403 Forbidden` without changing the counter or database.
