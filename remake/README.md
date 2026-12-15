# Bundesliga Manager Professional — Go remake

A re-implementation of the 1990s DOS football management game *Bundesliga
Manager Professional* in Go with [Ebitengine](https://ebitengine.org).

The rules were reverse-engineered from the original `BMMAIN.EXE` (see the
specifications in [`../docs/re`](../docs/re)). The pictures, fonts and the
club database are not redrawn: they are extracted from the original files
in [`../bmp`](../bmp) into open formats in
[`internal/embedded/data`](internal/embedded/data) and built into every binary. Screens are drawn on a 320×240 canvas like the
original.

## Contents

- [Requirements](#requirements)
- [Quick start](#quick-start)
- [Command-line options](#command-line-options)
- [Playing](#playing)
- [Project layout](#project-layout)
- [Development](#development)
- [Deviations from the original](#deviations-from-the-original)
- [Legal](#legal)

## Requirements

- **Go** in the version of [`go.mod`](go.mod)
- **[mise](https://mise.jdx.dev)** for the tasks below (optional; each task
  is a plain `go` command, see [`../mise.toml`](../mise.toml))
- **Linux only:** the GL and X11 headers Ebitengine builds against, e.g.
  `sudo apt-get install libgl1-mesa-dev xorg-dev`

The original game in `../bmp` is only needed to extract the files anew, for
the tests against `BMMAIN.EXE` and for the reverse-engineering tools.

## Quick start

From the repository root:

```sh
mise run remake:build   # = go build -o bin/bmp ./cmd/bmp
remake/bin/bmp
```

`mise run remake:restart` builds and starts it and ends the game it started
before, for trying out a change. Or run it straight from the sources with `mise run remake:run` (`go run
./cmd/bmp`).

### Windows and Mac programs

`mise run remake:dist` builds into `bin/dist`:

- `bmp.exe`, the game for 64-bit Windows, which cross-compiles on any system.
- On macOS only (`tools/dist-mac.sh`): `Bundesliga Manager Professional.app`,
  one binary for Apple Silicon and Intel, and `bmp-macos.dmg` with the app and
  a link to *Applications*.

The game files are built in, so each is a single file; saves go to the user's
config directory (`%AppData%\bmp`, `~/Library/Application Support/bmp`). They
carry the original files of Software 2000.

Two variables of the environment make the Mac app of a release:

- `SIGN_IDENTITY`: the codesign identity, e.g. `Developer ID Application: Name
  (TEAMID)`; everything is then signed with the hardened runtime and a
  timestamp, as notarization requires. Default `-`: ad hoc, enough to try the
  app; on another Mac Gatekeeper then blocks it until you click *Open Anyway*
  in *System Settings* → *Privacy & Security* or run `xattr -dr
  com.apple.quarantine` on it.
- `SPARKLE_PUBLIC_KEY`: the EdDSA public key of the updates. With it and a
  `SIGN_IDENTITY` (an ad-hoc app could not install the updates) the app
  carries Sparkle.framework (fetched into `bin/sparkle-*` and checked against
  its hash) and updates itself from `releases/latest/download/appcast.xml`.
  The game loads Sparkle at run time with purego (`cmd/bmp/update_darwin.go`),
  so builds without the framework (`go run`, `remake:build`) do not update.

The Windows program has no signature; `remake:dist` links the version into it
(`-X main.version`), and at each start it asks the GitHub API for the latest
release (`internal/update`) and offers a newer one in a dialog: *Ja* opens the
download page, *Nein* skips that version (file `update-skip` in the save
directory), *Abbrechen* asks again next time. Development builds have no
version and never ask. Decision in
[ADR 0011](../docs/adr/0011-updates-with-sparkle-and-a-release-check.md).

The release workflow runs the task on macOS, notarizes and staples the DMG,
signs it for Sparkle (`sign_update`), writes the appcast (`tools/appcast.sh`)
and attaches `bmp-windows-amd64.zip`, `bmp-macos.dmg` and `appcast.xml` to
the GitHub release.

The icon of both programs and of the game's window is `cmd/bmp/icon.png`: the
letters of the title banner (PIC/4.VGA) in three lines on its turf, framed by
the marble of PIC/22.CP, so that it still reads at small sizes.
`mise run remake:icon` (`go run ./cmd/bmpicon`) draws it anew from the
embedded files. For the `.exe`, the task runs go-winres (`go run
github.com/tc-hib/go-winres@v0.3.3`), which links the icon and the version of
`VERSION` into it; the app gets an `.icns` made with `iconutil`.

### The original files

`internal/embedded/data` holds what the game needs from `../bmp`, converted
into open formats (`Extract` in `internal/assets/extract.go`, decision in
[ADR 0005](../docs/adr/0005-extract-into-open-formats.md)). It is checked in
and embedded by every build, so neither building nor running needs the game
directory.

| File | From the original | Content |
|---|---|---|
| `clubs.json` | `MANA.DAT` | 200 clubs: name, three strength values; the 64 German ones also logo (picture number) and 20 player names by position (2 goalkeepers, 6 defenders, 7 midfielders, 5 forwards). Names in UTF-8, limited to code page 437 and 22 (clubs) or 25 (players) characters |
| `pic/N.png`, `pic/full/N.png` | `PIC/N.VGA`, `PIC/N.CP` | Pictures as indexed PNGs: the pixels are palette indices, the colour table is palette 0 for viewing. The club logos are `pic/80.png` to `pic/143.png` |
| `palettes.json` | `PIC/1.PAL` | The three palettes, 256 colours `#rrggbb` each |
| `scenes/N.T.json` etc. | `TORE/N.T` etc. | Goal scenes, one frame per line: panorama scroll and 27 objects `[x, y, sprite]` |
| `scenes/counts.json` | `TORE/ANZAHL` | Numbers of normal, penalty and joke scenes |
| `fonts.json` | `BMMAIN.EXE` | The bitmap fonts |

`mise run remake:extract` writes the directory anew from `../bmp`; a test
fails when the two differ, another that the conversion loses nothing.
`-data DIR` or `$BMP_DATA` makes the program read an extract from another
directory, for example one with edited clubs or logos (`go run
./cmd/bmpextract -out DIR` writes one to start from). An edited picture must
stay an indexed PNG.

### The real seasons

`internal/seasons/data` holds the clubs of the seasons 1990/91 to 2026/27 as
club databases in the format of `clubs.json`, with the logos of the clubs the
original does not have (`pic/`). These files are the data of the seasons; the
sources of the logos and of the tables of the first versions are in
`internal/seasons/credits` ([ADR 0009](../docs/adr/0009-real-seasons-from-transfermarkt.md)).

A season is updated or added from transfermarkt.de:

```sh
mise run remake:seasons-update             # the running season
mise run remake:seasons-update -- 2027     # one season
mise run remake:seasons-update -- 2025 2026   # several
```

The task fetches tables and squads with `tools/transfermarkt` into
`$BMP_TM_DIR` (default `.local/transfermarkt` in the repository, which git
ignores, with its cache), from 2008/09 on also
the Regionalliga, and the foreign clubs of the European cups
(`YYYY-YY.europe.json`). `cmd/bmpseasons update` writes the seasons from
them: the clubs on the places of the game with strengths from their table
and their most valuable players, the places outside the leagues from the
Regionalliga, the foreign clubs from the European cups. What the files
lack comes from the season before: clubs, logos, foreign clubs. A club
keeps the name it has in the season, else in the season before, else in
the latest earlier season that has it, so that names and logos do not
change with the spelling of Transfermarkt ("SG DYNAMO DRESDEN", "SV 07
ELVERSBERG"); second teams only take places no other club fills. Before
the
first game of a season its tables say nothing, so clubs without games rank
by the season before, the league they played in first, then their strength
there; fetch the season again later in the season for strengths from its
table. A new second team gets the logo of its first team, any other new
club a plain shield, noted as such in
`internal/seasons/credits/logos.csv` for `bmpseasons logo`. It runs
with `uv` (pinned in `../mise.toml`), which takes the Python packages
`requests` and `beautifulsoup4` from the group `transfermarkt` of
`../pyproject.toml`.

A new season, step by step:

1. `mise run remake:seasons-update -- 2027` and read its output: a league
   that could not be fetched, or that shows the running season instead of
   the one asked for, leaves the season unwritten; "Regionalliga not found"
   or no foreign clubs mean those come from the season before.
2. `git diff --stat remake/internal/seasons` shows what changed; "N new
   logos" in the output are clubs with a plain shield.
3. Give them their logos: `go run ./cmd/bmpseasons logo -club "NAME" -image
   FILE -source "…"` (below).
4. `mise run remake:shot seasons OUT.png` and the setup of the season: the
   clubs and their logos.
5. `mise run check`, then commit the season, its logos and credits.

Transfermarkt orders a squad by market value only from 2004/05 on; before,
in the order of its squad page, by position. The seasons 1995/96 to 2003/04
take their squads by the games in the league instead:

```sh
mise run remake:seasons-games              # 1995/96 to 2003/04
```

`tools/transfermarkt/tm_games.py` finds for each German club of a season the
Transfermarkt squad its players come from, fetches only for those clubs
their performance data (`YYYY-YY.squads.json`, the most games first, then
the most minutes), and `cmd/bmpseasons squads` gives the clubs those players
and changes nothing else. `remake:seasons-update` of one of these seasons
takes the squads of its `YYYY-YY.squads.json` too, so it keeps the order by
games; `remake:seasons-games` fetches them anew.

How the pieces fit, a pipeline of files: each stage reads the files of the
one before and can run, resume and be tested on its own.

```text
transfermarkt.de ── tm_fetch.py (reads the pages)
  → .cache/YYYY/*.json                            tables, squads, games, cups
  → tm_json.py, tm_games.py
  → YYYY-YY.json, .europe.json, .squads.json      in $BMP_TM_DIR
  → bmpseasons update | squads
  → internal/seasons/data/YYYY-YY.json            what the game reads
```

`internal/seasons/update` is the core: plain functions from these files and
the season before to a season (`Season`, `SetSquads`), plus the readers of
the Transfermarkt files (`ReadClubs`, `ReadForeign`, `ReadSquads`);
`cmd/bmpseasons` reads the seasons and writes the files. `match.go` and
`names.go` turn the names of Transfermarkt into those of the game, so that
its spellings do not leak into the seasons. New data belongs in a new stage, new rules for
the places, strengths or squads in `update`.

When Transfermarkt changes its pages, `tools/transfermarkt/tm_fetch.py`
reads nothing or too little; the output of step 1 shows it.

A club with a plain shield gets a logo of an image, drawn in the colours of
the logos of the original, in every season it plays in:

```sh
go run ./cmd/bmpseasons logo -club "SPVGG WEIDEN" -image weiden.png -source "where it comes from"   # in remake/
```

## Command-line options

| Flag | Default | Purpose |
|---|---|---|
| `-data DIR` | `$BMP_DATA`, else the built-in files | Directory of an extract of the original (see [The original files](#the-original-files)) |
| `-saves DIR` | user config directory | Save games and the high-score tables (`HIGH.xy` in the format of the original, so the tables of `../bmp` can be copied there) |
| `-scale N` | `3` | Window size as a multiple of 320×240 |
| `-demo NAME` | | Open a development demo screen |
| `-demo-team N` | `9` (Borussia Dortmund) | Club of the manager in the demo screens (`0`: 1.FC Kaiserslautern) |
| `-demos` | | List the demo screens and quit |
| `-shot FILE` | | Save the canvas as a PNG and quit (with `-shot-frame N`, default 10) |
| `-script FILE` | | Play a development input script and quit (see `internal/ui/script.go`) |
| `-control DIR` | | Play the scripts written to `DIR/cmd` while running, for playtests (driver: `tools/playtest.sh`) |
| `-tps N` | `60` | Ticks a second with `-control`; 600 plays ten times as fast |
| `-load FILE` | | Start with a save game |

## Playing

The controls follow the original: the left mouse button selects; the right
mouse button confirms in some places (setup, lineup reserves, sponsors) but
does not leave screens, which close with the HAUPT MENU or WEITER button.

1. **Season:** after the title, as in the original, comes the setup with
   the clubs of the original, which are those of 1991/92. When real seasons
   are built in (`internal/seasons`), left of the club name stands the
   season played with, right of it the key `S` that lists them; a season or
   ORIGINAL goes back to the setup with their clubs, keeping the names typed
   so far, and a right click goes back unchanged.
2. **Setup:** click the name field below a face and type the name. Click
   left or right of the middle of the logo strip to scroll it (hold the
   button to keep it moving), and click the empty field above the face to
   give that manager the club in the middle. Up to four managers. A right
   click opens the options (level, game length, historic start), a second
   right click starts the game. NEU in the disk menu adds managers later.
3. **Cup draws** ask whether to watch them ("ABER KLAR" shows the draw).
4. **Main menu:**
   - The icons on the left open the desk (statistics, eternal table,
     history, stadium, bank, sponsors), the leagues (tables, results,
     strengths) and the team (lineup with the pitch to place the players,
     contracts, transfer market, training, training camp, top scorers).
   - On the right: cups and the disk menu (load, save, high scores,
     options, NEU).
   - A click on the calendar sheet ends the turn, a click in the middle
     opens the messages, and a right click on the manager tearing his hair quits
     the game.
5. **Match days** run live with the goal scenes:

   | Input | Effect |
   |---|---|
   | Left button | Plays the rest of the half at once |
   | Space | Opens the options |
   | `r` or `w` after a scene | Replays it |
   | Right button | Names the author of the last scene |

### Hidden keys (cheats)

Like the original, the options screen reacts to a few keys that are not
shown anywhere (`f_262f_01b8`, `Cheat` in `internal/game/cheats.go`). Open
the screen with OPTIONEN in the disk menu or with Space on a match day and
type the letter; the frame of the screen flashes briefly when the key was
taken. The keys act on the manager who is on turn.

| Key | Effect |
|---|---|
| `0` to `5` | Sets the level to that digit, as shown in the header of the screen (`LEVEL n`); `0` is the easiest |
| `s` | Every player of the squad gets tendency 68 and fatigue 50 |
| `a` | Like `s`, and all three skills of every player become 99 and the account 99,999,999 DM |
| `g` | Adds 200,000 DM to the account |
| `d`, `p` | Keys of the original without an effect in the remake, which has no state for them (`d` clears the table of loaded saves, `p` sets a flag) |

The level selects the high-score table (`HIGH.<length><level>`), so a game
whose level was changed here is entered in the table of the new level.

The remake adds keys of its own, which the original does not have (why they
rate by the engine of the original: [ADR 0006](../docs/adr/0006-rate-lineups-by-the-engine-of-the-original.md)):

| Where | Key | Effect |
|---|---|---|
| Tactics board of the lineup screen in a turn (not the substitution screen of a match) | `o` | Sets the lineup with the most expected points against the next opponent |
| Training screen | `o` | Sets the training plan with the strongest eleven over the rest of the season |
| Stadium screen | `o` | Sets the ticket price with the most gate money at the next home match |
| Main menu of a turn | `o` | All three: the training, the lineup, the ticket price |
| Negotiation panel of a contract (contract list, season end, purchase) | `o` | Fills in the cheapest offer the player accepts for sure |
| Setup of a new game, with real seasons built in | `s` | Opens the choice of the season to play, or of the original |

#### The lineup key

It starts from the automatic lineups of the three formations and from the
lineup the manager has, improves each by swapping players (also with the
bench, never an injured or suspended one) or moving them to a free cell of
their line, always by the change that gains most, and takes the best. From
that one it tries every single swap, even one that loses, and improves again
from there, so that two changes that only help together are found too; this
takes about a fifth of a second. The rating is
the expected points per match (2 for a win, 1 for a draw) that the engine of
the original gives the lineup, so it weighs the goals scored against the goals
let in as a result does: the strengths of the lineup as the original
calculates them (`f_0f9d_0002`), the chances of a half (`f_0f9d_08e9`) and the
odds of a goal (`f_0f9d_0c3b`), in `internal/game/lineupmodel.go`; a test
checks it against a run of the dice of the engine. Cards, injuries,
substitutions and the 9 goals a side stops at are left out. Nobody is fielded
out of place: the goalkeeper stays in goal and a field player in his own line
or next to it. A tired player plays only if he is worth his load
(`internal/game/lineupload.go`): a match adds 7 to 10 to the Erschöpfung of a
player in the team, a turn day of training takes about 3 off, and above 135
his training does little and an injury in training gets likelier. The load
plays the next eight turn days of the calendar with the means of the dice,
once with the player in today's match and once without, and counts how far
the first runs above 135 more than the second, at 0,002 points a point and
day: at Erschöpfung 130 a player costs 0,07 points with a match a week and
0,12 in a week with two (0,03 and 0,11 if his Kondition beats his Technik),
and less before the winter break or at the end of the season. The turn days
before a match that is not today count with their training, and in the
winter break the training adds about 3 a turn day to the Erschöpfung, but on
level 2. The rating in the note does not count the load, so it can be
lower than before when a tired player rests. In a match of a cup (DFB-Pokal,
Europapokal) nobody rests for his load: the lineup is the best for the match,
whatever it costs later, and the note says `(POKAL)` after the opponent. A
cup match is rated by the chance to go through, a draw counting half a win
(extra time and the shoot-out are taken as a toss), where a league match
counts the points of the league. The second leg of a European tie is not
known to the rating.

Where the rating is no better for it, a player plays in the line of his
position: a player of the bench whose position is that line takes the place of
a field player out of his line if the rating less the load falls by less than
`LineupMinGain` in all, as the engine picks who scores and gets the cards by
the position, which the rating does not see. After that the stronger player
plays: a player of the bench who is a point of Strength (less a sixtieth of his Erschöpfung per
point) stronger than a player of his position takes his place if the rating
less the load does not fall, as the match leaves out what a stronger player
helps with (cards, injuries, substitutions, the clubs after the next). A
lineup that changes this way is manual.

- With a match today the rating is against the next opponent in his venue:
  the strengths of the clubs change before the turn and not again before the
  match, so he plays as the strengths screen shows him. The lineup values
  of the manager have dice of their own (a wrong side or position, no
  goalkeeper), so the rating is the mean of eight fixed series of them. The
  note names the opponent: `GEGEN` for a home match, `BEI` for an away
  match. An opponent with a human
  manager counts as no opponent, because his lineup is not known yet.
- Without a match, or against a human, the rating is the mean over every other
  club of the league, home and away, and the dice count with their mean. One club
  would not do there: the odds of a goal of the original have a step (with the
  attack 0 to 3 points behind the defence a chance is a goal for sure, one
  point ahead it is two in three), which the search would use for nothing
  against the others.

Each key leaves a note of what it did instead of a message, as long as the
screen is open: in the footer of the lineup screen (while no hint is shown
there; beside the tactics board on pages that turn every 2.5 seconds), under the intensity
of the training screen, below the table of the stadium screen, and in the
middle of the main menu until the turn ends. The lineup note gives the points
with a decimal comma (`OPTIMAL 1,13 +0,08`): the rating of the new lineup and
its gain, the two changes worth most (`MÜLLER FÜR MEIER +0,06`, `HOFF TAUSCHT
MIT KRAUS +0,04`, `KRAUS UMGESTELLT +0,03`, `KRAUS NEU` into a team that
had no 11 players, or `AUFSTELLUNG BLEIBT`), the
opponent and the ratings of the automatic lineups of the three formations
(`STAND.`: 4-4-2, 3-5-2, 3-4-3), against the same opponent or clubs. What a
change is worth is the score of the new lineup less the score with that change
alone undone, the load counted; a change that cannot be undone alone (a
forward who plays for a defender in a new formation, or a player new in a
team that had no 11 players) has no value. Until the squad changes by hand
(also by a sale or a contract in the contract talk), the footer of the
number, position or name of a player the key changed says why (`FÜR MEIER
+0,06 (ERSCH. 138)`; a move worth `+0,00` helps only together with the
others). A second press that finds nothing to change keeps the note and the
explanation of the first. Every other player says why
he plays or not, against the best swap with the other side of the team:
`SPIELT, +0,05 VOR POVLSEN` (the lineup with him is worth 0,05 points more
than with the best one who could come in for him), `BANK, -0,04 STATT ZORC
(ERSCH. 140)` (against the one he would best replace), `GLEICH GUT` for a
difference below 0,03, for which the key changes nothing, and `FEHLT:
VERLETZT` or `GESPERRT`. Without the key the footer is that of the
original. A change counts only if it raises the rating by 0,03 points (the model
is not more exact), so the lineup is left alone where nothing is gained. The
lineup stays automatic if the automatic one of the formation is already the
best, otherwise it becomes manual.

#### The training key

It sets the 20 training points, the intensity and the 10 position points. It
plays the rest of the season with the training of the original (`develop`,
the injuries in training and the Erschöpfung of the matches) on copies of the
game for each plan it tries: every split of the training points at intensity
6 and 10 over a part of the season, then every intensity for the best splits
and single moves of the position points over all of it
(`internal/game/trainingopt.go`). The strength is that of the best goalkeeper
and the ten best field players, (Kondition + Technik + Form) / 3 less the
Erschöpfung as the lineup counts it; the note names it for the new plan and
the old one (`OPTIMAL 41,0  BISHER 37,5`). Training camps and the youth work
are left alone. The plan looks to the end of the season, so pressing it again
now and then is enough: after transfers or long injuries.

#### The ticket price key

It tries every price of the screen (5..25 DM) and keeps the one with the most
expected gate money, attendance × price, at the next home match: today's if
it is at home, else the next home match of the league. The attendance is that
of the original (`f_0f9d_11e0`, `internal/game/ticketopt.go`), the mean of 32
fixed series of its dice. The note names the price, its gain against the
price before and the gate money (`EINTRITT 12 +12.157  EINNAHME 132.157`)
and the opponent; without a home match left the price
stays. The price changes nothing else in the original.

#### The contract key

Click a player in the contract list, press `o` in the panel below it and
then NEUER VERTRAG; at the season end and in a purchase the panel opens by
itself. The key fills in the length and the lowest salary that the player
accepts whatever the dice of the original draw (`f_2277_2270`,
`OptimalContract` in `internal/game/contracttalk.go`); it negotiates
nothing itself and uses no dice. With a length typed in first, it fills in
the salary for that length; otherwise it takes the longest length up to 4
that has a sure salary. A player who asks for a length himself gets it at
his salary. Otherwise the player draws a threshold of about
`value × (88 + 13 × seasons left) %` in a range of 10 points, at the
season end also times (132 − age) to (152 − age) %, and takes a salary
above it as long as the threshold stays below 100,000 DM: the key offers
1 DM above the highest threshold, rounded up to full 100 DM, and not less
than the salary so far. With no sure offer, the panel shows
`KEIN SICHERES ANGEBOT` in place of the player for a moment.

What the rules mean for a game over several seasons:

- A salary never goes down: an extension below it is refused. Every raise
  stays until the player leaves.
- The salary a player asks for grows with the cube of his skills, but a
  longer contract costs only about 13 points more per season. Extend young
  players who get better early and for 4 seasons.
- A player whose threshold can reach 100,000 DM refuses every extension, and
  at the season end he leaves for half his value. Extend stars for long
  while they still accept.
- At the season end the age makes a young player up to a third dearer, and
  players can retire. Extend the contracts with one season left late in the
  season instead.
- When a player offers an extension himself (one season left), it costs no
  raise.
- Every season left takes 1/7 off a transfer fee: keep players to be sold
  short.

#### The key of the main menu

It runs the training key, the lineup key and the ticket price key, and the
note names the ratings with their gain against the ones before
(`AUFSTELLUNG 1,13 +0,41`, `TRAINING 41,0 +3,5`, `EINTRITT 12 +12.157`) and the
opponent of the lineup. A submenu or the panel of the messages covers it; while
the panel with new messages is open, it takes the keys, so close it first.

## Project layout

| Path | Content |
|---|---|
| `cmd/bmp` | The game |
| `cmd/bmpextract` | Extracts the original files into open formats in `internal/embedded/data` |
| `cmd/bmpicon` | Draws the icon `cmd/bmp/icon.png` from the embedded title banner |
| `cmd/scenepreview` | Plays a single goal scene in a window, for development |
| `cmd/bmpseasons` | Writes real seasons into `internal/seasons/data` from Transfermarkt season files |
| `internal/assets` | Readers of the original files (EXEPACK unpacker, picture format, palettes, the bitmap fonts inside `BMMAIN.EXE`, `MANA.DAT`, goal scenes) and of the extract |
| `internal/game` | The rules: calendar, fixtures, match engine, cups, finances, stadium, players, transfers, season end. Deterministic (the random generator of the MS C runtime), saved as JSON |
| `internal/ui` | The screens on the 320×240 canvas |
| `internal/embedded` | The original files built into the binary |
| `internal/seasons` | The real seasons 1990/91–2026/27 built into the binary, their credits; `update` makes a season from Transfermarkt |
| `testdata/original` | Reference screenshots of the original (see its README) |
| `tools/transfermarkt` | Fetches tables, squads and games of seasons from transfermarkt.de (`mise run remake:seasons-update`, `remake:seasons-games`) |
| `tools/shots.sh` | Renders every demo screen to a PNG |
| `tools/readme-gif.sh` | Renders the tour of screens at the top of [`../README.md`](../README.md) (`../docs/screens.gif`) |
| `tools/playtest.sh` | Plays the game through `-control` for playtests (see [`../docs/playtest.md`](../docs/playtest.md)) |

## Development

### Tests

```sh
mise run remake:test       # go mod tidy -diff, go vet, gofmt -l and go test -short -timeout 300s
mise run remake:test-long  # all tests, also those that play whole seasons (CI)
mise run remake:test-tm    # the Transfermarkt scripts, offline with python3
mise run remake:test-amd64 # on Apple Silicon: seasons and extract as amd64, as in CI
```

Why the season tests are not in `check`: [ADR 0007](../docs/adr/0007-season-tests-outside-check.md).

The tests compare constant tables with the original executable, check the
start finances against the original, play several seasons with random
managers (only `remake:test-long`) and drive the screens headless with the
built-in files. Tests of
`BMMAIN.EXE` and of the extraction are skipped when `../bmp` is missing.
The timeout turns a screen that never closes into a failure instead of a
hang.

`mise run hooks` enables the pre-commit hook, which rejects file names
that differ only in case and builds, vets and checks the formatting of the
staged remake. CI ([`../.github/workflows/ci.yml`](../.github/workflows/ci.yml))
runs `mise run check` (golangci-lint, then this task and the tests of the save
server in `../images/wasm`) under xvfb, and uploads all demo screens as the
`remake-shots` artifact and the package docs (`go doc -all`) as
`remake-godoc`.

### Screenshots

```sh
mise run remake:shot DEMO OUT.png [SCRIPT]   # one screen
tools/shots.sh [OUTDIR]                      # every screen, default shots/
```

Ebitengine needs a display: on macOS keep it awake (`caffeinate -u`), on
Linux use `xvfb-run`.

### Working on screens and rules

- **Screens:** [`../docs/re/spec_ui.md`](../docs/re/spec_ui.md) describes how
  to drive the original in the browser and compare pixels, the original's
  drawing functions, layouts and mouse rules.
- **Rules:** `../docs/re/spec_*.md`.
- **Decompilation:** `mise run re:build` writes it to `../tools/re/work/`;
  `python3 ../tools/re/q.py` queries strings, functions, callers and data
  constants.

Notes for coding agents are in [`CLAUDE.md`](CLAUDE.md) and, for the whole
repository, [`../AGENTS.md`](../AGENTS.md).

## Deviations from the original

The engine follows the original including several of its bugs (for example
the shared popularity value after a season, the penalty score in two-legged
ties). Deliberate differences:

- The best series of the statistics screen start again every season.
- Prices of the training camps use the squad of the manager who asks.
- Original bugs that read uninitialised or stale memory are replaced by the
  intended behaviour. This includes the season-end return of listed
  players, which in the original can remove the wrong squad slot.
- Free players without a club get market skills from a fixed club strength
  (the original reads a byte behind the club table), tuned to the market of
  the reference game.
- The rejection marks of market bids are a field of their own; in the
  original they share a byte with the league goals of the player.
- When a 1- or 3-year game is over, ENDE under the high scores returns to the
  title screen, where a new game can start; the original quits the program
  (`f_076b_114c` in `f_1a58_3176`).
- The mouse pointer, the arrow of the original, is always drawn in the
  colours of the game's screens (the original shows it in other colours on
  the title) and stays visible during animations, where the original hides
  it at times.
- In a real season the second and third league are called after the real
  tiers of the year: Regionalliga until 1973/74, then Zweite Liga;
  Amateurliga until 1977/78, Am.-Oberliga until 1993/94, Regionalliga until
  2007/08, then 3. Liga. With the clubs of the original they keep the
  original's names, Zweite Liga and Am.-Oberliga.
- A real season starts with the European cups of its year: the clubs of the
  final 1. Liga table of the season before qualify (first the Landesmeister,
  then the UEFA-Pokal places), not the clubs the shuffle of the ids puts on
  the first places as in the original. The cup holders stay those of the
  original's start.
- Bugs of the match engine that the remake leaves out:
  - In cup matches the original checks the minutes of the chances against
    the person table instead of the chances (`f_0310_12fe`) and draws again
    on a hit; the remake takes every minute at once, like in the leagues.
  - In extra time the original gives cards and injuries in the
    Europapokal to no human team and in the DFB-Pokal only to the home team
    (`f_17c2_1226`); the remake gives them to every human team of a tied
    match.
  - When manager 0 has fewer than 8 players, the original has no cards and
    injuries for any human that day, and a team with fewer than 4 players
    on the pitch ends the events of all matches of the minute
    (`f_0310_2ee5`); the remake decides per match.
  - When the away manager of a match of two humans comes first by index and
    forfeits, the original returns before the home manager
    (`f_1a58_20b2`); the remake still books his gate money.
- A new game starts with only the newspaper on: the half-time scores, results
  and tables of all leagues, the goal scenes, the cup screens (DfB-Pokal,
  Europapokale) and the results of the replays (Nachholspiele) off, and the
  speed of the match days at the maximum (70); the original starts with them
  on and speed 40. With the cup screens off the
  draws are not shown, and the results of a cup round only in the last rounds
  of the season (after day 315). All stay changeable in the options screen.
- During a match the lineup screen leaves out the formation buttons below the
  tactics board, which do nothing there; the original draws them. The player
  taken out leaves the board at once (not checked against the original).
- A click anywhere in a row of the lineup list takes the player out or puts
  him in (or substitutes during a match), also on the name. The
  decompilation of `f_1ecd_1560` seems to make one click region of the whole
  list; whether the original also takes the name is not checked against the
  running original.
- WINTERPAUSE is shown once for each run of days of the winter break between
  two turns. The original also reads a pixel of the screen before it shows
  the flag (`f_3930_043a`), so it may show it less often; this is not
  checked against the running original (`docs/re/spec_ui.md`).
- The timed messages of manager 3 expire like those of the others; the
  original counts down only those of the managers 1 to 3 (index 0..2), so his
  never go.
- The key `o` on the training screen sets an optimal training plan, on the
  stadium screen an optimal ticket price, on the main menu all of them with the
  lineup (see *Hidden keys*).
- The key `o` on the tactics board sets an optimal lineup (see *Hidden keys*).
- When a player is sold to an offer for a squad player, the buyer and the
  strength boost come from the sold player; the original reads the next
  slot after removing him (`f_2277_04a5`).
- A manager added with NEU has no history before he joined; the original
  fills it with empty seasons that lower his rating. His start players come
  from persons 1..150; the original can draw 151, behind the person table.
- The high scores at the game end take a manager once, are sorted stably
  and highlight his row; the original can enter him twice
  (`f_1a58_3176`) and highlights row 18 in the menu.
- With real seasons built in, the setup of a new game shows the clubs it
  plays with left of the club name ("ORIGINAL 1991/92" or "SAISON
  1995/96") and "S: SAISON WÄHLEN" right of it, and the key S opens the
  season choice, a screen the original does not have; while a name is
  typed, S is a letter of it.
- Real seasons (see Playing) fit the places of the original: a league with
  more clubs than places passes its last ones down, one with fewer takes
  the best of the tier below; the third league is the Oberliga until
  1993/94, the Regionalliga until 2007/08, then the 3. Liga, without the
  second teams of professional clubs (Bayern II, Dortmund II, …), also
  where they played in the 3. Liga, unless the places cannot be filled
  without them. Strengths come from the
  goals and points per game of the season ([ADR 0009](../docs/adr/0009-real-seasons-from-transfermarkt.md)).
- Real seasons: the game starts in the year of the season; a
  1- or 3-year game ends one or three years later, the youth players come
  from the fourth season on, as in the original's modern start. The
  history of a manager counts from the year of the season; the original's
  modern start counts from 1991, a year before its first season.
- In a real season a win counts 3 points from 1995/96 on, as in the real
  leagues (the original's variable D:0x2271); with the clubs of the
  original it stays 2. When a new real season changes the points of a win
  or the name of a league, every manager gets a message about it. The balance of the eternal table (points and minus
  points) keeps counting by the 2-point rule, so that a game across
  1995/96 adds up one kind of points.

## Legal

The real seasons (`internal/seasons`) come from transfermarkt.de, whose data
is not openly licensed, and in their first versions also from the German
Wikipedia (CC BY-SA 4.0, the articles in `internal/seasons/credits/articles.txt`)
and Wikidata (CC0). `internal/seasons/credits/logos.csv` names the licence
and author of every logo. Club names and logos are trademarks of the clubs.

The original game files are copyrighted by Software 2000.
`internal/embedded/data` and every binary contain them; converted into PNG
and JSON they are still the same pictures and data. Share them only where
you would share the `bmp/` directory itself.
