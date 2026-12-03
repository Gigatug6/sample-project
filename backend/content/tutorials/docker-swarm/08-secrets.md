---
title: Create the secrets
---

Passwords must not be written in compose files or environment variables (they would be visible in `docker inspect`). Swarm **secrets** are stored encrypted in the Raft log and delivered **only to the services that request them**, mounted as in-memory files under `/run/secrets/`.

On `{{manager}}`:

```bash
head -c 24 /dev/urandom | base64 | tr -d '\n' | docker secret create db_password -
head -c 48 /dev/urandom | base64 | tr -d '\n' | docker secret create jwt_secret -
```

Verify (values are never displayed):

```bash
docker secret ls
```

## How the application uses them

- PostgreSQL reads `POSTGRES_PASSWORD_FILE=/run/secrets/db_password`.
- The Go backend reads `DB_PASSWORD_FILE` and `JWT_SECRET_FILE` (see `backend/internal/config/config.go`: any setting `X` can be supplied as `X_FILE`).
- Both are declared in `deploy/swarm/stack.yml`:

```yaml
secrets:
  db_password:
    external: true
  jwt_secret:
    external: true
```

> Secrets are immutable. To change one you create a new secret under a new name and update the services.

> The database password is only applied when PostgreSQL first initialises its data directory. If you recreate the secret later, the existing database keeps the old password.
