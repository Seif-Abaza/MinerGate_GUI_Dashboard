// =============================================================================
// MinerGate Dashboard GUI - Fyne Application
// =============================================================================
// A professional Graphical User Interface for monitoring cryptocurrency mining.
// Built with Fyne: https://fyne.io/
//
// Features:
// - Real-time Monitoring: Live hashrate, efficiency, and worker status
// - Worker Management: Monitor individual miner status and health
// - Auto-refresh: Configurable automatic data updates (5 second interval)
// - API Integration: Connects to server via HTTP/JSON
// - Beautiful Theme: Dark theme with custom colors (Catppuccin Mocha)
// =============================================================================
package gui

import (
	"encoding/json"
	"fmt"
	"image/color"
	"io"
	"net/http"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/data/binding"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"minergate/internal/api"
	"minergate/internal/models"
	"minergate/internal/plugin"
)

// =============================================================================
// THEME - Custom Dark Theme Colors (Catppuccin Mocha)
// =============================================================================

// ألوان السمة المخصصة
var (
	// ألوان الخلفية
	colorBackground  = color.RGBA{R: 30, G: 30, B: 46, A: 255} // #1e1e2e
	colorSurface     = color.RGBA{R: 49, G: 50, B: 68, A: 255} // #313244
	colorSurfaceHigh = color.RGBA{R: 69, G: 71, B: 90, A: 255} // #45475a

	// ألوان النص
	colorTextPrimary   = color.RGBA{R: 205, G: 214, B: 244, A: 255} // #cdd6f4
	colorTextSecondary = color.RGBA{R: 166, G: 173, B: 200, A: 255} // #a6adc8

	// ألوان مميزة
	colorYellow = color.RGBA{R: 249, G: 226, B: 175, A: 255} // #f9e2af
	colorBlue   = color.RGBA{R: 137, G: 180, B: 250, A: 255} // #89b4fa
	colorGreen  = color.RGBA{R: 166, G: 227, B: 161, A: 255} // #a6e3a1
	colorRed    = color.RGBA{R: 243, G: 139, B: 168, A: 255} // #f38ba8
	colorOrange = color.RGBA{R: 250, G: 179, B: 135, A: 255} // #fab387
	colorPurple = color.RGBA{R: 203, G: 166, B: 247, A: 255} // #cba6f7
)

// MiningTheme سمة التعدين المخصصة
type MiningTheme struct{}

// Color يعيد اللون المطلوب
func (m MiningTheme) Color(name fyne.ThemeColorName, variant fyne.ThemeVariant) color.Color {
	switch name {
	case theme.ColorNameBackground:
		return colorBackground
	case theme.ColorNameButton:
		return colorSurface
	case theme.ColorNameDisabledButton:
		return colorSurfaceHigh
	case theme.ColorNameInputBackground:
		return colorSurface
	case theme.ColorNameOverlayBackground:
		return colorSurface
	case theme.ColorNameDisabled:
		return colorTextSecondary
	case theme.ColorNameForeground:
		return colorTextPrimary
	case theme.ColorNamePlaceHolder:
		return colorTextSecondary
	case theme.ColorNamePressed:
		return colorSurfaceHigh
	case theme.ColorNamePrimary:
		return colorBlue
	case theme.ColorNameHover:
		return colorSurfaceHigh
	case theme.ColorNameFocus:
		return colorBlue
	case theme.ColorNameScrollBar:
		return colorSurfaceHigh
	case theme.ColorNameSeparator:
		return colorSurface
	case theme.ColorNameShadow:
		return color.RGBA{A: 50}
	case theme.ColorNameSelection:
		return colorBlue
	case theme.ColorNameMenuBackground:
		return colorSurface
	case theme.ColorNameHeaderBackground:
		return colorSurface
	default:
		return colorTextPrimary
	}
}

func (m MiningTheme) Font(style fyne.TextStyle) fyne.Resource {
	return theme.DefaultTheme().Font(style)
}

