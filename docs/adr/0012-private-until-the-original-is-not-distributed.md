---
status: accepted
---

# Private until the files of the original are no longer distributed

Before promoting the project (Show HN, Reddit, retro forums, press), its owner
had the legal side checked, on 2026-11-19, with Claude. The check is no legal
advice; it found four problems in what the project distributes:

- **Files of the original.** `bmp/` is in the repository, every binary embeds
  `remake/internal/embedded/data` (pictures, fonts, palettes, goal scenes,
  `clubs.json` from `MANA.DAT`), and the VNC and WASM images on Docker Hub
  hold the whole game. Software 2000 went bankrupt in early 2002 and its
  rights were offered for sale; who holds them today was not found (no entry
  in a quick search of the DPMA register either). The copyright runs until
  70 years after the authors' death, so the files are protected even without
  a known holder. Abandonware sites (MyAbandonware, Internet Archive) offer
  the game without a licence too; they rely on nobody complaining and on
  taking files down on request, which protects nobody who distributes it
  under his own name.
- **Texts of the original in the code.** A comparison of the string literals
  of `remake/internal` with the strings of the unpacked `BMMAIN.EXE` found
  728 literals (about 13,900 characters) identical, plus about 40 longer ones
  that differ only in umlauts or placeholders: about 16,000 characters in all.
  Most are the newspaper reports (`game/newspaper_text.go`, practically the
  whole set of sentences) and the messages (`game/msgtexts.go`); the screens
  in `ui/` hold short labels, which are not protected. The newspaper texts
  are creative enough to be protected as literary works.
- **Transfermarkt.** ADR 0009 already records that its terms forbid reusing
  its database. Apart from the terms, the database right (§ 87b UrhG) forbids
  distributing a substantial part of a database; the squads of 37 seasons in
  three leagues very likely are one.
- **Name and code.** "Bundesliga" is a trademark of the DFL, and the title
  belonged to Software 2000. The remake ports functions of the decompiled
  `BMMAIN.EXE` one by one (the `f_SSSS_OOOO` comments); § 69e UrhG allows
  decompiling only for interoperability, and a close port may count as an
  adaptation (§ 69c). Rules and ideas are not protected; a new structure in
  another language speaks for the remake.

## Considered Options

- **Make the GitHub repository and the Docker Hub repository `schowave/bmp`
  private now** (taken, 2026-11-19), and go public again only after the
  remake no longer distributes the original (below). Done and repeatable
  with the skill `repo-visibility`.
- Stay public and promote the project: rejected, the owner is easy to
  identify (name in GitHub and `LICENSE`, Developer ID of the Mac app,
  residence in Germany), and in Germany a claim usually starts with a costly
  Abmahnung.
- Repository private, releases from a separate public repository holding
  only releases: rejected for now, the apps would still contain the files and
  texts of the original, so the risk stays the same.
- Release while briefly public, then private again: rejected, a release of a
  private repository cannot be downloaded without a login, and the public
  window exposes everything again to crawlers, archives and the Go proxy.

## Consequences

- Nothing is distributed any more: the release downloads (DMG, ZIP,
  `appcast.xml`) need a login, the website returns 404 (GitHub deletes Pages
  of a private repository on the free plan), the images need a login. The
  download links in `README.md` and on the website are dead until the
  project is public again.
- Installed apps keep working but get no updates: the release check of the
  Windows program fails silently, Sparkle finds no appcast.
- The owner gets the signed DMG of a release with `mise run release:download
  [version]`, or builds the app locally with `mise run remake:dist` (ad-hoc
  signed, or with `SIGN_IDENTITY` and the Developer ID in the keychain; the
  certificate is there twice, so `codesign` may need its hash). The release
  workflow still runs, but its macOS job counts tenfold against the free
  Actions minutes of a private repository.
- GitHub does not enforce the ruleset of `main` in a private repository on
  the free plan: `main` takes pushes without CI.
- Copies already out stay out: downloaded apps, pulled images (Docker Hub
  counted more than 4,300 pulls, many probably from CI), possibly archives
  such as Software Heritage (not checked). The Go module proxy fetched the
  module `github.com/schowave/bmp/remake` (state `c43894f`) when the check
  requested its `@latest`; it takes no removal requests, but caches a module
  whose LICENSE forbids redistribution only for a while, so the copy expires.
- Past distribution stays a possible claim. If an Abmahnung comes: do not
  sign or pay at once, take it to a lawyer for copyright law; the declaration
  to cease and desist it encloses is often drawn too wide.

## Before going public again

1. **Bring your own original**: drop `bmp/` (also from the history, with
   `git filter-repo` and a forced push) and `internal/embedded/data` from the
   builds. On the first start the app asks for the directory of the original
   (or an image of its disks), checks for `MANA.DAT`, `PIC/`, `TORE/` and
   `BMMAIN.EXE`, and extracts them with `assets.Extract` into its data
   directory; `-data` and `$BMP_DATA` already read such an extract. This is
   how ScummVM, OpenRCT2, OpenMW, devilutionX and Julius work. The game is
   easy to get (second-hand on eBay, or the abandonware sites; the website
   should not link those, as knowingly linking infringing content can make
   liable). Test which editions the extraction reads: 1991, the Limited
   Edition of 1992, the budget edition of 1996.
2. **Texts from the EXE**: read the newspaper texts and the messages at their
   offsets in the unpacked `BMMAIN.EXE` during the extraction (as the fonts
   already are) into the data directory, and keep only keys in the code.
   Short labels of the screens can stay. Check whether `docs/re/spec_*.md`
   quote the newspaper texts.
3. **The VNC and WASM images** contain the whole original: they must also
   take it from the user, or be dropped.
4. **Real seasons without Transfermarkt** (back to Wikipedia and Wikidata as
   in ADR 0008, with gaps in the lower leagues), or as a separate optional
   download.
5. **An own name**, with "remake of Bundesliga Manager Professional, needs
   the original" as description, as OpenRCT2 does.
6. **One hour with a lawyer** for copyright and media law about the name, the
   closeness to the decompiled code and the seasons, before contacting the
   press.
7. Then `repo-visibility public`, run the Pages workflow, and promote:
   Show HN and Lobsters with a blog post about the reverse engineering,
   r/golang and the Ebitengine community, then kultboy.com, the forums of
   football manager games, r/de, r/retrogaming, r/Bundesliga, and the retro
   sections of GameStar, PC Games, Golem and heise.
