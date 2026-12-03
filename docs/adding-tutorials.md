# Adding a tutorial

Tutorials are plain Markdown files in `backend/content/tutorials/`. They are embedded into the backend binary and synchronised into PostgreSQL at startup.

## Layout

```
backend/content/tutorials/<slug>/
├── tutorial.yml          metadata
├── 01-first-step.md
├── 02-second-step.md
└── ...
```

The folder name is the tutorial **slug** (used in the URL). Steps are ordered by file name, so keep the numeric prefix.

### `tutorial.yml`

```yaml
title: Build a Docker Swarm cluster on Debian VMs   # required
summary: One or two sentences shown on the list page
category: Docker                                    # shown as a tag
position: 1                                         # ordering on the list page
```

### Step files

Each step starts with a YAML front matter containing a `title`, followed by Markdown:

````markdown
---
title: Install Docker
---

Some text, then a command (the site adds a Copy button to code blocks):

```bash
apt install -y docker-ce
```
````

Supported highlighting languages: `bash`, `sh`, `yaml`, `json`, `ini`, `dockerfile` (others render as plain text; register more in `frontend/src/markdown.ts`). Raw HTML is disabled.

## Publishing changes

- **Development:** save the file; the backend restarts and re-seeds.
- **Production (Swarm):** rebuild and push the backend image with a new tag, then update the service (see tutorial step *Scale, rolling update and rollback*).

The seeder is idempotent: it updates existing tutorials, and **removes** tutorials and steps whose files no longer exist.

## Checklist for a good tutorial

- State the goal and the prerequisites first.
- Give copy-pasteable commands and the **expected output**.
- Add a "verify" section to every step that changes something.
- Explain *why*, not only *what*.