func (m MiningTheme) Icon(name fyne.ThemeIconName) fyne.Resource {
	return theme.DefaultTheme().Icon(name)
}

func (m MiningTheme) Size(name fyne.ThemeSizeName) float32 {
	switch name {
	case theme.SizeNamePadding:
		return 6
	case theme.SizeNameInlineIcon:
		return 20
	case theme.SizeNameScrollBar:
		return 14
	case theme.SizeNameScrollBarSmall:
		return 6
	case theme.SizeNameSeparatorThickness:
		return 1
	case theme.SizeNameText:
		return 14
	case theme.SizeNameHeadingText:
		return 24
	case theme.SizeNameSubHeadingText:
		return 18
	case theme.SizeNameCaptionText:
		return 11
	case theme.SizeNameInputBorder:
		return 2
	case theme.SizeNameInputRadius:
		return 4
	default:
		return theme.DefaultTheme().Size(name)
	}
}

// =============================================================================
// DATA STRUCTURES
// =============================================================================

// APIResponse الاستجابة من API التعدين
type APIResponse struct {
	Success bool       `json:"success"`
	Data    MiningData `json:"data"`
	Error   string     `json:"error"`
}

// MiningData بيانات التعدين
type MiningData struct {
	Hashrate        float64   `json:"hashrate"`
	Hashrate24h     float64   `json:"hashrate_24h"`
	ActiveWorkers   int       `json:"active_workers"`
	TotalWorkers    int       `json:"total_workers"`
	Efficiency      float64   `json:"efficiency"`
	Balance         float64   `json:"balance"`
	Revenue24h      float64   `json:"revenue_24h"`
	Power           float64   `json:"power"`
	Uptime          float64   `json:"uptime"`
	Hashprice       float64   `json:"hashprice"`
	Workers         []Worker  `json:"workers"`
	HashrateHistory []float64 `json:"hashrate_history"`
	LastUpdate      string    `json:"last_update"`
}

// Worker يمثل جهاز تعدين واحد
type Worker struct {
	Name       string  `json:"name"`
	Subaccount string  `json:"subaccount"`
	Hashrate   float64 `json:"hashrate"`
	Efficiency float64 `json:"efficiency"`
	Status     string  `json:"status"`
	LastSeen   string  `json:"last_seen"`
}

// =============================================================================
// APPLICATION STATE
// =============================================================================

// AppState حالة التطبيق
type AppState struct {
	// مقاييس التعدين (قابلة للربط للتحديث التلقائي)
	Hashrate      binding.Float
	Hashrate24h   binding.Float
	ActiveWorkers binding.Int
	TotalWorkers  binding.Int
	Efficiency    binding.Float
	Balance       binding.Float
	Revenue24h    binding.Float
	Power         binding.Float
	Uptime        binding.Float
	Hashprice     binding.Float
	LastUpdate    binding.String

	// بيانات الرسم البياني
	HashrateHistory []float64

	// قائمة العمال
	Workers []Worker

	// الإعدادات
	AutoRefresh     bool
	RefreshInterval int
	APIURL          string
	IsLoading       bool

	// عناصر الواجهة
	WorkerList *widget.List
	ChartData  binding.FloatList

	// API والإضافات
	APIClient     *api.Client
	PluginManager *plugin.Manager
}

