// Package main نقطة الدخول الرئيسية لـ MinerGate Dashboard
// =============================================================================
// MinerGate Dashboard v1.0.2 - Professional Mining Monitor
// =============================================================================
package main

import (
	"fmt"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"

	"minergate/internal/api"
	"minergate/internal/config"
	"minergate/internal/gui"
	"minergate/internal/models"
	"minergate/internal/plugin"
	"minergate/internal/update"
)

// ============================================================================
// الثوابت
// ============================================================================

const Version = "1.0.2"
const UpdateCheckURL = "https://api.minergate.io/update/check"

// ============================================================================
// الدالة الرئيسية
// ============================================================================

func main() {
	printBanner()

	// تحميل الإعدادات
	cfg := loadConfig()

	// إنشاء عميل API
	apiClient := api.NewClient(cfg.ServerURL, cfg.APIKey)

	// إنشاء مدير الإضافات
	pluginMgr := plugin.NewManager(cfg.PluginPath)
	if err := pluginMgr.LoadAll(); err != nil {
		fmt.Printf("⚠️ تحذير: فشل تحميل بعض الإضافات: %v\n", err)
	}

	// التحقق من التحديثات في الخلفية
	go checkUpdates()

	// إنشاء تطبيق Fyne
	a := app.NewWithID("io.minergate.dashboard")

	// إنشاء لوحة التحكم الرئيسية
	dashboard := gui.NewApp(a, apiClient, pluginMgr, cfg)

	// تشغيل التطبيق
	fmt.Println("🚀 تشغيل واجهة المستخدم الرسومية...")
	dashboard.Run()

	// تنظيف الموارد عند الإغلاق
	pluginMgr.Cleanup()
	fmt.Println("👋 تم إغلاق MinerGate بنجاح")
}

// ============================================================================
// دوال مساعدة
// ============================================================================

// printBanner يطبع شعار MinerGate
func printBanner() {
	fmt.Println()
	fmt.Println("ooo        ooooo  o8o                                   .oooooo.                .             ")
	fmt.Println(".88.       .888`  .``                                  d8P`  .Y8b             .o8             ")
	fmt.Println(" 888b     d`888  oooo  ooo. .oo.    .ooooo.  oooo d8b 888            .oooo. .o888oo  .ooooo.  ")
	fmt.Println(" 8 Y88. .P  888  .888  .888P`Y88b  d88` .88b .888``8P 888           .P  )88b  888   d88` .88b")
	fmt.Println(" 8  .888`   888   888   888   888  888ooo888  888     888     ooooo  .oP`888  888   888ooo888 ")
	fmt.Println(" 8    Y     888   888   888   888  888    .o  888     .88.    .88`  d8(  888  888 . 888    .o")
	fmt.Println("o8o        o888o o888o o888o o888o .Y8bod8P` d888b     .Y8bood8P`   .Y888``8o `888` .Y8bod8P`")
	fmt.Println()
	fmt.Println("                    ██████╗ ███╗   ███╗██╗███╗   ██╗███████╗██████╗ ")
	fmt.Println("                    ██╔══██╗████╗ ████║██║████╗  ██║██╔════╝██╔══██╗")
	fmt.Println("                    ███████║██╔████╔██║██║██╔██╗ ██║█████╗  ██████╔╝")
	fmt.Println("                    ██╔══██║██║╚██╔╝██║██║██║╚██╗██║██╔══╝  ██╔══██╗")
	fmt.Println("                    ██║  ██║██║ ╚═╝ ██║██║██║ ╚████║███████╗██║  ██║")
	fmt.Println("                    ╚═╝  ╚═╝╚═╝     ╚═╝╚═╝╚═╝  ╚═══╝╚══════╝╚═╝  ╚═╝")
	fmt.Println()
	fmt.Println("                      Dashboard v" + Version + " - GUI Edition")
	fmt.Println("                    ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
	fmt.Println()
}

// loadConfig يحمل الإعدادات
func loadConfig() *models.Config {
	configMgr := config.NewConfigManager("./config.json")
	if err := configMgr.Load(); err != nil {
		fmt.Printf("⚠️ تحذير: فشل تحميل الإعدادات: %v\n", err)
		fmt.Println("📝 استخدام الإعدادات الافتراضية...")
		return configMgr.Get()
	}
	return configMgr.Get()
}

// checkUpdates يتحقق من التحديثات
func checkUpdates() {
	updater := update.NewUpdater(Version, UpdateCheckURL)
	info, err := updater.CheckForUpdate()
	if err != nil {
		return
	}
	if info != nil {
		fmt.Printf("🔄 تحديث متاح: %s\n", info.Version)
	}
}

// NewApp دالة مساعدة لإنشاء التطبيق
func NewApp(a fyne.App, client *api.Client, pluginMgr *plugin.Manager, cfg *models.Config) *gui.MiningApp {
	return gui.NewApp(a, client, pluginMgr, cfg)
}
