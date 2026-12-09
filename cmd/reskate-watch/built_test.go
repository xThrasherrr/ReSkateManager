package main

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// A release built from its tag, or from a hotfix after it, as 2.0.7 was:
// only a later change to Server/ counts, and a pull request's from its merge.
func TestBuiltFrom(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("no git")
	}
	dir := t.TempDir()
	run := func(date string, args ...string) {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", dir, "-c", "commit.gpgsign=false", "-c", "tag.gpgsign=false"}, args...)...)
		cmd.Env = append(os.Environ(), "GIT_AUTHOR_DATE="+date, "GIT_COMMITTER_DATE="+date,
			"GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@example.com", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@example.com")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, out)
		}
	}
	commit := func(date, file string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Join(dir, filepath.Dir(file)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, file), []byte(date), 0o644); err != nil {
			t.Fatal(err)
		}
		run(date, "add", "-A")
		run(date, "commit", "-q", "-m", file)
	}
	head := func() string {
		t.Helper()
		out, err := git(dir, "rev-parse", "HEAD")
		if err != nil {
			t.Fatal(err)
		}
		return strings.TrimSpace(out)
	}
	run("2026-10-11T00:00:00Z", "init", "-q", "-b", "main")
	commit("2026-10-11T01:00:00Z", "Server/main.cpp")
	run("2026-10-11T01:00:00Z", "tag", "v1")
	// A pull request written now, on the tag, and merged after the hotfix's
	// files were built.
	run("2026-10-11T01:10:00Z", "checkout", "-q", "-b", "pr")
	commit("2026-10-11T03:30:00Z", "Server/pr.cpp")
	run("2026-10-11T03:30:00Z", "checkout", "-q", "main")
	commit("2026-10-11T02:00:00Z", "Engine/game.cpp") // not the server's
	commit("2026-10-11T03:00:00Z", "Server/hotfix.cpp")
	hotfix := head()
	run("2026-10-11T05:00:00Z", "merge", "-q", "--no-ff", "-m", "merge pr", "pr")
	merged := head()
	for at, want := range map[string]string{
		"2026-10-11T01:30:00Z": "v1",
		"2026-10-11T02:30:00Z": "v1", // only the game changed since
		"2026-10-11T04:00:00Z": hotfix,
		"2026-10-11T06:00:00Z": merged,
	} {
		when, _ := time.Parse(time.RFC3339, at)
		if got, err := builtFrom(dir, "v1", when); err != nil || got != want {
			t.Errorf("built by %s: %q (%v), want %q", at, got, err, want)
		}
	}
}

// A release is dated by its server's files: 2.0.7's launcher went up again
// alone, three days after its server.
func TestUploaded(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, `{"assets":[{"name":"launcher.json","updated_at":"2026-10-15T19:40:16Z"},
			{"name":"ReSkateServer-2.0.7.zip","updated_at":"2026-10-12T02:24:18Z"},
			{"name":"ReSkateServer-Linux-2.0.7.tar.gz","updated_at":"2026-10-12T02:25:04Z"},
			{"name":"ReSkateLauncher.exe","updated_at":"2026-10-15T19:40:29Z"}]}`)
	}))
	defer srv.Close()
	old := githubAPI
	githubAPI = srv.URL
	defer func() { githubAPI = old }()
	got, err := uploaded(context.Background(), "o/r", "v2.0.7")
	if want := time.Date(2026, 10, 12, 2, 25, 4, 0, time.UTC); err != nil || !got.Equal(want) {
		t.Errorf("uploaded = %v (%v), want %v", got, err, want)
	}
}

func TestSourceName(t *testing.T) {
	if got := sourceName("v2.0.7", "d2b8e180973b1c997a4329afda3e0cef8300fdb2"); got != "v2.0.7 as built (d2b8e18)" {
		t.Errorf("sourceName = %q", got)
	}
	if got := sourceName("v2.0.6", "v2.0.6"); got != "v2.0.6" {
		t.Errorf("sourceName = %q", got)
	}
}

// The token goes to GitHub's API and nowhere else, such as the host a
// release's files are downloaded from.
func TestGithubAuth(t *testing.T) {
	var got string
	a := githubAuth{"secret", roundTrip(func(r *http.Request) (*http.Response, error) {
		got = r.Header.Get("Authorization")
		return &http.Response{StatusCode: http.StatusOK, Body: http.NoBody}, nil
	})}
	for url, want := range map[string]string{
		"https://api.github.com/repos/a/b/releases/latest": "Bearer secret",
		"https://objects.githubusercontent.com/file":       "",
		"https://github.com/a/b/releases/download/x/y":     "",
	} {
		req, _ := http.NewRequest(http.MethodGet, url, nil)
		if _, err := a.RoundTrip(req); err != nil {
			t.Fatal(err)
		}
		if got != want {
			t.Errorf("%s: Authorization %q, want %q", url, got, want)
		}
		if req.Header.Get("Authorization") != "" {
			t.Errorf("%s: the caller's request was changed", url)
		}
	}
}

type roundTrip func(*http.Request) (*http.Response, error)

func (f roundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
