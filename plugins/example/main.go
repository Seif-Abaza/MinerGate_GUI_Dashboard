// Package main مثال على إضافة للوحة تحكم التعدين
// هذا الملف يوضح كيفية إنشاء إضافة متوافقة مع النظام
package main

import (
	"fmt"
	"log"

	"mining-dashboard/internal/models"
	"mining-dashboard/internal/plugin"
)

// Plugin هي الإضافة الرئيسية
// يجب أن تصدر هذا الرمز لكي يتمكن النظام من تحميل الإضافة
var Plugin plugin.PluginInterface = &ExamplePlugin{}

// ExamplePlugin مثال على إضافة بسيطة
// تنفذ واجهة PluginInterface
type ExamplePlugin struct {
	name        string
	version     string
	description string
	config      map[string]interface{}
}

// GetName يعيد اسم الإضافة
func (p *ExamplePlugin) GetName() string {
	return p.name
}

// GetVersion يعيد إصدار الإضافة
func (p *ExamplePlugin) GetVersion() string {
	return p.version
}

// GetDescription يعيد وصف الإضافة
func (p *ExamplePlugin) GetDescription() string {
	return p.description
}

// Initialize يهيئ الإضافة
// تُستدعى عند تحميل الإضافة لأول مرة
func (p *ExamplePlugin) Initialize(config map[string]interface{}) error {
	p.name = "مراقب الأداء"
	p.version = "1.0.0"
	p.description = "يراقب أداء أجهزة التعدينويسجل التنبيهات"
	p.config = config

	log.Println("✅ تم تهيئة إضافة مراقب الأداء")
	return nil
}

// OnMinerUpdate تُستدعى عند تحديث بيانات جهاز
// يمكن استخدامها لمراقبة الأداء وإرسال تنبيهات
func (p *ExamplePlugin) OnMinerUpdate(miner *models.Miner) error {
	// فحص درجة الحرارة
	if miner.Stats.Temperature > 80 {
		log.Printf("⚠️ تحذير: جهاز %s حرارته عالية: %.1f°C\n",
			miner.Name, miner.Stats.Temperature)
	}

	// فحص معدل الأخطاء
	if miner.Stats.Errors > 5 {
		log.Printf("⚠️ تحذير: جهاز %s لديه %d خطأ\n",
			miner.Name, miner.Stats.Errors)
	}

	// فحص نسبة التشغيل
	if miner.Stats.Uptime < 90 {
		log.Printf("⚠️ تحذير: جهاز %s نسبة تشغيله منخفضة: %.1f%%\n",
			miner.Name, miner.Stats.Uptime)
	}

	return nil
}

// OnFarmUpdate تُستدعى عند تحديث بيانات المزرعة
func (p *ExamplePlugin) OnFarmUpdate(farm *models.Farm) error {
	// فحص عدد الأجهزة غير المتصلة
	offlineCount := farm.Stats.TotalDevices - farm.Stats.OnlineDevices
	if offlineCount > 0 {
		log.Printf("⚠️ %d جهاز غير متصل في المزرعة %s\n", offlineCount, farm.Name)
	}

	// فحص الربحية
	if farm.Stats.EstimatedDailyProfit < 0 {
		log.Printf("📉 المزرعة %s تعمل بخسارة: $%.2f يومياً\n",
			farm.Name, farm.Stats.EstimatedDailyProfit)
	}

	return nil
}

// OnAction تُستدعى عند تنفيذ إجراء
// يمكنها منع الإجراء بإرجاع false
func (p *ExamplePlugin) OnAction(action string, minerID string) (bool, error) {
	// تسجيل الإجراء
	log.Printf("📝 إجراء: %s على الجهاز %s\n", action, minerID)

	// يمكن منع إجراءات معينة
	// مثال: منع إعادة التشغيل إذا كان الجهاز يعمل بشكل جيد
	if action == "restart" {
		log.Println("⏳ الإضافة تراقب طلب إعادة التشغيل...")
		// يمكن إرجاع false لمنع الإجراء
	}

	return true, nil // السماح بالإجراء
}

// Cleanup تنظف موارد الإضافة
// تُستدعى عند إغلاق البرنامج
func (p *ExamplePlugin) Cleanup() error {
	log.Println("🧹 تنظيف إضافة مراقب الأداء")
	return nil
}

func main() {
	fmt.Println("هذا ملف إضافة - لا يمكن تشغيله مباشرة")
	fmt.Println("قم ببنائه باستخدام: go build -buildmode=plugin -o example.so main.go")
}
