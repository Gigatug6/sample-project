---
title: Deploy the stack
---

## 1. Deploy

On `{{manager}}`, in `/root/project`:

```bash
TAG=1.0 docker stack deploy -c deploy/swarm/stack.yml tutorials
```

## 2. Watch it converge

```bash
docker stack services tutorials
```

Expected after a minute:

```text
NAME                  MODE         REPLICAS
tutorials_backend     replicated   3/3
tutorials_db          replicated   1/1
tutorials_frontend    replicated   2/2
```

See where each task runs:

```bash
docker stack ps tutorials
```

Things to notice:

- `tutorials_db` runs on `{{worker1}}` (the label).
- The 3 backend tasks and 2 frontend tasks are spread over the nodes.
- Backend tasks may restart once or twice at first: they wait for PostgreSQL to become ready. This is normal.

> **Troubleshooting: `tutorials_db` stays at `0/1` and the backend logs `database not reachable`.**
> Run `docker service ps tutorials_db --no-trunc`. If the error says `no suitable node (scheduling constraints not satisfied ...)`, you forgot the label of the "Inspect the cluster and label the database node" step: run `docker node update --label-add db=true {{worker1}}`. Swarm then starts the database by itself and the backend tasks recover within a minute.
> Any other error: read `docker service logs tutorials_db` (missing secret? check `docker secret ls`).

If a task keeps failing:

```bash
docker service logs tutorials_backend
docker service ps tutorials_backend --no-trunc
```

## 3. Open the site

From the browser **on your computer**, open the forwarded port: <http://127.0.0.1:{{web_port}}> (the `web` rule, which targets `{{manager}}`).

Every node answers on port 80, even if the frontend container is not on that node: that is the **routing mesh**. If you created the optional rules, <http://127.0.0.1:{{web_port_worker1}}> (`{{worker1}}`) and <http://127.0.0.1:{{web_port_worker2}}> (`{{worker2}}`) show the same site.

Tutorials are public, so you can read this page without an account. Create an account and log in anyway: that exercises the whole chain (nginx, backend, PostgreSQL).

## 4. Check from the command line

```bash
curl http://127.0.0.1:{{web_port}}/api/health
```

Expected: `{"hostname":"<container id>","status":"ok"}`
