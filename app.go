package main

import (
	"context"

	"DLsiteTools/internal/dlsite"
	"DLsiteTools/internal/httpx"
	"DLsiteTools/internal/models"
	"DLsiteTools/internal/update"
	"DLsiteTools/internal/version"
)

// App 是绑定到前端的应用入口。
type App struct {
	ctx    context.Context
	dlsite *dlsite.Client
}

// NewApp 创建应用实例。
func NewApp() *App {
	return &App{dlsite: dlsite.NewClient()}
}

// startup 在窗口启动时保存上下文，供后续调用 Wails runtime。
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	_ = httpx.Load()
	update.Cleanup()
}

// shutdown 在窗口关闭时取消进行中的 DLsite 请求。
func (a *App) shutdown(ctx context.Context) {
	dlsite.CancelBrowse()
}

// AppName 返回应用名称，供前端确认 Wails 绑定可用。
func (a *App) AppName() string {
	return "DLsiteTools"
}

// CurrentVersion 返回当前程序版本。
func (a *App) CurrentVersion() string {
	return version.Current()
}

// CheckUpdate 查询 GitHub 上是否有更新的 Release。
func (a *App) CheckUpdate() (models.UpdateInfo, error) {
	ctx := a.ctx
	if ctx == nil {
		ctx = context.Background()
	}
	info, err := update.Check(ctx)
	return models.UpdateInfo{
		Current:   info.Current,
		Latest:    info.Latest,
		Available: info.Available,
		Notes:     info.Notes,
		URL:       info.URL,
	}, err
}

// ApplyUpdate 下载并安装最新版本，成功后会重新启动程序。
func (a *App) ApplyUpdate() error {
	ctx := a.ctx
	if ctx == nil {
		ctx = context.Background()
	}
	return update.Apply(ctx)
}

func (a *App) GetNetworkSettings() models.NetworkSettingsDTO {
	s := httpx.Load()
	return toNetworkDTO(s)
}

func (a *App) SaveNetworkSettings(in models.NetworkSettingsDTO) (models.NetworkSettingsDTO, error) {
	s, err := httpx.Save(httpx.Settings{
		Enabled:    in.Enabled,
		Mode:       in.Mode,
		ProxyURL:   in.ProxyURL,
		TimeoutSec: in.TimeoutSec,
	})
	if err != nil {
		return toNetworkDTO(s), err
	}
	return toNetworkDTO(s), nil
}

func (a *App) TestProxyConnection() models.ProxyTestResult {
	return httpx.TestConnection()
}

func toNetworkDTO(s httpx.Settings) models.NetworkSettingsDTO {
	label, _ := httpx.EffectiveProxy(s)
	return models.NetworkSettingsDTO{
		Enabled:    s.Enabled,
		Mode:       s.Mode,
		ProxyURL:   s.ProxyURL,
		ProxyLabel: label,
		TimeoutSec: s.TimeoutSec,
	}
}
