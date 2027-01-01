package httpx

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"runtime"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

const snippetLimit = 1200

type apiKey struct{}

type CallRecord struct {
	At         string
	DurationMs int64
	Method     string
	URL        string
	Status     int
	ErrorClass string
	Bytes      int
	Snippet    string
	Egress     string
	Callers    []string
	API        string
}

func (r CallRecord) Map() map[string]interface{} {
	callers := r.Callers
	if callers == nil {
		callers = []string{}
	}
	return map[string]interface{}{
		"at":         r.At,
		"durationMs": r.DurationMs,
		"method":     r.Method,
		"url":        r.URL,
		"status":     r.Status,
		"errorClass": r.ErrorClass,
		"bytes":      r.Bytes,
		"snippet":    r.Snippet,
		"egress":     r.Egress,
		"callers":    callers,
		"api":        r.API,
	}
}

type CallHook func(CallRecord)

var (
	hookMu sync.RWMutex
	hook   CallHook
)

func SetCallHook(fn CallHook) {
	hookMu.Lock()
	hook = fn
	hookMu.Unlock()
}

func WithAPI(ctx context.Context, name string) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	name = strings.TrimSpace(name)
	if name == "" {
		return ctx
	}
	return context.WithValue(ctx, apiKey{}, name)
}

func APIFrom(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	s, _ := ctx.Value(apiKey{}).(string)
	return s
}

func Finish(req *http.Request, resp *http.Response, err error, start time.Time) (*http.Response, error) {
	return finishObserved(req, resp, err, start)
}

func finishObserved(req *http.Request, resp *http.Response, err error, start time.Time) (*http.Response, error) {
	if _, ok := bodyOf(resp).(*observeBody); ok {
		return resp, err
	}
	rec := baseRecord(req, start)
	if err != nil || resp == nil {
		status := 0
		if resp != nil {
			status = resp.StatusCode
		}
		rec.Status = status
		rec.ErrorClass = classifyCall(status, err)
		rec.Snippet = snippetFor(rec.ErrorClass, status, errText(err))
		rec.DurationMs = time.Since(start).Milliseconds()
		emit(rec)
		return resp, err
	}
	rec.Status = resp.StatusCode
	rec.ErrorClass = classifyCall(resp.StatusCode, nil)
	if rec.ErrorClass != "" || resp.StatusCode < 200 || resp.StatusCode >= 400 {
		text, body := peekBody(resp.Body, snippetLimit)
		resp.Body = body
		rec.Snippet = snippetFor(rec.ErrorClass, resp.StatusCode, text)
	}
	resp.Body = &observeBody{ReadCloser: resp.Body, rec: rec, start: start}
	return resp, nil
}

func bodyOf(resp *http.Response) io.ReadCloser {
	if resp == nil {
		return nil
	}
	return resp.Body
}

type observeBody struct {
	io.ReadCloser
	rec   CallRecord
	start time.Time
	n     int
	once  sync.Once
}

func (b *observeBody) Read(p []byte) (int, error) {
	if b.ReadCloser == nil {
		return 0, io.EOF
	}
	n, err := b.ReadCloser.Read(p)
	b.n += n
	return n, err
}

func (b *observeBody) Close() error {
	var err error
	if b.ReadCloser != nil {
		err = b.ReadCloser.Close()
	}
	b.once.Do(func() {
		b.rec.Bytes = b.n
		b.rec.DurationMs = time.Since(b.start).Milliseconds()
		emit(b.rec)
	})
	return err
}

func baseRecord(req *http.Request, start time.Time) CallRecord {
	method := http.MethodGet
	rawURL := ""
	api := ""
	if req != nil {
		if req.Method != "" {
			method = req.Method
		}
		if req.URL != nil {
			rawURL = req.URL.String()
		}
		api = APIFrom(req.Context())
	}
	return CallRecord{
		At:      start.UTC().Format(time.RFC3339Nano),
		Method:  method,
		URL:     RedactURL(rawURL),
		Egress:  egressLabel(),
		Callers: callerNames(),
		API:     api,
	}
}

func emit(rec CallRecord) {
	hookMu.RLock()
	fn := hook
	hookMu.RUnlock()
	if fn == nil {
		return
	}
	fn(rec)
}

func classifyCall(status int, err error) string {
	if err != nil && errors.Is(err, context.Canceled) {
		return "cancel"
	}
	if status == http.StatusUnauthorized || status == http.StatusForbidden {
		return "auth"
	}
	if status == http.StatusTooManyRequests {
		return "rate"
	}
	if err != nil && status == 0 {
		if errors.Is(err, context.DeadlineExceeded) || Classify(err) == KindTimeout {
			return "timeout"
		}
		return "dial"
	}
	return ""
}

