---
status: accepted
---

# Updates with Sparkle on the Mac and a release check on Windows

The programs of the remake were downloaded from the GitHub release and never
learned of a newer one; the Mac app was signed ad hoc, so Gatekeeper blocked
it at the first start. The Mac app is now a DMG signed with a Developer ID and
notarized, and both programs should learn of new releases.

## Considered Options

- Mac: Sparkle 2, as in browserdoor: it reads an appcast attached to each
  release, checks the update's EdDSA signature, shows the release notes,
  replaces the app and restarts it. Chosen. The Go program loads
  Sparkle.framework at run time with purego (`cmd/bmp/update_darwin.go`),
  which Ebitengine uses already, so the build needs neither cgo nor the
  framework, and builds without it do not update.
- Mac: link Sparkle with cgo: rejected, every build of `cmd/bmp` on macOS
  would need the framework and its headers.
- Mac and Windows: an own check of the GitHub API that only opens the
  download page: chosen for Windows, rejected for the Mac, where Sparkle
  also installs the update.
- Windows: WinSparkle: rejected, it is a DLL next to the .exe, and the
  program is a single file the player puts anywhere, often where it may not
  write; the release check needs nothing beyond `golang.org/x/sys`.

## Consequences

- Each release attaches `bmp-macos.dmg` and `appcast.xml`; the app's
  SUFeedURL is `releases/latest/download/appcast.xml`, so it always sees the
  newest release. `bmp-macos.zip` is gone; old apps (without Sparkle) never
  update themselves.
- The release workflow needs the Apple secrets (certificate, notary API key)
  and the Sparkle key pair; without them it builds the app ad hoc and without
  updates, as before.
- Losing `SPARKLE_PRIVATE_KEY` strands installed apps: they accept only
  updates signed with the key they carry.
- The Windows program asks the GitHub API (no token, 60 requests an hour per
  address) at each start; a failed request is ignored.
