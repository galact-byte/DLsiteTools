package httpx

import (
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestRedactTextHidesKeysInErrors(t *testing.T) {
	raw := `Get "https://translation.googleapis.com/language/translate/v2?key=AIzaSyDUMMYKEY123456789012345": dial tcp`
	got := RedactText(raw)
	if strings.Contains(got, "AIza") {
		t.Fatalf("google key leaked: %s", got)
	}
	dlsite := `Get "https://www.dlsite.com/maniax/?key=0123456789abcdef0123456789abcdef": eof`
	got = RedactText(dlsite)
	if strings.Contains(got, "0123456789abcdef0123456789abcdef") {
		t.Fatalf("query key leaked: %s", got)
	}
}

func TestAnnotateRedactsURL(t *testing.T) {
	err := Annotate(
		errors.New(`Get "https://www.dlsite.com/maniax/?key=0123456789abcdef0123456789abcdef": dial tcp`),
		errors.New("网络请求失败"),
	)
	if strings.Contains(err.Error(), "0123456789abcdef0123456789abcdef") {
		t.Fatalf("annotate leaked key: %s", err)
	}
}

func TestEOFIsNotDial(t *testing.T) {
	if Classify(errors.New("unexpected EOF")) == KindDial {
		t.Fatal("响应截断不应记成拨号失败")
	}
}

func TestProxyBypass(t *testing.T) {
	if !proxyBypassed("localhost", "<local>;example.com") {
		t.Fatal("localhost should bypass")
	}
	if !proxyBypassed("store.example.com", "*.example.com") {
		t.Fatal("suffix should bypass")
	}
	if proxyBypassed("www.dlsite.com", "<local>;example.com") {
		t.Fatal("dlsite host should not bypass")
	}
}

func TestRedactURL(t *testing.T) {
	raw := "https://www.dlsite.com/maniax/?key=0123456789abcdef0123456789abcdef"
	got := RedactURL(raw)
	if strings.Contains(got, "0123456789abcdef0123456789abcdef") {
		t.Fatalf("key leaked: %s", got)
	}
	if !strings.Contains(got, "key=[已脱敏]") && !strings.Contains(got, "[key]") {
		t.Fatalf("query key not redacted: %s", got)
	}
}

func TestFinishRestoresErrorBody(t *testing.T) {
	payload := strings.Repeat("x", 2000) + "TAIL"
	req, err := http.NewRequest(http.MethodGet, "https://example.test/rate?key=secret", nil)
	if err != nil {
		t.Fatal(err)
	}
	resp := &http.Response{
		StatusCode: http.StatusTooManyRequests,
		Body:       io.NopCloser(strings.NewReader(payload)),
		Header:     make(http.Header),
		Request:    req,
	}
	var got CallRecord
	SetCallHook(func(r CallRecord) { got = r })
	defer SetCallHook(nil)

	out, err := finishObserved(req, resp, nil, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	body, err := io.ReadAll(out.Body)
	if err != nil {
		t.Fatal(err)
	}
	if err = out.Body.Close(); err != nil {
		t.Fatal(err)
	}
	if string(body) != payload {
		t.Fatalf("body changed: %d", len(body))
	}
	if got.Status != http.StatusTooManyRequests || got.ErrorClass != "rate" {
		t.Fatalf("record: %+v", got)
	}
	if strings.Contains(got.URL, "secret") {
		t.Fatalf("url leaked: %s", got.URL)
	}
	if got.Snippet == "" || strings.Contains(got.Snippet, "TAIL") {
		t.Fatalf("snippet: %q", got.Snippet)
	}
	if got.Bytes != len(payload) {
		t.Fatalf("bytes %d", got.Bytes)
	}
}

func TestFinishSkipsSuccessSnippet(t *testing.T) {
	req, _ := http.NewRequest(http.MethodGet, "https://example.test/ok", nil)
	resp := &http.Response{
		StatusCode: http.StatusOK,
		Body:       io.NopCloser(strings.NewReader("hello")),
		Header:     make(http.Header),
		Request:    req,
	}
	var got CallRecord
	SetCallHook(func(r CallRecord) { got = r })
	defer SetCallHook(nil)
	out, err := finishObserved(req, resp, nil, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	b, _ := io.ReadAll(out.Body)
	_ = out.Body.Close()
	if string(b) != "hello" {
		t.Fatalf("body %q", b)
	}
	if got.Snippet != "" || got.ErrorClass != "" || got.Bytes != 5 {
		t.Fatalf("record %+v", got)
	}
}
