# CLAUDE.md

Development guidelines for this project. Read them before changing anything.

## What this project is

A reusable full-stack platform that serves step-by-step technology tutorials. The first tutorial builds a Docker Swarm cluster on VirtualBox Debian VMs and deploys this very project on it. The platform is meant to be reused for other technologies, so keep it generic: tutorial content, not code, should differ between topics.

- **Backend:** Go (`chi`, `pgx`, `golang-migrate`), JWT in an httpOnly cookie
- **Frontend:** Vue 3 + TypeScript + Vite + Pinia (nginx in production)
- **Database:** PostgreSQL 17
- **Deployment:** Docker Swarm (`deploy/swarm/`), done manually by the owner on VMs

Layout and design details: `README.md`, `docs/architecture.md`, `docs/development.md`, `docs/adding-tutorials.md`, `docs/virtualbox-lab.md`.

## Language

- **Everything in the repository is in English:** code, identifiers, comments, commit messages, docs, UI text, tutorial content.
- Talk to the owner in the language they use in the conversation (they write French).

## Hard rules

1. **Nothing is installed on the host.** The only host requirement is Docker (+ Compose). Run Go, Node, `psql`, `migrate`, linters, etc. in containers (`make` targets, `docker compose run/exec`, or throwaway `docker run --rm`). Caches and `node_modules` live in Docker volumes. When a container writes files into the repo, run it with `--user $(id -u):$(id -g)` so they are not owned by root.
2. **The repository is public.** Never commit secrets, real passwords, tokens or personal data. `.env` is git-ignored; only `.env.example` (dev-only values) is tracked. Production secrets are Docker secrets read through `*_FILE` variables.
3. **Do not commit or push unless asked.** Do not run destructive commands (`make clean`, `docker volume rm`, `down -v`) without asking.
4. **Mind the owner's memory.** The owner often has VirtualBox VMs running. Start the dev stack only when needed and run `make down` when done (it keeps data).

## Everyday commands

```bash
make init         # one-off: .env + resolve Go/Node dependencies in containers
make up / down    # dev stack with hot reload (frontend :5173, API :8080)
make test         # go test ./... + vue-tsc type-check, in containers
make lint         # go vet
make psql         # SQL shell
make build-prod   # production images
```

Before finishing a change: `gofmt` clean (`docker run --rm -v $PWD/backend:/app -w /app golang:1.26-alpine gofmt -l .` prints nothing), `go vet`, `go test`, `npm run typecheck`, and a frontend `npm run build` if the frontend changed.

## Backend conventions (Go)

- Standard layout: `cmd/server` wiring only; logic in `internal/<package>`. Handlers live in `internal/handlers`, one file per area, methods on `API`.
- Config comes from environment variables. Every secret supports a `NAME_FILE` variant (Docker secrets) via `internal/config`. Add new settings there, never read `os.Getenv` elsewhere.
- Errors: wrap with `fmt.Errorf("...: %w", err)`; return generic messages to clients, never leak internals. Log with `log/slog`.
- SQL: always parameterised (`$1`), never string-built. Use transactions for multi-statement writes.
- The service must stay **stateless** (sessions are JWT cookies) and safe to run as several replicas: startup tasks (migrations, seeding) must be idempotent and lock-protected.
- `/api/health` is a liveness probe and must **not** touch the database (otherwise a DB outage makes Swarm restart healthy replicas). DB checks belong in `/api/ready`.
- Public vs authenticated: tutorials are public; routes needing a session go in the `RequireAuth` group in `internal/handlers/handlers.go`.
- Add tests next to the code (`*_test.go`). Prefer table-driven tests. `internal/tutorials/content_test.go` validates the real embedded tutorials.

## Database migrations

- Files in `backend/migrations/`, numbered: `NNNN_name.up.sql` **and** `NNNN_name.down.sql`. Every migration must have a working rollback.
- Never edit a migration that was already deployed: add a new one.
- Migrations are applied automatically at backend startup (embedded). A newer database cannot be used by an older image, so a rollback means `down` first, then the older image. Procedure: `docs/development.md`.
- Test both directions on the dev database (up, `down 1`, up again) with the `migrate/migrate` image as described in `docs/development.md`, and remove the tool image afterwards.

## Frontend conventions (Vue)

- `<script setup lang="ts">`, strict TypeScript, no `any`. Keep API types in `src/api/client.ts` in sync with the backend JSON.
- State in Pinia stores (`src/stores`), views in `src/views`, one `fetch` wrapper (`src/api/client.ts`) with `credentials: 'include'`. The JWT is httpOnly: JavaScript never touches it.
- Markdown is rendered with `markdown-it` (raw HTML disabled) and sanitised with DOMPurify. Never render unsanitised HTML.
- Plain hand-written CSS in `src/styles/main.css`, light/dark via CSS variables. No UI framework.
- In dev, Vite proxies `/api`; in production nginx does. The browser only ever talks to one origin, so no CORS config.

## Tutorials (the content)

Full guide: `docs/adding-tutorials.md`. Essentials:

- A tutorial is a folder `backend/content/tutorials/<slug>/` with `tutorial.yml` and ordered `NN-name.md` steps (front matter `title:`). Content is embedded in the binary and upserted into PostgreSQL at startup, so **changing a tutorial requires rebuilding the backend image**.
- Never hard-code environment-specific values (host names, IPs, ports, user names) in a step. Declare a **variable** in `tutorial.yml` and write `{{key}}` in the Markdown. Readers customise them on the Preferences page (cookie for anonymous readers, also saved in `user_preferences` when logged in).
- Variable types and their value patterns exist **twice** and must stay in sync: `backend/internal/tutorials/variables.go` and `frontend/src/preferences.ts`. They are strict on purpose (values are pasted into shell commands).
- Go template syntax in commands (`{{ .Spec.Labels }}`, `{{.ID}}`) is left untouched: only `{{lowercase_key}}` is substituted.
- Write for someone following along on real VMs: state the goal, give copy-pasteable commands, show the expected output, add a "verify" part to each step that changes something, explain why.
- Tutorials describe commands that were not all run by the author on a real cluster: when a step changes, say what was and was not verified.

## Docker / Swarm

- Dev: `docker-compose.yml` (bind mounts, hot reload). Production: `deploy/swarm/stack.yml` and `registry.yml`. Keep both consistent when adding a service or an environment variable.
- Images are referenced as `127.0.0.1:5000/<name>:<tag>` (private registry in the cluster). Use a **new tag** for each deployment and update the tutorial steps if the procedure changes.
- The database is a single instance pinned to the node labelled `db=true` (intentional simplification, documented in the tutorial). Stateful services need placement constraints.
- Validate stack files without a cluster: `docker stack config -c deploy/swarm/stack.yml`.

## Documentation

- Update the docs in the same change as the code: `docs/architecture.md` (API table, schema, behaviour), `docs/development.md` (workflow), `docs/adding-tutorials.md` (content format), `README.md` (quick start).
- Keep `docs/virtualbox-lab.md` as the single reference of the VirtualBox lab; tutorials reuse it.

## Definition of done

- Works in the dev stack (`make up`), tests and type-check pass, formatting is clean.
- New API behaviour is covered by a test or exercised with `curl` against the running stack.
- Migrations have a tested rollback.
- Docs updated; no secrets added; nothing committed unless the owner asked.
- Say clearly what was verified and what was not (for example Swarm behaviour that was only validated with `docker stack config`).
