---
title: Prepare the VirtualBox VMs
---

You will create **one** VM, prepare it, and clone it twice. This saves a lot of repetition.

## 1. Create the host-only network

In VirtualBox: **File → Tools → Network Manager → Host-only Networks → Create**. Use `192.168.56.1/24` and **disable the DHCP server** (we use static IPs).

## 2. Create the template VM

1. New VM named `manager1`, type *Linux / Debian (64-bit)*, 2048 MB RAM, 2 CPUs, 15 GB disk.
2. **Settings → Network**:
   - Adapter 1: **NAT** (Internet access).
   - Adapter 2: **Host-only Adapter**, attached to the network created above.
3. Install Debian from the netinst ISO. Choose only **SSH server** and **standard system utilities** (no desktop environment).

## 3. Give the VM a static IP on the host-only adapter

Log in as root (or `su -`) and list the interfaces:

```bash
ip -br a
```

You should see two interfaces, typically `enp0s3` (NAT, gets `10.0.2.15` by DHCP) and `enp0s8` (host-only, no IP yet). Adjust the names below if yours differ.

```bash
cat > /etc/network/interfaces.d/enp0s8 <<'EOF'
auto enp0s8
iface enp0s8 inet static
    address 192.168.56.11/24
EOF
systemctl restart networking
ip -br a
```

Check that `enp0s8` now has `192.168.56.11/24`. From your computer, `ping 192.168.56.11` must answer. You can now work through SSH, which makes copy/paste easy:

```bash
ssh root@192.168.56.11
```

> If root SSH login is refused, log in with your normal user and use `su -`.

## 4. Check the clock

Swarm uses TLS certificates, so VM clocks must be reasonably accurate:

```bash
timedatectl
```

`System clock synchronized: yes` is what you want. If not: `apt install -y systemd-timesyncd`.

## 5. Ports used by Swarm

Debian has no firewall enabled by default, so nothing to do. If you enabled one, Swarm needs:

| Port | Protocol | Purpose |
| --- | --- | --- |
| 2377 | TCP | cluster management (managers only) |
| 7946 | TCP and UDP | node-to-node communication |
| 4789 | UDP | overlay network (VXLAN) traffic |
