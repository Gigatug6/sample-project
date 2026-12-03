---
title: Observe load balancing
---

The `/api/health` endpoint returns the **hostname of the container** that answered, which is the container ID. Call it many times from `{{manager}}` (port 80 is published on every node, including this one):

```bash
for i in $(seq 1 12); do curl -s http://127.0.0.1/api/health; echo; done
```

You should see **three different hostnames** rotating. Compare with the running tasks:

```bash
docker ps --filter name=tutorials_backend --format '{{.ID}} {{.Names}}'
```

(on each node, `docker ps` shows only the containers of that node.)

## What happened to your request

```text
browser -> any node :80 (routing mesh, IPVS)
        -> a frontend replica (nginx)
        -> "backend" virtual IP (Swarm DNS, IPVS)
        -> one of the 3 backend replicas
        -> "db" (PostgreSQL)
```

- **Routing mesh**: every node listens on published ports and forwards to a healthy task, wherever it runs.
- **Service virtual IP**: the name `backend` resolves to one stable IP that spreads connections across all healthy backend tasks. That is how nginx (`frontend/nginx.conf`) reaches the API without knowing how many replicas exist.
- Because JWT sessions are stateless (stored in a signed cookie), **any backend replica can serve any user**. No sticky sessions are required.

## Try it

Log in in the browser, then reload several times. You stay logged in although different replicas answer.
