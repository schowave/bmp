<h1 align="center">
  <img src="remake/cmd/bmp/icon.png" alt="" width="96"><br>
  Bundesliga Manager Professional
</h1>

<p align="center">
  The 1990s DOS football management game by Software 2000, re-implemented in Go<br>
  for macOS and Windows, with the rules of the original and the real seasons from 1990/91 to today.
</p>

<p align="center">
  <a href="https://github.com/schowave/bmp/releases/latest"><img src="https://img.shields.io/github/v/release/schowave/bmp" alt="Latest release"></a>
  <a href="https://github.com/schowave/bmp/actions/workflows/ci.yml"><img src="https://github.com/schowave/bmp/actions/workflows/ci.yml/badge.svg" alt="CI"></a>
  <a href="https://github.com/schowave/bmp/actions/workflows/release.yml"><img src="https://github.com/schowave/bmp/actions/workflows/release.yml/badge.svg" alt="Release"></a>
</p>

<p align="center">
  <a href="https://schowave.github.io/bmp/"><b>Website</b></a> ·
  <a href="https://github.com/schowave/bmp/releases/latest/download/bmp-macos.dmg"><b>Download for Mac</b></a> ·
  <a href="https://github.com/schowave/bmp/releases/latest/download/bmp-windows-amd64.zip"><b>Download for Windows</b></a>
</p>

<p align="center">
  <img src="docs/screens.gif" alt="Screens of the Go remake: title, club choice, season choice, main menu, squad, training, stadium, sponsor, transfer market, a league match, newspaper, table and statistics" width="640">
  <br>
  <sub>One season with 1.FC Kaiserslautern</sub>
</p>

## Contents

