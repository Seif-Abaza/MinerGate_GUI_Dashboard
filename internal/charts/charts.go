// Package charts يوفر إنشاء الرسوم البيانية
// هذا الملف يدير إنشاء الرسوم البيانية باستخدام go-chart
package charts

import (
        "fmt"
        "os"
        "time"

        "github.com/wcharczuk/go-chart/v2"

        "mining-dashboard/internal/models"
)

// ChartGenerator يولد الرسوم البيانية
// هذه البنية مسؤولة عن إنشاء صور الرسوم البيانية
type ChartGenerator struct {
        // عرض الرسم البياني
        width int
        // ارتفاع الرسم البياني
        height int
}

// NewChartGenerator ينشئ مولد رسوم بيانية جديد
func NewChartGenerator(width, height int) *ChartGenerator {
        return &ChartGenerator{
                width:  width,
                height: height,
        }
}

// GenerateHashrateChart يولد رسم بياني لمعدل التجزئة
// هذا الرسم يعرض أداء الجهاز عبر الزمن
func (cg *ChartGenerator) GenerateHashrateChart(data []models.HistoricalData, outputPath string) error {
        // إنشاء سلسلة البيانات
        var xValues []time.Time
        var yValues []float64

        for _, d := range data {
                xValues = append(xValues, d.Timestamp)
                yValues = append(yValues, d.Hashrate)
        }

        // إنشاء السلسلة
        series := chart.TimeSeries{
                Name: "معدل التجزئة (TH/s)",
                XValues: xValues,
                YValues: yValues,
        }

        // إنشاء الرسم البياني
        graph := chart.Chart{
                Title: "معدل التجزئة - آخر 24 ساعة",
                TitleStyle: chart.Style{
                        FontSize:  12,
                        FontColor: chart.ColorWhite,
                },
                Background: chart.Style{
                        Padding: chart.Box{
                                Top:    20,
                                Left:   20,
                                Right:  20,
                                Bottom: 20,
                        },
                        FillColor: chart.ColorBlack,
                },
                XAxis: chart.XAxis{
                        Name: "الوقت",
                        NameStyle: chart.Style{
                                FontColor: chart.ColorWhite,
                        },
                        Style: chart.Style{
                                FontColor: chart.ColorWhite,
                        },
                },
                YAxis: chart.YAxis{
                        Name: "TH/s",
                        NameStyle: chart.Style{
                                FontColor: chart.ColorWhite,
                        },
                        Style: chart.Style{
                                FontColor: chart.ColorWhite,
                        },
                },
                Series: []chart.Series{series},
        }

        // إضافة اللون للسلسلة
        graph.Elements = []chart.Renderable{
                chart.Legend(&graph),
        }

        // إنشاء الملف
        f, err := os.Create(outputPath)
        if err != nil {
                return err
        }
        defer f.Close()

        // رسم الرسم البياني
        return graph.Render(chart.PNG, f)
}

// GenerateTemperatureChart يولد رسم بياني لدرجة الحرارة
func (cg *ChartGenerator) GenerateTemperatureChart(data []models.HistoricalData, outputPath string) error {
        var xValues []time.Time
        var yValues []float64

        for _, d := range data {
                xValues = append(xValues, d.Timestamp)
                yValues = append(yValues, d.Temperature)
        }

        series := chart.TimeSeries{
                Name: "درجة الحرارة (°C)",
                XValues: xValues,
                YValues: yValues,
        }

        graph := chart.Chart{
                Title: "درجة الحرارة - آخر 24 ساعة",
                TitleStyle: chart.Style{
                        FontSize:  12,
                        FontColor: chart.ColorWhite,
                },
                Background: chart.Style{
                        Padding: chart.Box{
                                Top:    20,
                                Left:   20,
                                Right:  20,
                                Bottom: 20,
                        },
                        FillColor: chart.ColorBlack,
                },
                XAxis: chart.XAxis{
                        Name: "الوقت",
                        NameStyle: chart.Style{
                                FontColor: chart.ColorWhite,
                        },
                        Style: chart.Style{
                                FontColor: chart.ColorWhite,
                        },
                },
                YAxis: chart.YAxis{
                        Name: "°C",
                        NameStyle: chart.Style{
                                FontColor: chart.ColorWhite,
                        },
                        Style: chart.Style{
                                FontColor: chart.ColorWhite,
                        },
                },
                Series: []chart.Series{series},
        }

        f, err := os.Create(outputPath)
        if err != nil {
                return err
        }
        defer f.Close()

        return graph.Render(chart.PNG, f)
}

// GeneratePowerChart يولد رسم بياني لاستهلاك الطاقة
func (cg *ChartGenerator) GeneratePowerChart(data []models.HistoricalData, outputPath string) error {
        var xValues []time.Time
        var yValues []float64

        for _, d := range data {
                xValues = append(xValues, d.Timestamp)
                yValues = append(yValues, float64(d.Power))
        }

        series := chart.TimeSeries{
                Name: "استهلاك الطاقة (W)",
                XValues: xValues,
                YValues: yValues,
        }

        graph := chart.Chart{
                Title: "استهلاك الطاقة - آخر 24 ساعة",
                TitleStyle: chart.Style{
                        FontSize:  12,
                        FontColor: chart.ColorWhite,
                },
                Background: chart.Style{
                        Padding: chart.Box{
                                Top:    20,
                                Left:   20,
                                Right:  20,
                                Bottom: 20,
                        },
                        FillColor: chart.ColorBlack,
                },
                XAxis: chart.XAxis{
                        Name: "الوقت",
                        NameStyle: chart.Style{
                                FontColor: chart.ColorWhite,
                        },
                        Style: chart.Style{
                                FontColor: chart.ColorWhite,
                        },
                },
                YAxis: chart.YAxis{
                        Name: "W",
                        NameStyle: chart.Style{
                                FontColor: chart.ColorWhite,
                        },
                        Style: chart.Style{
                                FontColor: chart.ColorWhite,
                        },
                },
                Series: []chart.Series{series},
        }

        f, err := os.Create(outputPath)
        if err != nil {
                return err
        }
        defer f.Close()

        return graph.Render(chart.PNG, f)
}

