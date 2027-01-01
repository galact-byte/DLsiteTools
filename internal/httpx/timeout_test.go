package httpx

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestDoTimeoutOutlivesGlobalBudget(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(300 * time.Millisecond)
		w.WriteHeader(http.StatusNoContent)
	}))
	t.Cleanup(srv.Close)

	req, err := http.NewRequest(http.MethodGet, srv.URL, nil)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := DoTimeout(req, 3*time.Second)
	if err != nil {
		t.Fatalf("3 秒内应能返回: %v", err)
	}
	resp.Body.Close()

	slow := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(1500 * time.Millisecond)
		w.WriteHeader(http.StatusNoContent)
	}))
	t.Cleanup(slow.Close)
	req, err = http.NewRequest(http.MethodGet, slow.URL, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = DoTimeout(req, time.Second); err == nil {
		t.Fatal("1 秒超时应失败")
	}
}