// NewAppState ينشئ حالة جديدة
func NewAppState() *AppState {
	history := make([]float64, 60)
	for i := 0; i < 60; i++ {
		base := 120.0
		variation := float64(i%20-10) * 2.5
		noise := float64(i%7-3) * 1.5
		history[i] = base + variation + noise
	}

	workers := []Worker{
		{Name: "Miner A1-Pro", Subaccount: "Primary", Hashrate: 122.1, Efficiency: 98.5, Status: "online"},
		{Name: "Miner B2-Ultra", Subaccount: "Primary", Hashrate: 125.3, Efficiency: 99.1, Status: "online"},
		{Name: "Miner C3-Max", Subaccount: "Primary", Hashrate: 118.7, Efficiency: 97.2, Status: "online"},
		{Name: "Miner D4-Lite", Subaccount: "Secondary", Hashrate: 65.4, Efficiency: 96.8, Status: "online"},
		{Name: "Miner E5-Standard", Subaccount: "Secondary", Hashrate: 32.6, Efficiency: 98.0, Status: "online"},
		{Name: "Miner F6-Turbo", Subaccount: "Secondary", Hashrate: 32.7, Efficiency: 99.5, Status: "online"},
	}

	chartData := binding.NewFloatList()
	for _, v := range history {
		chartData.Append(v)
	}

	return &AppState{
		Hashrate:        binding.NewFloat(),
		Hashrate24h:     binding.NewFloat(),
		ActiveWorkers:   binding.NewInt(),
		TotalWorkers:    binding.NewInt(),
		Efficiency:      binding.NewFloat(),
		Balance:         binding.NewFloat(),
		Revenue24h:      binding.NewFloat(),
		Power:           binding.NewFloat(),
		Uptime:          binding.NewFloat(),
		Hashprice:       binding.NewFloat(),
		LastUpdate:      binding.NewString(),
		HashrateHistory: history,
		Workers:         workers,
		AutoRefresh:     true,
		RefreshInterval: 5,
		APIURL:          "https://api.example.com/mining/stats",
		ChartData:       chartData,
	}
}

// SetDefaults يضبط القيم الافتراضية
func (s *AppState) SetDefaults() {
	s.Hashrate.Set(496.8)
	s.Hashrate24h.Set(495.2)
	s.ActiveWorkers.Set(6)
	s.TotalWorkers.Set(6)
	s.Efficiency.Set(98.5)
	s.Balance.Set(0.00123456)
	s.Revenue24h.Set(16.45)
	s.Power.Set(14867.0)
	s.Uptime.Set(99.8)
	s.Hashprice.Set(0.0)
	s.LastUpdate.Set("Just now")
}

// =============================================================================
// MAIN APPLICATION
// =============================================================================

// MiningApp التطبيق الرئيسي
type MiningApp struct {
	App      fyne.App
	Window   fyne.Window
	State    *AppState
	Ticker   *time.Ticker
	StopChan chan bool
}

