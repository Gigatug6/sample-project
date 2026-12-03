---
title: Failure testing
---

A cluster is only useful if it survives failures. Keep the request loop from the previous step running in a second terminal on `{{manager}}`.

## 1. Drain a node (planned maintenance)

```bash
docker node update --availability drain {{worker2}}
docker stack ps tutorials --filter desired-state=running
```

Swarm moves all tasks off `{{worker2}}` to the other nodes. The site keeps working. Bring the node back:

```bash
docker node update --availability active {{worker2}}
```

> Swarm does **not** automatically move tasks back to a returning node. To rebalance, run `docker service update --force tutorials_backend`.

## 2. Power off a worker (unplanned failure)

Power off `{{worker2}}` from VirtualBox (right-click the VM → **Close → Power Off**). On `{{manager}}`:

```bash
docker node ls
docker stack ps tutorials
```

After a few seconds `{{worker2}}` is `Down`, and Swarm **reschedules** its tasks on the surviving nodes to restore the desired replica count. The site stays available: <http://127.0.0.1:{{web_port}}> still works (it goes through `{{manager}}`, which is up), and so does `http://127.0.0.1:{{web_port_worker1}}` if you created the optional rules.

Start `{{worker2}}` again: it rejoins the cluster automatically.

## 3. Power off the database node

Now power off `{{worker1}}`, which holds PostgreSQL.

- The frontend still loads and the backend replicas stay up (`/api/health` is a liveness check that does not touch the database)... but `/api/ready` returns `503`, and login and tutorials fail with errors.
- `docker stack ps tutorials` shows the `db` task pending: the constraint `node.labels.db == true` cannot be satisfied anywhere else.

Start `{{worker1}}` again: PostgreSQL restarts, reuses its volume and everything recovers, with no data loss.

This is the key lesson about **stateful services**: stateless services scale and heal for free, whereas data needs its own strategy (replication, shared storage, managed database...).

## 4. Kill a single container

On the node running a backend task:

```bash
docker kill $(docker ps -q --filter name=tutorials_backend | head -n 1)
```

Swarm detects it and starts a replacement within seconds (`restart_policy`).
