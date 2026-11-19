# Container images

Two images run the original DOS game in the browser, from the files in
[`../bmp`](../bmp). They are the other way to play besides the
[Go remake](../README.md).

| Image | How it runs | Saves | Details |
|---|---|---|---|
| **VNC** `schowave/bmp:latest` | DOSBox in the container, streamed to the browser with [noVNC](https://novnc.com) | Host directory, drive `D:` | This page |
| **WASM** `schowave/bmp:wasm` | DOSBox as WebAssembly in the browser ([js-dos](https://js-dos.com/)); the container only serves files and saves | Host directory, one save per browser | [wasm/README.md](wasm/README.md) |

Both are built for `linux/amd64`, published on
[Docker Hub](https://hub.docker.com/r/schowave/bmp) by the
[release workflow](../README.md#releases), and labeled for
[Watchtower](https://containrrr.dev/watchtower/), which pulls new images on
release.

## Contents

- [Quick start](#quick-start)
- [Features](#features)
- [Architecture](#architecture)
- [Deployment](#deployment)
- [Access control](#access-control)
- [Savegames](#savegames)
- [Help page](#help-page)
- [Development](#development)

## Quick start

### VNC image

```bash
docker run -d -p 8080:8080 -v ./savegame:/savegame schowave/bmp:latest
```

Open <http://localhost:8080> and save to `D:` in the game.

<p align="center">
  <img src="../docs/bmp.png" alt="The original game in the browser: club choice with 1.FC Kaiserslautern" width="640">
</p>

### WASM image

```bash
docker run -d -p 8090:8080 -v ./bmp-saves:/data schowave/bmp:wasm
```

Open <http://localhost:8090>. See [wasm/README.md](wasm/README.md) for the
save API and the Synology setup.

### From source

```bash
mise run vnc:run          # VNC image on port 8080, saves in .local/savegame/vnc/
mise run wasm:run-docker  # WASM image on port 8090, saves in .local/savegame/wasm/
```

## Features

- **Browser-based**: play in any browser, nothing to install on the client
- **Persistent savegames**: saves live on the host through a Docker volume (`D:` in the game)
- **Auto-updates**: [Watchtower](https://containrrr.dev/watchtower/)-compatible through container labels
- **Tuned for streaming**: DOSBox config for low-latency VNC (640x480, 16-bit, frameskip)
- **Idle when unused**: DOSBox is paused while no browser is connected, so the container uses next to no CPU between sessions
- **German quick reference** at `/hilfe.html` in both images, see [Help page](#help-page)

## Architecture

The VNC image:

```
Browser (noVNC) ──WebSocket──▸ websockify :8080 ──▸ TigerVNC :5901
                                                       │
                                                  Ratpoison WM
                                                       │
                                                  DOSBox 0.74-3
                                                   ├── C: /dos/bmp     (game files)
                                                   └── D: /savegame    (persistent saves)
```

The WASM image is described in [wasm/README.md](wasm/README.md#architecture).

## Deployment

### Synology NAS

1. Create a project folder on your NAS (e.g. `/volume1/docker/bmp/`)
2. Add `images/vnc/docker-compose.yml` from this repository
3. In **Container Manager** → **Project** → **Create**, point to the folder and start
4. If using a reverse proxy, add WebSocket headers under **Custom Header**:

   | Header | Value |
   |---|---|
   | `Upgrade` | `$http_upgrade` |
   | `Connection` | `$connection_upgrade` |

If a Watchtower instance runs on the NAS, it pulls new images on release.

### Other platforms

```yaml
services:
  bmp:
    image: schowave/bmp:latest
    ports:
      - "8080:8080"
    volumes:
      - ./savegame:/savegame
    # The group that owns ./savegame on the host, so the game may write there.
    # See Savegames below.
    group_add:
      - "100"
    restart: unless-stopped
```

## Access control

> [!WARNING]
> Neither image asks for a password. Do not forward the port to the internet as it is.

The VNC server runs with `-SecurityTypes None`, so anyone who reaches its port is in the running game, with mouse and keyboard, and can overwrite the saves on `D:`. There is only one game, so whoever connects plays it alongside you. The WASM image gives each browser its own save, but anyone who knows or guesses a slot name can read and overwrite it through the API, see [wasm/README.md](wasm/README.md#save-files).

That is fine on a home network. To play from outside, reach the NAS through a VPN such as WireGuard or Tailscale, or put a reverse proxy with its own login in front, for example nginx with basic auth or Authelia. The reverse proxy built into DSM forwards requests but does not ask for a login by itself.

## Savegames

The VNC image mounts two DOS drives:

| Drive | Mount | Purpose |
|---|---|---|
| `C:` | `/dos/bmp` | Game files (inside container) |
| `D:` | `/savegame` | Persistent saves (host directory) |

Save to `D:` in the game. A save placed on `C:` lives inside the container and is gone with the next image, so it does not survive an update. To rescue one from a running container before rebuilding it:

```bash
docker exec bmp find /dos -iname '*.MAN' -exec ls -la {} \;
docker cp bmp:/dos/bmp/YOURSAVE.MAN ./savegame/YOURSAVE.MAN
```

`AUTOSAVE.MAN` ships with the image, so go by the modification date rather than the name to tell your own save apart: the game overwrites `AUTOSAVE.MAN` as you play, which makes a recent date on it yours.

### The mount has to be writable

The game runs unprivileged as user `bmp` (uid 1000), while the mounted directory belongs to whoever created it on the host. If that is somebody else, saving to `D:` simply fails and the game gives no useful hint. Check it directly:

```bash
docker exec bmp sh -c 'touch /savegame/PROBE && echo writable || echo denied; rm -f /savegame/PROBE'
```

`images/vnc/docker-compose.yml` therefore runs the container in group `100`, which on a Synology is `users`, the group owning the shared folders, and whose ACL grants write access:

```yaml
    group_add:
      - "100"
```

On a Synology the POSIX mode can read `drwxrwxrwx` while writing is still refused, because the ACL decides; `chmod` does not help there. On another host, either use the group that owns the directory or `chown -R 1000:1000 ./savegame` instead.

## Help page

Both images ship a German quick reference for the game at `/hilfe.html`, linked from the
bottom right of the game page. The WASM variant also answers the shorter `/hilfe`; the VNC
one does not, because websockify serves files literally, which is why both pages link to
`hilfe.html`.

The page lives at `images/shared/hilfe.html` since both images serve it; both Docker builds take it
from there.

## Development

| Path | Contents |
|---|---|
| `shared/` | Help page and favicon, served by both images |
| `vnc/` | VNC image: `Dockerfile`, start script, DOSBox config, noVNC player page, `docker-compose.yml` |
| `vnc/bench/` | Benchmark for the VNC image with Playwright, see [vnc/bench/README.md](vnc/bench/README.md) |
| `wasm/` | WASM image and its save server, see [wasm/README.md](wasm/README.md) |

| Command | Description |
|---|---|
| `mise run vnc:build` | Build the VNC image |
| `mise run vnc:run` | Stop, build, and start in detached mode |
| `mise run vnc:stop` | Stop and remove the container |
| `mise run vnc:bench [label]` | Build and benchmark the image with checks, see [vnc/bench/README.md](vnc/bench/README.md) |
| `mise run wasm:smoke` | Build the WASM image and check page, bundle and save API |

Both Dockerfiles build with the repository root as context, e.g. `docker build -f images/vnc/Dockerfile .`

CI builds both images on every push to `main` and every pull request. The VNC
image runs the benchmark with `--check`: the picture has to fill the screen,
clicks have to arrive, and the container must go idle without a client; the
screenshot is attached to the run. The WASM image gets a smoke test without a
browser, `wasm/smoke.sh`: page and bundle are served, a save comes back byte
for byte, invalid names and oversized saves are refused, and the server does
not run as root.
