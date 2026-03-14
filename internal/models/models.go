// Package models يحتوي على هياكل البيانات الرئيسية للوحة تحكم التعدين
// هذا الملف يحدد جميع هياكل البيانات المستخدمة في التطبيق
package models

import "time"

// Farm يمثل مزرعة التعدين التي تحتوي على أجهزة متعددة
// هذا الهيكل يحتوي على معلومات المزرعة الأساسية
type Farm struct {
	// المعرف الفريد للمزرعة - يستخدم للاتصال بالخادم
	UUID string `json:"uuid"`
	// اسم المزرعة المعروض في الواجهة
	Name string `json:"name"`
	// قائمة أجهزة التعدين المرتبطة بالمزرعة
	Miners []Miner `json:"miners"`
	// إحصائيات المزرعة الإجمالية
	Stats FarmStats `json:"stats"`
}

// FarmStats يحتوي على الإحصائيات الإجمالية للمزرعة
// هذه البيانات يتم تحديثها من الخادم بشكل دوري
type FarmStats struct {
	// عدد الأجهزة المتصلة من إجمالي الأجهزة
	OnlineDevices int `json:"online_devices"`
	// إجمالي عدد الأجهزة
	TotalDevices int `json:"total_devices"`
	// إجمالي معدل التجزئة بالتيرا هاش في الثانية
	TotalHashrate float64 `json:"total_hashrate"`
	// إجمالي استهلاك الطاقة بالواط
	TotalPower int `json:"total_power"`
	// التقدير اليومي للبيتكوين المعدن
	EstimatedDailyBTC float64 `json:"estimated_daily_btc"`
	// التقدير اليومي للربح بالدولار
	EstimatedDailyProfit float64 `json:"estimated_daily_profit"`
	// التقدير الشهري للربح بالدولار
	EstimatedMonthlyProfit float64 `json:"estimated_monthly_profit"`
}

// Miner يمثل جهاز تعدين واحد
// كل جهاز له إحصائياته الخاصة وحالته
type Miner struct {
	// المعرف الفريد للجهاز
	ID string `json:"id"`
	// اسم الجهاز المعروض
	Name string `json:"name"`
	// طراز الجهاز (مثل S19 Pro, L7, etc.)
	Model string `json:"model"`
	// حالة الجهاز (online, offline, error)
	Status string `json:"status"`
	// إحصائيات الجهاز الحالية
	Stats MinerStats `json:"stats"`
	// وقت آخر تحديث للبيانات
	LastUpdate time.Time `json:"last_update"`
	// تاريخ ووقت تشغيل الجهاز
	StartTime time.Time `json:"start_time"`
}

// MinerStats يحتوي على إحصائيات جهاز التعدين
// هذه القيم يتم تحديثها كل فترة زمنية محددة
type MinerStats struct {
	// معدل التجزئة بالتيرا هاش في الثانية
	Hashrate float64 `json:"hashrate"`
	// درجة الحرارة بالمئوية
	Temperature float64 `json:"temperature"`
	// استهلاك الطاقة بالواط
	Power int `json:"power"`
	// نسبة وقت التشغيل (0-100)
	Uptime float64 `json:"uptime"`
	// الكفاءة بالجول لكل تيرا هاش
	Efficiency float64 `json:"efficiency"`
	// عدد الأخطاء
	Errors int `json:"errors"`
	// سرعة المروحة
	FanSpeed int `json:"fan_speed"`
}

// MinerAction يمثل إجراء يمكن تنفيذه على الجهاز
// تستخدم للأزرار والتحكم عن بعد
type MinerAction struct {
	// اسم الإجراء
	Name string `json:"name"`
	// وصف الإجراء
	Description string `json:"description"`
	// أيقونة الإجراء (للعرض)
	Icon string `json:"icon"`
	// ما إذا كان الإجراء خطيراً (يتطلب تأكيد)
	Dangerous bool `json:"dangerous"`
}

// HistoricalData يمثل البيانات التاريخية للرسوم البيانية
// يتم تخزينها لفترة زمنية محددة (مثل 24 ساعة)
type HistoricalData struct {
	// الطابع الزمني للبيانات
	Timestamp time.Time `json:"timestamp"`
	// معدل التجزئة
	Hashrate float64 `json:"hashrate"`
	// درجة الحرارة
	Temperature float64 `json:"temperature"`
	// استهلاك الطاقة
	Power int `json:"power"`
}

