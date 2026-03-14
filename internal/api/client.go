// Package api يوفر عميل HTTP للاتصال بخادم التعدين
// هذا الملف يدير جميع طلبات HTTP والاتصال بالخادم
package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"mining-dashboard/internal/models"
)

// Client يمثل عميل API للاتصال بالخادم
// يحتوي على إعدادات الاتصال ومعلومات المصادقة
type Client struct {
	// عنوان URL الأساسي للخادم
	baseURL string
	// مفتاح API للمصادقة
	apiKey string
	// عميل HTTP المخصص
	httpClient *http.Client
	// مهلة الطلب الافتراضية
	timeout time.Duration
}

// NewClient ينشئ عميل API جديد
// هذا هو المنشئ الرئيسي للعميل
// المعاملات:
//   - baseURL: عنوان الخادم الأساسي
//   - apiKey: مفتاح المصادقة
func NewClient(baseURL, apiKey string) *Client {
	return &Client{
		baseURL: baseURL,
		apiKey:  apiKey,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
		timeout: 30 * time.Second,
	}
}

// SetTimeout يضبط مهلة الطلب
// تستخدم لتخصيص مهلة الانتظار
func (c *Client) SetTimeout(timeout time.Duration) {
	c.timeout = timeout
	c.httpClient.Timeout = timeout
}

// doRequest ينفذ طلب HTTP عام
// هذه الدالة الأساسية لجميع الطلبات
// المعاملات:
//   - method: طريقة HTTP (GET, POST, etc.)
//   - endpoint: نقطة النهاية
//   - body: جسم الطلب (قد يكون nil)
// القيمة المرجعة: الاستجابة كـ []byte والخطأ
func (c *Client) doRequest(method, endpoint string, body interface{}) ([]byte, error) {
	// تحويل الجسم إلى JSON إذا وجد
	var reqBody io.Reader
	if body != nil {
		jsonData, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("فشل تحويل البيانات إلى JSON: %w", err)
		}
		reqBody = bytes.NewBuffer(jsonData)
	}

	// إنشاء الطلب
	url := fmt.Sprintf("%s%s", c.baseURL, endpoint)
	req, err := http.NewRequest(method, url, reqBody)
	if err != nil {
		return nil, fmt.Errorf("فشل إنشاء الطلب: %w", err)
	}

	// إضافة رؤوس الطلب
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", c.apiKey))
	req.Header.Set("User-Agent", "MiningDashboard/1.0")

	// تنفيذ الطلب
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("فشل تنفيذ الطلب: %w", err)
	}
	defer resp.Body.Close()

	// قراءة الاستجابة
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("فشل قراءة الاستجابة: %w", err)
	}

	// التحقق من حالة الاستجابة
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("خطأ من الخادم (%d): %s", resp.StatusCode, string(respBody))
	}

	return respBody, nil
}

// GetFarm يجلب بيانات المزرعة من الخادم
// هذه الدالة تحصل على جميع بيانات المزرعة والأجهزة
func (c *Client) GetFarm(farmID string) (*models.Farm, error) {
	endpoint := fmt.Sprintf("/api/v1/farms/%s", farmID)
	respBody, err := c.doRequest("GET", endpoint, nil)
	if err != nil {
		return nil, err
	}

	var response models.APIResponse
	if err := json.Unmarshal(respBody, &response); err != nil {
		return nil, fmt.Errorf("فشل تحليل الاستجابة: %w", err)
	}

	if !response.Success {
		return nil, fmt.Errorf("فشل الطلب: %s", response.Error)
	}

	// تحويل البيانات إلى هيكل المزرعة
	farmData, err := json.Marshal(response.Data)
	if err != nil {
		return nil, fmt.Errorf("فشل تحويل بيانات المزرعة: %w", err)
	}

	var farm models.Farm
	if err := json.Unmarshal(farmData, &farm); err != nil {
		return nil, fmt.Errorf("فشل تحليل بيانات المزرعة: %w", err)
	}

	return &farm, nil
}

// GetMiners يجلب قائمة أجهزة التعدين
// تحصل على قائمة بجميع الأجهزة المرتبطة بالمزرعة
func (c *Client) GetMiners(farmID string) ([]models.Miner, error) {
	endpoint := fmt.Sprintf("/api/v1/farms/%s/miners", farmID)
	respBody, err := c.doRequest("GET", endpoint, nil)
	if err != nil {
		return nil, err
	}

	var response models.APIResponse
	if err := json.Unmarshal(respBody, &response); err != nil {
		return nil, fmt.Errorf("فشل تحليل الاستجابة: %w", err)
	}

	if !response.Success {
		return nil, fmt.Errorf("فشل الطلب: %s", response.Error)
	}

	minersData, err := json.Marshal(response.Data)
	if err != nil {
		return nil, fmt.Errorf("فشل تحويل بيانات الأجهزة: %w", err)
	}

	var miners []models.Miner
	if err := json.Unmarshal(minersData, &miners); err != nil {
		return nil, fmt.Errorf("فشل تحليل بيانات الأجهزة: %w", err)
	}

	return miners, nil
}

