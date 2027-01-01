package httpx

import (
	"net/http"
	"strings"
	"testing"
)

func withProxyHooks(t *testing.T, pac func(string) string, raw func(Settings) string) {
	t.Helper()
	oldPAC := lookupPAC
	oldRaw := rawProxyOf
	if pac != nil {
		lookupPAC = pac
	}
	if raw != nil {
		rawProxyOf = raw
	}
	t.Cleanup(func() {
		lookupPAC = oldPAC
		rawProxyOf = oldRaw
	})
}

func TestNormalizeProxyEntryKeepsSOCKS(t *testing.T) {
	cases := []struct {
		in, want string
	}{
		{"socks=127.0.0.1:1080", "socks5://127.0.0.1:1080"},
		{"SOCKS5 127.0.0.1:1080", "socks5://127.0.0.1:1080"},
		{"socks5://127.0.0.1:1080", "socks5://127.0.0.1:1080"},
		{"PROXY 127.0.0.1:7890", "http://127.0.0.1:7890"},
		{"http=127.0.0.1:7890", "http://127.0.0.1:7890"},
		{"127.0.0.1:7890", "http://127.0.0.1:7890"},
		{"DIRECT", ""},
	}
	for _, tc := range cases {
		if got := normalizeProxyEntry(tc.in); got != tc.want {
			t.Fatalf("%q: got %q want %q", tc.in, got, tc.want)
		}
	}
}

func TestPACSOCKSOverridesHTTPDefault(t *testing.T) {
	withProxyHooks(t, func(raw string) string {
		if strings.Contains(raw, "special.example") {
			return "socks5://127.0.0.1:1080"
		}
		return ""
	}, func(Settings) string { return "http://127.0.0.1:7890" })

	req, err := http.NewRequest(http.MethodGet, "https://special.example/x", nil)
	if err != nil {
		t.Fatal(err)
	}
	s := Settings{Enabled: true, Mode: ModeSystem, TimeoutSec: 20}
	d := selectProxy(s, req)
	if d.kind != proxySOCKS || d.url == nil || d.url.Host != "127.0.0.1:1080" {
		t.Fatalf("PAC SOCKS was skipped: %+v", d)
	}
	got, err := resolveProxyURL(s, req)
	if err != nil {
		t.Fatal(err)
	}
	if got != nil {
		t.Fatalf("SOCKS host must not be handed to the HTTP proxy func, got %s", got)
	}

	plain, err := http.NewRequest(http.MethodGet, "https://example.com/x", nil)
	if err != nil {
		t.Fatal(err)
	}
	httpDecision := selectProxy(s, plain)
	if httpDecision.kind != proxyHTTP || httpDecision.url == nil || httpDecision.url.String() != "http://127.0.0.1:7890" {
		t.Fatalf("default HTTP proxy = %+v", httpDecision)
	}
}

func TestDLsitePACSOCKSUsedWhenHostPACEmpty(t *testing.T) {
	withProxyHooks(t, func(raw string) string {
		if strings.Contains(raw, "www.dlsite.com/") && !strings.Contains(raw, "maniax") {
			return "SOCKS5 127.0.0.1:1080"
		}
		return ""
	}, func(Settings) string { return "http://127.0.0.1:7890" })

	req, err := http.NewRequest(http.MethodGet, "https://www.dlsite.com/maniax/work/=/product_id/RJ000000.html", nil)
	if err != nil {
		t.Fatal(err)
	}
	d := selectProxy(Settings{Enabled: true, Mode: ModeSystem, TimeoutSec: 20}, req)
	if d.kind != proxySOCKS || d.url == nil || d.url.Scheme != "socks5" {
		t.Fatalf("dlsite PAC SOCKS = %+v", d)
	}
}

func TestSystemBypassSkipsManualProxy(t *testing.T) {
	old := readBypassList
	readBypassList = func() string { return "localhost;127.0.0.1" }
	t.Cleanup(func() { readBypassList = old })
	withProxyHooks(t, func(string) string { return "" }, func(Settings) string { return "http://127.0.0.1:7890" })
	req, err := http.NewRequest(http.MethodGet, "http://localhost/x", nil)
	if err != nil {
		t.Fatal(err)
	}
	d := selectProxy(Settings{Enabled: true, Mode: ModeSystem, TimeoutSec: 20}, req)
	if d.kind != proxyDirect {
		t.Fatalf("绕过名单应直连，got %+v", d)
	}
}

func TestPACDirectSkipsManualProxy(t *testing.T) {
	withProxyHooks(t, func(string) string { return "DIRECT" }, func(Settings) string { return "http://127.0.0.1:7890" })
	req, err := http.NewRequest(http.MethodGet, "https://example.com/x", nil)
	if err != nil {
		t.Fatal(err)
	}
	d := selectProxy(Settings{Enabled: true, Mode: ModeSystem, TimeoutSec: 20}, req)
	if d.kind != proxyDirect {
		t.Fatalf("PAC DIRECT 应直连，got %+v", d)
	}
}

func TestSpecificHTTPPacDoesNotTakeLaterSOCKS(t *testing.T) {
	withProxyHooks(t, func(raw string) string {
		if strings.Contains(raw, "www.dlsite.com/maniax") {
			return "http://127.0.0.1:7897"
		}
		return "socks5://127.0.0.1:1080"
	}, func(Settings) string { return "http://127.0.0.1:7890" })

	req, err := http.NewRequest(http.MethodGet, "https://www.dlsite.com/maniax/", nil)
	if err != nil {
		t.Fatal(err)
	}
	d := selectProxy(Settings{Enabled: true, Mode: ModeSystem, TimeoutSec: 20}, req)
	if d.kind != proxyHTTP {
		t.Fatalf("specific HTTP PAC must stay on HTTP, got %+v", d)
	}
}
