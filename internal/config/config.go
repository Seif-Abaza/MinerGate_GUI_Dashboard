// Package config يوفر إدارة إعدادات التطبيق
// هذا الملف يدير تحميل وحفظ الإعدادات
package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"mining-dashboard/internal/models"
)

// ConfigManager يدير إعدادات التطبيق
type ConfigManager struct {
	// مسار ملف الإعدادات
	configPath string
	// الإعدادات المحملة
	config *models.Config
}

// NewConfigManager ينشئ مدير إعدادات جديد
func NewConfigManager(configPath string) *ConfigManager {
	return &ConfigManager{
		configPath: configPath,
		config:     getDefaultConfig(),
	}
}

// getDefaultConfig يعيد الإعدادات الافتراضية
// هذه الإعدادات تُستخدم عند عدم وجود ملف إعدادات
func getDefaultConfig() *models.Config {
	return &models.Config{
		ServerURL:       "http://localhost:8080",
		APIKey:          "",
		RefreshInterval: 10,
		AutoRefresh:     true,
		PluginPath:      "./plugins",
		LogLevel:        "info",
	}
}

// Load يحمل الإعدادات من الملف
// هذه الدالة تقرأ ملف JSON وتحوله إلى هيكل الإعدادات
func (cm *ConfigManager) Load() error {
	// التحقق من وجود الملف
	if _, err := os.Stat(cm.configPath); os.IsNotExist(err) {
		// إنشاء ملف بالإعدادات الافتراضية
		return cm.Save()
	}

	// قراءة الملف
	data, err := os.ReadFile(cm.configPath)
	if err != nil {
		return fmt.Errorf("فشل قراءة ملف الإعدادات: %w", err)
	}

	// تحويل JSON إلى هيكل الإعدادات
	if err := json.Unmarshal(data, cm.config); err != nil {
		return fmt.Errorf("فشل تحليل ملف الإعدادات: %w", err)
	}

	return nil
}

// Save يحفظ الإعدادات إلى الملف
func (cm *ConfigManager) Save() error {
	// التأكد من وجود المجلد
	dir := filepath.Dir(cm.configPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("فشل إنشاء مجلد الإعدادات: %w", err)
	}

	// تحويل الإعدادات إلى JSON
	data, err := json.MarshalIndent(cm.config, "", "  ")
	if err != nil {
		return fmt.Errorf("فشل تحويل الإعدادات: %w", err)
	}

	// كتابة الملف
	if err := os.WriteFile(cm.configPath, data, 0644); err != nil {
		return fmt.Errorf("فشل كتابة ملف الإعدادات: %w", err)
	}

	return nil
}

// Get يعيد الإعدادات الحالية
func (cm *ConfigManager) Get() *models.Config {
	return cm.config
}

// Set يحدث الإعدادات
func (cm *ConfigManager) Set(config *models.Config) {
	cm.config = config
}

// UpdateServerURL يحدث عنوان الخادم
func (cm *ConfigManager) UpdateServerURL(url string) {
	cm.config.ServerURL = url
}

// UpdateAPIKey يحدث مفتاح API
func (cm *ConfigManager) UpdateAPIKey(key string) {
	cm.config.APIKey = key
}

// UpdateRefreshInterval يحدث فترة التحديث
func (cm *ConfigManager) UpdateRefreshInterval(interval int) {
	cm.config.RefreshInterval = interval
}

// ToggleAutoRefresh يبدل حالة التحديث التلقائي
func (cm *ConfigManager) ToggleAutoRefresh() {
	cm.config.AutoRefresh = !cm.config.AutoRefresh
}
