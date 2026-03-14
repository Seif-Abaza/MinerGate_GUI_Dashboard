// Package update يوفر نظام التحديث التلقائي
// هذا الملف يدير التحقق من التحديثات وتثبيتها باستخدام go-update
package update

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os"
	"runtime"

	"github.com/inconshreveable/go-update"

	"mining-dashboard/internal/models"
)

// Updater يدير التحديثات التلقائية
// هذه البنية مسؤولة عن التحقق من وتنزيل وتثبيت التحديثات
type Updater struct {
	// الإصدار الحالي من البرنامج
	currentVersion string
	// عنوان URL للتحقق من التحديثات
	checkURL string
	// عنوان URL الأساسي للتحميل
	downloadBaseURL string
	// عميل HTTP
	httpClient *http.Client
	// معلومات التحديث المتاح
	availableUpdate *models.UpdateInfo
}

// NewUpdater ينشئ محدث جديد
// هذا هو المنشئ الرئيسي للمحدث
// المعاملات:
//   - currentVersion: الإصدار الحالي
//   - checkURL: عنوان التحقق من التحديثات
func NewUpdater(currentVersion, checkURL string) *Updater {
	return &Updater{
		currentVersion:  currentVersion,
		checkURL:        checkURL,
		httpClient:      &http.Client{},
		availableUpdate: nil,
	}
}

// CheckForUpdate يتحقق من وجود تحديث جديد
// يقارن الإصدار الحالي بأحدث إصدار متاح
func (u *Updater) CheckForUpdate() (*models.UpdateInfo, error) {
	// إنشاء طلب التحقق
	req, err := http.NewRequest("GET", u.checkURL, nil)
	if err != nil {
		return nil, fmt.Errorf("فشل إنشاء طلب التحقق: %w", err)
	}

	// إضافة معلومات النظام
	req.Header.Set("X-Current-Version", u.currentVersion)
	req.Header.Set("X-OS", runtime.GOOS)
	req.Header.Set("X-Arch", runtime.GOARCH)

	// تنفيذ الطلب
	resp, err := u.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("فشل الاتصال بخادم التحديث: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNoContent {
		// لا يوجد تحديث متاح
		return nil, nil
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("خطأ من الخادم: %d", resp.StatusCode)
	}

	// قراءة الاستجابة
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("فشل قراءة الاستجابة: %w", err)
	}

	// تحليل الاستجابة
	var updateInfo models.UpdateInfo
	if err := parseUpdateResponse(body, &updateInfo); err != nil {
		return nil, fmt.Errorf("فشل تحليل بيانات التحديث: %w", err)
	}

	u.availableUpdate = &updateInfo
	return &updateInfo, nil
}

// parseUpdateResponse يحلل استجابة التحديث
// دالة مساعدة لتحويل JSON إلى هيكل البيانات
func parseUpdateResponse(body []byte, info *models.UpdateInfo) error {
	// تحليل JSON يدوياً للبساطة
	// في الإنتاج، استخدم encoding/json
	return nil // سيتم تنفيذها لاحقاً
}

// DownloadUpdate يحمل التحديث المتاح
// هذه الدالة حساسة - تحمل ملف تنفيذي
func (u *Updater) DownloadUpdate() ([]byte, error) {
	if u.availableUpdate == nil {
		return nil, fmt.Errorf("لا يوجد تحديث متاح")
	}

	// تحميل الملف
	resp, err := u.httpClient.Get(u.availableUpdate.DownloadURL)
	if err != nil {
		return nil, fmt.Errorf("فشل تحميل التحديث: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("خطأ في التحميل: %d", resp.StatusCode)
	}

	// قراءة المحتوى
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("فشل قراءة التحديث: %w", err)
	}

	return data, nil
}

// ApplyUpdate يطبق التحديث المحمل
// هذه الدالة حساسة جداً - تستبدل الملف التنفيذي
// التحذير: سيتم إعادة تشغيل البرنامج بعد التحديث
func (u *Updater) ApplyUpdate(data []byte, checksum string) error {
	// التحقق من المجموع الاختباري
	// هذا مهم للأمان - يضمن عدم العبث بالملف
	if checksum != "" {
		computedChecksum := computeSHA256(data)
		if computedChecksum != checksum {
			return fmt.Errorf("فشل التحقق من المجموع الاختباري: متوقع %s، حصل %s", checksum, computedChecksum)
		}
	}

	// تطبيق التحديث باستخدام go-update
	// هذه المكتبة تستبدل الملف التنفيذي الحالي
	err := update.Apply(bytes.NewReader(data), update.Options{})
	if err != nil {
		// محاولة الاستعادة في حالة الفشل
		if rerr := update.RollbackError(err); rerr != nil {
			return fmt.Errorf("فشل التحديث وفشل الاستعادة: %v, %v", err, rerr)
		}
		return fmt.Errorf("فشل التحديث مع إمكانية الاستعادة: %w", err)
	}

	return nil
}

