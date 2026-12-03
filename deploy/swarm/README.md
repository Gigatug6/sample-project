# Swarm deployment files

| File | Purpose |
| --- | --- |
| `registry.yml` | Private registry (`registry:2`) running as a Swarm service on the manager |
| `stack.yml` | The application: `frontend`, `backend`, `db` |

The complete, explained procedure is the site's first tutorial
(`backend/content/tutorials/docker-swarm/`). Cheat sheet, run on the manager from the project root:

```bash
docker swarm init --advertise-addr <manager-ip>             # then join the workers
docker node update --label-add db=true <worker>              # pin the database

docker stack deploy -c deploy/swarm/registry.yml registry

docker build --target prod -t 127.0.0.1:5000/tutorials-backend:1.0 backend/
docker build --target prod -t 127.0.0.1:5000/tutorials-frontend:1.0 frontend/
docker push 127.0.0.1:5000/tutorials-backend:1.0
docker push 127.0.0.1:5000/tutorials-frontend:1.0

head -c 24 /dev/urandom | base64 | tr -d '\n' | docker secret create db_password -
head -c 48 /dev/urandom | base64 | tr -d '\n' | docker secret create jwt_secret -

TAG=1.0 docker stack deploy -c deploy/swarm/stack.yml tutorials
```

Validate the stack file without a cluster: `docker stack config -c deploy/swarm/stack.yml`.
