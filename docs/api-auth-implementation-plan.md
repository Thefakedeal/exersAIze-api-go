# API Auth Implementation Plan

Implementation plan for the mobile/app authentication API described in `migrate_docs/API.md` and `migrate_docs/mobile-auth.md`:

- `POST /api/register` — create a user, hash the password, issue an access token.
- `POST /api/login` — verify credentials and issue a new access token.
- `POST /api/logout` — revoke only the bearer token used on the request.
- `GET /api/user` — return the authenticated user (required by the mobile session-restore flow and the auth guard).

The API is token-only: no session cookie auth, no CSRF, no Sanctum package. The installed framework docs (`docs/authentication.md`, "Stateless authentication") recommend a custom request guard with `auth.Via(guard)` and a hashed token table, which is what this plan uses.

## Scope

In scope:

- `personal_access_tokens` migration and model.
- Token generation, hashing, parsing, lookup, and revocation.
- Stateless bearer-token request guard.
- Register, login, logout, and current-user handlers.
- API route wiring and middleware.
- Login throttling and feature tests.

Out of scope:

- Web login/register pages and frontend changes.
- Custom exercise and routine endpoints (they will reuse the guard created here).
- Email verification, password reset, roles/permissions in API responses.

## Response and token contract

- `POST /api/register` → `201` with `message`, `user` (`id`, `name`, `email` only), `token`, `token_type: "Bearer"`.
- `POST /api/login` → `200` with the same shape; incorrect credentials return `401 {"message":"The provided credentials are incorrect."}` without revealing whether the email exists.
- `POST /api/logout` → `200 {"message":"Logged out successfully."}`.
- `GET /api/user` → user model with `password` and `remember_token` hidden.
- Protected endpoints return `401 {"message":"Unauthenticated."}` for missing, malformed, or invalid bearer tokens.
- Token format: `id|plain-secret`. Only the SHA-256 hash of the plain secret is stored in `personal_access_tokens.token`; the plain token is returned once at issuance.
- Tokens default to full access and do not expire; logout revokes only the presented token, leaving other devices' tokens valid.

## Technical approach

### Schema and model

Add a forward-only migration `database/migrations/0001_01_01_000003_create_personal_access_tokens_table.go` and register it in `database/migrations/migrations.go`.

Minimal columns:

- `id` primary key
- `user_id` indexed (foreign key to `users.id`)
- `name` string (device name)
- `token` string, unique (SHA-256 hex hash)
- `last_used_at` nullable timestamp (optional; may stay unset if unused by handlers)
- `created_at`, `updated_at`

Abilities and expiry columns are omitted because every token has full access and tokens do not expire in the documented contract.

Add `models/personal_access_token.go` with matching fields and `json:"-"` on the token hash.

### Token issue, parse, lookup, revoke

Place token helpers next to the API auth handlers (for example, `handlers/auth/tokens.go`):

- **Issue:** generate 32 random bytes with `crypto/rand`, encode as hex/base64url; insert row with SHA-256 hash; return `fmt.Sprintf("%d|%s", row.ID, plain)`.
- **Parse:** split the bearer value on `|`. Reject without any database query when the token is empty, has no separator, has more than one separator, has a non-positive/non-numeric id, or has an empty or excessively large secret.
- **Lookup:** load token by id, hash the supplied secret, compare with `subtle.ConstantTimeCompare`, then load the owning user. Any failure returns `nil` (guest → `401`).
- **Revoke:** parse the bearer token, hash the secret, and delete only the matching row (`id` + `token` hash match).

The guard is a function `func(*web.Request) (*models.User, error)` using `r.BearerToken()`; routes attach it with `auth.Via(guard)`.

### Email normalization

- Normalize `email` to lowercase in register and login, matching `handlers/sessions` behavior.
- Store the normalized email on registration.
- Use `rule.Unique("users", "email").IgnoreCase()` on register and a case-insensitive lookup on login so existing users created with mixed case still authenticate.

### Duplicate-email race

- Keep the validation-time unique check for normal `422` responses.
- On user insert failure, detect the unique violation with `db.IsUniqueViolation(err)` and translate it into the same field-level `422` error on `email` instead of returning `500`.

### Handlers (`handlers/auth`)

Keep handlers lean and separate from the Inertia `handlers/sessions` package.

- **Register:** validate `name` (required, max 255), `email` (required, email, max 255, unique ignoring case), `password` (required, `rule.Password`, `hash.Password`), `device_name` (optional, max 255, default `mobile`). Hash password with `hash.Make`, create user, issue token, return documented `201`.
- **Login:** validate `email` and `password` plus optional `device_name`. Look up user case-insensitively; verify with `hash.Check`; on any mismatch return the generic `401` message. Apply throttling before checking credentials, and clear the counter on success. Create a token and return documented `200`.
- **Logout:** requires the guard; revoke only the presented token and return the documented `200` message.
- **Current user:** requires the guard; return `models.CurrentUser(r)` directly.

