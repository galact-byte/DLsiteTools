package dlsite

import (
	"testing"
	"time"

	"DLsiteTools/internal/models"
	"DLsiteTools/internal/settings"
)

func TestSaveDlsiteListCacheAsyncWritesWithoutBlocking(t *testing.T) {
	restore := settings.RedirectConfigDir(t.TempDir())
	defer restore()

	done := make(chan struct{}, 4)
	SetDlsiteProgress(func(stage string, current, total int, message string) {
		if stage == "cache" && current == 1 {
			done <- struct{}{}
		}
	})
	defer SetDlsiteProgress(nil)

	q := models.DlsiteListQuery{Kind: "announce", Site: "maniax", Mode: "rank7"}
	result := models.DlsiteListResult{
		Kind: "announce", Site: "maniax", Mode: "rank7",
		CachedAt: time.Now().UTC().Format(time.RFC3339),
		Items:    []models.DlsiteItem{{WorkNo: "RJ00000001", Name: "测试作品"}},
	}

	start := time.Now()
	saveDlsiteListCacheAsync(q, result)
	if time.Since(start) > 50*time.Millisecond {
		t.Fatalf("async cache start blocked for %s", time.Since(start))
	}

	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		cached, _, ok := loadDlsiteListCache(q)
		if ok && len(cached.Items) == 1 && cached.Items[0].WorkNo == "RJ00000001" {
			select {
			case <-done:
			case <-time.After(time.Second):
				t.Fatal("cache progress did not finish")
			}
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatal("async cache was not written")
}
