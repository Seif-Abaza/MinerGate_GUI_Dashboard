// Package plugin يوفر نظام الإضافات الديناميكي
// هذا الملف يدير تحميل وتنفيذ الإضافات باستخدام pkg.go.dev/plugin
package plugin

import (
	"fmt"
	"os"
	"path/filepath"
	"plugin"

	"mining-dashboard/internal/models"
)

// PluginInterface يحدد الواجهة التي يجب أن تنفذها جميع الإضافات
// كل إضافة يجب أن تصدر رمزاً باسم "Plugin" ينفذ هذه الواجهة
type PluginInterface interface {
	// GetName يعيد اسم الإضافة
	GetName() string
	// GetVersion يعيد إصدار الإضافة
	GetVersion() string
	// GetDescription يعيد وصف الإضافة
	GetDescription() string
	// Initialize يهيئ الإضافة مع البيانات الأساسية
	// هذه الدالة تُستدعى عند تحميل الإضافة
	Initialize(config map[string]interface{}) error
	// OnMinerUpdate يُستدعى عند تحديث بيانات جهاز التعدين
	// يمكن للإضافة معالجة البيانات أو تعديلها
	OnMinerUpdate(miner *models.Miner) error
	// OnFarmUpdate يُستدعى عند تحديث بيانات المزرعة
	// يمكن للإضافة معالجة البيانات أو تعديلها
	OnFarmUpdate(farm *models.Farm) error
	// OnAction يُستدعى عند تنفيذ إجراء
	// يمكن للإضافة مراقبة أو تعديل الإجراءات
	OnAction(action string, minerID string) (bool, error)
	// Cleanup ينظف الموارد عند إغلاق الإضافة
	Cleanup() error
}

// LoadedPlugin يمثل إضافة محملة
type LoadedPlugin struct {
	// معلومات الإضافة
	Info models.PluginInfo
	// الواجهة البرمجية للإضافة
	Instance PluginInterface
}

// Manager يدير جميع الإضافات
// هذه البنية مسؤولة عن تحميل وتفريغ وتنسيق الإضافات
type Manager struct {
	// مسار مجلد الإضافات
	pluginPath string
	// الإضافات المحملة
	plugins map[string]*LoadedPlugin
	// قائمة الأخطاء
	errors []error
}

// NewManager ينشئ مدير إضافات جديد
// هذا هو المنشئ الرئيسي للمدير
func NewManager(pluginPath string) *Manager {
	return &Manager{
		pluginPath: pluginPath,
		plugins:    make(map[string]*LoadedPlugin),
		errors:     make([]error, 0),
	}
}

// LoadAll يحمل جميع الإضافات من المجلد
// يبحث عن ملفات .so في المجلد المحدد
// هذه الدالة حساسة لأنها تحمل كود خارجي
func (m *Manager) LoadAll() error {
	// التحقق من وجود المجلد
	if _, err := os.Stat(m.pluginPath); os.IsNotExist(err) {
		return fmt.Errorf("مجلد الإضافات غير موجود: %s", m.pluginPath)
	}

	// البحث عن ملفات الإضافات
	// ملاحظة: الإضافات في Go هي ملفات .so (shared objects)
	files, err := filepath.Glob(filepath.Join(m.pluginPath, "*.so"))
	if err != nil {
		return fmt.Errorf("فشل البحث عن الإضافات: %w", err)
	}

	// تحميل كل إضافة
	for _, file := range files {
		if err := m.Load(file); err != nil {
			m.errors = append(m.errors, fmt.Errorf("فشل تحميل %s: %w", file, err))
		}
	}

	return nil
}

// Load يحمل إضافة واحدة من ملف
// هذه الدالة حساسة جداً - تحمل كود خارجي وتنفذه
// التحذير: يجب التأكد من مصدر الإضافة قبل تحميلها
func (m *Manager) Load(path string) error {
	// فتح ملف الإضافة
	// ملاحظة: plugin.Open يحمل مكتبة ديناميكية
	p, err := plugin.Open(path)
	if err != nil {
		return fmt.Errorf("فشل فتح الإضافة: %w", err)
	}

	// البحث عن الرمز "Plugin" في الإضافة
	// هذا هو الرمز المتفق عليه للوصول إلى الإضافة
	sym, err := p.Lookup("Plugin")
	if err != nil {
		return fmt.Errorf("الإضافة لا تحتوي على رمز 'Plugin': %w", err)
	}

	// التحقق من أن الرمز ينفذ الواجهة المطلوبة
	pluginInstance, ok := sym.(PluginInterface)
	if !ok {
		return fmt.Errorf("الرمز 'Plugin' لا ينفذ الواجهة المطلوبة")
	}

	// تهيئة الإضافة
	if err := pluginInstance.Initialize(nil); err != nil {
		return fmt.Errorf("فشل تهيئة الإضافة: %w", err)
	}

	// تخزين الإضافة المحملة
	loaded := &LoadedPlugin{
		Info: models.PluginInfo{
			Name:        pluginInstance.GetName(),
			Version:     pluginInstance.GetVersion(),
			Description: pluginInstance.GetDescription(),
			Path:        path,
			Enabled:     true,
		},
		Instance: pluginInstance,
	}

	m.plugins[loaded.Info.Name] = loaded
	return nil
}

