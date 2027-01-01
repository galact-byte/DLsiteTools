package main

import (
	"DLsiteTools/internal/dlsite"
	"DLsiteTools/internal/models"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

func (a *App) PeekDlsiteList(q models.DlsiteListQuery) models.DlsiteListResult {
	return a.dlsite.PeekDlsiteList(q)
}

func (a *App) GetDlsiteList(q models.DlsiteListQuery) (models.DlsiteListResult, error) {
	dlsite.ArmBrowse()
	dlsite.SetDlsiteProgress(func(stage string, current, total int, message string) {
		if a.ctx == nil {
			return
		}
		runtime.EventsEmit(a.ctx, "dlsite-list-progress", map[string]interface{}{
			"stage":   stage,
			"current": current,
			"total":   total,
			"message": message,
		})
	})
	return a.dlsite.GetDlsiteList(q)
}

func (a *App) PeekDlsiteProduct(workno string) models.DlsiteProductResult {
	return a.dlsite.PeekDlsiteProduct(workno)
}

func (a *App) GetDlsiteProduct(workno string) (models.DlsiteProductResult, error) {
	dlsite.ArmBrowse()
	return a.dlsite.GetDlsiteProduct(workno)
}
