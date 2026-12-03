# VirtualBox lab reference

Reference configuration of the VirtualBox lab used by the tutorials (starting with *Build a Docker Swarm cluster on Debian VMs*). Other tutorials can reuse it as is. The step-by-step procedure is in the first two steps of that tutorial (`backend/content/tutorials/docker-swarm/`).

> Every value of this lab (host names, IPs, ports, user) can be changed on the site's **Preferences** page, and the tutorial commands follow. The tables below show the defaults.

## Network: NAT Network `Swarm-NAT`

| Setting | Value |
| --- | --- |
| Range | `192.168.100.0/24` |
| Gateway | `192.168.100.1` |
| DHCP | disabled (static IPs) |
| DNS used inside the VMs | `1.1.1.1`, `8.8.8.8` |

VMs can reach each other and the Internet. Your computer reaches them **only** through the port forwarding rules below.

### Port forwarding (TCP, host IP `127.0.0.1`)

| Name | Host port | Guest IP | Guest port |
| --- | --- | --- | --- |
| `ssh1` to `ssh5` | 2201 to 2205 | `192.168.100.3` to `.7` | 22 |
| `web` | 8080 | `192.168.100.3` | 80 |
| `web2` (optional) | 8082 | `192.168.100.4` | 80 |
| `web3` (optional) | 8083 | `192.168.100.5` | 80 |

The `web` guest port is **80**, the port published by the `frontend` service in `deploy/swarm/stack.yml`. Add more rules (for example `8081 -> 8081`) when a tutorial publishes other ports.

## The VMs

| VM | Hostname | IP | Swarm role | SSH from your computer |
| --- | --- | --- | --- | --- |
| `DOCKER1` | `docker1` | `192.168.100.3` | manager (leader) | `ssh -p 2201 <user>@127.0.0.1` |
| `DOCKER2` | `docker2` | `192.168.100.4` | worker (database node) | port 2202 |
| `DOCKER3` | `docker3` | `192.168.100.5` | worker | port 2203 |
| `DOCKER4` | `docker4` | `192.168.100.6` | worker, optionally promoted to manager | port 2204 |
| `DOCKER5` | `docker5` | `192.168.100.7` | worker, optionally promoted to manager | port 2205 |

`DOCKER4` and `DOCKER5` are optional (only needed for the high-availability manager step).

## Hardware and system (identical on all VMs)

| Setting | Value |
| --- | --- |
| OS | Debian 12 (bookworm), 64-bit, netinst ISO |
| RAM / CPU | 2048 MB / 2 vCPU |
| Disk | 20 GB, VDI |
| Network | 1 adapter (Intel PRO/1000 MT Desktop), mode **NAT Network** `Swarm-NAT` |
| Display | VMSVGA, 16 MB, no desktop environment (console only) |
| Software | SSH server and standard system utilities only |
| Users | a normal user; admin commands as root with `su -` |
| Docker | Docker Engine from the official Docker apt repository, with the Compose and Buildx plugins |

## How the VMs are made

- `DOCKER1` is installed first, then Docker is installed, then the VM is shut down and a **snapshot** is taken.
- `DOCKER2` to `DOCKER5` are **full clones** with new MAC addresses. On each clone: new hostname, new static IP, new `machine-id`, new SSH host keys.

## Security notes

- Forwarding rules bind to `127.0.0.1`, so the VMs are not reachable from your LAN.
- Keep SSH root login disabled (or key-only: `PermitRootLogin prohibit-password`). Log in with your user and use `su -`.
- Docker Swarm join tokens and the private registry have no encryption or authentication in this lab. They are for a closed lab network only.

## Useful VirtualBox tips

- Take a snapshot before an experiment (for example before Docker is installed, or before the cluster is built) so you can come back.
- If RAM is short, run only `DOCKER1` to `DOCKER3`: the tutorial works with three nodes.
