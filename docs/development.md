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

### Rolling a migration back

Every migration has a `.down.sql`. The backend only ever applies migrations forward, so to roll back run the `migrate` CLI in a throwaway container (nothing to install):

```bash
M() { docker run --rm --network sample-project_default -v $PWD/backend/migrations:/migrations:ro \
  migrate/migrate -path /migrations \
  -database "postgres://tutorials:devpassword@db:5432/tutorials?sslmode=disable" "$@"; }

M version      # current version
M down 1       # undo the last migration (drops its data!)
M up 1         # apply it again
```

Careful:

- The backend re-applies pending migrations at its next start, so after a `down` it will migrate forward again unless you also start an older image.
- An **older image cannot start on a newer database**: if `schema_migrations` says version 4 and the binary only knows migrations up to 3, `migrate` fails at startup. So, to go back to an older version, roll the **database back first**, then the image.

### Rolling back in a Swarm cluster

The overlay network is not attachable, so use `psql` inside the database container instead of the `migrate` CLI. Example: go from version 4 back to 3 (undo `0004_user_preferences`):

```bash
# 1. on the manager: stop the backend so no replica re-applies the migration
docker service scale tutorials_backend=0

# 2. on the node running the database
docker exec -i $(docker ps -q -f name=tutorials_db) psql -U tutorials -d tutorials \
  < backend/migrations/0004_user_preferences.down.sql      # or paste the SQL
docker exec -i $(docker ps -q -f name=tutorials_db) psql -U tutorials -d tutorials \
  -c "UPDATE schema_migrations SET version = 3, dirty = false;"

# 3. on the manager: previous image, then start the replicas again
docker service update --image 127.0.0.1:5000/tutorials-backend:<old-tag> tutorials_backend
docker service scale tutorials_backend=3
```

## Resetting

```bash
make clean && make up
```
