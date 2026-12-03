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

## Customisable values (variables and preferences)

Commands in a tutorial often contain values that depend on the reader's environment (host names, IP addresses, ports, user names). Instead of hard-coding them, declare **variables** in `tutorial.yml` and reference them as `{{key}}` in the Markdown:

```yaml
variables:
  - key: manager            # [a-z][a-z0-9_]*, referenced as {{manager}}
    label: Manager hostname # shown on the Preferences page
    type: hostname          # hostname | ip | cidr | port | username | text
    default: docker1        # must be valid for the type
    group: Cluster nodes    # section of the Preferences page (default: General)
    description: Optional help text
```

````markdown
```bash
ssh {{ssh_user}}@{{manager_ip}}
```
````

How it works:

- The reader sets their values on the **Preferences** page. Anonymous readers keep them in a **cookie in their browser** (`tutorial_prefs`, one year); no account is needed. Logged-in readers also have them saved on their account (table `user_preferences`), so they follow them across devices.
- The browser replaces every `{{key}}` with the reader's value, or the default if none is set or the stored value is invalid. Titles are substituted too.
- Values are validated against a strict pattern per type (no spaces or shell metacharacters), because readers paste them into a shell. The patterns exist twice and must stay in sync: `backend/internal/tutorials/variables.go` and `frontend/src/preferences.ts`.
- The same `key` can be declared by several tutorials (for example a shared VirtualBox lab); the Preferences page shows it once and the value is shared.
- The backend refuses to start if a step uses an undeclared `{{key}}`, a default is invalid, or a key is declared twice (`go test ./...` checks the real tutorials too). Go template syntax such as `{{ .Spec.Labels }}` or `{{.ID}}` is not affected: only `{{lowercase_key}}` is substituted.
- Do not store secrets in preferences: cookies are sent with every request to the site, and preferences are stored in clear text in the database.

## Publishing changes

- **Development:** save the file; the backend restarts and re-seeds.
- **Production (Swarm):** rebuild and push the backend image with a new tag, then update the service (see tutorial step *Scale, rolling update and rollback*).

The seeder is idempotent: it updates existing tutorials, and **removes** tutorials and steps whose files no longer exist.

## Checklist for a good tutorial

- State the goal and the prerequisites first.
- Give copy-pasteable commands and the **expected output**.
- Add a "verify" section to every step that changes something.
- Explain *why*, not only *what*.
