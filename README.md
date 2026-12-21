# Exersaize

Exersaize is a full-stack exercise management application. It provides a permission-gated admin dashboard for managing an exercise library — equipment, system exercises, and user-created custom exercises — alongside a bearer-token JSON API consumed by a mobile app.

The web dashboard is server-rendered with Inertia; the API is token-only and shares nothing with the session-based web auth.

## Features

- [Roles & permissions (RBAC)](docs/rbac.md) — role and permission CRUD, user role assignment, and a seeded super-user.
- [API authentication](docs/api-auth.md) — bearer-token register, login, logout, and current-user endpoints for the mobile app.
- [Equipment catalog](docs/equipment.md) — permission-gated equipment CRUD with categories, a JSON-seeded catalog, and a public read-only API.
- [Exercises](docs/exercises-implementation-plan.md) — exercises with typed vocabulary (type, category, difficulty, muscles, track options), permission-gated dashboard CRUD for system exercises, and public read-only API endpoints.
- [Custom exercises](docs/custom-exercises-implementation-plan.md) — per-user exercise ownership with system-content guards, managed through the authenticated API (no dashboard UI).

## Documentation

Project docs live in [`docs/`](docs/):

| Document | Contents |
|---|---|
| [docs/rbac.md](docs/rbac.md) | Permission catalog, roles, super-admin, guards, and routes. |
| [docs/api-auth.md](docs/api-auth.md) | API endpoints, token model, request guard, throttling. |
| [docs/equipment.md](docs/equipment.md) | Equipment schema, API contract, seeder, and frontend. |
| [docs/exercises-implementation-plan.md](docs/exercises-implementation-plan.md) | Exercise schema, enums, handlers, routes, and tests. |
| [docs/custom-exercises-implementation-plan.md](docs/custom-exercises-implementation-plan.md) | Ownership resolution, validation, and system-content guards. |
| `docs/api-auth-implementation-plan.md`, `docs/equipment-implementation-plan.md` | Implementation plans behind the shipped API auth and equipment features. |

Legacy reference material from the original application lives in [`migrate_docs/`](migrate_docs/) (`API.md`, `ARCHITECTURE.md`, `AUTHORIZATION.md`, `DEVELOPMENT.md`, `mobile-auth.md`, and `features/`).

Framework documentation: [Laravel for Go](https://laravel.com/go/docs).

## Tech stack

| Layer | Technology |
|---|---|
| Language | [Go 1.27](https://go.dev/) |
| Backend framework | [Laravel for Go](https://laravel.com/go/docs) (`go.laravel.com` v0.3.0) |
| Authorization | [spatie/laravel-permission-go](https://github.com/spatie/laravel-permission-go) v0.1.3 |
| Database | PostgreSQL and MySQL (both drivers registered in `bootstrap/app.go`) |
| Frontend | [Inertia](https://laravel.com/go/docs/inertia) v3 + [React](https://react.dev/) 19 + [TypeScript](https://www.typescriptlang.org/) |
| Styling | [Tailwind CSS](https://tailwindcss.com/) 4 |
| Build | [Vite](https://vite.dev/) (Vite Plus) with SSR support |
| API auth | Bearer tokens via personal access tokens (no session auth on the API) |
| Background work | Queued jobs, listeners, and scheduled tasks registered in `bootstrap/app.go` |
| Dev tooling | [Air](https://github.com/air-verse/air) live reload, `concurrently` for server/queue/Vite |

## License

Exersaize is open-sourced software licensed under the [MIT license](LICENSE.md).
