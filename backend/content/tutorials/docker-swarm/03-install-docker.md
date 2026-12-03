---
title: Install Docker Engine and clone the VMs
---

## 1. Install Docker from the official repository

Run as root (`su -`) on `{{manager}}`, the template VM:

```bash
apt update
apt install -y ca-certificates curl

install -m 0755 -d /etc/apt/keyrings
curl -fsSL https://download.docker.com/linux/debian/gpg -o /etc/apt/keyrings/docker.asc
chmod a+r /etc/apt/keyrings/docker.asc

cat > /etc/apt/sources.list.d/docker.sources <<EOF
Types: deb
URIs: https://download.docker.com/linux/debian
Suites: $(. /etc/os-release && echo "$VERSION_CODENAME")
Components: stable
Signed-By: /etc/apt/keyrings/docker.asc
EOF

apt update
apt install -y docker-ce docker-ce-cli containerd.io docker-buildx-plugin docker-compose-plugin
```

Verify:

```bash
docker version
docker run --rm hello-world
```

Also install `git` and `rsync` (handy later):

```bash
apt install -y git rsync
```

## 2. Take a snapshot (recommended)

Before cloning, shut the VM down (`poweroff`) and take a VirtualBox **snapshot** named, for example, `docker-installed`. It is your way back if a later experiment breaks the VM.

## 3. Clone the VM

For each of `{{worker1}}`, `{{worker2}}` (and `{{worker3}}`, `{{worker4}}` if you want five nodes): right-click `{{manager}}` → **Clone** → **Full clone**, and set *MAC Address Policy* to **Generate new MAC addresses for all network adapters**.

## 4. Make each clone unique

Boot each clone **one at a time**: until you change it, a clone has the same IP as `{{manager}}` (`{{manager_ip}}`). Log in on the VirtualBox console and run as root. Example for `{{worker1}}`:

```bash
hostnamectl set-hostname {{worker1}}
sed -i 's/{{manager_ip}}/{{worker1_ip}}/' /etc/network/interfaces

# New unique machine id (a copied one would be duplicated)
rm -f /etc/machine-id /var/lib/dbus/machine-id
systemd-machine-id-setup

# New SSH host keys (the clone would otherwise share {{manager}}'s identity)
rm -f /etc/ssh/ssh_host_*
dpkg-reconfigure openssh-server

reboot
```

| VM | Hostname | IP to put in `/etc/network/interfaces` |
| --- | --- | --- |
| `{{worker1}}` | `{{worker1}}` | `{{worker1_ip}}` |
| `{{worker2}}` | `{{worker2}}` | `{{worker2_ip}}` |
| `{{worker3}}` | `{{worker3}}` | `{{worker3_ip}}` |
| `{{worker4}}` | `{{worker4}}` | `{{worker4_ip}}` |

Finally, on **all** VMs, make names resolvable (adapt to the VMs you created):

```bash
cat >> /etc/hosts <<'EOF'
{{manager_ip}} {{manager}}
{{worker1_ip}} {{worker1}}
{{worker2_ip}} {{worker2}}
{{worker3_ip}} {{worker3}}
{{worker4_ip}} {{worker4}}
EOF
```

## Verify

From `{{manager}}`:

```bash
ping -c 2 {{worker1}}
ping -c 2 {{worker2}}
```

Each must answer, `hostname` must print a different name on every VM, and from your computer `ssh -p {{ssh_port_worker1}} {{ssh_user}}@127.0.0.1` must reach `{{worker1}}`.
