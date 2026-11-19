---
name: repo-visibility
description: Sets the GitHub repository and the Docker Hub repository schowave/bmp together to private or public, and checks what an anonymous visitor then sees (website, release downloads, images). Use when the user wants to hide or publish the project, set the repo or the images private or public ("Repo privat stellen", "wieder öffentlich machen"), or asks whether the project is currently visible.
---

# Set the visibility of the project

The project is visible in two places that must change together: the GitHub
repository (code, `bmp/`, release downloads, website) and the Docker Hub
repository (VNC and WASM images, which contain the original files). The
background is the legal assessment of the original files, the texts of the
original in the code and the Transfermarkt data: hiding only one of the two
leaves the other public.

Changing the visibility is outward-facing. Run `private` or `public` only when
the user asked for exactly that in this conversation; otherwise show `status`
and ask.

## Status

```bash
python3 -I .claude/skills/repo-visibility/scripts/visibility.py status
```

## Private

```bash
python3 -I .claude/skills/repo-visibility/scripts/visibility.py private
```

Tell the user what this costs, as it is not obvious:

- The release downloads (DMG, ZIP, `appcast.xml`) need a login, so the
  website's download links break and installed apps get no updates (Windows
  fails silently, `remake/cmd/bmp/update_windows.go`).
- GitHub Pages is deleted on the free plan; the website returns 404.
- Copies already out stay out: downloaded apps and pulled images.
- The Go module proxy (`proxy.golang.org/github.com/schowave/bmp/remake`)
  does not accept removal requests (its FAQ). It caches a module whose
  LICENSE does not allow redistribution only temporarily, and `LICENSE` says
  "All rights reserved", so its copy expires once the repository is private.
  Do not suggest filing an issue in `golang/go`: it would be refused and is
  public.
- Do not request `proxy.golang.org` URLs of the module while it is public:
  a request makes the proxy fetch and cache the current version.
- On the free plan, GitHub does not enforce the ruleset of `main` in a
  private repository, so `main` takes pushes without CI while it is private.

## Public

Before running it, check what would become public and tell the user:

- Does `bmp/` exist, or `remake/internal/embedded/data`? Are the texts of the
  original still in `remake/internal/game/newspaper_text.go` and
  `msgtexts.go`? If yes, the original files and texts go public again; ask
  whether that is intended.

```bash
python3 -I .claude/skills/repo-visibility/scripts/visibility.py public
```

The script re-creates the Pages site (build type GitHub Actions) when it is
gone. The site only comes back with a run of the Pages workflow; AGENTS.md
requires asking before `gh workflow run`, so ask, then:

```bash
gh workflow run pages.yml --repo schowave/bmp
```

## Credentials

Docker Hub uses `$DOCKERHUB_USERNAME`/`$DOCKERHUB_TOKEN`, else the docker.io
login of podman (`podman login docker.io`). The token needs read, write and
delete rights to change the privacy. The script never prints it; do not print
it either.

## Check the result

The script ends with `status`. Expected for private: repository PRIVATE,
Docker Hub not visible (HTTP 404), Pages not configured, website and download
HTTP 404. For public: PUBLIC, Docker Hub PUBLIC, website HTTP 200 after the
Pages workflow, download HTTP 200 (or 404 if no release exists).
