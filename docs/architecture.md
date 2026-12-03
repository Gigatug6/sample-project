# Architecture

```
browser ──► frontend (nginx) ──/api──► backend (Go) ──► db (PostgreSQL)
             serves the Vue SPA          stateless         one instance, volume
```

## Components

| Component | Tech | Responsibility |
| --- | --- | --- |
| `frontend` | Vue 3, Pinia, Vue Router, markdown-it | UI, client-side routing, Markdown rendering (sanitised with DOMPurify) |
| `backend` | Go, chi, pgx | JSON API, authentication, tutorial storage |
| `db` | PostgreSQL 17 | users and tutorials |

In development, Vite's dev server plays the role of nginx and proxies `/api` to the backend. The browser therefore always talks to a single origin, so no CORS configuration is needed.

## Backend

```
cmd/server/main.go      wiring: config -> db -> migrations -> seed -> HTTP server (graceful shutdown)
internal/config         environment variables; every secret also accepts a NAME_FILE variant
internal/db             connection pool (with retry), embedded SQL migrations
internal/auth           bcrypt, JWT (HS256), session cookie helpers
internal/middleware     auth guard, JSON content-type guard, body size limit, request logging
internal/handlers       routes and handlers
internal/tutorials      Markdown parser and idempotent database seeder
migrations/             numbered SQL files, embedded with go:embed
content/tutorials/      tutorial Markdown files, embedded with go:embed
```

### Startup sequence

1. Load configuration (secrets from `*_FILE` when present).
2. Connect to PostgreSQL, retrying for up to 60 s (in Swarm the database may start later).
3. Apply migrations. The migration library takes a PostgreSQL advisory lock, so several replicas starting simultaneously are safe.
4. Seed tutorials from the embedded Markdown (upsert in one transaction, also under an advisory lock).
5. Serve HTTP.

### API

| Method | Path | Auth | Description |
| --- | --- | --- | --- |
| GET | `/api/health` | no | Liveness. Returns the container hostname (used to show load balancing). Does not touch the DB. |
| GET | `/api/ready` | no | Readiness. Pings the database. |
| POST | `/api/auth/register` | no | Create an account and log in |
| POST | `/api/auth/login` | no | Log in (sets the session cookie) |
| POST | `/api/auth/logout` | no | Clear the cookie |
| GET | `/api/auth/me` | yes | Current user |
| GET | `/api/preferences` | yes | Saved preference overrides of the user, `{key: value}` |
| PUT | `/api/preferences` | yes | Merge `{"values": {key: value}}` (keys must be declared tutorial variables, values must match their type; all-or-nothing) |
| DELETE | `/api/preferences/{key}` | yes | Reset one preference |
| DELETE | `/api/preferences` | yes | Reset all preferences |
| GET | `/api/tutorials` | no | List tutorials (public) |
| GET | `/api/tutorials/{slug}` | no | One tutorial with all its steps (public) |

### Authentication and security

- Passwords are hashed with bcrypt (8 to 72 characters).
- The session is a signed JWT stored in an **httpOnly, SameSite=Lax** cookie; JavaScript never sees it. The `Secure` flag is controlled by `COOKIE_SECURE` (false for the plain-HTTP lab, true behind TLS).
- Sessions are stateless, so any backend replica can serve any user (no sticky sessions needed in a cluster).
- Mutating requests must be `application/json`, which, together with SameSite, blocks simple cross-site form posts.
- Login errors are generic and the timing for unknown emails is equalised.
- Request bodies are limited to 1 MiB.

### Configuration

| Variable | Default | Notes |
| --- | --- | --- |
| `DB_HOST` / `DB_PORT` / `DB_NAME` / `DB_USER` | `db` / `5432` / `tutorials` / `tutorials` | |
| `DB_PASSWORD` or `DB_PASSWORD_FILE` | required | |
| `JWT_SECRET` or `JWT_SECRET_FILE` | required, 16+ chars | |
| `JWT_TTL_HOURS` | `24` | |
| `COOKIE_SECURE` | `false` | |
| `PORT` | `8080` | |

## Reader preferences

Tutorials can declare customisable variables (`variables:` in `tutorial.yml`, stored as JSON in `tutorials.variables`). The Preferences page lets readers override them, and the browser applies them when a step is rendered.

- **Anonymous readers:** overrides live in a browser cookie (`tutorial_prefs`) only. Nothing is stored on the server.
- **Logged-in readers:** overrides are also saved in PostgreSQL (`user_preferences`), so they follow the user across browsers. The cookie stays as a local copy.
- **Sync:** when a user is known (page load with a session, login, sign-up) the frontend merges cookie and account. The account wins on conflicts; values set while anonymous that the account lacks are uploaded. Later changes are saved to the account in batches (500 ms debounce).
- **Validation:** the server accepts only keys declared by a tutorial, with values matching the variable's type pattern (`backend/internal/tutorials/variables.go`); the same patterns exist in `frontend/src/preferences.ts`.

See [adding-tutorials.md](adding-tutorials.md#customisable-values-variables-and-preferences).

## Database schema

- `users(id uuid, email unique lowercase, password_hash, created_at)`
- `tutorials(id, slug unique, title, summary, category, position, variables jsonb, updated_at)`
- `tutorial_steps(id, tutorial_id -> tutorials, position, title, body_md)`
- `user_preferences(user_id -> users, key, value, updated_at, primary key (user_id, key))`, deleted with the user

## Production on Docker Swarm

See [`deploy/swarm/stack.yml`](../deploy/swarm/stack.yml): `frontend` x2 (port 80 via the routing mesh), `backend` x3, `db` x1 pinned to a labelled node, secrets for passwords, rolling updates with automatic rollback. The database is deliberately a single instance; high availability for PostgreSQL is out of scope for the first tutorial.
