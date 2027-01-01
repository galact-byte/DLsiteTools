//go:build windows

package httpx

import (
	"strings"

	"golang.org/x/sys/windows/registry"
)

func init() {
	readBypassList = systemBypassList
}

func systemBypassList() string {
	k, err := registry.OpenKey(registry.CURRENT_USER, `Software\Microsoft\Windows\CurrentVersion\Internet Settings`, registry.QUERY_VALUE)
	if err != nil {
		return ""
	}
	defer k.Close()
	bypass, _, err := k.GetStringValue("ProxyOverride")
	if err != nil {
		return ""
	}
	return bypass
}

func systemProxyURL() string {
	if !manualProxyEnabled() {
		return ""
	}
	k, err := registry.OpenKey(registry.CURRENT_USER, `Software\Microsoft\Windows\CurrentVersion\Internet Settings`, registry.QUERY_VALUE)
	if err != nil {
		return ""
	}
	defer k.Close()
	server, _, serr := k.GetStringValue("ProxyServer")
	if serr != nil {
		return ""
	}
	return parseWinProxyServer(server)
}

func manualProxyEnabled() bool {
	k, err := registry.OpenKey(registry.CURRENT_USER, `Software\Microsoft\Windows\CurrentVersion\Internet Settings`, registry.QUERY_VALUE)
	if err != nil {
		return false
	}
	defer k.Close()
	enable, _, err := k.GetIntegerValue("ProxyEnable")
	return err == nil && enable == 1
}

func parseWinProxyServer(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	if strings.Contains(raw, "://") {
		return raw
	}
	if strings.Contains(raw, "=") {
		kv := map[string]string{}
		for _, part := range strings.Split(raw, ";") {
			part = strings.TrimSpace(part)
			k, v, ok := strings.Cut(part, "=")
			if !ok {
				continue
			}
			kv[strings.ToLower(strings.TrimSpace(k))] = strings.TrimSpace(v)
		}
		if v := kv["https"]; v != "" {
			return ensureHTTP(v)
		}
		if v := kv["http"]; v != "" {
			return ensureHTTP(v)
		}
		if v := kv["socks"]; v != "" {
			return "socks5://" + stripScheme(v)
		}
	}
	return ensureHTTP(raw)
}