### Login throttling

Use the existing `rate` package, mirroring `handlers/sessions.Store`:

- Limit: 5 attempts per minute, keyed by normalized email + request IP.
- On over-limit, pass `*rate.TooManyAttemptsError` directly to `web.Fail` so the API returns `429 Too Many Requests` with the standard JSON error body and `Retry-After` headers.
- Do not use `tooMany.On(...)`, which is the web/Inertia field-error form.
- Clear attempts after a successful login.

### Routes

In `routes/api.go`:

- Public: `POST /register`, `POST /login`.
- Guarded group (`auth.Via(guard)`): `POST /logout`, `GET /user`.
- Future custom exercise/routine routes join the guarded group.

API routes must not add session or CSRF middleware.

## Implementation tasks in order

1. **Migration and model** — add `personal_access_tokens` migration, register in `migrations.All`, add `models.PersonalAccessToken`.
2. **Token helpers and guard** — implement issue, parse, lookup, revoke, and the `auth.Via`-compatible guard.
3. **Register handler** — validation, normalization, unique-race handling, user creation, token issuance, `201` response.
4. **Login handler** — validation, throttling, credential check with generic `401`, token issuance, `200` response.
5. **Logout and current-user handlers** — revoke current token; return authenticated user.
6. **Route wiring** — wire public and guarded endpoints.
7. **Feature tests** — add `tests/feature/api_auth_test.go`.
8. **Run migrations and verify** — apply the migration locally and run the full test suite.

Tasks 3, 4, and 5 can be implemented in parallel after tasks 1 and 2.

## Tests

Using `tests.New(t)`:

- Register success returns `201` with the documented body; password is hashed in the database; returned token authenticates protected requests.
- Register validation errors (`name`, `email`, `password`, `device_name`) return `422` with field errors.
- Duplicate email returns `422` on `email`, including mixed-case duplicates and the unique-violation race path.
- Default `device_name` is `mobile`; supplied `device_name` is stored.
- Login success returns a new token distinct from previously issued tokens.
- Wrong password and unknown email both return the same generic `401` message.
- Mixed-case email input authenticates against a lowercase stored email.
- Repeated failed logins return `429` with `Retry-After`; successful login clears the counter.
- Missing, malformed, non-numeric-id, multi-separator, empty-secret, and unknown tokens return `401` JSON on protected endpoints.
- Logout revokes only the presented token; a second token for the same user still works.
- `GET /api/user` returns the user without `password` or `remember_token`.
- Existing web session auth (`/login`, `/logout`, dashboard) and `GET /api/version` remain unaffected.

## Migrations and verification

- Register the new migration in `database/migrations/migrations.go` so `migrate:status` recognizes it.
- Run `laravel migrate` (or `go run . migrate`) against the local database.
- Run `laravel migrate:status` to confirm the migration is recorded as ran.
- In deployment, the compiled binary runs `./app migrate --force`.
- Tests use `laraveltest.RefreshDatabase` and apply the new migration automatically.
- No embedded schema dump file exists under `database/schema` at the time of planning, so no schema dump regeneration is required.
- Verify with `go test ./...` and `go vet ./...`.

## Acceptance criteria

- All four endpoints match the paths, status codes, request fields, and response bodies in `migrate_docs/API.md`.
- Plain-text tokens are never persisted and are returned only from register/login.
- Tokens are looked up from `Authorization: Bearer`; invalid tokens produce `401 {"message":"Unauthenticated."}`.
- Logout revokes only the current token; other devices stay signed in.
- Registration normalizes and enforces email uniqueness; login does not reveal whether an account exists.
- Repeated failed logins are throttled with a JSON `429` and `Retry-After`.
- Existing web authentication and `/api/version` are unchanged.
- `go test ./...` passes and the migration is applied.

## Risks and notes

- **Throttling contract:** `API.md` does not specify a `429` body for login throttling; the plan returns the framework's standard JSON 429 plus `Retry-After`. Confirm with the mobile client if a custom message is needed.
- **Token leakage:** keep token/hash fields out of JSON and avoid logging bearer headers or token values.
- **Existing users:** users created before this change can log in normally; no backfill is needed.
- **Web register page:** `API.md` mentions web `/register` pages posting to the API, but this repo currently has no register page; that frontend work is separate.
- **Schema dumps:** if deployments switch to embedded schema dumps later, add the new migration before regenerating dumps.
