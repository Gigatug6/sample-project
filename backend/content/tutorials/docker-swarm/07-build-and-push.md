---
title: Build and push the images
---

On `{{manager}}`, in `/root/project`:

## 1. Build the production images

```bash
docker build --target prod -t 127.0.0.1:5000/tutorials-backend:1.0 backend/
docker build --target prod -t 127.0.0.1:5000/tutorials-frontend:1.0 frontend/
```

Each `Dockerfile` is a **multi-stage build**: the compilers and build tools stay in the build stages, and only a small runtime image is kept (a static Go binary on Alpine, and nginx with the compiled Vue files).

The first build downloads dependencies and takes a few minutes.

## 2. Push them to the registry

```bash
docker push 127.0.0.1:5000/tutorials-backend:1.0
docker push 127.0.0.1:5000/tutorials-frontend:1.0
```

Verify:

```bash
curl http://127.0.0.1:5000/v2/_catalog
curl http://127.0.0.1:5000/v2/tutorials-backend/tags/list
```

Expected: both repositories are listed, and the backend has the tag `1.0`.

## 3. Check that a worker can pull

On `{{worker2}}`:

```bash
docker pull 127.0.0.1:5000/tutorials-backend:1.0
```

This works because `127.0.0.1:5000` on `{{worker2}}` is forwarded by the routing mesh to the registry on `{{manager}}`. Swarm will do exactly this when it schedules tasks on workers.
