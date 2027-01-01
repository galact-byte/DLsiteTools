package dlsite

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"DLsiteTools/internal/httpx"
)

const (
	maxResponseBytes = 16 << 20
	storeBrowserUA   = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/122.0.0.0 Safari/537.36"
	minRequestGap    = 400 * time.Millisecond
	hostSlowGap      = 12 * time.Second
)

type Client struct {
	reqMu     sync.Mutex
	nextHost  map[string]time.Time
	slowUntil map[string]time.Time
}

func NewClient() *Client {
	return &Client{
		nextHost:  map[string]time.Time{},
		slowUntil: map[string]time.Time{},
	}
}

func paceHost(host string) string {
	return strings.ToLower(strings.TrimSpace(host))
}

func (c *Client) noteHost429(host string) {
	host = paceHost(host)
	if host == "" {
		return
	}
	c.reqMu.Lock()
	defer c.reqMu.Unlock()
	if c.slowUntil == nil {
		c.slowUntil = map[string]time.Time{}
	}
	if c.nextHost == nil {
		c.nextHost = map[string]time.Time{}
	}
	until := time.Now().Add(hostSlowGap)
	if prev := c.slowUntil[host]; prev.After(until) {
		until = prev
	}
	c.slowUntil[host] = until
	if c.nextHost[host].Before(until) {
		c.nextHost[host] = until
	}
}

func (c *Client) throttleFor(ctx context.Context, host string) error {
	host = paceHost(host)
	gap := minRequestGap
	c.reqMu.Lock()
	now := time.Now()
	ready := now
	if c.nextHost == nil {
		c.nextHost = map[string]time.Time{}
	}
	if t := c.nextHost[host]; t.After(ready) {
		ready = t
	}
	if until := c.slowUntil[host]; until.After(ready) {
		ready = until
	}
	c.nextHost[host] = ready.Add(gap)
	c.reqMu.Unlock()
	if wait := time.Until(ready); wait > 0 {
		return sleepCtx(ctx, wait)
	}
	return nil
}

func (c *Client) doGETExtra(ctx context.Context, rawURL string, params url.Values, ua, accept string, throttle bool, extra http.Header) ([]byte, int, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	u, err := url.Parse(rawURL)
	if err != nil {
		return nil, 0, wrapNet(err)
	}
	if throttle {
		if err := c.throttleFor(ctx, u.Host); err != nil {
			return nil, 0, err
		}
	}
	if len(params) > 0 {
		u.RawQuery = params.Encode()
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, 0, wrapNet(err)
	}
	req.Header.Set("Accept", accept)
	req.Header.Set("Accept-Language", "zh-CN,zh;q=0.9")
	if ua == "" {
		ua = storeBrowserUA
	}
	req.Header.Set("User-Agent", ua)
	for k, vs := range extra {
		if len(vs) == 0 {
			continue
		}
		req.Header.Set(k, vs[0])
	}

	resp, err := httpx.Do(req)
	if err != nil {
		if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
			return nil, 0, err
		}
		return nil, 0, wrapNet(err)
	}
	defer resp.Body.Close()

	body, err := readLimited(resp.Body)
	if err != nil {
		if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) || ctx.Err() != nil {
			if ctx.Err() != nil {
				return nil, resp.StatusCode, ctx.Err()
			}
			return nil, resp.StatusCode, err
		}
		return nil, resp.StatusCode, wrapNet(err)
	}
	if resp.StatusCode == 429 {
		if req.URL != nil {
			c.noteHost429(req.URL.Host)
		}
		return body, resp.StatusCode, ErrRateLimited
	}
	return body, resp.StatusCode, nil
}

func readLimited(r io.Reader) ([]byte, error) {
	body, err := io.ReadAll(io.LimitReader(r, maxResponseBytes+1))
	if err != nil {
		return nil, err
	}
	if len(body) > maxResponseBytes {
		return nil, fmt.Errorf("响应超过 %d 字节", maxResponseBytes)
	}
	return body, nil
}

func wrapNet(err error) error {
	if err == nil {
		return nil
	}
	if httpx.Classify(err) == httpx.KindTimeout {
		return fmt.Errorf("%w: %s", ErrTimeout, httpx.RedactText(err.Error()))
	}
	return httpx.Annotate(err, ErrNetwork)
}