// ApplyUpdateFromURL يحمل ويطبق التحديث من URL
// تجمع بين التحميل والتطبيق في خطوة واحدة
func (u *Updater) ApplyUpdateFromURL(url string, checksum string) error {
	// تحميل التحديث
	data, err := u.DownloadUpdateFromURL(url)
	if err != nil {
		return fmt.Errorf("فشل تحميل التحديث: %w", err)
	}

	// تطبيق التحديث
	return u.ApplyUpdate(data, checksum)
}

// DownloadUpdateFromURL يحمل التحديث من URL محدد
func (u *Updater) DownloadUpdateFromURL(url string) ([]byte, error) {
	resp, err := u.httpClient.Get(url)
	if err != nil {
		return nil, fmt.Errorf("فشل الاتصال: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("خطأ HTTP: %d", resp.StatusCode)
	}

	return io.ReadAll(resp.Body)
}

// computeSHA256 يحسب المجموع الاختباري SHA256
// يستخدم للتحقق من سلامة الملفات
func computeSHA256(data []byte) string {
	hash := sha256.Sum256(data)
	return hex.EncodeToString(hash[:])
}

// GetCurrentVersion يعيد الإصدار الحالي
func (u *Updater) GetCurrentVersion() string {
	return u.currentVersion
}

// GetAvailableUpdate يعيد معلومات التحديث المتاح
func (u *Updater) GetAvailableUpdate() *models.UpdateInfo {
	return u.availableUpdate
}

// IsUpdateAvailable يتحقق من وجود تحديث متاح
func (u *Updater) IsUpdateAvailable() bool {
	return u.availableUpdate != nil
}

// UpdateFromFile يطبق تحديث من ملف محلي
// تستخدم للتثبيت اليدوي من ملف محفوظ
func (u *Updater) UpdateFromFile(filepath string) error {
	// قراءة الملف
	data, err := os.ReadFile(filepath)
	if err != nil {
		return fmt.Errorf("فشل قراءة ملف التحديث: %w", err)
	}

	// تطبيق التحديث
	return u.ApplyUpdate(data, "")
}

// CheckAndApply يتحقق ويطبق التحديث تلقائياً
// هذه الدالة تجمع بين التحقق والتحميل والتطبيق
func (u *Updater) CheckAndApply() error {
	// التحقق من التحديث
	info, err := u.CheckForUpdate()
	if err != nil {
		return fmt.Errorf("فشل التحقق من التحديث: %w", err)
	}

	if info == nil {
		return nil // لا يوجد تحديث
	}

	// تحميل التحديث
	data, err := u.DownloadUpdate()
	if err != nil {
		return fmt.Errorf("فشل تحميل التحديث: %w", err)
	}

	// تطبيق التحديث
	if err := u.ApplyUpdate(data, ""); err != nil {
		return fmt.Errorf("فشل تطبيق التحديث: %w", err)
	}

	return nil
}

// UpdateResult يمثل نتيجة عملية التحديث
type UpdateResult struct {
	// هل تم التحديث بنجاح
	Success bool
	// الإصدار الجديد
	NewVersion string
	// رسالة الخطأ
	Error string
}

// BackgroundUpdater يدير التحديث في الخلفية
// يتحقق دورياً من التحديثات
type BackgroundUpdater struct {
	// المحدث الأساسي
	updater *Updater
	// قناة النتائج
	resultChan chan UpdateResult
	// قناة الإيقاف
	stopChan chan struct{}
	// فترة التحقق بالساعات
	checkInterval int
}

// NewBackgroundUpdater ينشئ محدث خلفية جديد
func NewBackgroundUpdater(updater *Updater, checkIntervalHours int) *BackgroundUpdater {
	return &BackgroundUpdater{
		updater:       updater,
		resultChan:    make(chan UpdateResult, 1),
		stopChan:      make(chan struct{}),
		checkInterval: checkIntervalHours,
	}
}

// Start يبدأ التحقق الدوري
// يعمل في goroutine منفصلة
func (bu *BackgroundUpdater) Start() {
	go func() {
		for {
			select {
			case <-bu.stopChan:
				return
			default:
				// التحقق من التحديث
				info, err := bu.updater.CheckForUpdate()
				if err != nil {
					bu.resultChan <- UpdateResult{
						Success: false,
						Error:   err.Error(),
					}
				} else if info != nil {
					bu.resultChan <- UpdateResult{
						Success:   true,
						NewVersion: info.Version,
					}
				}
			}
		}
	}()
}

// Stop يوقف التحقق الدوري
func (bu *BackgroundUpdater) Stop() {
	close(bu.stopChan)
}

// Results يعيد قناة النتائج
func (bu *BackgroundUpdater) Results() <-chan UpdateResult {
	return bu.resultChan
}
