package site

import (
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lmorchard/byom-sync/internal/playlist"
)

func TestURLsEscapeUnsafePathSegments(t *testing.T) {
	cases := []struct {
		name string
		got  string
		want string
	}{
		{"canonical space and hash", canonical("https://mix.test", "Mix #3 (rough)"), "https://mix.test/Mix%20%233%20%28rough%29/"},
		{"canonical nested", canonical("https://mix.test/", "a/Night Drive"), "https://mix.test/a/Night%20Drive/"},
		{"root href", rootHref("art/ab/c d.jpg"), "/art/ab/c%20d.jpg"},
		{"node href", nodeHref("Mix #3 (rough)"), "/Mix%20%233%20%28rough%29/"},
		{"joined URL", joinURL("https://mix.test/", "art/ab/c d.jpg"), "https://mix.test/art/ab/c%20d.jpg"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if tc.got != tc.want {
				t.Fatalf("got %q, want %q", tc.got, tc.want)
			}
		})
	}

	u, err := url.Parse(canonical("https://mix.test", "Mix #3 (rough)"))
	if err != nil {
		t.Fatalf("generated URL does not parse: %v", err)
	}
	if u.Fragment != "" {
		t.Errorf("generated URL has fragment %q; a raw # leaked into the path", u.Fragment)
	}
	if u.Path != "/Mix #3 (rough)/" {
		t.Errorf("decoded path = %q", u.Path)
	}
}

func TestCoverAndThumbURLsAreEscaped(t *testing.T) {
	p := &playlist.Playlist{ImageFile: "art/ab/c d#1.jpg"}
	if got, want := coverHref(p), "/art/ab/c%20d%231.jpg"; got != want {
		t.Errorf("coverHref = %q, want %q", got, want)
	}
	if got, want := playlistImage(p, "https://mix.test"), "https://mix.test/art/ab/c%20d%231.jpg"; got != want {
		t.Errorf("playlistImage = %q, want %q", got, want)
	}
	track := playlist.Track{ImageFile: "art/ab/c d.jpg"}
	if got, want := trackThumb(track, "https://mix.test"), "https://mix.test/art/ab/c%20d.jpg"; got != want {
		t.Errorf("trackThumb = %q, want %q", got, want)
	}
}

func TestUnsafePlaylistPathInFeedAndLanding(t *testing.T) {
	out := t.TempDir()
	rel := writeArt(t, out, "art/ab/c d.jpg", 4096)
	root := &Node{IsDir: true, Children: []*Node{
		{Name: "Mix #3 (rough)", Title: "Mix #3", Path: "Mix #3 (rough)", Playlist: &playlist.Playlist{
			Title:  "Mix #3",
			Tracks: []playlist.Track{{Title: "One", ImageFile: rel}},
		}},
	}}

	if err := WriteFeed(out, testSite(), root); err != nil {
		t.Fatalf("WriteFeed: %v", err)
	}
	feed, err := os.ReadFile(filepath.Join(out, "feed.xml"))
	if err != nil {
		t.Fatal(err)
	}
	s := string(feed)
	for _, want := range []string{
		`https://mix.test/Mix%20%233%20%28rough%29/`,
		`https://mix.test/art/ab/c%20d.jpg`,
	} {
		if !strings.Contains(s, want) {
			t.Errorf("feed missing escaped URL %q", want)
		}
	}
	if strings.Contains(s, `https://mix.test/Mix #3`) {
		t.Error("feed contains an unescaped playlist URL")
	}

	r, err := NewRenderer(testSite())
	if err != nil {
		t.Fatal(err)
	}
	if err := r.RenderSite(out, root); err != nil {
		t.Fatalf("RenderSite: %v", err)
	}
	landing, err := os.ReadFile(filepath.Join(out, "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(landing), `href="/Mix%20%233%20%28rough%29/"`) {
		t.Error("landing page missing escaped playlist link")
	}
}
