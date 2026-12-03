---
title: Highly-available managers and cleanup
---

## 1. The manager is a single point of failure

If `manager1` is lost, the running containers keep running, but you can no longer manage the cluster (no scaling, no updates, no rescheduling). Managers use the **Raft** consensus algorithm and need a **majority (quorum)** to work:

| Managers | Tolerated failures |
| --- | --- |
| 1 | 0 |
| 3 | 1 |
| 5 | 2 |

Always use an **odd** number of managers.

## 2. Optional: make all three nodes managers

```bash
docker node promote worker1 worker2
docker node ls
```

All nodes now show a `MANAGER STATUS` (`Leader` or `Reachable`). Try powering off the leader: another manager is elected and cluster commands keep working from the remaining managers.

> **Caveat:** the registry is constrained to `node.role == manager` and stores its images in a local volume on `manager1`. If it were rescheduled onto another manager, it would start empty and you would have to push the images again. This is the same stateful-service problem as the database.

## 3. Cleanup

Remove the stacks and the secrets:

```bash
docker stack rm tutorials registry
docker secret rm db_password jwt_secret
```

The volumes (`tutorials_pgdata`, `registry_registry-data`) stay on their nodes until you remove them with `docker volume rm`. Finally, leave the swarm:

```bash
# on each worker
docker swarm leave
# on the manager(s), once the workers have left
docker swarm leave --force
```

## What you learned

- Building a Swarm cluster: `init`, `join`, tokens, labels.
- Services, replicas, placement constraints and preferences.
- Overlay networking, service discovery and the routing mesh.
- Secrets, rolling updates, rollbacks and health checks.
- How a cluster reacts to failures, and why state is the hard part.

Reuse this lab for the next tutorials: the cluster and the website are ready.
