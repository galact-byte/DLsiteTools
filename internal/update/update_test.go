package update

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"DLsiteTools/internal/version"
)

func TestCompare(t *testing.T) {
	if Compare("0.1.1", "0.1.0") <= 0 {
		t.Fatal("0.1.1 should be newer than 0.1.0")
	}
	if Compare("v0.1.0", "0.1.0") != 0 {
		t.Fatal("v prefix should be ignored")
	}
	if Compare("0.1.0", "0.2.0") >= 0 {
		t.Fatal("0.1.0 should be older than 0.2.0")
	}
}

func TestParseChecksum(t *testing.T) {
	sum, ok := parseChecksum("abc\n0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef  DLsiteTools.exe\n", "DLsiteTools.exe")
	if !ok || sum != "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef" {
		t.Fatalf("parseChecksum = %q %v", sum, ok)
	}
}

func TestCheckDetectsNewerRelease(t *testing.T) {
	oldVersion := version.Version
	oldURL := latestURL
	oldDo := httpDo
	t.Cleanup(func() {
		version.Version = oldVersion
		latestURL = oldURL
		httpDo = oldDo
	})
	version.Version = "0.1.0"

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(latestRelease{
			TagName: "v0.1.1",
			HTMLURL: "https://example.test/release",
			Body:    "fixes",
			Assets: []releaseAsset{{
				Name:               assetName,
				BrowserDownloadURL: "https://example.test/DLsiteTools.exe",
			}},
		})
	}))
	t.Cleanup(srv.Close)
	latestURL = srv.URL
	httpDo = srv.Client().Do

	info, err := Check(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if !info.Available || info.Latest != "0.1.1" || info.Current != "0.1.0" {
		t.Fatalf("unexpected info: %+v", info)
	}
}

func TestReplaceExecutable(t *testing.T) {
	dir := t.TempDir()
	current := filepath.Join(dir, "DLsiteTools.exe")
	downloaded := filepath.Join(dir, "new.exe")
	if err := os.WriteFile(current, []byte("old"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(downloaded, []byte("new"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := replaceExecutable(current, downloaded); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(current)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "new" {
		t.Fatalf("current = %q", got)
	}
	old, err := os.ReadFile(current + ".old")
	if err != nil {
		t.Fatal(err)
	}
	if string(old) != "old" {
		t.Fatalf("old = %q", old)
	}
}