// GenerateCombinedChart يولد رسم بياني مدمج للحرارة والطاقة
func (cg *ChartGenerator) GenerateCombinedChart(data []models.HistoricalData, outputPath string) error {
        var xValues []time.Time
        var tempValues []float64
        var powerValues []float64

        for _, d := range data {
                xValues = append(xValues, d.Timestamp)
                tempValues = append(tempValues, d.Temperature)
                powerValues = append(powerValues, float64(d.Power))
        }

        // سلسلة درجة الحرارة
        tempSeries := chart.TimeSeries{
                Name: "درجة الحرارة (°C)",
                XValues: xValues,
                YValues: tempValues,
                YAxis:   chart.YAxisPrimary,
        }

        // سلسلة الطاقة
        powerSeries := chart.TimeSeries{
                Name: "استهلاك الطاقة (W)",
                XValues: xValues,
                YValues: powerValues,
                YAxis:   chart.YAxisSecondary,
        }

        graph := chart.Chart{
                Title: "درجة الحرارة والطاقة - آخر 24 ساعة",
                TitleStyle: chart.Style{
                        FontSize:  12,
                        FontColor: chart.ColorWhite,
                },
                Background: chart.Style{
                        Padding: chart.Box{
                                Top:    20,
                                Left:   20,
                                Right:  20,
                                Bottom: 20,
                        },
                        FillColor: chart.ColorBlack,
                },
                XAxis: chart.XAxis{
                        Name: "الوقت",
                        NameStyle: chart.Style{
                                FontColor: chart.ColorWhite,
                        },
                        Style: chart.Style{
                                FontColor: chart.ColorWhite,
                        },
                },
                YAxis: chart.YAxis{
                        Name: "°C",
                        NameStyle: chart.Style{
                                FontColor: chart.ColorCyan,
                        },
                        Style: chart.Style{
                                FontColor: chart.ColorCyan,
                        },
                },
                YAxisSecondary: chart.YAxis{
                        Name: "W",
                        NameStyle: chart.Style{
                                FontColor: chart.ColorYellow,
                        },
                        Style: chart.Style{
                                FontColor: chart.ColorYellow,
                        },
                },
                Series: []chart.Series{tempSeries, powerSeries},
        }

        f, err := os.Create(outputPath)
        if err != nil {
                return err
        }
        defer f.Close()

        return graph.Render(chart.PNG, f)
}

// ChartDataAsString يولد تمثيل نصي للرسم البياني
// تستخدم للعرض في الطرفية بدون صور
func (cg *ChartGenerator) ChartDataAsString(data []models.HistoricalData, width int) string {
        if len(data) == 0 {
                return "لا توجد بيانات"
        }

        // إيجاد القيم الدنيا والعظمى
        minHash := data[0].Hashrate
        maxHash := data[0].Hashrate
        for _, d := range data {
                if d.Hashrate < minHash {
                        minHash = d.Hashrate
                }
                if d.Hashrate > maxHash {
                        maxHash = d.Hashrate
                }
        }

        // إنشاء الرسم النصي
        result := ""
        height := 5
        scale := maxHash - minHash
        if scale == 0 {
                scale = 1
        }

        for row := height; row >= 0; row-- {
                threshold := minHash + (scale * float64(row) / float64(height))
                line := ""
                for _, d := range data {
                        if d.Hashrate >= threshold {
                                line += "█"
                        } else {
                                line += " "
                        }
                }
                if row == height {
                        line += fmt.Sprintf(" %.1f TH/s", maxHash)
                } else if row == 0 {
                        line += fmt.Sprintf(" %.1f TH/s", minHash)
                }
                result += line + "\n"
        }

        return result
}

// ChartType يمثل نوع الرسم البياني
type ChartType int

const (
        // ChartTypeHashrate رسم معدل التجزئة
        ChartTypeHashrate ChartType = iota
        // ChartTypeTemperature رسم درجة الحرارة
        ChartTypeTemperature
        // ChartTypePower رسم استهلاك الطاقة
        ChartTypePower
        // ChartTypeCombined رسم مدمج
        ChartTypeCombined
)

// GenerateChart يولد رسم بياني حسب النوع
func (cg *ChartGenerator) GenerateChart(chartType ChartType, data []models.HistoricalData, outputPath string) error {
        switch chartType {
        case ChartTypeHashrate:
                return cg.GenerateHashrateChart(data, outputPath)
        case ChartTypeTemperature:
                return cg.GenerateTemperatureChart(data, outputPath)
        case ChartTypePower:
                return cg.GeneratePowerChart(data, outputPath)
        case ChartTypeCombined:
                return cg.GenerateCombinedChart(data, outputPath)
        default:
                return fmt.Errorf("نوع الرسم البياني غير معروف")
        }
}
