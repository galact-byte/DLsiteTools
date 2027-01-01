package httpx

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"golang.org/x/net/proxy"
)

const ProductUserAgent = "DLsiteTools/0.1.0"

const (
	proxyDirect = "direct"
	proxyHTTP   = "http"
	proxySOCKS  = "socks"
)

type proxyDecision struct {
	kind string
	url  *url.URL
}

type proxyDecisionKeyType struct{}

var proxyDecisionKey proxyDecisionKeyType

// lookupPAC 与 rawProxyOf 在生产环境指向系统 PAC 和当前代理，测试可以替换。
var (
	lookupPAC      = pacProxyForURL
	rawProxyOf     = effectiveRawURL
	readBypassList = func() string { return "" }
)

type routingTransport struct {
	base     *http.Transport
	settings Settings
}

func (rt *routingTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if req == nil || rt.base == nil {
		return rt.base.RoundTrip(req)
	}
	d := selectProxy(rt.settings, req)
	ctx := context.WithValue(req.Context(), proxyDecisionKey, d)
	return rt.base.RoundTrip(req.WithContext(ctx))
}

func (rt *routingTransport) CloseIdleConnections() {
	if rt.base != nil {
		rt.base.CloseIdleConnections()
	}
}

var (
	clientMu    sync.Mutex
	cached      *http.Client
	cachedStamp string
	longMu      sync.Mutex
	longCached  *http.Client
	longStamp   string
)

func invalidateClient() {
	clientMu.Lock()
	old := cached
	cached = nil
	cachedStamp = ""
	clientMu.Unlock()
	longMu.Lock()
	oldLong := longCached
	longCached = nil
	longStamp = ""
	longMu.Unlock()
	if old != nil {
		old.CloseIdleConnections()
	}
	if oldLong != nil {
		oldLong.CloseIdleConnections()
	}
}

func Client() *http.Client {
	s := Current()
	raw := ""
	if s.Enabled && s.Mode != ModeDirect {
		raw = effectiveRawURL(s)
	}
	stamp := fmt.Sprintf("%v|%s|%s|%d|%s", s.Enabled, s.Mode, s.ProxyURL, s.TimeoutSec, raw)
	clientMu.Lock()
	defer clientMu.Unlock()
	if cached != nil && cachedStamp == stamp {
		return cached
	}
	if cached != nil {
		cached.CloseIdleConnections()
	}
	cached = buildClient(s)
	cachedStamp = stamp
	return cached
}

func Do(req *http.Request) (*http.Response, error) {
	start := time.Now()
	resp, err := Client().Do(req)
	return finishObserved(req, resp, err, start)
}

// DoTimeout 使用当前代理设置，但这次请求按 d 计时。模型生成经常超过全局的 20 秒。
func DoTimeout(req *http.Request, d time.Duration) (*http.Response, error) {
	start := time.Now()
	resp, err := clientFor(d).Do(req)
	return finishObserved(req, resp, err, start)
}

func clientFor(d time.Duration) *http.Client {
	s := Current()
	if d <= 0 {
		return Client()
	}
	sec := int((d + time.Second - 1) / time.Second)
	if sec < 1 {
		sec = 1
	}
	if sec == s.TimeoutSec {
		return Client()
	}
	raw := ""
	if s.Enabled && s.Mode != ModeDirect {
		raw = effectiveRawURL(s)
	}
	stamp := fmt.Sprintf("%v|%s|%s|%d|%s", s.Enabled, s.Mode, s.ProxyURL, sec, raw)
	longMu.Lock()
	defer longMu.Unlock()
	if longCached != nil && longStamp == stamp {
		return longCached
	}
	if longCached != nil {
		longCached.CloseIdleConnections()
	}
	s.TimeoutSec = sec
	longCached = buildClient(s)
	longStamp = stamp
	return longCached
}

func noProxy(*http.Request) (*url.URL, error) { return nil, nil }

func buildClient(s Settings) *http.Client {
	timeout := time.Duration(s.TimeoutSec) * time.Second
	tr := http.DefaultTransport.(*http.Transport).Clone()
	tr.Proxy = noProxy

	raw := rawProxyOf(s)
	u, err := url.Parse(raw)
	// 系统代理要按主机看绕过名单和 PAC，不能把 SOCKS 拨号器套到所有连接上。
	globalSOCKS := err == nil && isSOCKS(u) && s.Mode == ModeCustom
	if globalSOCKS {
		d, derr := socksContextDialer(u, timeout)
		tr.Proxy = noProxy
		if derr != nil {
			tr.DialContext = func(ctx context.Context, network, addr string) (net.Conn, error) {
				return nil, derr
			}
		} else {
			tr.DialContext = d.DialContext
		}
	} else {
		dialer := &net.Dialer{Timeout: timeout, KeepAlive: 30 * time.Second}
		tr.Proxy = proxyFunc(s)
		tr.DialContext = func(ctx context.Context, network, addr string) (net.Conn, error) {
			if d, ok := ctx.Value(proxyDecisionKey).(proxyDecision); ok && d.kind == proxySOCKS && d.url != nil {
				sd, derr := socksContextDialer(d.url, timeout)
				if derr != nil {
					return nil, derr
				}
				return sd.DialContext(ctx, network, addr)
			}
			return dialer.DialContext(ctx, network, addr)
		}
	}

	hs := timeout / 2
	if hs > 10*time.Second {
		hs = 10 * time.Second
	}
	if hs < 5*time.Second {
		hs = 5 * time.Second
	}
	tr.TLSHandshakeTimeout = hs
	tr.ResponseHeaderTimeout = timeout
	tr.IdleConnTimeout = 90 * time.Second
	if globalSOCKS {
		return &http.Client{Timeout: timeout, Transport: tr}
	}
	return &http.Client{Timeout: timeout, Transport: &routingTransport{base: tr, settings: s}}
}

