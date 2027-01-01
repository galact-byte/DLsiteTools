package httpx

import "strings"

func IsDLsiteHost(host string) bool {
	h := strings.ToLower(strings.TrimSpace(host))
	if i := strings.IndexByte(h, ':'); i >= 0 {
		h = h[:i]
	}
	if h == "dlsite.com" || h == "www.dlsite.com" {
		return true
	}
	return strings.HasSuffix(h, ".dlsite.com")
}
