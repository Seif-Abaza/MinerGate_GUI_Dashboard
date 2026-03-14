// Package main خادم تجريبي للاختبار
// يوفر نقاط نهاية API لاختبار لوحة التحكم
package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"time"

	"mining-dashboard/internal/models"
)

func main() {
	// إعداد الخادم
	http.HandleFunc("/api/v1/farms/", handleFarm)
	http.HandleFunc("/api/v1/miners/", handleMinerStats)

	// بدء الخادم
	fmt.Println("🌐 بدء تشغيل الخادم التجريبي على المنفذ 8080...")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

// handleFarm يعالج طلبات المزرعة
func handleFarm(w http.ResponseWriter, r *http.Request) {
	// إنشاء بيانات تجريبية
	farm := models.Farm{
		UUID: "demo-farm-001",
		Name: "Demo Mining Farm",
		Stats: models.FarmStats{
			OnlineDevices:         6,
			TotalDevices:          6,
			TotalHashrate:         903.4 + rand.Float64()*10,
			TotalPower:            16640 + rand.Intn(200),
			EstimatedDailyBTC:     0.00050861,
			EstimatedDailyProfit:  -9.42 + rand.Float64()*2,
			EstimatedMonthlyProfit: -282.57,
		},
		Miners: generateDemoMiners(),
	}

	// إرسال الاستجابة
	response := models.APIResponse{
		Success:   true,
		Data:      farm,
		Timestamp: time.Now(),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// handleMinerStats يعالج طلبات إحصائيات الجهاز
func handleMinerStats(w http.ResponseWriter, r *http.Request) {
	stats := models.MinerStats{
		Hashrate:     144.4 + rand.Float64()*5,
		Temperature:  70.0 + rand.Float64()*5,
		Power:        2740 + rand.Intn(100),
		Uptime:       95.0 + rand.Float64()*5,
		Efficiency:   27.0 + rand.Float64()*2,
		Errors:       rand.Intn(5),
		FanSpeed:     80 + rand.Intn(10),
	}

	response := models.APIResponse{
		Success:   true,
		Data:      stats,
		Timestamp: time.Now(),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// generateDemoMiners يولد قائمة أجهزة تجريبية
func generateDemoMiners() []models.Miner {
	return []models.Miner{
		{
			ID:     "miner-001",
			Name:   "Miner A1-Pro",
			Model:  "S19 Pro",
			Status: "online",
			Stats: models.MinerStats{
				Hashrate:     144.4 + rand.Float64()*2,
				Temperature:  72.0 + rand.Float64()*3,
				Power:        2740 + rand.Intn(50),
				Uptime:       97.0,
				Efficiency:   27.0,
				Errors:       2,
				FanSpeed:     85,
			},
		},
		{
			ID:     "miner-002",
			Name:   "Miner B2-Ultra",
			Model:  "S19 XP",
			Status: "online",
			Stats: models.MinerStats{
				Hashrate:     150.2 + rand.Float64()*2,
				Temperature:  68.0 + rand.Float64()*3,
				Power:        2800 + rand.Intn(50),
				Uptime:       99.0,
				Efficiency:   25.5,
				Errors:       0,
				FanSpeed:     78,
			},
		},
		{
			ID:     "miner-003",
			Name:   "Miner C3-Max",
			Model:  "S19j Pro",
			Status: "online",
			Stats: models.MinerStats{
				Hashrate:     148.8 + rand.Float64()*2,
				Temperature:  70.0 + rand.Float64()*3,
				Power:        2760 + rand.Intn(50),
				Uptime:       98.0,
				Efficiency:   26.0,
				Errors:       1,
				FanSpeed:     80,
			},
		},
		{
			ID:     "miner-004",
			Name:   "Miner D4-Lite",
			Model:  "S19",
			Status: "online",
			Stats: models.MinerStats{
				Hashrate:     140.5 + rand.Float64()*2,
				Temperature:  75.0 + rand.Float64()*3,
				Power:        2700 + rand.Intn(50),
				Uptime:       95.0,
				Efficiency:   28.0,
				Errors:       3,
				FanSpeed:     88,
			},
		},
		{
			ID:     "miner-005",
			Name:   "Miner E5-Standard",
			Model:  "S19 Pro+",
			Status: "online",
			Stats: models.MinerStats{
				Hashrate:     155.0 + rand.Float64()*2,
				Temperature:  71.0 + rand.Float64()*3,
				Power:        2850 + rand.Intn(50),
				Uptime:       96.0,
				Efficiency:   24.5,
				Errors:       0,
				FanSpeed:     82,
			},
		},
		{
			ID:     "miner-006",
			Name:   "Miner F6-Turbo",
			Model:  "S19 XP",
			Status: "online",
			Stats: models.MinerStats{
				Hashrate:     164.5 + rand.Float64()*2,
				Temperature:  69.0 + rand.Float64()*3,
				Power:        2790 + rand.Intn(50),
				Uptime:       100.0,
				Efficiency:   23.5,
				Errors:       0,
				FanSpeed:     76,
			},
		},
	}
}
