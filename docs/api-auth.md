# API Authentication

Token-only authentication for the mobile/app JSON API. Implemented from [`api-auth-implementation-plan.md`](api-auth-implementation-plan.md) to match the contract in `migrate_docs/API.md` and `migrate_docs/mobile-auth.md`.

The API uses bearer tokens only: no session cookie auth, no CSRF, no Sanctum package. Web session authentication (`/login`, `/logout`, the dashboard) is unchanged and shares nothing with these endpoints.

## Endpoints

| Method | Path | Auth | Success |
|---|---|---|---|
| `POST` | `/api/register` | None | `201` with `message`, `user`, `token`, `token_type` |
| `POST` | `/api/login` | None | `200` with the same body |
| `POST` | `/api/logout` | Bearer token | `200 {"message":"Logged out successfully."}` |
| `GET` | `/api/user` | Bearer token | `200` with the user model |

Send `Content-Type: application/json` and `Accept: application/json` on requests, and `Authorization: Bearer <token>` on protected ones.

### Register and login request fields

| Field | Type | Required | Rules |
|---|---|---|---|
| `name` | string | Register only | Required, max 255 |
| `email` | string | Yes | Required, valid email, max 255; register also checks uniqueness ignoring case |
| `password` | string | Yes | Register: `rule.Password` (min 8) and `hash.Password` (≤ 72 bytes). Login: non-empty |
| `device_name` | string | No | Max 255; stored as the token name, defaults to `mobile` |

### Success body

```json
{
  "message": "Registration successful.",
  "user": { "id": 1, "name": "Jane Doe", "email": "jane@example.com" },
  "token": "1|plain-text-token",
  "token_type": "Bearer"
}
```

`user` carries only `id`, `name`, and `email`. The plain `token` is returned once, at issuance, and never again.

### Error bodies