- [Download](#download)
- [Features](#features)
- [Build from source](#build-from-source)
- [Playing](#playing)
- [Other ways to play](#other-ways-to-play)
- [Development](#development)
- [Releases](#releases)
- [Legal](#legal)

## Download

> The repository and the images are private since 2026-11-19, so these links
> need a login; `mise run release:download` gets the DMG with `gh`. Why, and
> what comes before going public again:
> [ADR 0012](docs/adr/0012-private-until-the-original-is-not-distributed.md).

| System | Download | |
|---|---|---|
| macOS 12 or later, Apple Silicon and Intel | [`bmp-macos.dmg`](https://github.com/schowave/bmp/releases/latest/download/bmp-macos.dmg) | Open the DMG and drag the app into *Applications*. Signed and notarized by Apple; updates itself. |
| Windows 10 or later, 64-bit | [`bmp-windows-amd64.zip`](https://github.com/schowave/bmp/releases/latest/download/bmp-windows-amd64.zip) | Unzip and start `bmp.exe`. SmartScreen warns on the first start: *More info* → *Run anyway*. |

Each program is a single file with the game built in; nothing else to install.
Saves go to `~/Library/Application Support/bmp` or `%AppData%\bmp`.

The Mac app looks for a new release once a day and installs it on request
([Sparkle](https://sparkle-project.org)). The Windows program asks at each
start and offers to open the download page. All releases are on the
[releases page](https://github.com/schowave/bmp/releases).

## Features

- **The rules of the original**: reverse-engineered from the decompiled
  `BMMAIN.EXE` ([specifications](docs/re)), down to its random generator and
  its bugs, so matches, transfers and finances play out as in the original.
- **The original screens**: pictures, fonts and club data are extracted from
  the original files, and each screen is compared pixel by pixel with the
  running original.
- **Real seasons**: besides the clubs of the original, every season from
  1990/91 to 2026/27 with its clubs, squads and logos, from the Bundesliga down
  to the Regionalliga.
- **Up to four managers** on one computer, live match days with goal scenes,
  the DFB-Pokal and the European cups.
- **Hidden keys** of the original's options screen, and the remake's own key
  `o` for the optimal lineup, training and ticket price
  ([list](remake/README.md#hidden-keys-cheats)).

Where the remake deliberately differs from the original is listed under
[*Deviations from the original*](remake/README.md#deviations-from-the-original).

## Build from source

Needs [mise](https://mise.jdx.dev/), which installs the pinned Go; on Linux
also the GL and X11 headers (`sudo apt-get install libgl1-mesa-dev xorg-dev`).

```bash
git clone https://github.com/schowave/bmp.git
cd bmp
mise run setup        # once: pinned tools, Go modules, git hooks
mise run remake:run   # build and play
```

`mise run remake:build` builds `remake/bin/bmp`, `mise run remake:dist` the
Windows program and (on macOS) the Mac app and DMG in `remake/bin/dist`. The
command-line options are in [remake/README.md](remake/README.md#command-line-options).

## Playing

The controls follow the original: the left mouse button selects, screens
close with *HAUPT MENU* or *WEITER*. After the title choose the season, type
the managers' names below the faces and click a club for each; a right click
opens the options, a second one starts the game. In the main menu a click on
the calendar sheet ends the turn. The full walk-through is in
[remake/README.md](remake/README.md#playing).

## Other ways to play

The original DOS game also runs in the browser from two container images, one
streaming DOSBox over VNC and one running DOSBox as WebAssembly:

```bash
docker run -d -p 8080:8080 -v ./savegame:/savegame schowave/bmp:latest
```

Setup, Synology, saves and security are in [images/README.md](images/README.md).

## Development

Tasks are defined in `mise.toml`; `mise tasks` lists them all.

| Command | Description |
|---|---|
| `mise run setup` | Once after cloning: install the pinned tools, download the Go modules, enable the pre-commit hook |
| `mise run check` | All fast checks: golangci-lint, then vet, format and tests of `remake/` and the save server |
| `mise run remake:test-long` | The tests that play whole seasons |
| `mise run remake:shot DEMO OUT` | Screenshot of a screen of the remake |
| `mise run release [version]` | Start the release workflow, see [Releases](#releases) |
| `mise run release:download [version]` | Download the signed DMG of a release (default: the latest) with `gh` into `~/Downloads` and open it, also while the repository is private |

| Path | Contents |
|---|---|
| `remake/` | The Go remake, see [remake/README.md](remake/README.md) |
| `site/` | The website, published to GitHub Pages by `.github/workflows/pages.yml` |
| `docs/re/` | Rules and screens of the original, reverse-engineered from `BMMAIN.EXE` |
| `docs/adr/`, `docs/glossary.md` | Architecture decisions and the terms of the game |
| `tools/re/` | Reverse-engineering tools and the decompilation, see [tools/re/README.md](tools/re/README.md) |
| `images/` | The two container images, see [images/README.md](images/README.md) |
| `bmp/` | The original game files |
| `go.work` | Go workspace of both modules (`remake/`, `images/wasm/`) |

Every push to `main` and every pull request runs `mise run check`, the season
tests, and builds and checks both images. Notes for coding agents are in
[AGENTS.md](AGENTS.md), review rules in [CODING_STANDARDS.md](CODING_STANDARDS.md).
The animation at the top is rendered from the remake's demo screens with
`remake/tools/readme-gif.sh` (needs ImageMagick and an awake display).

## Releases

Releases are made by GitHub Actions only:

1. Run **Actions** → **Release** → **Run workflow**, or `mise run release [version]` (needs the `gh` CLI).
2. Enter a version (e.g. `5.2.0`) or leave it empty for the next patch version. It must be above the latest tag.
3. The workflow runs CI, builds both images and pushes them under the version tag alone, and builds the Windows and Mac programs (`mise run remake:dist`). The DMG is signed with a Developer ID, notarized and stapled, and signed for Sparkle.
4. Only once all of that worked does it tag the commit it built (with `VERSION` set), move the image tags `latest` and `wasm`, and attach `bmp-windows-amd64.zip`, `bmp-macos.dmg` and `appcast.xml` (the Mac app's update feed) to the GitHub release.
5. Last it merges the `VERSION` commit into `main` through a pull request, opened by the GitHub App `bmp-release` so that CI runs on it as the ruleset of `main` requires; the pull request merges by itself once CI is green.

A run that fails or is cancelled before step 4 leaves no tag behind; one that fails in step 5 leaves a complete release, and the next run counts from its tag. Only one release runs at a time.

> [!NOTE]
> Needs the secrets `DOCKERHUB_USERNAME`, `DOCKERHUB_TOKEN` and `RELEASE_APP_PRIVATE_KEY` with the variable `RELEASE_APP_ID` (the GitHub App `bmp-release`, installed on this repository with write access to contents and pull requests). The Mac app is
> signed, notarized and updates itself only with the secrets
> `DEVELOPER_ID_CERT_P12` (base64), `DEVELOPER_ID_CERT_PASSWORD`,
> `NOTARY_API_KEY`, `NOTARY_API_KEY_ID`, `NOTARY_API_ISSUER`,
> `SPARKLE_PRIVATE_KEY` and the variable `SPARKLE_PUBLIC_KEY`; without them the
> DMG is signed ad hoc and the release has no appcast.

## Legal

*Bundesliga Manager Professional* and the original files in `bmp/` belong to
Software 2000. This is a fan project, not affiliated with the rights holders;
it keeps the game playable and re-implements it for study.

The rest of the repository is not openly licensed: [LICENSE](LICENSE) says
what it covers and what not.