// APIResponse يمثل الاستجابة العامة من الخادم
// تستخدم كقالب لجميع استجابات API
type APIResponse struct {
	// هل العملية ناجحة
	Success bool `json:"success"`
	// البيانات المرجعة
	Data interface{} `json:"data"`
	// رسالة الخطأ في حالة الفشل
	Error string `json:"error,omitempty"`
	// وقت الاستجابة
	Timestamp time.Time `json:"timestamp"`
}

// Config يمثل إعدادات التطبيق
// يتم تحميلها من ملف التكوين
type Config struct {
	// عنوان URL للخادم
	ServerURL string `json:"server_url"`
	// مفتاح API للمصادقة
	APIKey string `json:"api_key"`
	// فترة التحديث التلقائي بالثواني
	RefreshInterval int `json:"refresh_interval"`
	// تفعيل التحديث التلقائي
	AutoRefresh bool `json:"auto_refresh"`
	// مسار مجلد الإضافات
	PluginPath string `json:"plugin_path"`
	// مستوى التسجيل
	LogLevel string `json:"log_level"`
}

// PluginInfo يحتوي على معلومات الإضافة
// تستخدم لعرض وتحميل الإضافات
type PluginInfo struct {
	// اسم الإضافة
	Name string `json:"name"`
	// إصدار الإضافة
	Version string `json:"version"`
	// وصف الإضافة
	Description string `json:"description"`
	// المؤلف
	Author string `json:"author"`
	// المسار إلى ملف الإضافة
	Path string `json:"path"`
	// هل الإضافة مفعلة
	Enabled bool `json:"enabled"`
}

// UpdateInfo يحتوي على معلومات التحديث
// تستخدم للتحقق من وجود تحديثات جديدة
type UpdateInfo struct {
	// إصدار التحديث المتاح
	Version string `json:"version"`
	// رابط تحميل التحديث
	DownloadURL string `json:"download_url"`
	// حجم التحديث بالميجابايت
	Size float64 `json:"size"`
	// ملاحظات الإصدار
	ReleaseNotes string `json:"release_notes"`
	// هل التحديث إلزامي
	Mandatory bool `json:"mandatory"`
	// تاريخ إصدار التحديث
	ReleaseDate time.Time `json:"release_date"`
}

// ChartData يمثل البيانات للرسوم البيانية
// تستخدم لرسم مخططات الأداء
type ChartData struct {
	// عنوان الرسم البياني
	Title string `json:"title"`
	// البيانات التاريخية
	Points []DataPoint `json:"points"`
	// وحدة القياس
	Unit string `json:"unit"`
	// اللون المستخدم
	Color string `json:"color"`
}

// DataPoint يمثل نقطة بيانات واحدة في الرسم البياني
type DataPoint struct {
	// الطابع الزمني
	Time time.Time `json:"time"`
	// القيمة
	Value float64 `json:"value"`
}

// DashboardState يمثل حالة لوحة التحكم الكاملة
// تستخدم لتجميع كل البيانات المطلوبة للعرض
type DashboardState struct {
	// المزرعة الحالية
	Farm Farm `json:"farm"`
	// الجهاز المحدد حالياً
	SelectedMiner *Miner `json:"selected_miner,omitempty"`
	// وقت آخر تحديث
	LastUpdate time.Time `json:"last_update"`
	// حالة التحديث التلقائي
	AutoRefresh bool `json:"auto_refresh"`
	// فترة التحديث بالثواني
	RefreshInterval int `json:"refresh_interval"`
	// الإضافات المحملة
	Plugins []PluginInfo `json:"plugins"`
	// معلومات التحديث المتاح
	UpdateAvailable *UpdateInfo `json:"update_available,omitempty"`
}

// ActionRequest يمثل طلب تنفيذ إجراء
// يرسل إلى الخادم لتنفيذ الأوامر
type ActionRequest struct {
	// معرف الجهاز
	MinerID string `json:"miner_id"`
	// نوع الإجراء
	Action string `json:"action"`
	// معاملات إضافية
	Params map[string]interface{} `json:"params,omitempty"`
}

// ActionResponse يمثل استجابة تنفيذ الإجراء
type ActionResponse struct {
	// هل تم التنفيذ بنجاح
	Success bool `json:"success"`
	// رسالة النتيجة
	Message string `json:"message"`
	// وقت التنفيذ
	Timestamp time.Time `json:"timestamp"`
}
