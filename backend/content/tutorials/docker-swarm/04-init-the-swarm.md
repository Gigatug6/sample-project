---
title: Initialise the swarm and join the workers
---

## 1. Create the swarm on the manager

On `manager1`:

```bash
docker swarm init --advertise-addr 192.168.56.11
```

> **Always pass `--advertise-addr`.** Every VM has a NAT adapter with the *same* address (`10.0.2.15`). If Docker picks that one, the other nodes can never reach the manager.

Docker prints a `docker swarm join --token ...` command. You can print it again at any time:

```bash
docker swarm join-token worker
```

## 2. Join the workers

Copy the printed command and run it on `worker1` and on `worker2`:

```bash
docker swarm join --token SWMTKN-1-xxxxxxxx... 192.168.56.11:2377
```

Expected output: `This node joined a swarm as a worker.`

## 3. Check the cluster

Back on `manager1` (only managers can run cluster commands):

```bash
docker node ls
```

Expected output (IDs differ):

```text
ID                            HOSTNAME   STATUS    AVAILABILITY   MANAGER STATUS
abc... *                      manager1   Ready     Active         Leader
def...                        worker1    Ready     Active
ghi...                        worker2    Ready     Active
```

If a node is missing, check the network (`ping`), the clock and the ports from the previous steps.

## How it works

- The manager stores the cluster state in a **Raft** log and schedules containers (called *tasks*) onto nodes.
- Workers only run tasks. They cannot run cluster commands.
- Join tokens are secrets: anybody holding the worker token can add a node to your cluster. Rotate with `docker swarm join-token --rotate worker`.
