package httpx

import (
	"net"
	"strings"
)

func proxyBypassed(host, list string) bool {
	host = strings.ToLower(strings.TrimSpace(host))
	if h, _, err := net.SplitHostPort(host); err == nil {
		host = h
	}
	if host == "" || strings.TrimSpace(list) == "" {
		return false
	}
	for _, part := range strings.FieldsFunc(list, func(r rune) bool {
		return r == ';' || r == ',' || r == ' '
	}) {
		part = strings.ToLower(strings.TrimSpace(part))
		if part == "" {
			continue
		}
		if part == "<local>" {
			if host == "localhost" || !strings.Contains(host, ".") {
				return true
			}
			continue
		}
		part = strings.TrimPrefix(part, "*.")
		if host == part || strings.HasSuffix(host, "."+part) {
			return true
		}
	}
	return false
}
