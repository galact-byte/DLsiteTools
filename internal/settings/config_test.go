package settings

import (
	"os"
	"path/filepath"
	"testing"
)

func TestConfigDirUsesDLsiteToolsName(t *testing.T) {
	dir := ConfigDir()
	if filepath.Base(dir) != "DLsiteTools" {
		t.Fatalf("ConfigDir=%q, want basename DLsiteTools", dir)
	}
	info, err := os.Stat(dir)
	if err != nil {
		t.Fatal(err)
	}
	if !info.IsDir() {
		t.Fatalf("ConfigDir is not a directory: %s", dir)
	}
}

func TestRedirectConfigDir(t *testing.T) {
	tmp := t.TempDir()
	restore := RedirectConfigDir(tmp)
	defer restore()
	if got := ConfigDir(); got != tmp {
		t.Fatalf("redirected ConfigDir=%q, want %q", got, tmp)
	}
	restore()
	if got := ConfigDir(); got == tmp {
		t.Fatal("restore should leave the temp dir")
	}
	if filepath.Base(ConfigDir()) != "DLsiteTools" {
		t.Fatalf("after restore ConfigDir=%q", ConfigDir())
	}
}
