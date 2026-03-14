// Package gui يوفر واجهة المستخدم الرسومية لـ MinerGate Dashboard
package gui

import (
	"fyne.io/fyne/v2"

	"minergate/internal/api"
	"minergate/internal/models"
	"minergate/internal/plugin"
)

// NewApp ينشئ تطبيق MinerGate جديد
// هذه الدالة هي نقطة الدخول الرئيسية لإنشاء التطبيق
func NewApp(a fyne.App, client *api.Client, pluginMgr *plugin.Manager, cfg *models.Config) *MiningApp {
	if a == nil {
		a = fyne.CurrentApp()
	}

	a.Settings().SetTheme(&MiningTheme{})

	w := a.NewWindow("⬡ MinerGate Dashboard v1.0.2")
	w.Resize(fyne.NewSize(1200, 800))
	w.CenterOnScreen()

	state := NewAppState()
	state.SetDefaults()
	state.APIClient = client
	state.PluginManager = pluginMgr
	state.RefreshInterval = cfg.RefreshInterval
	state.AutoRefresh = cfg.AutoRefresh

	return &MiningApp{
		App:      a,
		Window:   w,
		State:    state,
		StopChan: make(chan bool),
	}
}
