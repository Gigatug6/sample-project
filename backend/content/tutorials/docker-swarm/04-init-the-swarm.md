---
title: Initialise the swarm and join the workers
---

## 1. Create the swarm on the manager

On `{{manager}}`, as root:

```bash
docker swarm init --advertise-addr {{manager_ip}}
```

> Always pass `--advertise-addr`: it is the address the other nodes use to reach the manager. Be explicit instead of letting Docker guess.

Docker prints a `docker swarm join --token ...` command. You can print it again at any time:

```bash
docker swarm join-token worker
```

## 2. Join the workers

Copy the printed command and run it on `{{worker1}}` and `{{worker2}}` (and on `{{worker3}}` and `{{worker4}}` if you created them):

```bash
docker swarm join --token SWMTKN-1-xxxxxxxx... {{manager_ip}}:2377
```

Expected output: `This node joined a swarm as a worker.`

## 3. Check the cluster

Back on `{{manager}}` (only managers can run cluster commands):

```bash
docker node ls
```

Expected output (IDs differ):

```text
ID                            HOSTNAME   STATUS    AVAILABILITY   MANAGER STATUS
abc... *                      {{manager}}    Ready     Active         Leader
def...                        {{worker1}}    Ready     Active
ghi...                        {{worker2}}    Ready     Active
```

If a node is missing, check the network (`ping`), the clock and the ports from the previous steps.

## How it works

- The manager stores the cluster state in a **Raft** log and schedules containers (called *tasks*) onto nodes.
- Workers only run tasks. They cannot run cluster commands.
- Join tokens are secrets: anybody holding the worker token can add a node to your cluster. Rotate with `docker swarm join-token --rotate worker`.
