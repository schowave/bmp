// Package update finds out whether a newer release of the remake is out, for
// the programs that do not update themselves (Windows); the Mac app updates
// itself with Sparkle (cmd/bmp/update_darwin.go).
package update

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// LatestURL is the GitHub API address of the latest release.
const LatestURL = "https://api.github.com/repos/schowave/bmp/releases/latest"

// PageURL is the page of the latest release, where the programs are.
const PageURL = "https://github.com/schowave/bmp/releases/latest"

// skipFile is the file in the save directory that holds the version the
// player chose to skip.
const skipFile = "update-skip"

// Latest returns the version of the latest release at url (LatestURL),
// without the leading "v" of its tag.
func Latest(ctx context.Context, url string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("update: %s: %s", url, resp.Status)
	}
	var rel struct {
		TagName string `json:"tag_name"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&rel); err != nil {
		return "", fmt.Errorf("update: %w", err)
	}
	v := strings.TrimPrefix(rel.TagName, "v")
	if _, ok := parse(v); !ok {
		return "", fmt.Errorf("update: tag %q is not a version", rel.TagName)
	}
	return v, nil
}

// Newer reports whether version a (X.Y.Z) is above version b. A version that
// does not parse is never newer, and nothing is newer than one that does not
// parse, so a development build (no version) is never offered an update.
func Newer(a, b string) bool {
	va, okA := parse(a)
	vb, okB := parse(b)
	if !okA || !okB {
		return false
	}
	for i := range va {
		if va[i] != vb[i] {
			return va[i] > vb[i]
		}
	}
	return false
}

func parse(v string) ([3]int, bool) {
	var out [3]int
	parts := strings.Split(v, ".")
	if len(parts) != 3 {
		return out, false
	}
	for i, p := range parts {
		n, err := strconv.Atoi(p)
		if err != nil || n < 0 {
			return out, false
		}
		out[i] = n
	}
	return out, true
}

// Skipped returns the version the player chose to skip, "" if none.
func Skipped(dir string) string {
	b, err := os.ReadFile(filepath.Join(dir, skipFile))
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(b))
}

// Skip remembers that the player does not want version v offered again.
func Skip(dir, v string) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, skipFile), []byte(v+"\n"), 0o644)
}

// Offer returns the version to offer the player of version current, "" if
// none: the latest release, unless it is not newer or was skipped.
func Offer(ctx context.Context, url, current, dir string) (string, error) {
	if _, ok := parse(current); !ok {
		return "", nil
	}
	latest, err := Latest(ctx, url)
	if err != nil {
		return "", err
	}
	if !Newer(latest, current) || latest == Skipped(dir) {
		return "", nil
	}
	return latest, nil
}
