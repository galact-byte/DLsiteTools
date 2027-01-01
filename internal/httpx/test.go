package httpx

import (
	"fmt"
	"io"
	"net/http"

	"DLsiteTools/internal/models"
)

const (
	dlsitePingURL = "https://www.dlsite.com/maniax/"
	browserUA     = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/122.0.0.0 Safari/537.36"
)

func TestConnection() (out models.ProxyTestResult) {
	defer func() {
		if rec := recover(); rec != nil {
			out = failResult(proxyLabel(), "代理测试失败，请检查代理地址是否正确")
		}
	}()
	label := proxyLabel()
	if pingDLsite() {
		return models.ProxyTestResult{
			OK:      true,
			Proxy:   label,
			Message: fmt.Sprintf("代理测试成功，代理地址 %s（DLsite 可达）", label),
		}
	}
	return failResult(label, fmt.Sprintf("代理测试失败，当前代理 %s 无法连接 DLsite，请检查代理配置", label))
}

func pingDLsite() bool {
	req, err := http.NewRequest(http.MethodGet, dlsitePingURL, nil)
	if err != nil {
		return false
	}
	req.Header.Set("Accept", "text/html")
	req.Header.Set("User-Agent", browserUA)
	req.Header.Set("Cookie", "adultchecked=1; locale=zh_CN")
	req.Header.Set("Referer", "https://www.dlsite.com/")
	resp, err := Do(req)
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, resp.Body)
	return resp.StatusCode >= 200 && resp.StatusCode < 400
}

func proxyLabel() string {
	label, _ := EffectiveProxy(Current())
	return label
}

func failResult(label, message string) models.ProxyTestResult {
	return models.ProxyTestResult{
		OK:      false,
		Proxy:   label,
		Message: message,
	}
}
