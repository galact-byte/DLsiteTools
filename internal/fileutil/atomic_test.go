package fileutil

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestWriteAtomicCreatesFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "cfg.json")
	data := []byte(`{"ok":true}`)

	if err := WriteAtomic(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, data) {
		t.Fatalf("content=%q", got)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS != "windows" && info.Mode().Perm() != 0o600 {
		t.Fatalf("perm=%o", info.Mode().Perm())
	}
	if leftovers := globTmp(dir); len(leftovers) != 0 {
		t.Fatalf("leftover tmp: %v", leftovers)
	}
}

func TestWriteAtomicOverwritesExisting(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "accounts.json")
	if err := os.WriteFile(path, []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}
	next := []byte("new-payload")
	if err := WriteAtomic(path, next, 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, next) {
		t.Fatalf("content=%q", got)
	}
	if leftovers := globTmp(dir); len(leftovers) != 0 {
		t.Fatalf("leftover tmp: %v", leftovers)
	}
	if _, err := os.Stat(path + ".bak"); !os.IsNotExist(err) {
		t.Fatalf("unexpected bak: %v", err)
	}
}

func TestWriteAtomicEmptyPayload(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "empty.bin")
	if err := WriteAtomic(path, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 0 {
		t.Fatalf("want empty, got %q", got)
	}
}

func TestWriteAtomicMissingDir(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing", "out.json")
	err := WriteAtomic(path, []byte("{}"), 0o600)
	if err == nil {
		t.Fatal("expected error for missing parent dir")
	}
}

func TestQuarantineWritesCorruptSibling(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "itad.json")
	raw := []byte("{broken")
	Quarantine(path, raw)
	got, err := os.ReadFile(path + ".corrupt")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, raw) {
		t.Fatalf("corrupt=%q", got)
	}
}

func TestQuarantineNoop(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "x.json")
	Quarantine("", []byte("a"))
	Quarantine(path, nil)
	if _, err := os.Stat(path + ".corrupt"); !os.IsNotExist(err) {
		t.Fatal("should not write corrupt sibling")
	}
}

func globTmp(dir string) []string {
	matches, _ := filepath.Glob(filepath.Join(dir, "*.tmp"))
	return matches
}
