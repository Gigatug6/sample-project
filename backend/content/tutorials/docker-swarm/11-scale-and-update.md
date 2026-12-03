---
title: Scale, rolling update and rollback
---

## 1. Scale

```bash
docker service scale tutorials_backend=5
docker service ps tutorials_backend
```

Then go back down:

```bash
docker service scale tutorials_backend=3
```

## 2. Rolling update with zero downtime

First, in a **second terminal** (SSH to `manager1`), run a request loop that prints errors if the site ever fails:

```bash
while true; do curl -s -o /dev/null -w '%{http_code} ' http://192.168.56.11/api/health; sleep 0.3; done
```

You should only see `200`. Now publish a "new version". In real life you would change the code and rebuild; here we simply tag the same image as `1.1`:

```bash
docker tag 127.0.0.1:5000/tutorials-backend:1.0 127.0.0.1:5000/tutorials-backend:1.1
docker push 127.0.0.1:5000/tutorials-backend:1.1
```

Start the update and watch:

```bash
docker service update --image 127.0.0.1:5000/tutorials-backend:1.1 tutorials_backend
```

Swarm replaces the tasks **one at a time** (`parallelism: 1`), starting the new task *before* stopping the old one (`order: start-first`) and waiting for its health check. The loop in the other terminal should keep printing `200`.

These behaviours come from `deploy.update_config` in `stack.yml`.

## 3. A failing update rolls back automatically

Deploy an image that does not exist:

```bash
docker service update --image 127.0.0.1:5000/tutorials-backend:does-not-exist tutorials_backend
```

Check the status after a short time:

```bash
docker service inspect tutorials_backend --format '{{ .UpdateStatus.State }}'
```

Because of `failure_action: rollback`, Swarm goes back to the previous image and the state becomes `rollback_completed`. The site never went down.

You can also roll back manually at any time:

```bash
docker service rollback tutorials_backend
```
