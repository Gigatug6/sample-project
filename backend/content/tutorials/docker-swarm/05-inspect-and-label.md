---
title: Inspect the cluster and label the database node
---

## 1. Look around

```bash
docker node inspect --pretty worker1
docker info | grep -A 12 "Swarm:"
docker network ls
```

Note the `ingress` overlay network and the `docker_gwbridge`: they are created automatically and carry the routing mesh.

## 2. Why label a node?

PostgreSQL keeps its data in a volume that lives **on one specific machine**. If Swarm moved the database container to another node, it would start with an empty volume. So we pin the database to one node using a **label** and a **placement constraint** (already present in `deploy/swarm/stack.yml`):

```yaml
placement:
  constraints:
    - node.labels.db == true
```

Add the label to `worker1`:

```bash
docker node update --label-add db=true worker1
```

Verify:

```bash
docker node inspect worker1 --format '{{ .Spec.Labels }}'
```

Expected: `map[db:true]`.

> Pinning is the simplest way to run a stateful service in Swarm. The trade-off is clear: if `worker1` dies, the database is unavailable until it returns. You will test this in the failure step.
