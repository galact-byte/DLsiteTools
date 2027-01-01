package httpx

import (
	"strings"
	"testing"
)

func TestFailResultMentionsDLsiteAndProxy(t *testing.T) {
	got := failResult("http://127.0.0.1:7890", "代理测试失败，当前代理 http://127.0.0.1:7890 无法连接 DLsite，请检查代理配置")
	if got.OK {
		t.Fatal("failResult should not be OK")
	}
	if got.Proxy != "http://127.0.0.1:7890" {
		t.Fatalf("proxy=%q", got.Proxy)
	}
	if !strings.Contains(got.Message, "DLsite") {
		t.Fatalf("message should mention DLsite: %s", got.Message)
	}
	if !strings.Contains(got.Message, "http://127.0.0.1:7890") {
		t.Fatalf("message should mention proxy label: %s", got.Message)
	}
	if strings.Contains(strings.ToLower(got.Message), "steam") {
		t.Fatalf("message must not mention Steam: %s", got.Message)
	}
}

func TestDLsitePingURL(t *testing.T) {
	if dlsitePingURL != "https://www.dlsite.com/maniax/" {
		t.Fatalf("ping URL=%q", dlsitePingURL)
	}
}