| Status | Body |
|---|---|
| `401` | `{"message":"The provided credentials are incorrect."}` — wrong password and unknown email return the identical body |
| `401` | `{"message":"Unauthenticated."}` — missing, malformed, revoked, or unknown bearer token on any protected endpoint |
| `422` | Laravel's validation shape: `{"message":"...","errors":{"field":["..."]}}` |
| `429` | `{"message":"Too Many Attempts."}` plus a `Retry-After` header — see [Login throttling](#login-throttling) |

`GET /api/user` returns the user model directly (not wrapped in `data`), with `password` and `remember_token` hidden by their `json:"-"` tags.

## Token model

- **Format:** `id|plain-secret`. The secret is 32 random bytes from `crypto/rand`, hex-encoded.
- **Storage:** only `sha256(hex-secret)` is written to `personal_access_tokens.token` (unique). The plain token exists only in the register/login response.
- **Lifetime:** tokens have full access and do not expire. There are no abilities or expiry columns, because the documented contract never uses them.
- **Revocation:** `POST /api/logout` deletes only the row matching the presented `id` + hash, so other devices' tokens stay valid.

Schema (`0001_01_01_000003_create_personal_access_tokens_table`):

| Column | Type | Notes |
|---|---|---|
| `id` | bigint primary key | Token id — the prefix of the bearer token |
| `user_id` | bigint, FK → `users.id` | Cascade delete |
| `name` | string | Device name (`device_name`, default `mobile`) |
| `token` | string, unique | SHA-256 hex hash of the secret |
| `last_used_at` | nullable timestamp | Reserved; no handler writes it yet |
| `created_at`, `updated_at` | timestamps | |

## Code map

| File | Responsibility |
|---|---|
| `database/migrations/0001_01_01_000003_create_personal_access_tokens_table.go` | Table; registered in `database/migrations/migrations.go` |
| `models/personal_access_token.go` | `models.PersonalAccessToken` (hash tagged `json:"-"`) |
| `handlers/auth/tokens.go` | Issue, parse, constant-time lookup, revoke, the `Guard`, and the shared response body |
| `handlers/auth/auth.go` | `Register`, `Login`, `Logout`, `CurrentUser`, input forms, throttling, email lookup |
| `routes/api.go` | Public routes and the guarded group |
| `tests/feature/api_auth_test.go` | Feature tests |

### Request guard

`Guard` is a plain function `func(*web.Request) (*models.User, error)` attached with `auth.Via(apiauth.Guard)`:

1. Parse the bearer value on `|`. Empty token, missing separator, extra separator, non-positive or non-numeric id, empty secret, or a secret over 128 bytes rejects **without a database query**.
2. Load the token row by id; a missing row means guest.
3. Compare the stored hash with `sha256(secret)` using `subtle.ConstantTimeCompare`; a mismatch means guest.
4. Load the owning user; a missing row means guest.

Any `nil, nil` result becomes `401 {"message":"Unauthenticated."}` through `auth.Via`. A real database failure surfaces as a 500 instead of silently treating the request as a guest.

Routes in `routes/api.go`:

```go
route.Post("/register", apiauth.Register)
route.Post("/login", apiauth.Login)

route.Middleware(auth.Via(apiauth.Guard)).Group(func(route *routing.Router) {
	route.Post("/logout", apiauth.Logout)
	route.Get("/user", apiauth.CurrentUser)
})
```

Future custom exercise and routine endpoints join the guarded group. The API stack adds no session or CSRF middleware and renders every error as JSON.

## Email handling

- Both forms tag `email` with `transform:"lowercase"`, so input is normalized before validation, lookup, and storage — registration stores the lowercase address.
- Register enforces uniqueness with `rule.Unique("users", "email").IgnoreCase()`, so mixed-case duplicates are rejected on any database collation.
- Login finds users with `LOWER(email) = LOWER(?)`, so accounts created before normalization (or with mixed case) still authenticate.
- If two registrations race past the validation-time check, the unique index rejects the second insert and `db.IsUniqueViolation` translates it into the same field-level `422` on `email` instead of a `500`.

## Login throttling

Mirrors `handlers/sessions.Store`, using the `rate` package directly rather than the web form's `tooMany.On(...)` field error:

- Limit: 5 attempts per minute, keyed by `login:<normalized email>|<request IP>`.
- The limit is checked **before** credentials are verified; a failed attempt calls `rate.Hit`, a successful login calls `rate.Clear`.
- Over the limit, the raw `*rate.TooManyAttemptsError` goes to `web.Fail`, which renders the standard JSON `429` with `Retry-After` (plus `X-Ratelimit-Limit`, `X-Ratelimit-Remaining`, and `X-Ratelimit-Reset`) headers.

## Tests

`tests/feature/api_auth_test.go` covers:

- Register: `201` body, password stored as a bcrypt hash, stored token is the SHA-256 hash of the plain secret, returned token authenticates `GET /api/user`, email normalization, `422` field errors for `name`/`email`/`password`/`device_name`, duplicate emails including mixed case, and `device_name` defaulting to `mobile`.
- Duplicate-race: concurrent registrations with one email must produce exactly one `201` and `422`s otherwise — never a server error.
- Login: a distinct token per login, identical generic `401` for wrong password and unknown email, mixed-case input and mixed-case stored emails, `429` + `Retry-After` after five failures, and a successful login clearing the counter.
- Protected endpoints: missing, malformed, non-numeric-id, multi-separator, empty-secret, oversized-secret, unknown-id, and wrong-secret tokens all return the `401` JSON body.
- Logout revokes only the presented token; a second token for the same user keeps working.
- `GET /api/user` omits `password` and `remember_token`.
- Web sessions do not authenticate API calls, bearer tokens do not authenticate web pages, and `GET /api/version` still works.

## Verification

```sh
go test ./...        # full suite passes
go vet ./...
gofmt -l .           # clean
laravel migrate      # applied; migrate:status shows the migration as ran
laravel route:list   # /api/register, /api/login, /api/logout, /api/user
```

The endpoints were also smoke-tested against `laravel serve` with curl (register → mixed-case login → `GET /api/user` → invalid token `401` → logout → `401`).

## Notes

- **429 body:** `API.md` does not specify one for login throttling, so the framework's standard JSON `429` is returned. Confirm with the mobile client if a custom message is needed.
- **Existing users:** accounts created before this change log in normally; no backfill was required.
- **Out of scope:** custom exercise/routine endpoints (they reuse this guard), email verification, password reset, roles/permissions in API responses, and web register pages.
- **Schema dumps:** if deployments later switch to embedded schema dumps under `database/schema`, add this migration before regenerating them.
