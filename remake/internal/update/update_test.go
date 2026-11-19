package update

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestNewer(t *testing.T) {
	for _, c := range []struct {
		a, b string
		want bool
	}{
		{"4.0.2", "4.0.1", true},
		{"4.1.0", "4.0.9", true},
		{"10.0.0", "9.9.9", true},
		{"4.0.1", "4.0.1", false},
		{"4.0.0", "4.0.1", false},
		{"4.0.2", "", false},
		{"4.0.2", "dev", false},
		{"x", "4.0.1", false},
	} {
		if got := Newer(c.a, c.b); got != c.want {
			t.Errorf("Newer(%q, %q) = %v, want %v", c.a, c.b, got, c.want)
		}
	}
}

func release(t *testing.T, tag string) string {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"tag_name":"` + tag + `","name":"x"}`))
	}))
	t.Cleanup(srv.Close)
	return srv.URL
}

// The latest release is offered once it is newer, until the player skips it.
func TestOffer(t *testing.T) {
	dir := t.TempDir()
	url := release(t, "v4.0.3")
	ctx := context.Background()
	for _, c := range []struct{ current, want string }{
		{"4.0.2", "4.0.3"},
		{"4.0.3", ""},
		{"", ""},
	} {
		got, err := Offer(ctx, url, c.current, dir)
		if err != nil || got != c.want {
			t.Errorf("Offer(%q) = %q, %v, want %q", c.current, got, err, c.want)
		}
	}
	if err := Skip(dir, "4.0.3"); err != nil {
		t.Fatal(err)
	}
	if got, err := Offer(ctx, url, "4.0.2", dir); err != nil || got != "" {
		t.Errorf("skipped version offered: %q, %v", got, err)
	}
	if got, _ := Offer(ctx, release(t, "v4.0.4"), "4.0.2", dir); got != "4.0.4" {
		t.Errorf("a newer version after the skipped one: %q", got)
	}
}

func TestLatestRejectsOtherTags(t *testing.T) {
	if v, err := Latest(context.Background(), release(t, "nightly")); err == nil {
		t.Errorf("Latest = %q, want an error", v)
	}
}
