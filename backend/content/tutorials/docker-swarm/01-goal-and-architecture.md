---
title: Goal and lab architecture
---

In this tutorial you build a real **Docker Swarm cluster** out of three Debian virtual machines and deploy **this website** on it. By the end you will have seen, hands-on:

- a cluster with one manager and two workers,
- a private image registry running *inside* the cluster,
- replicated services behind the Swarm **routing mesh** (built-in load balancing),
- **secrets** instead of passwords in files,
- **rolling updates** and **rollbacks** without downtime,
- what happens when a node is drained or a VM is powered off.

## The lab

```text
                 your computer (VirtualBox host)
                           |
              host-only network 192.168.56.0/24
      +--------------------+--------------------+
      |                    |                    |
 +----------+        +----------+         +----------+
 | manager1 |        | worker1  |         | worker2  |
 | .56.11   |        | .56.12   |         | .56.13   |
 | registry |        | database |         |          |
 +----------+        +----------+         +----------+
        each VM also has a NAT adapter for Internet access
```

| VM | Role | Host-only IP | Runs |
| --- | --- | --- | --- |
| `manager1` | Swarm manager | `192.168.56.11` | registry, building images, some app replicas |
| `worker1` | Swarm worker | `192.168.56.12` | PostgreSQL (pinned with a label), app replicas |
| `worker2` | Swarm worker | `192.168.56.13` | app replicas |

## What gets deployed

| Service | Replicas | Notes |
| --- | --- | --- |
| `frontend` | 2 | nginx serving the Vue app, proxies `/api` to the backend. Published on port 80 of **every** node. |
| `backend` | 3 | The Go API. Reads its secrets from `/run/secrets`. |
| `db` | 1 | PostgreSQL, pinned to the node labelled `db=true`, data in a volume. |
| `registry` | 1 | Private image registry, pinned to the manager. |

> A single PostgreSQL instance is an intentional simplification: it keeps the focus on Swarm. Highly-available databases are a topic of their own.

## What you need

- VirtualBox 7.x on your computer.
- A Debian netinst ISO (Debian 12 or 13).
- About 2 vCPU, 2 GB RAM and 15 GB disk per VM.
- The project source code (the repository you are reading this from).
