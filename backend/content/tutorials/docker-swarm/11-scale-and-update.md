---
title: Scale, ship an update from Git and roll back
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

## 2. Ship an update from Git

This is the everyday workflow: you change the code, push it to Git, and bring the new version to the cluster **without downtime**.

```text
your computer          Git server           {{manager}} (manager)                     cluster
 edit + push  ------>  repository  ------>  git pull -> docker build -> docker push -> stack deploy
                                                                  |                        |
                                                          private registry  <---- every node pulls
```

### a. Change something and push it

On your computer, change the project. For example edit a tutorial (the Markdown files in `backend/content/tutorials/` are embedded in the backend image, so changing them means a new backend image), then:

```bash
git add -A
git commit -m "Describe your change"
git push
```

### b. Get the new code on the manager

SSH to `{{manager}}` (`ssh -p {{ssh_port_manager}} {{ssh_user}}@127.0.0.1`, then `su -`):

```bash
cd /root/project
git pull
```

> If you copied the project as an archive (option B of the registry step), copy a new archive and extract it over `/root/project` instead.

### c. Pick a new image tag

**Never reuse a tag.** Swarm only pulls an image when the reference changes, so re-pushing `:1.0` would not update running services, and you would lose track of which version runs where. A good tag is the Git commit:

```bash
V=$(git rev-parse --short HEAD)
echo $V
```

The `V` variable only exists in this shell session. Use the same terminal for the next commands.

### d. Build and push the images

```bash
docker build --target prod -t 127.0.0.1:5000/tutorials-backend:$V backend/
docker build --target prod -t 127.0.0.1:5000/tutorials-frontend:$V frontend/
docker push 127.0.0.1:5000/tutorials-backend:$V
docker push 127.0.0.1:5000/tutorials-frontend:$V
```

Docker caches unchanged layers, so the next builds are much faster than the first one.

### e. Watch the site while it updates

In a **second terminal** (`ssh -p {{ssh_port_manager}} {{ssh_user}}@127.0.0.1`, then `su -`), run a request loop that prints a status code every 0.3 s:

```bash
while true; do curl -s -o /dev/null -w '%{http_code} ' http://127.0.0.1/api/health; sleep 0.3; done
```

You should only see `200`, before, during and after the update.

### f. Deploy the new version

Back in the first terminal:

```bash
TAG=$V docker stack deploy -c deploy/swarm/stack.yml tutorials
```

`docker stack deploy` is idempotent: it compares the stack file with what runs and only updates the services that changed. Here the image tags of `backend` and `frontend` changed, while `db` is untouched.

> **Always pass `TAG=...`.** The stack file uses `${TAG:-1.0}`. A later `docker stack deploy` without `TAG` falls back to `1.0` and would silently **downgrade** the application.

Swarm replaces the tasks **one at a time** (`parallelism: 1`), starting the new task *before* stopping the old one (`order: start-first`) and waiting for its health check. The loop in the second terminal keeps printing `200`. These behaviours come from `deploy.update_config` in `stack.yml`.

### g. Verify

```bash
docker stack services tutorials
docker service ps tutorials_backend --filter desired-state=running
docker service inspect tutorials_backend --format '{{.Spec.TaskTemplate.ContainerSpec.Image}}'
```

Expected: all replicas `n/n`, the running tasks use the new image, and the last command prints the image with your new tag. Then reload the site in your browser: your change is there. (Tutorial text is loaded into the database when a backend replica starts, which is why a content change needs the backend update.)

### Updating a single service

You can also update one service by hand, for example only the backend:

```bash
docker service update --image 127.0.0.1:5000/tutorials-backend:$V tutorials_backend
```

If a release contains a **database migration**, update the backend first and the frontend afterwards: the migration is applied automatically when the first new backend replica starts. Migrations should be additive (new tables or columns) so that old replicas keep working while the update rolls through.

## 3. A failing update rolls back automatically

Deploy an image that does not exist:

```bash
docker service update --image 127.0.0.1:5000/tutorials-backend:does-not-exist tutorials_backend
```

Check the status after a short time:

```bash
docker service inspect tutorials_backend --format '{{.UpdateStatus.State}}'
```

Because of `failure_action: rollback`, Swarm goes back to the previous image and the state becomes `rollback_completed`. The site never went down (check the loop in the second terminal).

## 4. Roll back by hand

If a new version starts fine but behaves badly, go back to the previous one:

```bash
docker service rollback tutorials_backend
docker service rollback tutorials_frontend
```

Or redeploy a known-good tag: `TAG=<old tag> docker stack deploy -c deploy/swarm/stack.yml tutorials`.

> **Database migrations are not undone by a rollback.** An older image cannot start on a database that a newer image migrated further. If the update included a migration, roll the database back **first** (scale the backend to 0, run the migration's `.down.sql`, reset `schema_migrations`), then deploy the older image. The exact commands are in `docs/development.md` of the project, section "Rolling back in a Swarm cluster".

## Cheat sheet: ship an update

```bash
# on {{manager}}, in /root/project
git pull
V=$(git rev-parse --short HEAD)
docker build --target prod -t 127.0.0.1:5000/tutorials-backend:$V backend/
docker build --target prod -t 127.0.0.1:5000/tutorials-frontend:$V frontend/
docker push 127.0.0.1:5000/tutorials-backend:$V
docker push 127.0.0.1:5000/tutorials-frontend:$V
TAG=$V docker stack deploy -c deploy/swarm/stack.yml tutorials
```
