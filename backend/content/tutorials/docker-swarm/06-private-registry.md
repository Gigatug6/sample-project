---
title: Run a private registry in the cluster
---

All nodes must be able to download the application images. Instead of using a public registry, we run our own as a Swarm service.

## 1. Put the project on the manager

The project goes in `/root/project` on `{{manager}}`. Prefer **Git**: later, shipping an update is just a `git pull` (see the "Scale, ship an update from Git and roll back" step).

### Option A: clone from Git (recommended)

On `{{manager}}`, as root:

```bash
git clone {{repo_url}} /root/project
cd /root/project
ls
```

This needs a repository the VM can reach (a public repository, or one with a deploy key). Change the URL on the *Preferences* page.

### Option B: copy an archive (no Git server)

Your computer reaches `{{manager}}` through the forwarded port {{ssh_port_manager}}. From the project root on your computer (PowerShell on Windows, a terminal on Linux/macOS):

```bash
tar --exclude=node_modules --exclude=.git --exclude=.env -czf project.tgz .
scp -P {{ssh_port_manager}} project.tgz {{ssh_user}}@127.0.0.1:
```

(`scp` uses a capital `-P` for the port.) Then on `{{manager}}`, as root:

```bash
mkdir -p /root/project
tar -xzf /home/{{ssh_user}}/project.tgz -C /root/project
cd /root/project
ls
```

With this option every update means copying a new archive by hand.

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
