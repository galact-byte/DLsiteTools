package httpx

import (
	"net/url"
	"strings"
)

func ensureHTTP(v string) string {
	v = strings.TrimSpace(v)
	if v == "" {
		return ""
	}
	if strings.Contains(v, "://") {
		return v
	}
	return "http://" + v
}

func stripScheme(v string) string {
	if i := strings.Index(v, "://"); i >= 0 {
		return v[i+3:]
	}
	return v
}

// normalizeProxyEntry 保留 PAC / WinHTTP 返回的 SOCKS。
// socks=127.0.0.1:1080 和 "SOCKS5 127.0.0.1:1080" 都要变成 socks5 URL，
// 不能再被当成 http://127.0.0.1:1080。
func normalizeProxyEntry(part string) string {
	part = strings.TrimSpace(part)
	if part == "" || strings.EqualFold(part, "DIRECT") {
		return ""
	}
	fields := strings.Fields(part)
	if len(fields) == 2 {
		switch strings.ToLower(fields[0]) {
		case "socks", "socks5", "socks5h":
			return socksProxyURL(fields[1])
		case "proxy", "http", "https":
			return ensureHTTP(fields[1])
		}
	}
	if i := strings.IndexByte(part, '='); i >= 0 {
		key := strings.ToLower(strings.TrimSpace(part[:i]))
		val := strings.TrimSpace(part[i+1:])
		switch key {
		case "socks", "socks5", "socks5h":
			return socksProxyURL(val)
		default:
			return ensureHTTP(val)
		}
	}
	return ensureHTTP(part)
}

func socksProxyURL(v string) string {
	v = strings.TrimSpace(stripScheme(v))
	if v == "" {
		return ""
	}
	return "socks5://" + v
}

func parseProxyEntryURL(raw string) *url.URL {
	raw = normalizeProxyEntry(raw)
	if raw == "" {
		return nil
	}
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return nil
	}
	return u
}
