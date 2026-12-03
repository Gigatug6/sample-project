---
title: Deploy the stack
---

## 1. Deploy

On `manager1`, in `/root/project`:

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

- `tutorials_db` runs on `worker1` (the label).
- The 3 backend tasks and 2 frontend tasks are spread over the nodes.
- Backend tasks may restart once or twice at first: they wait for PostgreSQL to become ready. This is normal.

If a task keeps failing:

```bash
docker service logs tutorials_backend
docker service ps tutorials_backend --no-trunc
```

## 3. Open the site

From the browser **on your computer**, open any node:

- `http://192.168.56.11`
- `http://192.168.56.12`
- `http://192.168.56.13`

All three work, even if the frontend container is not on that node: that is the **routing mesh**. Tutorials are public, so you can read this page without an account. Create an account and log in anyway: that exercises the whole chain (nginx, backend, PostgreSQL).

## 4. Check from the command line

```bash
curl http://192.168.56.13/api/health
```

Expected: `{"hostname":"<container id>","status":"ok"}`
