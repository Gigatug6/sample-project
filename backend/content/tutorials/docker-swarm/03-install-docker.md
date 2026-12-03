---
title: Install Docker Engine and clone the VMs
---

## 1. Install Docker from the official repository

Run as root on `manager1` (the template VM):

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

Also install `git` (handy later) and `rsync`:

```bash
apt install -y git rsync
```

## 2. Clone the VM twice

1. Shut the VM down: `poweroff`.
2. In VirtualBox, right-click `manager1` → **Clone** → name it `worker1`. Choose **Full clone** and set *MAC Address Policy* to **Generate new MAC addresses for all network adapters**.
3. Repeat to create `worker2`.

## 3. Make each clone unique

Boot each clone **one at a time** (they still share `192.168.56.11` until you change it). On the console of each clone, run as root. Example for `worker1`:

```bash
hostnamectl set-hostname worker1
sed -i 's/192.168.56.11/192.168.56.12/' /etc/network/interfaces.d/enp0s8

# New unique machine id (a copied one would be duplicated)
rm -f /etc/machine-id /var/lib/dbus/machine-id
systemd-machine-id-setup

reboot
```

For `worker2` use the name `worker2` and `192.168.56.13`.

Finally, on **all three** VMs, make names resolvable:

```bash
cat >> /etc/hosts <<'EOF'
192.168.56.11 manager1
192.168.56.12 worker1
192.168.56.13 worker2
EOF
```

## Verify

From `manager1`:

```bash
ping -c 2 worker1
ping -c 2 worker2
```

Both must answer, and `hostname` must print a different name on each VM.
