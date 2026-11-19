#!/bin/sh
# Prints the Sparkle appcast of one release (used by release.yml):
#
#   tools/appcast.sh VERSION DMG_URL SIGNATURE
#
# SIGNATURE is what Sparkle's sign_update prints for the DMG:
# sparkle:edSignature="…" length="…". The appcast is attached to each
# release, so releases/latest/download/appcast.xml (SUFeedURL of the app) is
# always the newest one. The release notes link to the GitHub release page.
set -eu
fail() { echo "appcast: $1" >&2; exit 1; }
[ $# -eq 3 ] || fail "usage: appcast.sh VERSION DMG_URL SIGNATURE"
version="$1" url="$2" signature="$3"
echo "$version" | grep -qE '^[0-9]+\.[0-9]+\.[0-9]+$' || fail "version must look like 1.2.3, got $version"
echo "$signature" | grep -qE '^sparkle:edSignature="[A-Za-z0-9+/=]+" length="[0-9]+"$' \
  || fail "unexpected sign_update output: $signature"
page="https://github.com/schowave/bmp/releases/tag/v$version"
cat <<EOF
<?xml version="1.0" encoding="utf-8"?>
<rss version="2.0" xmlns:sparkle="http://www.andymatuschak.org/xml-namespaces/sparkle">
  <channel>
    <title>Bundesliga Manager Professional</title>
    <link>https://github.com/schowave/bmp</link>
    <language>de</language>
    <item>
      <title>Bundesliga Manager Professional $version</title>
      <sparkle:version>$version</sparkle:version>
      <sparkle:shortVersionString>$version</sparkle:shortVersionString>
      <sparkle:minimumSystemVersion>12.0</sparkle:minimumSystemVersion>
      <sparkle:fullReleaseNotesLink>$page</sparkle:fullReleaseNotesLink>
      <description><![CDATA[<p>Was neu ist, steht auf der <a href="$page">Seite des Release</a>.</p>]]></description>
      <enclosure url="$url" type="application/octet-stream" $signature/>
    </item>
  </channel>
</rss>
EOF
