# Development workflow

The only host requirement is **Docker with the Compose plugin**. Go, Node and PostgreSQL all run in containers; dependencies and caches live in Docker volumes.

## First run

```bash
make init   # creates .env from .env.example, runs `go mod tidy` and `npm install --package-lock-only` in throwaway containers
make up
```

`make init` runs the containers with your user id, so generated files (`go.sum`, `package-lock.json`) are owned by you, not root.

## Daily use

| Command | Description |
| --- | --- |
| `make up` / `make down` | Start / stop the stack (the database volume is kept) |
| `make logs` | Follow all logs |
| `make test` | Go tests + frontend type-check, in containers |
| `make lint` | `go vet` |
| `make psql` | SQL shell in the database container |
| `make build-prod` | Build the production images locally |
| `make clean` | Stop and **delete all volumes** (database included) |

## Hot reload

- **Backend:** [air](https://github.com/air-verse/air) rebuilds and restarts on changes to `.go`, `.sql`, `.md` and `.yml` files. Editing a tutorial Markdown file re-seeds the database automatically.
- **Frontend:** Vite HMR. File watching uses polling so it also works on WSL2 and shared folders.

## Adding dependencies

```bash
# Go
docker compose run --rm --user $(id -u):$(id -g) -e HOME=/tmp -e GOCACHE=/tmp/gocache -e GOPATH=/tmp/gopath backend go get <module>

# Node (the node_modules folder is a Docker volume; run npm inside the container)
docker compose exec frontend npm install <package>
```

Then rebuild if needed: `docker compose up -d --build`.

## Database changes

Add a new numbered pair in `backend/migrations/`, e.g. `0003_progress.up.sql` and `0003_progress.down.sql`. Migrations are applied automatically at backend startup.

## Resetting

```bash
make clean && make up
```
