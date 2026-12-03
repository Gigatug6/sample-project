# Tech Tutorials platform

A small full-stack platform that serves step-by-step technology tutorials behind a login.

- **Frontend:** Vue 3 + TypeScript + Vite (served by nginx in production)
- **Backend:** Go (`chi`, `pgx`), JWT sessions in an httpOnly cookie
- **Database:** PostgreSQL 17
- **First tutorial:** *Build a Docker Swarm cluster on Debian VMs*, which deploys this very project on a 3-node cluster.

Everything runs in Docker. **Nothing is installed on the host** except Docker itself (with the Compose plugin).

## Quick start (development)

```bash
make init   # one-off: creates .env, resolves Go/Node dependencies inside containers
make up     # builds and starts db + backend (hot reload) + frontend (Vite)
```

Open <http://localhost:5173>. Tutorials are public; accounts exist for future features (progress tracking, admin, ...). Set your own host names, IPs and ports on the **Preferences** page: the tutorial commands follow (kept in a browser cookie, and saved on your account if you are logged in).

| URL | What |
| --- | --- |
| <http://localhost:5173> | Web app (Vite dev server, proxies `/api`) |
| <http://localhost:8080/api/health> | Backend API (direct access) |

Other commands: `make help` lists them all (`logs`, `test`, `lint`, `psql`, `down`, `clean`, ...).

## Deploying on a Swarm cluster

The production stack is in [`deploy/swarm/`](deploy/swarm). The full walkthrough (VirtualBox VMs, Swarm, registry, secrets, deployment, updates, failure tests) is **the first tutorial of the site itself**, stored in
[`backend/content/tutorials/docker-swarm/`](backend/content/tutorials/docker-swarm).

## Project layout

```
backend/            Go API, SQL migrations, tutorial Markdown content (embedded in the binary)
frontend/           Vue single-page app + nginx config
deploy/swarm/       registry.yml and stack.yml for Docker Swarm
docs/               architecture, development workflow, how to add tutorials
docker-compose.yml  development stack
```

## Documentation

- [Architecture](docs/architecture.md)
- [Development workflow](docs/development.md)
- [Adding a new tutorial](docs/adding-tutorials.md)
- [VirtualBox lab reference](docs/virtualbox-lab.md) (network, VMs, port forwarding)
