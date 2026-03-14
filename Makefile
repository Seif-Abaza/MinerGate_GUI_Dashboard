# ============================================================================
# Makefile لـ MinerGate Dashboard v1.0.2
# ============================================================================

APP_NAME := minergate
VERSION := 1.0.2
BUILD_DIR := ./build
GO := go

LDFLAGS := -ldflags "-s -w -X main.Version=$(VERSION)"

.PHONY: all build run clean deps install test help

all: deps build

build:
	@echo "🔨 بناء MinerGate Dashboard v$(VERSION)..."
	@mkdir -p $(BUILD_DIR)
	$(GO) build $(LDFLAGS) -o $(BUILD_DIR)/$(APP_NAME) ./cmd/mining-dashboard
	@echo "✅ تم البناء بنجاح: $(BUILD_DIR)/$(APP_NAME)"

run: build
	@echo "🚀 تشغيل MinerGate..."
	./$(BUILD_DIR)/$(APP_NAME)

deps:
	@echo "📦 تحديث التبعيات..."
	$(GO) mod tidy
	$(GO) mod download
	@echo "✅ تم تحديث التبعيات"

clean:
	@echo "🧹 تنظيف..."
	@rm -rf $(BUILD_DIR)
	@echo "✅ تم التنظيف"

install: build
	@echo "📥 تثبيت..."
	$(GO) install ./cmd/mining-dashboard
	@echo "✅ تم التثبيت"

test:
	@echo "🧪 تشغيل الاختبارات..."
	$(GO) test -v ./...

# Linux dependencies for Fyne
deps-linux:
	@echo "📦 تثبيت اعتماديات Linux..."
	sudo apt-get install libgl1-mesa-dev xorg-dev libxcursor-dev libxrandr-dev libxinerama-dev libxi-dev

help:
	@echo ""
	@echo "╔═══════════════════════════════════════════════════════════════╗"
	@echo "║           MinerGate Dashboard v$(VERSION)                      ║"
	@echo "╠═══════════════════════════════════════════════════════════════╣"
	@echo "║  make build        بناء MinerGate                              ║"
	@echo "║  make run          تشغيل MinerGate                             ║"
	@echo "║  make deps         تحديث التبعيات                              ║"
	@echo "║  make deps-linux   تثبيت اعتماديات Linux                       ║"
	@echo "║  make clean        تنظيف ملفات البناء                          ║"
	@echo "║  make install      تثبيت على النظام                            ║"
	@echo "║  make test         تشغيل الاختبارات                            ║"
	@echo "╚═══════════════════════════════════════════════════════════════╝"
	@echo ""