func errText(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

func snippetFor(class string, status int, text string) string {
	if class == "" && status >= 200 && status < 400 {
		return ""
	}
	return clipSnippet(text)
}

func peekBody(rc io.ReadCloser, n int) (string, io.ReadCloser) {
	if rc == nil {
		return "", rc
	}
	buf, _ := io.ReadAll(io.LimitReader(rc, int64(n)))
	return string(buf), &replayBody{Reader: io.MultiReader(bytes.NewReader(buf), rc), Closer: rc}
}

type replayBody struct {
	io.Reader
	io.Closer
}

func egressLabel() string {
	label, using := EffectiveProxy(Current())
	if !using {
		return "直连"
	}
	if u, err := url.Parse(label); err == nil && u.Host != "" {
		return u.Host
	}
	return label
}

var (
	steamIDRe   = regexp.MustCompile(`7656119\d{10}`)
	hexKeyRe    = regexp.MustCompile(`\b[0-9a-fA-F]{32}\b`)
	googleKeyRe = regexp.MustCompile(`AIza[0-9A-Za-z\-_]{20,}`)
	urlInTextRe = regexp.MustCompile(`https?://[^\s"'<>]+`)
	secretKey   = map[string]bool{
		"key": true, "api_key": true, "apikey": true, "api-key": true,
		"access_token": true, "token": true, "password": true,
		"secret": true, "webkey": true,
	}
)

func RedactURL(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	u, err := url.Parse(raw)
	if err != nil {
		return redactText(raw)
	}
	u.User = nil
	if u.RawQuery != "" {
		parts := strings.Split(u.RawQuery, "&")
		for i, p := range parts {
			k, v, ok := strings.Cut(p, "=")
			if !ok || v == "" {
				continue
			}
			name, _ := url.QueryUnescape(k)
			if secretKey[strings.ToLower(name)] {
				parts[i] = k + "=[已脱敏]"
			}
		}
		u.RawQuery = strings.Join(parts, "&")
	}
	return redactText(u.String())
}

func RedactText(s string) string {
	s = urlInTextRe.ReplaceAllStringFunc(s, func(raw string) string {
		trimmed := strings.TrimRight(raw, ".,);]")
		suffix := raw[len(trimmed):]
		return RedactURL(trimmed) + suffix
	})
	return redactText(s)
}

func redactText(s string) string {
	s = steamIDRe.ReplaceAllStringFunc(s, maskSteamID)
	s = hexKeyRe.ReplaceAllString(s, "[key]")
	s = googleKeyRe.ReplaceAllString(s, "[key]")
	return s
}

func maskSteamID(m string) string {
	if len(m) <= 8 {
		return m
	}
	return m[:4] + "…" + m[len(m)-4:]
}

func clipSnippet(s string) string {
	s = strings.TrimSpace(RedactText(s))
	if s == "" {
		return ""
	}
	if !utf8.ValidString(s) || binaryText(s) {
		return "[非文本响应]"
	}
	if len(s) > snippetLimit {
		s = s[:snippetLimit]
	}
	for len(s) > 0 && !utf8.ValidString(s) {
		s = s[:len(s)-1]
	}
	return s
}

func binaryText(s string) bool {
	bad := 0
	for _, r := range s {
		if r == '\n' || r == '\r' || r == '\t' {
			continue
		}
		if r < 32 {
			bad++
		}
	}
	return bad > 8
}

func callerNames() []string {
	pcs := make([]uintptr, 24)
	n := runtime.Callers(2, pcs)
	frames := runtime.CallersFrames(pcs[:n])
	out := make([]string, 0, 8)
	for {
		f, more := frames.Next()
		name := shortFunc(f.Function)
		if keepCaller(f.Function, name) {
			out = append(out, name)
			if len(out) >= 8 {
				break
			}
		}
		if !more {
			break
		}
	}
	return out
}

func shortFunc(full string) string {
	if i := strings.LastIndex(full, "."); i >= 0 {
		full = full[i+1:]
	}
	return strings.TrimSpace(full)
}

func keepCaller(full, short string) bool {
	if short == "" || strings.HasPrefix(short, "func") {
		return false
	}
	if strings.Contains(full, "/internal/httpx.") || strings.Contains(full, "/httpx.") {
		return false
	}
	switch short {
	case "Do", "Finish", "finishObserved", "callerNames", "emit",
		"doGET", "doGETExtra", "doGETCtx", "getJSON", "getJSONCtx", "getJSONExtra",
		"getJSONWithUA", "getJSONWithUACtx", "finishHTTP", "getBody", "postJSON", "postJSONExtra":
		return false
	default:
		return true
	}
}
