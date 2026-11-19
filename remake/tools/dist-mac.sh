#!/bin/sh
# Builds the Mac app of the remake and packs it into a DMG (called by
# `mise run remake:dist`, in remake/):
#
#   tools/dist-mac.sh OUT VERSION
#
# OUT/Bundesliga Manager Professional.app, universal (arm64 and amd64), and
# OUT/bmp-macos.dmg with the app and a link to /Applications.
#
# Environment:
#   SIGN_IDENTITY       codesign identity, e.g. "Developer ID Application:
#                       Name (TEAMID)"; default "-" (ad hoc, enough to try the
#                       app locally). With an identity everything is signed
#                       with the hardened runtime and a timestamp, as
#                       notarization requires; notarizing is release.yml's job.
#   SPARKLE_PUBLIC_KEY  the EdDSA public key of the updates. With it and a real
#                       SIGN_IDENTITY the app carries Sparkle.framework and
#                       updates itself from the appcast of the latest release.
#                       Without a key Sparkle refuses to start; with an ad-hoc
#                       signature it finds updates but cannot install them, as
#                       it wants the same signer for the update.
set -eu
out="$1"
version="$2"
identity="${SIGN_IDENTITY:--}"
name="Bundesliga Manager Professional"
app="$out/$name.app"
repo=https://github.com/schowave/bmp
sparkle_version=2.10.1
sparkle_sha256=1a856d2a9edb8e628de88121d7be04cf0e2167f8641650b78fca00b14244cf27

rm -rf "$app" "$out/bmp-macos.dmg"
mkdir -p "$app/Contents/MacOS" "$app/Contents/Resources"
iconset="$out/bmp.iconset"
mkdir -p "$iconset"
for px in 16 32 128 256 512; do
  sips -z $px $px cmd/bmp/icon.png --out "$iconset/icon_${px}x${px}.png" >/dev/null
  sips -z $((px * 2)) $((px * 2)) cmd/bmp/icon.png --out "$iconset/icon_${px}x${px}@2x.png" >/dev/null
done
iconutil -c icns -o "$app/Contents/Resources/bmp.icns" "$iconset"
rm -r "$iconset"
GOOS=darwin GOARCH=arm64 go build -trimpath -o "$out/bmp-arm64" ./cmd/bmp
GOOS=darwin GOARCH=amd64 go build -trimpath -o "$out/bmp-amd64" ./cmd/bmp
lipo -create -output "$app/Contents/MacOS/bmp" "$out/bmp-arm64" "$out/bmp-amd64"
rm "$out/bmp-arm64" "$out/bmp-amd64"
cat > "$app/Contents/Info.plist" <<EOF
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
  <key>CFBundleName</key><string>$name</string>
  <key>CFBundleIdentifier</key><string>com.github.schowave.bmp</string>
  <key>CFBundleExecutable</key><string>bmp</string>
  <key>CFBundleIconFile</key><string>bmp</string>
  <key>CFBundlePackageType</key><string>APPL</string>
  <key>CFBundleShortVersionString</key><string>$version</string>
  <key>CFBundleVersion</key><string>$version</string>
  <key>LSMinimumSystemVersion</key><string>12.0</string>
  <key>NSHighResolutionCapable</key><true/>
</dict>
</plist>
EOF

if [ -n "${SPARKLE_PUBLIC_KEY:-}" ] && [ "$identity" = - ]; then
  echo "dist-mac: SPARKLE_PUBLIC_KEY ignored without SIGN_IDENTITY: an ad-hoc app cannot install updates" >&2
elif [ -n "${SPARKLE_PUBLIC_KEY:-}" ]; then
  # Sparkle's release, kept in bin/ and checked against its hash.
  cache="bin/sparkle-$sparkle_version"
  if [ ! -d "$cache/Sparkle.framework" ]; then
    rm -rf "$cache"
    mkdir -p "$cache"
    curl -sSfL -o "$cache.tar.xz" \
      "https://github.com/sparkle-project/Sparkle/releases/download/$sparkle_version/Sparkle-$sparkle_version.tar.xz"
    echo "$sparkle_sha256  $cache.tar.xz" | shasum -a 256 -c - >/dev/null
    tar -xJf "$cache.tar.xz" -C "$cache"
    rm "$cache.tar.xz"
  fi
  mkdir -p "$app/Contents/Frameworks"
  ditto "$cache/Sparkle.framework" "$app/Contents/Frameworks/Sparkle.framework"
  plist="$app/Contents/Info.plist"
  plutil -insert SUFeedURL -string "$repo/releases/latest/download/appcast.xml" "$plist"
  plutil -insert SUPublicEDKey -string "$SPARKLE_PUBLIC_KEY" "$plist"
  plutil -insert SUEnableAutomaticChecks -bool YES "$plist"
else
  echo "dist-mac: SPARKLE_PUBLIC_KEY not set: the app will not update itself" >&2
fi

# Inside out, as Sparkle's documentation asks for an app outside the sandbox:
# its XPC services, Autoupdate and Updater.app, the framework, then the app.
if [ "$identity" = - ]; then
  sign() { codesign --force --sign - "$@"; }
else
  sign() { codesign --force --sign "$identity" --options runtime --timestamp "$@"; }
fi
fw="$app/Contents/Frameworks/Sparkle.framework"
if [ -d "$fw" ]; then
  sign "$fw/Versions/B/XPCServices/Installer.xpc"
  sign --preserve-metadata=entitlements "$fw/Versions/B/XPCServices/Downloader.xpc"
  sign "$fw/Versions/B/Autoupdate"
  sign "$fw/Versions/B/Updater.app"
  sign "$fw"
fi
sign "$app"
codesign --verify --deep --strict "$app"

stage="$(mktemp -d)"
trap 'rm -rf "$stage"' EXIT
ditto "$app" "$stage/$name.app"
ln -s /Applications "$stage/Applications"
hdiutil create -quiet -volname "$name" -srcfolder "$stage" -fs HFS+ -format UDZO "$out/bmp-macos.dmg"
if [ "$identity" = - ]; then
  codesign --force --sign - "$out/bmp-macos.dmg"
else
  codesign --force --sign "$identity" --timestamp "$out/bmp-macos.dmg"
fi
echo "$app"
echo "$out/bmp-macos.dmg (signed by $identity)"
