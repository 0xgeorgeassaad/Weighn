# Weighn API

![Weighn logo](assets/logo.png)

Weighn (from "weigh in") is a tiny, Twitter-like API for posting short text weighns. This repo is a hobby server that is supposed to back the Weighn website/app and focuses on a clean, minimal HTTP API.

## Highlights

- JWT access tokens + long-lived refresh tokens
- Postgres persistence with migrations via goose
- SQL is defined in [sql/queries](sql/queries) and compiled into Go with sqlc ([sqlc.yaml](sqlc.yaml))
- Static app assets are served at `/app/`
- Simple admin metrics and a dev-only reset endpoint

## Setup

Environment variables (see [.env](.env) on your machine):

- `DB_URL`: Postgres connection string
- `JWT_SECRET`: HMAC secret for access tokens
- `POLKA_KEY`: API key for webhook calls
- `PLATFORM`: set to `dev` to allow `/admin/reset`

Run the server:

```sh
go run .
```

Server listens on `:8080`.

## API

All responses are JSON unless stated otherwise. Error payloads follow:

```json
{ "error": "message" }
```

### Auth

Use the `Authorization` header:

- `Bearer <access_token>` for protected user/weighn endpoints
- `Bearer <refresh_token>` for `/api/refresh` and `/api/revoke`
- `ApiKey <POLKA_KEY>` for `/api/weighns/webhooks`

### Endpoints

#### Health

- `GET /api/healthz` -> `200 OK`, body: `OK` (text/plain)

#### Users

- `POST /api/users`
  - Body: `{ "email": "...", "password": "..." }`
  - Returns: `201` user object

- `POST /api/login`
  - Body: `{ "email": "...", "password": "..." }`
  - Returns: `200` user object + `token` + `refresh_token`

- `PUT /api/users` (requires Bearer access token)
  - Body: `{ "email": "...", "password": "..." }`
  - Returns: `200` updated user object

User response shape:

```json
{
  "id": "uuid",
  "created_at": "timestamp",
  "updated_at": "timestamp",
  "email": "name@example.com",
  "is_chirpy_red": false
}
```

#### Weighns

- `POST /api/weighns` (requires Bearer access token)
  - Body: `{ "body": "text" }`
  - Rules: max length 140; certain profane words are masked with `****`
  - Returns: `201` weighn object

- `GET /api/weighns`
  - Query params:
    - `author_id=<uuid>` to filter by user
    - `sort=desc` for newest-first (default is ascending)
  - Returns: `200` array of weighn objects

- `GET /api/weighns/{weighnID}`
  - Returns: `200` weighn object

- `DELETE /api/weighns/{weighnID}` (requires Bearer access token)
  - Only the owning user can delete
  - Returns: `204 No Content`

Weighn response shape:

```json
{
  "id": "uuid",
  "created_at": "timestamp",
  "updated_at": "timestamp",
  "body": "text",
  "user_id": "uuid"
}
```

#### Tokens

- `POST /api/refresh` (requires Bearer refresh token)
  - Returns: `200` `{ "token": "access_token" }`

- `POST /api/revoke` (requires Bearer refresh token)
  - Returns: `204 No Content`

#### Webhook

- `POST /api/weighns/webhooks` (requires `ApiKey` header)
  - Body:
    ```json
    { "event": "user.upgraded", "data": { "user_id": "uuid" } }
    ```
  - Marks the user as `is_chirpy_red: true`
  - Returns: `204 No Content`

#### Admin

- `GET /admin/metrics` -> `200 OK`, HTML page with file-server hit count
- `POST /admin/reset` -> `200 OK` (only when `PLATFORM=dev`)

## Notes Worth Calling Out

- Access tokens are short-lived (1 hour); refresh tokens live for 60 days.
- The server serves static assets from the repo root under `/app/`.
- Profanity filtering is simple and word-based; it replaces a few hard-coded terms.