// Unload يفرغ إضافة من الذاكرة
// ملاحظة: في Go لا يمكن تفريغ الإضافات فعلياً
// هذه الدالة تستدعي Cleanup فقط
func (m *Manager) Unload(name string) error {
	plugin, exists := m.plugins[name]
	if !exists {
		return fmt.Errorf("الإضافة غير موجودة: %s", name)
	}

	// تنظيف الموارد
	if err := plugin.Instance.Cleanup(); err != nil {
		return fmt.Errorf("فشل تنظيف الإضافة: %w", err)
	}

	// إزالة من القائمة
	delete(m.plugins, name)
	return nil
}

// GetPlugin يحصل على إضافة محملة
func (m *Manager) GetPlugin(name string) (*LoadedPlugin, error) {
	plugin, exists := m.plugins[name]
	if !exists {
		return nil, fmt.Errorf("الإضافة غير موجودة: %s", name)
	}
	return plugin, nil
}

// GetAllPlugins يحصل على جميع الإضافات المحملة
func (m *Manager) GetAllPlugins() []*LoadedPlugin {
	plugins := make([]*LoadedPlugin, 0, len(m.plugins))
	for _, p := range m.plugins {
		plugins = append(plugins, p)
	}
	return plugins
}

// GetPluginInfos يحصل على معلومات جميع الإضافات
func (m *Manager) GetPluginInfos() []models.PluginInfo {
	infos := make([]models.PluginInfo, 0, len(m.plugins))
	for _, p := range m.plugins {
		infos = append(infos, p.Info)
	}
	return infos
}

// NotifyMinerUpdate يخطر جميع الإضافات بتحديث جهاز
// تستدعى هذه الدالة عند تحديث بيانات أي جهاز
func (m *Manager) NotifyMinerUpdate(miner *models.Miner) []error {
	errors := make([]error, 0)
	for name, p := range m.plugins {
		if !p.Info.Enabled {
			continue
		}
		if err := p.Instance.OnMinerUpdate(miner); err != nil {
			errors = append(errors, fmt.Errorf("إضافة %s: %w", name, err))
		}
	}
	return errors
}

// NotifyFarmUpdate يخطر جميع الإضافات بتحديث المزرعة
// تستدعى هذه الدالة عند تحديث بيانات المزرعة
func (m *Manager) NotifyFarmUpdate(farm *models.Farm) []error {
	errors := make([]error, 0)
	for name, p := range m.plugins {
		if !p.Info.Enabled {
			continue
		}
		if err := p.Instance.OnFarmUpdate(farm); err != nil {
			errors = append(errors, fmt.Errorf("إضافة %s: %w", name, err))
		}
	}
	return errors
}

// NotifyAction يخطر جميع الإضافات بإجراء
// تستدعى هذه الدالة قبل تنفيذ أي إجراء
// يمكن للإضافة منع الإجراء بإرجاع false
func (m *Manager) NotifyAction(action, minerID string) (bool, []error) {
	errors := make([]error, 0)
	proceed := true

	for name, p := range m.plugins {
		if !p.Info.Enabled {
			continue
		}
		allowed, err := p.Instance.OnAction(action, minerID)
		if err != nil {
			errors = append(errors, fmt.Errorf("إضافة %s: %w", name, err))
		}
		if !allowed {
			proceed = false
		}
	}

	return proceed, errors
}

// Enable يفعل إضافة
func (m *Manager) Enable(name string) error {
	plugin, exists := m.plugins[name]
	if !exists {
		return fmt.Errorf("الإضافة غير موجودة: %s", name)
	}
	plugin.Info.Enabled = true
	return nil
}

// Disable يعطل إضافة
func (m *Manager) Disable(name string) error {
	plugin, exists := m.plugins[name]
	if !exists {
		return fmt.Errorf("الإضافة غير موجودة: %s", name)
	}
	plugin.Info.Enabled = false
	return nil
}

// GetErrors يحصل على قائمة الأخطاء
func (m *Manager) GetErrors() []error {
	return m.errors
}

// Cleanup ينظف جميع الإضافات
// تستدعى عند إغلاق التطبيق
func (m *Manager) Cleanup() {
	for name, p := range m.plugins {
		if err := p.Instance.Cleanup(); err != nil {
			m.errors = append(m.errors, fmt.Errorf("فشل تنظيف %s: %w", name, err))
		}
	}
}