// GetMinerStats يجلب إحصائيات جهاز معين
// تحصل على الإحصائيات الحالية لجهاز محدد
func (c *Client) GetMinerStats(minerID string) (*models.MinerStats, error) {
	endpoint := fmt.Sprintf("/api/v1/miners/%s/stats", minerID)
	respBody, err := c.doRequest("GET", endpoint, nil)
	if err != nil {
		return nil, err
	}

	var response models.APIResponse
	if err := json.Unmarshal(respBody, &response); err != nil {
		return nil, fmt.Errorf("فشل تحليل الاستجابة: %w", err)
	}

	if !response.Success {
		return nil, fmt.Errorf("فشل الطلب: %s", response.Error)
	}

	statsData, err := json.Marshal(response.Data)
	if err != nil {
		return nil, fmt.Errorf("فشل تحويل بيانات الإحصائيات: %w", err)
	}

	var stats models.MinerStats
	if err := json.Unmarshal(statsData, &stats); err != nil {
		return nil, fmt.Errorf("فشل تحليل بيانات الإحصائيات: %w", err)
	}

	return &stats, nil
}

// ExecuteAction تنفذ إجراء على جهاز التعدين
// هذه الدالة حساسة لأنها ترسل أوامر تحكم فعلية
// التحذير: يمكن أن تؤثر على تشغيل الجهاز
func (c *Client) ExecuteAction(req models.ActionRequest) (*models.ActionResponse, error) {
	endpoint := fmt.Sprintf("/api/v1/miners/%s/action", req.MinerID)
	respBody, err := c.doRequest("POST", endpoint, req)
	if err != nil {
		return nil, err
	}

	var response models.APIResponse
	if err := json.Unmarshal(respBody, &response); err != nil {
		return nil, fmt.Errorf("فشل تحليل الاستجابة: %w", err)
	}

	actionData, err := json.Marshal(response.Data)
	if err != nil {
		return nil, fmt.Errorf("فشل تحويل بيانات الاستجابة: %w", err)
	}

	var actionResp models.ActionResponse
	if err := json.Unmarshal(actionData, &actionResp); err != nil {
		return nil, fmt.Errorf("فشل تحليل بيانات الاستجابة: %w", err)
	}

	return &actionResp, nil
}

// GetHistoricalData يجلب البيانات التاريخية للرسم البياني
// تستخدم لعرض أداء الجهاز عبر الزمن
func (c *Client) GetHistoricalData(minerID string, period string) ([]models.HistoricalData, error) {
	endpoint := fmt.Sprintf("/api/v1/miners/%s/history?period=%s", minerID, period)
	respBody, err := c.doRequest("GET", endpoint, nil)
	if err != nil {
		return nil, err
	}

	var response models.APIResponse
	if err := json.Unmarshal(respBody, &response); err != nil {
		return nil, fmt.Errorf("فشل تحليل الاستجابة: %w", err)
	}

	if !response.Success {
		return nil, fmt.Errorf("فشل الطلب: %s", response.Error)
	}

	historyData, err := json.Marshal(response.Data)
	if err != nil {
		return nil, fmt.Errorf("فشل تحويل البيانات التاريخية: %w", err)
	}

	var history []models.HistoricalData
	if err := json.Unmarshal(historyData, &history); err != nil {
		return nil, fmt.Errorf("فشل تحليل البيانات التاريخية: %w", err)
	}

	return history, nil
}

// RestartMiner يعيد تشغيل جهاز التعدين
// هذه دالة حساسة - تؤثر على تشغيل الجهاز
func (c *Client) RestartMiner(minerID string) error {
	_, err := c.ExecuteAction(models.ActionRequest{
		MinerID: minerID,
		Action:  "restart",
	})
	return err
}

// GetMinerErrors يجلب سجل أخطاء الجهاز
// تستخدم للتشخيص والمراقبة
func (c *Client) GetMinerErrors(minerID string) ([]string, error) {
	endpoint := fmt.Sprintf("/api/v1/miners/%s/errors", minerID)
	respBody, err := c.doRequest("GET", endpoint, nil)
	if err != nil {
		return nil, err
	}

	var response models.APIResponse
	if err := json.Unmarshal(respBody, &response); err != nil {
		return nil, fmt.Errorf("فشل تحليل الاستجابة: %w", err)
	}

	if !response.Success {
		return nil, fmt.Errorf("فشل الطلب: %s", response.Error)
	}

	errorsData, err := json.Marshal(response.Data)
	if err != nil {
		return nil, fmt.Errorf("فشل تحويل بيانات الأخطاء: %w", err)
	}

	var errors []string
	if err := json.Unmarshal(errorsData, &errors); err != nil {
		return nil, fmt.Errorf("فشل تحليل بيانات الأخطاء: %w", err)
	}

	return errors, nil
}