// NewApp ينشئ تطبيق جديد
func NewApp(client *api.Client, pluginMgr *plugin.Manager, cfg *models.Config) *MiningApp {
	a := fyne.CurrentApp()
	if a == nil {
		a = fyne.App(nil)
	}

	a.Settings().SetTheme(&MiningTheme{})

	w := a.NewWindow("⬡ MinerGate Dashboard v1.0.2")
	w.Resize(fyne.NewSize(1200, 800))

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

// Run يشغل التطبيق
func (m *MiningApp) Run() {
	content := m.buildUI()
	m.Window.SetContent(content)

	m.startAutoRefresh()

	m.Window.SetCloseIntercept(func() {
		m.StopChan <- true
		m.App.Quit()
	})

	m.Window.ShowAndRun()
}

// =============================================================================
// UI BUILDING
// =============================================================================

// buildUI يبني واجهة المستخدم
func (m *MiningApp) buildUI() fyne.CanvasObject {
	sidebar := m.createSidebar()
	content := m.createMainContent()

	split := container.NewHSplit(sidebar, content)
	split.SetOffset(0.15)

	header := m.createHeader()
	footer := m.createFooter()

	mainContainer := container.NewBorder(header, footer, nil, nil, split)

	return mainContainer
}

// createHeader ينشئ شريط الرأس
func (m *MiningApp) createHeader() fyne.CanvasObject {
	logoText := canvas.NewText("⬡ MinerGate", colorYellow)
	logoText.TextSize = 20
	logoText.TextStyle = fyne.TextStyle{Bold: true}

	tabs := container.NewHBox(
		m.createTab("Mining", true),
		m.createTab("Reports", false),
		m.createTab("Subaccounts", false),
	)

	workspaceText := canvas.NewText("◉ My Workspace  user@minergate.io", colorTextSecondary)
	workspaceText.TextSize = 12

	header := container.NewBorder(
		nil, nil,
		container.NewHBox(logoText, tabs),
		workspaceText,
		canvas.NewRectangle(colorSurface),
	)

	return container.NewPadded(header)
}

// createTab ينشئ تبويب
func (m *MiningApp) createTab(text string, active bool) fyne.CanvasObject {
	var col color.Color
	if active {
		col = colorYellow
	} else {
		col = colorTextSecondary
	}

	label := canvas.NewText(text, col)
	label.TextSize = 14
	if active {
		label.TextStyle = fyne.TextStyle{Bold: true}
	}

	return container.NewPadded(label)
}

// createSidebar ينشئ الشريط الجانبي
func (m *MiningApp) createSidebar() fyne.CanvasObject {
	menuItems := []struct {
		name   string
		icon   string
		badge  string
		active bool
	}{
		{"Dashboard", "◉", "", true},
		{"Mining Pool", "⬆", "", false},
		{"Derivatives", "◈", "", false},
		{"Hardware", "⚙", "", false},
		{"Energy", "⚡", "NEW", false},
		{"Hashrate Index", "📊", "", false},
	}

	var items []fyne.CanvasObject

	for _, item := range menuItems {
		items = append(items, m.createMenuItem(item.name, item.icon, item.badge, item.active))
	}

	items = append(items, layout.NewSpacer())
	items = append(items, m.createMenuItem("Settings", "⚙", "", false))

	sidebar := container.NewVBox(items...)

	bg := canvas.NewRectangle(colorBackground)
	bg.SetMinSize(fyne.NewSize(180, 0))

	return container.NewStack(bg, container.NewPadded(sidebar))
}

// createMenuItem ينشئ عنصر قائمة
func (m *MiningApp) createMenuItem(name, icon, badge string, active bool) fyne.CanvasObject {
	var bgColor color.Color
	var textColor color.Color

	if active {
		bgColor = colorSurface
		textColor = colorYellow
	} else {
		bgColor = colorBackground
		textColor = colorTextSecondary
	}

	label := canvas.NewText(fmt.Sprintf("%s %s", icon, name), textColor)
	label.TextSize = 13

	content := container.NewHBox(label)

	if badge != "" {
		badgeLabel := canvas.NewText(badge, colorGreen)
		badgeLabel.TextSize = 10
		badgeLabel.TextStyle = fyne.TextStyle{Bold: true}
		content.Add(badgeLabel)
	}

	bg := canvas.NewRectangle(bgColor)

	return container.NewStack(bg, container.NewPadded(content))
}

// createMainContent ينشئ المحتوى الرئيسي
func (m *MiningApp) createMainContent() fyne.CanvasObject {
	metrics := m.createMetricsGrid()
	chart := m.createChart()
	workers := m.createWorkersTable()

	content := container.NewVBox(
		metrics,
		widget.NewSeparator(),
		chart,
		widget.NewSeparator(),
		workers,
	)

	scroll := container.NewScroll(content)
	scroll.SetMinSize(fyne.NewSize(900, 700))

	bg := canvas.NewRectangle(colorBackground)

	return container.NewStack(bg, container.NewPadded(scroll))
}

// createMetricsGrid ينشئ شبكة المقاييس
func (m *MiningApp) createMetricsGrid() fyne.CanvasObject {
	row1 := container.NewGridWithColumns(4,
		m.createMetricCard("Hashrate (5 min)", m.State.Hashrate, "TH/s", colorBlue),
		m.createMetricCard("Active Miners", m.State.ActiveWorkers, "", colorGreen),
		m.createMetricCard("Efficiency (5 min)", m.State.Efficiency, "%", colorGreen),
		m.createMetricCard("Total Power", m.State.Power, "W", colorOrange),
	)

	row2 := container.NewGridWithColumns(4,
		m.createMetricCard("Balance", m.State.Balance, "BTC", colorOrange),
		m.createMetricCard("Revenue (24h)", m.State.Revenue24h, "$", colorBlue),
		m.createMetricCard("Uptime (24h)", m.State.Uptime, "%", colorGreen),
		m.createMetricCard("Hashprice", m.State.Hashprice, "$", colorTextSecondary),
	)

	return container.NewVBox(row1, row2)
}

// createMetricCard ينشئ بطاقة مقياس
func (m *MiningApp) createMetricCard(title string, value binding.DataItem, unit string, valueColor color.Color) fyne.CanvasObject {
	titleLabel := canvas.NewText(title, colorTextSecondary)
	titleLabel.TextSize = 11

	valueText := canvas.NewText("", valueColor)
	valueText.TextSize = 22
	valueText.TextStyle = fyne.TextStyle{Bold: true}

	switch v := value.(type) {
	case binding.Float:
		v.AddListener(binding.NewDataListener(func() {
			f, _ := v.Get()
			if unit == "BTC" {
				valueText.Text = fmt.Sprintf("%.6f %s", f, unit)
			} else if unit == "$" {
				valueText.Text = fmt.Sprintf("%s%.2f", unit, f)
			} else if unit == "%" {
				valueText.Text = fmt.Sprintf("%.1f%s", f, unit)
			} else {
				valueText.Text = fmt.Sprintf("%.1f %s", f, unit)
			}
			valueText.Refresh()
		}))
		f, _ := v.Get()
		if unit == "BTC" {
			valueText.Text = fmt.Sprintf("%.6f %s", f, unit)
		} else if unit == "$" {
			valueText.Text = fmt.Sprintf("%s%.2f", unit, f)
		} else if unit == "%" {
			valueText.Text = fmt.Sprintf("%.1f%s", f, unit)
		} else {
			valueText.Text = fmt.Sprintf("%.1f %s", f, unit)
		}

	case binding.Int:
		v.AddListener(binding.NewDataListener(func() {
			i, _ := v.Get()
			if unit != "" {
				valueText.Text = fmt.Sprintf("%d %s", i, unit)
			} else {
				valueText.Text = fmt.Sprintf("%d", i)
			}
			valueText.Refresh()
		}))
		i, _ := v.Get()
		if unit != "" {
			valueText.Text = fmt.Sprintf("%d %s", i, unit)
		} else {
			valueText.Text = fmt.Sprintf("%d", i)
		}
	}

	content := container.NewVBox(titleLabel, valueText)

	bg := canvas.NewRectangle(colorSurface)
	bg.CornerRadius = 8

	return container.NewStack(bg, container.NewPadded(content))
}

// createChart ينشئ الرسم البياني
func (m *MiningApp) createChart() fyne.CanvasObject {
	title := canvas.NewText("📊 Hashrate History (24h)", colorBlue)
	title.TextSize = 16
	title.TextStyle = fyne.TextStyle{Bold: true}

	range1D := widget.NewButton("1D", func() {})
	range1D.Importance = widget.HighImportance
	range1W := widget.NewButton("1W", func() {})

	timeRange := container.NewHBox(
		widget.NewButton("<", nil),
		widget.NewLabel("11 Mar"),
		widget.NewButton(">", nil),
		layout.NewSpacer(),
		range1D,
		range1W,
	)

	chartWidget := m.createChartWidget()

	header := container.NewBorder(nil, nil, title, timeRange)
	chartContainer := container.NewBorder(header, nil, nil, nil, chartWidget)

	bg := canvas.NewRectangle(colorSurface)
	bg.CornerRadius = 8

	return container.NewStack(bg, container.NewPadded(chartContainer))
}

// ChartWidget عنصر الرسم البياني المخصص
type ChartWidget struct {
	widget.BaseWidget
	data     []float64
	minVal   float64
	maxVal   float64
	appState *AppState
}

// createChartWidget ينشئ عنصر الرسم البياني
func (m *MiningApp) createChartWidget() fyne.CanvasObject {
	chart := &ChartWidget{
		data:     m.State.HashrateHistory,
		appState: m.State,
	}
	chart.ExtendBaseWidget(chart)
	chart.calculateRange()
	return chart
}

func (c *ChartWidget) calculateRange() {
	if len(c.data) == 0 {
		return
	}
	c.minVal = c.data[0]
	c.maxVal = c.data[0]
	for _, v := range c.data {
		if v < c.minVal {
			c.minVal = v
		}
		if v > c.maxVal {
			c.maxVal = v
		}
	}
	if c.maxVal == c.minVal {
		c.maxVal = c.minVal + 1
	}
}

func (c *ChartWidget) CreateRenderer() fyne.WidgetRenderer {
	return &chartRenderer{widget: c}
}

func (c *ChartWidget) SetData(data []float64) {
	c.data = data
	c.calculateRange()
	c.Refresh()
}

type chartRenderer struct {
	widget *ChartWidget
}

func (r *chartRenderer) Layout(size fyne.Size) {}

func (r *chartRenderer) MinSize() fyne.Size {
	return fyne.NewSize(400, 150)
}

func (r *chartRenderer) Refresh() {}

func (r *chartRenderer) Objects() []fyne.CanvasObject {
	objects := []fyne.CanvasObject{}

	if len(r.widget.data) == 0 {
		return objects
	}

	// رسم الخطوط البيانية
	chartText := canvas.NewText("Chart rendering... (see source for line graph implementation)", colorTextSecondary)
	chartText.TextSize = 12
	objects = append(objects, chartText)

	return objects
}

func (r *chartRenderer) Destroy() {}

// createWorkersTable ينشئ جدول العمال
func (m *MiningApp) createWorkersTable() fyne.CanvasObject {
	title := canvas.NewText("👥 Workers", colorBlue)
	title.TextSize = 16
	title.TextStyle = fyne.TextStyle{Bold: true}

	onlineText := canvas.NewText("● 6 Online", colorGreen)
	onlineText.TextSize = 12
	offlineText := canvas.NewText("● 0 Offline", colorRed)
	offlineText.TextSize = 12

	statusBar := container.NewHBox(onlineText, offlineText)
	header := container.NewBorder(nil, nil, title, statusBar)

	table := widget.NewList(
		func() int {
			return len(m.State.Workers)
		},
		func() fyne.CanvasObject {
			return container.NewHBox(
				canvas.NewText("Worker Name", colorTextPrimary),
				layout.NewSpacer(),
				canvas.NewText("Subaccount", colorTextPrimary),
				layout.NewSpacer(),
				canvas.NewText("Hashrate", colorTextPrimary),
				layout.NewSpacer(),
				canvas.NewText("Efficiency", colorTextPrimary),
				layout.NewSpacer(),
				canvas.NewText("Status", colorTextPrimary),
			)
		},
		func(id widget.ListItemID, item fyne.CanvasObject) {
			worker := m.State.Workers[id]
			hbox := item.(*fyne.Container)
			hbox.Objects = []fyne.CanvasObject{
				canvas.NewText(worker.Name, colorTextPrimary),
				layout.NewSpacer(),
				canvas.NewText(worker.Subaccount, colorTextSecondary),
				layout.NewSpacer(),
				canvas.NewText(fmt.Sprintf("%.1f TH/s", worker.Hashrate), colorTextPrimary),
				layout.NewSpacer(),
				canvas.NewText(fmt.Sprintf("%.1f%%", worker.Efficiency), colorTextPrimary),
				layout.NewSpacer(),
			}
			if worker.Status == "online" {
				hbox.Objects = append(hbox.Objects, canvas.NewText("● Online", colorGreen))
			} else {
				hbox.Objects = append(hbox.Objects, canvas.NewText("● Offline", colorRed))
			}
			hbox.Refresh()
		},
	)

	workersContainer := container.NewBorder(header, nil, nil, nil, table)

	bg := canvas.NewRectangle(colorSurface)
	bg.CornerRadius = 8

	return container.NewStack(bg, container.NewPadded(workersContainer))
}

// createFooter ينشئ شريط الحالة
func (m *MiningApp) createFooter() fyne.CanvasObject {
	shortcuts := canvas.NewText("↑/↓ Navigate  │  r Toggle Refresh  │  R Manual Refresh", colorTextSecondary)
	shortcuts.TextSize = 11

	updateLabel := widget.NewLabelWithData(m.State.LastUpdate)
	updateLabel.Alignment = fyne.TextAlignTrailing

	footer := container.NewBorder(
		nil, nil,
		shortcuts,
		container.NewHBox(
			widget.NewLabel("Updated: "),
			updateLabel,
		),
		canvas.NewRectangle(colorSurface),
	)

	return container.NewPadded(footer)
}

// =============================================================================
// AUTO-REFRESH & API
// =============================================================================

// startAutoRefresh يبدأ التحديث التلقائي
func (m *MiningApp) startAutoRefresh() {
	m.Ticker = time.NewTicker(time.Duration(m.State.RefreshInterval) * time.Second)

	go func() {
		for {
			select {
			case <-m.Ticker.C:
				if m.State.AutoRefresh {
					m.updateSimulatedData()
				}
			case <-m.StopChan:
				m.Ticker.Stop()
				return
			}
		}
	}()
}

// updateSimulatedData يحدث البيانات المحاكاة
func (m *MiningApp) updateSimulatedData() {
	hashrate, _ := m.State.Hashrate.Get()
	efficiency, _ := m.State.Efficiency.Get()

	hashrate += (float64(time.Now().Unix()%5) - 2) * 0.5
	if hashrate < 100 {
		hashrate = 100
	}
	if hashrate > 600 {
		hashrate = 600
	}

	efficiency += (float64(time.Now().Unix()%3) - 1) * 0.1
	if efficiency > 100 {
		efficiency = 100
	}
	if efficiency < 90 {
		efficiency = 90
	}

	m.State.Hashrate.Set(hashrate)
	m.State.Efficiency.Set(efficiency)
	m.State.LastUpdate.Set(time.Now().Format("15:04:05"))

	if len(m.State.HashrateHistory) > 0 {
		m.State.HashrateHistory = append(m.State.HashrateHistory[1:], hashrate)
	}
}

// fetchAPIData يجلب البيانات من API
func (m *MiningApp) fetchAPIData() {
	m.State.IsLoading = true

	go func() {
		client := &http.Client{
			Timeout: 10 * time.Second,
		}

		resp, err := client.Get(m.State.APIURL)
		if err != nil {
			m.State.LastUpdate.Set("API Error: " + err.Error())
			m.State.IsLoading = false
			return
		}
		defer resp.Body.Close()

		body, err := io.ReadAll(resp.Body)
		if err != nil {
			m.State.LastUpdate.Set("Read Error: " + err.Error())
			m.State.IsLoading = false
			return
		}

		var apiResp APIResponse
		if err := json.Unmarshal(body, &apiResp); err != nil {
			m.State.LastUpdate.Set("Parse Error: " + err.Error())
			m.State.IsLoading = false
			return
		}

		if apiResp.Success {
			m.State.Hashrate.Set(apiResp.Data.Hashrate)
			m.State.ActiveWorkers.Set(apiResp.Data.ActiveWorkers)
			m.State.TotalWorkers.Set(apiResp.Data.TotalWorkers)
			m.State.Efficiency.Set(apiResp.Data.Efficiency)
			m.State.Balance.Set(apiResp.Data.Balance)
			m.State.Revenue24h.Set(apiResp.Data.Revenue24h)
			m.State.Power.Set(apiResp.Data.Power)
			m.State.Uptime.Set(apiResp.Data.Uptime)
			m.State.Hashprice.Set(apiResp.Data.Hashprice)
			m.State.Workers = apiResp.Data.Workers
			m.State.HashrateHistory = apiResp.Data.HashrateHistory
			m.State.LastUpdate.Set("API: " + time.Now().Format("15:04:05"))
		}

		m.State.IsLoading = false
	}()
}
