---
title: Goal and lab architecture
---

In this tutorial you build a real **Docker Swarm cluster** out of Debian virtual machines and deploy **this website** on it. By the end you will have seen, hands-on:

- a cluster with managers and workers,
- a private image registry running *inside* the cluster,
- replicated services behind the Swarm **routing mesh** (built-in load balancing),
- **secrets** instead of passwords in files,
- **rolling updates** and **rollbacks** without downtime,
- what happens when a node is drained or a VM is powered off.

## The lab

Five VMs on one VirtualBox **NAT Network**. The host reaches them only through port forwarding on `127.0.0.1`.

```text
your computer (VirtualBox host)
  127.0.0.1:{{ssh_port_manager}} ... {{ssh_port_worker4}}  ->  SSH to each VM
  127.0.0.1:{{web_port}}                      ->  the website
        |
NAT Network "Swarm-NAT", {{subnet}}, gateway {{gateway}}, no DHCP
  |-- {{manager}}   {{manager_ip}}   manager (leader), registry
  |-- {{worker1}}   {{worker1_ip}}   worker, database
  |-- {{worker2}}   {{worker2_ip}}   worker
  |-- {{worker3}}   {{worker3_ip}}   worker, promoted to manager in the last step *
  `-- {{worker4}}   {{worker4_ip}}   worker, promoted to manager in the last step *

* optional VMs
```

> Names, IPs, ports and user name used in this tutorial are **your preferences**: they are filled in from the *Preferences* page of this site (stored in a cookie in your browser; if you are logged in they are also saved on your account). If your lab differs from the defaults, change them once and every command on every page follows.

| VM | Role | IP | Runs |
| --- | --- | --- | --- |
| `{{manager}}` | Swarm manager | `{{manager_ip}}` | registry, image builds, app replicas |
| `{{worker1}}` | Swarm worker | `{{worker1_ip}}` | PostgreSQL (pinned with a label), app replicas |
| `{{worker2}}` | Swarm worker | `{{worker2_ip}}` | app replicas |
| `{{worker3}}` | worker, later manager | `{{worker3_ip}}` | app replicas (optional VM) |
| `{{worker4}}` | worker, later manager | `{{worker4_ip}}` | app replicas (optional VM) |

The **minimum** is `{{manager}}` to `{{worker2}}`. `{{worker3}}` and `{{worker4}}` are only needed for the last step (a 3-manager cluster).

## What gets deployed

| Service | Replicas | Notes |
| --- | --- | --- |
| `frontend` | 2 | nginx serving the Vue app, proxies `/api` to the backend. Published on port 80 of **every** node. |
| `backend` | 3 | The Go API. Reads its secrets from `/run/secrets`. |
| `db` | 1 | PostgreSQL, pinned to the node labelled `db=true`, data in a volume. |
| `registry` | 1 | Private image registry, pinned to a manager. |

> A single PostgreSQL instance is an intentional simplification: it keeps the focus on Swarm. Highly-available databases are a topic of their own.

## What you need

- VirtualBox 7.x on your computer.
- A Debian 12 netinst ISO.
- Per VM: 2 vCPU, 2 GB RAM, 20 GB disk. Five VMs need about 10 GB of free RAM; with less, start with three.
- The project source code (the repository you are reading this from).

The complete reference of this lab (network, forwarding rules, VM table) is also in `docs/virtualbox-lab.md` in the repository, so other tutorials can reuse it.