func proxyFunc(s Settings) func(*http.Request) (*url.URL, error) {
	return func(req *http.Request) (*url.URL, error) {
		return resolveProxyURL(s, req)
	}
}

func resolveProxyURL(s Settings, req *http.Request) (*url.URL, error) {
	d := decisionFor(s, req)
	if d.kind != proxyHTTP || d.url == nil {
		return nil, nil
	}
	return d.url, nil
}

func decisionFor(s Settings, req *http.Request) proxyDecision {
	if req != nil {
		if d, ok := req.Context().Value(proxyDecisionKey).(proxyDecision); ok && d.kind != "" {
			return d
		}
	}
	return selectProxy(s, req)
}

// selectProxy 在默认代理是 HTTP 时，仍采用该主机 PAC 返回的 SOCKS。
// HTTP 传输不能把 socks URL 交给 Proxy，调用方会改走 SOCKS 拨号。
func selectProxy(s Settings, req *http.Request) proxyDecision {
	if !s.Enabled || s.Mode == ModeDirect {
		return proxyDecision{kind: proxyDirect}
	}
	if s.Mode == ModeCustom && s.ProxyURL != "" {
		u, err := url.Parse(s.ProxyURL)
		if err != nil || u.Host == "" || isSOCKS(u) {
			return proxyDecision{kind: proxyDirect}
		}
		return proxyDecision{kind: proxyHTTP, url: u}
	}
	if u := pacSOCKS(req); u != nil {
		return proxyDecision{kind: proxySOCKS, url: u}
	}
	host := ""
	if req != nil && req.URL != nil {
		host = req.URL.Hostname()
	}
	if s.Mode == ModeSystem && proxyBypassed(host, readBypassList()) {
		return proxyDecision{kind: proxyDirect}
	}
	if req != nil && req.URL != nil && pacIsDirect(lookupPAC(req.URL.String())) {
		return proxyDecision{kind: proxyDirect}
	}
	if s.Mode == ModeSystem {
		if u := socksURL(rawProxyOf(s)); u != nil {
			return proxyDecision{kind: proxySOCKS, url: u}
		}
	}
	try := []string{rawProxyOf(s)}
	if req != nil && req.URL != nil {
		try = append(try, lookupPAC(req.URL.String()))
		if IsDLsiteHost(host) {
			try = append(try,
				lookupPAC("https://www.dlsite.com/"),
				lookupPAC("https://www.dlsite.com/maniax/"),
			)
		}
	}
	try = append(try, envProxyURL())
	for _, raw := range try {
		if u := httpProxyURL(raw); u != nil {
			return proxyDecision{kind: proxyHTTP, url: u}
		}
	}
	return proxyDecision{kind: proxyDirect}
}

func pacIsDirect(raw string) bool {
	return strings.EqualFold(strings.TrimSpace(raw), "DIRECT")
}

func pacSOCKS(req *http.Request) *url.URL {
	if req == nil || req.URL == nil {
		return nil
	}
	specific := strings.TrimSpace(lookupPAC(req.URL.String()))
	if u := socksURL(specific); u != nil {
		return u
	}
	if specific != "" || !IsDLsiteHost(req.URL.Host) {
		return nil
	}
	for _, raw := range []string{
		"https://www.dlsite.com/",
		"https://www.dlsite.com/maniax/",
	} {
		if u := socksURL(lookupPAC(raw)); u != nil {
			return u
		}
	}
	return nil
}

func socksURL(raw string) *url.URL {
	u := parseProxyEntryURL(raw)
	if u == nil || !isSOCKS(u) {
		return nil
	}
	return u
}

func httpProxyURL(raw string) *url.URL {
	u := parseProxyEntryURL(raw)
	if u == nil || isSOCKS(u) {
		return nil
	}
	return u
}

func effectiveRawURL(s Settings) string {
	if !s.Enabled || s.Mode == ModeDirect {
		return ""
	}
	if s.Mode == ModeCustom {
		return s.ProxyURL
	}
	return systemProxyURL()
}

func isSOCKS(u *url.URL) bool {
	if u == nil {
		return false
	}
	switch strings.ToLower(u.Scheme) {
	case "socks", "socks5", "socks5h":
		return true
	default:
		return false
	}
}

func socksContextDialer(u *url.URL, timeout time.Duration) (proxy.ContextDialer, error) {
	var auth *proxy.Auth
	if u.User != nil {
		pass, _ := u.User.Password()
		auth = &proxy.Auth{User: u.User.Username(), Password: pass}
	}
	base := &net.Dialer{Timeout: timeout, KeepAlive: 30 * time.Second}
	addr := u.Host
	d, err := proxy.SOCKS5("tcp", addr, auth, base)
	if err != nil {
		return nil, err
	}
	cd, ok := d.(proxy.ContextDialer)
	if !ok {
		return nil, fmt.Errorf("socks5 拨号器不可用")
	}
	return cd, nil
}

func Annotate(err error, base error) error {
	if err == nil {
		return nil
	}
	raw := RedactText(err.Error())
	if Classify(err) == KindTimeout {
		return fmt.Errorf("%w: 请求超时 (%s)", base, raw)
	}
	if UsingProxy() {
		return fmt.Errorf("%w: 代理连接异常，请检查代理配置 (%s)", base, raw)
	}
	return fmt.Errorf("%w: 直连访问 DLsite 失败，请开启代理 (%s)", base, raw)
}
