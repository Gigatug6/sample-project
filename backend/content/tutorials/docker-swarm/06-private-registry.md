---
title: Run a private registry in the cluster
---

All nodes must be able to download the application images. Instead of using a public registry, we run our own as a Swarm service.

## 1. Put the project on the manager

Copy the project to `manager1`. From your computer (use PowerShell on Windows, a terminal on Linux/macOS), at the root of the project:

```bash
tar --exclude=node_modules --exclude=.git --exclude=.env -czf project.tgz .
scp project.tgz root@192.168.56.11:/root/
```

Then on `manager1`:

```bash
mkdir -p /root/project && tar -xzf /root/project.tgz -C /root/project
cd /root/project
ls
```

You can use `git clone` instead if you pushed the project to a Git server.

## 2. Deploy the registry

```bash
docker stack deploy -c deploy/swarm/registry.yml registry
docker stack services registry
```

Wait until `REPLICAS` shows `1/1`, then:

```bash
curl http://127.0.0.1:5000/v2/_catalog
```

Expected: `{"repositories":[]}`

## Why `127.0.0.1:5000`?

- The registry is published with the **routing mesh**: port 5000 is open on every node and forwarded to the node that actually runs the registry.
- So each node can always use the address `127.0.0.1:5000`, wherever the registry runs.
- Docker allows plain HTTP for `127.0.0.0/8` by default, so no TLS and no `daemon.json` change is needed for this lab.

> In production you would use TLS and authentication on the registry, and never publish it to an untrusted network.
