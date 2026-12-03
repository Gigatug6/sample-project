---
title: Configure VirtualBox and create the template VM
---

You will create the network, then **one** template VM, install Docker on it (next step) and clone it. This avoids repeating the installation five times.

## 1. Create the NAT Network

In VirtualBox: **Tools → Network → NAT Networks → Create**, then edit it:

| Setting | Value |
| --- | --- |
| Name | `Swarm-NAT` |
| IPv4 prefix | `{{subnet}}` |
| Enable DHCP | **off** (we use static IPs) |

A *NAT Network* (not plain "NAT") is what lets the VMs talk to each other **and** reach the Internet. Each VM keeps its own address, which is what Swarm needs.

## 2. Add the port forwarding rules

Select the network → **Port Forwarding** → add these **TCP** rules, always with host IP `127.0.0.1` (so nothing is exposed to your LAN):

| Name | Host port | Guest IP | Guest port |
| --- | --- | --- | --- |
| `ssh1` | {{ssh_port_manager}} | `{{manager_ip}}` | 22 |
| `ssh2` | {{ssh_port_worker1}} | `{{worker1_ip}}` | 22 |
| `ssh3` | {{ssh_port_worker2}} | `{{worker2_ip}}` | 22 |
| `ssh4` | {{ssh_port_worker3}} | `{{worker3_ip}}` | 22 |
| `ssh5` | {{ssh_port_worker4}} | `{{worker4_ip}}` | 22 |
| `web` | {{web_port}} | `{{manager_ip}}` | 80 |

Optional but useful for the failure tests, so the site stays reachable from your browser when `{{manager}}` is not the node you query:

| Name | Host port | Guest IP | Guest port |
| --- | --- | --- | --- |
| `web2` | {{web_port_worker1}} | `{{worker1_ip}}` | 80 |
| `web3` | {{web_port_worker2}} | `{{worker2_ip}}` | 80 |

The guest port of the web rules is **80**: that is the port the `frontend` service publishes (see `deploy/swarm/stack.yml`).

## 3. Create the template VM

1. New VM named `{{manager}}`, type *Linux / Debian (64-bit)*, ISO `debian-12.x-amd64-netinst.iso`.
2. 2048 MB RAM, **2 CPUs**, 20 GB VDI disk. Graphics: VMSVGA (a console is enough).
3. **Settings → Network → Adapter 1**: *Attached to* **NAT Network**, *Name* `Swarm-NAT`. One adapter is enough.
4. Install Debian. In the installer:
   - Network: DHCP is disabled, so autoconfiguration fails. Choose **manual** configuration: IP `{{manager_ip}}`, netmask `255.255.255.0`, gateway `{{gateway}}`, DNS `1.1.1.1`.
   - Create a normal user and set a root password (admin commands run as root with `su -`).
   - Software selection: only **SSH server** and **standard system utilities**, no desktop.

## 4. Check the static IP and DNS

If the installer did not leave you with a working static configuration, edit `/etc/network/interfaces` as root. First find the interface name:

```bash
ip -br a
```

It is usually `enp0s3`. Replace the existing `allow-hotplug`/`iface ... dhcp` lines for it with:

```text
auto enp0s3
iface enp0s3 inet static
    address {{manager_ip}}/24
    gateway {{gateway}}
```

Set the DNS servers:

```bash
cat > /etc/resolv.conf <<'EOF'
nameserver 1.1.1.1
nameserver 8.8.8.8
EOF
systemctl restart networking
```

Verify:

```bash
ip -br a              # {{manager_ip}}/24
ping -c 2 {{gateway}}
ping -c 2 deb.debian.org
```

## 5. Connect with SSH from your computer

Thanks to the forwarding rule, from the machine running VirtualBox:

```bash
ssh -p {{ssh_port_manager}} {{ssh_user}}@127.0.0.1
```

Then `su -` for root. Working over SSH gives you copy/paste.

> Keep SSH root login **disabled** (the Debian default is key-only for root). Use your normal user and `su -`. If you enabled `PermitRootLogin` with a password for a lab, set it back to `prohibit-password` afterwards.

## 6. Check the clock

Swarm uses TLS certificates, so VM clocks must be reasonably accurate:

```bash
timedatectl
```

`System clock synchronized: yes` is what you want. If not: `apt install -y systemd-timesyncd`.

## 7. Ports used by Swarm

Debian has no firewall enabled by default, and all VMs share one private network, so nothing to do. If you enabled one, Swarm needs:

| Port | Protocol | Purpose |
| --- | --- | --- |
| 2377 | TCP | cluster management (managers only) |
| 7946 | TCP and UDP | node-to-node communication |
| 4789 | UDP | overlay network (VXLAN) traffic |
