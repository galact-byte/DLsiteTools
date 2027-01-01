package httpx

import (
	"os"
	"testing"

	"DLsiteTools/internal/settings"
)

func TestCorruptNetworkQuarantine(t *testing.T) {
	defer settings.RedirectConfigDir(t.TempDir())()
	mu.Lock()
	loaded = false
	loadWarning = ""
	current = Settings{}
	mu.Unlock()
	t.Cleanup(func() {
		mu.Lock()
		loaded = false
		loadWarning = ""
		current = Settings{}
		mu.Unlock()
	})
	if err := os.MkdirAll(settings.ConfigDir(), 0o755); err != nil {
		t.Fatal(err)
	}
	broken := []byte(`{"version":`)
	if err := os.WriteFile(filePath(), broken, 0o600); err != nil {
		t.Fatal(err)
	}
	got := Load()
	if got.Mode != ModeSystem {
		t.Fatalf("损坏代理配置应回退系统代理: %+v", got)
	}
	if LoadWarning() == "" {
		t.Fatal("应提示代理配置损坏")
	}
	backup, err := os.ReadFile(filePath() + ".corrupt")
	if err != nil {
		t.Fatal(err)
	}
	if string(backup) != string(broken) {
		t.Fatalf("应保留损坏样本")
	}
}