// GetMinerPools يجلب معلومات مجمعات التعدين
// تستخدم لعرض إعدادات الاتصال بالمجمعات
func (c *Client) GetMinerPools(minerID string) ([]map[string]interface{}, error) {
	endpoint := fmt.Sprintf("/api/v1/miners/%s/pools", minerID)
	respBody, err := c.doRequest("GET", endpoint, nil)
	if err != nil {
		return nil, err
	}

	var response models.APIResponse
	if err := json.Unmarshal(respBody, &response); err != nil {
		return nil, fmt.Errorf("فشل تحليل الاستجابة: %w", err)
	}

	if !response.Success {
		return nil, fmt.Errorf("فشل الطلب: %s", response.Error)
	}

	poolsData, err := json.Marshal(response.Data)
	if err != nil {
		return nil, fmt.Errorf("فشل تحويل بيانات المجمعات: %w", err)
	}

	var pools []map[string]interface{}
	if err := json.Unmarshal(poolsData, &pools); err != nil {
		return nil, fmt.Errorf("فشل تحليل بيانات المجمعات: %w", err)
	}

	return pools, nil
}

// GetFanStatus يجلب حالة مراوح التبريد
// تستخدم لمراقبة درجة الحرارة والتبريد
func (c *Client) GetFanStatus(minerID string) (map[string]int, error) {
	endpoint := fmt.Sprintf("/api/v1/miners/%s/fans", minerID)
	respBody, err := c.doRequest("GET", endpoint, nil)
	if err != nil {
		return nil, err
	}

	var response models.APIResponse
	if err := json.Unmarshal(respBody, &response); err != nil {
		return nil, fmt.Errorf("فشل تحليل الاستجابة: %w", err)
	}

	if !response.Success {
		return nil, fmt.Errorf("فشل الطلب: %s", response.Error)
	}

	fansData, err := json.Marshal(response.Data)
	if err != nil {
		return nil, fmt.Errorf("فشل تحويل بيانات المراوح: %w", err)
	}

	var fans map[string]int
	if err := json.Unmarshal(fansData, &fans); err != nil {
		return nil, fmt.Errorf("فشل تحليل بيانات المراوح: %w", err)
	}

	return fans, nil
}

// GetPowerInfo يجلب معلومات الطاقة
// تستخدم لمراقبة استهلاك الطاقة والكفاءة
func (c *Client) GetPowerInfo(minerID string) (map[string]interface{}, error) {
	endpoint := fmt.Sprintf("/api/v1/miners/%s/power", minerID)
	respBody, err := c.doRequest("GET", endpoint, nil)
	if err != nil {
		return nil, err
	}

	var response models.APIResponse
	if err := json.Unmarshal(respBody, &response); err != nil {
		return nil, fmt.Errorf("فشل تحليل الاستجابة: %w", err)
	}

	if !response.Success {
		return nil, fmt.Errorf("فشل الطلب: %s", response.Error)
	}

	powerData, err := json.Marshal(response.Data)
	if err != nil {
		return nil, fmt.Errorf("فشل تحويل بيانات الطاقة: %w", err)
	}

	var power map[string]interface{}
	if err := json.Unmarshal(powerData, &power); err != nil {
		return nil, fmt.Errorf("فشل تحليل بيانات الطاقة: %w", err)
	}

	return power, nil
}

// CheckUpdate يتحقق من وجود تحديثات
// تستخدم للتحقق من وجود نسخة جديدة
func (c *Client) CheckUpdate() (*models.UpdateInfo, error) {
	endpoint := "/api/v1/update/check"
	respBody, err := c.doRequest("GET", endpoint, nil)
	if err != nil {
		return nil, err
	}

	var response models.APIResponse
	if err := json.Unmarshal(respBody, &response); err != nil {
		return nil, fmt.Errorf("فشل تحليل الاستجابة: %w", err)
	}

	if !response.Success {
		return nil, fmt.Errorf("فشل الطلب: %s", response.Error)
	}

	updateData, err := json.Marshal(response.Data)
	if err != nil {
		return nil, fmt.Errorf("فشل تحويل بيانات التحديث: %w", err)
	}

	var update models.UpdateInfo
	if err := json.Unmarshal(updateData, &update); err != nil {
		return nil, fmt.Errorf("فشل تحليل بيانات التحديث: %w", err)
	}

	return &update, nil
}

// DownloadUpdate يحمل ملف التحديث
// تستخدم لتحميل التحديث الجديد
func (c *Client) DownloadUpdate(downloadURL string) ([]byte, error) {
	resp, err := c.httpClient.Get(downloadURL)
	if err != nil {
		return nil, fmt.Errorf("فشل تحميل التحديث: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("خطأ في التحميل: %d", resp.StatusCode)
	}

	return io.ReadAll(resp.Body)
}
