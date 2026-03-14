# ⬡ MinerGate Dashboard v1.0.2

لوحة تحكم التعدين الاحترافية بواجهة رسومية (GUI) مبنية باستخدام Go و Fyne.

![MinerGate Dashboard](screenshot.png)

## ✨ المميزات

| الميزة | الوصف |
|--------|-------|
| **المراقبة في الوقت الفعلي** | معدل التجزئة الحي والكفاءة وحالة العمال |
| **إدارة العمال** | مراقبة حالة كل جهاز تعدين وصحته |
| **تحديث تلقائي** | فترة تحديث قابلة للتعديل (5 ثوانٍ افتراضياً) |
| **تكامل API** | يتصل بالخادم عبر HTTP/JSON |
| **سمة جميلة** | سمة Catppuccin Mocha الداكنة |
| **نظام الإضافات** | دعم pkg.go.dev/plugin |
| **تحديث تلقائي** | باستخدام go-update |
| **رسوم بيانية** | باستخدام go-chart |

## 📋 المتطلبات

- Go 1.21 أو أحدث
- اعتماديات النظام لـ Fyne:
  - **Linux**: `libgl1-mesa-dev xorg-dev libxcursor-dev libxrandr-dev`
  - **macOS**: Xcode Command Line Tools
  - **Windows**: MinGW-w64 أو MSVC

## 🛠️ التثبيت

### Linux

```bash
# تثبيت الاعتماديات
sudo apt-get install libgl1-mesa-dev xorg-dev libxcursor-dev libxrandr-dev libxinerama-dev libxi-dev

# بناء المشروع
make build

# تشغيل
make run
```

### macOS

```bash
# تثبيت Xcode Command Line Tools
xcode-select --install

# بناء وتشغيل
make build
make run
```

### Windows

```bash
# تثبيت MinGW-w64
# ثم:
make deps
make build
make run
```

## 🎮 الاستخدام

```bash
make run
```

### اختصارات لوحة التحكم

| المفتاح | الوظيفة |
|---------|---------|
| `↑/↓` | التنقل في القائمة |
| `r` | تبديل التحديث التلقائي |
| `R` | تحديث يدوي |

## 📁 هيكل المشروع

```
minergate/
├── cmd/
│   └── mining-dashboard/main.go  # نقطة الدخول
├── internal/
│   ├── api/                      # عميل HTTP و API
│   ├── charts/                   # الرسوم البيانية
│   ├── config/                   # إدارة الإعدادات
│   ├── gui/                      # واجهة Fyne الرسومية
│   ├── models/                   # نماذج البيانات
│   ├── plugin/                   # نظام الإضافات
│   └── update/                   # التحديث التلقائي
├── plugins/example/              # مثال على إضافة
├── config.json                   # ملف الإعدادات
├── Makefile                      # أوامر البناء
└── README.md                     # هذا الملف
```

## ⚙️ الإعدادات

```json
{
    "server_url": "http://localhost:8080",
    "api_key": "",
    "refresh_interval": 5,
    "auto_refresh": true,
    "plugin_path": "./plugins",
    "log_level": "info"
}
```

## 🔌 API Endpoints

| Endpoint | الطريقة | الوصف |
|----------|---------|-------|
| `/api/v1/farms/{id}` | GET | بيانات المزرعة |
| `/api/v1/farms/{id}/miners` | GET | قائمة الأجهزة |
| `/api/v1/miners/{id}/stats` | GET | إحصائيات الجهاز |
| `/api/v1/miners/{id}/action` | POST | تنفيذ إجراء |

## 🎨 السمة

Catppuccin Mocha Dark Theme:
- خلفية: `#1e1e2e`
- سطح: `#313244`
- نص أساسي: `#cdd6f4`
- أصفر: `#f9e2af`
- أزرق: `#89b4fa`
- أخضر: `#a6e3a1`
- أحمر: `#f38ba8`

## 📝 الترخيص

MIT License

## 🙏 شكر وتقدير

- [Fyne](https://fyne.io/) - إطار الواجهات الرسومية
- [go-chart](https://github.com/wcharczuk/go-chart) - الرسوم البيانية
- [go-update](https://github.com/inconshreveable/go-update) - التحديث التلقائي
