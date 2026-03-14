// Package gui يوفر واجهة المستخدم الرسومية
// هذا الملف يحتوي على السمة المخصصة للوحة التحكم
package gui

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
)

// ============================================================================
// ألوان السمة المخصصة (مطابقة لنسخة Rust)
// ============================================================================

// الألوان الأساسية
var (
	// الخلفية الأساسية الداكنة
	ColorBgPrimary = color.RGBA{R: 0x1e, G: 0x1e, B: 0x2e, A: 0xff}
	// الخلفية الثانوية للوحات
	ColorBgSecondary = color.RGBA{R: 0x31, G: 0x32, B: 0x44, A: 0xff}
	// الخلفية للشريط الجانبي
	ColorBgSidebar = color.RGBA{R: 0x18, G: 0x18, B: 0x25, A: 0xff}
	// الخلفية للبطاقات
	ColorBgCard = color.RGBA{R: 0x31, G: 0x32, B: 0x44, A: 0xff}
)

// ألوان النص
var (
	// النص الأبيض
	ColorWhite = color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}
	// النص الرمادي
	ColorGray = color.RGBA{R: 0x6c, G: 0x70, B: 0x86, A: 0xff}
	// النص الرمادي الداكن
	ColorDarkGray = color.RGBA{R: 0x45, G: 0x47, B: 0x5a, A: 0xff}
)

// ألوان مميزة
var (
	// السماوي (للعناوين والقيم المميزة)
	ColorCyan = color.RGBA{R: 0x89, G: 0xb4, B: 0xfa, A: 0xff}
	// الأصفر
	ColorYellow = color.RGBA{R: 0xf9, G: 0xe2, B: 0xaf, A: 0xff}
	// الأخضر (للحالات الإيجابية)
	ColorGreen = color.RGBA{R: 0xa6, G: 0xe3, B: 0xa1, A: 0xff}
	// الأحمر (للحالات السلبية والأخطاء)
	ColorRed = color.RGBA{R: 0xf3, G: 0x8b, B: 0xa8, A: 0xff}
	// البرتقالي (للبيتكوين)
	ColorOrange = color.RGBA{R: 0xf7, G: 0x93, B: 0x1a, A: 0xff}
)

// ============================================================================
// السمة المخصصة
// ============================================================================

// MiningTheme سمة لوحة التحكم المخصصة
// ترث من السمة الافتراضية وتعيد تعريف الألوان
type MiningTheme struct {
	fyne.Theme
}

// NewMiningTheme ينشئ سمة جديدة
func NewMiningTheme() fyne.Theme {
	return &MiningTheme{
		Theme: theme.DarkTheme(),
	}
}

// Color يعيد اللون المطلوب
// هذه الدالة حساسة - تحدد مظهر الواجهة بالكامل
func (t *MiningTheme) Color(name fyne.ThemeColorName, variant fyne.ThemeVariant) color.Color {
	switch name {
	// الخلفيات
	case theme.ColorNameBackground:
		return ColorBgPrimary
	case theme.ColorNameButton:
		return ColorBgSecondary
	case theme.ColorNameDisabledButton:
		return ColorDarkGray
	case theme.ColorNameInputBackground:
		return ColorBgSecondary
	case theme.ColorNameOverlayBackground:
		return ColorBgPrimary
	case theme.ColorNameMenuBackground:
		return ColorBgSecondary

	// النصوص
	case theme.ColorNameForeground:
		return ColorWhite
	case theme.ColorNameDisabled:
		return ColorGray
	case theme.ColorNamePlaceHolder:
		return ColorGray

	// العناصر التفاعلية
	case theme.ColorNamePrimary:
		return ColorCyan
	case theme.ColorNameFocus:
		return ColorCyan
	case theme.ColorNameSelection:
		return ColorCyan
	case theme.ColorNameHover:
		return ColorBgSecondary
	case theme.ColorNamePressed:
		return ColorBgSidebar

	// الحدود والفواصل
	case theme.ColorNameBorder:
		return ColorDarkGray
	case theme.ColorNameDisabledBorder:
		return ColorDarkGray
	case theme.ColorNameSeparator:
		return ColorDarkGray

	// حالات خاصة
	case theme.ColorNameSuccess:
		return ColorGreen
	case theme.ColorNameError:
		return ColorRed
	case theme.ColorNameWarning:
		return ColorYellow

	default:
		return t.Theme.Color(name, variant)
	}
}

// Font يعيد الخط المطلوب
func (t *MiningTheme) Font(style fyne.TextStyle) fyne.Resource {
	return t.Theme.Font(style)
}

// Icon يعيد الأيقونة المطلوبة
func (t *MiningTheme) Icon(name fyne.ThemeIconName) fyne.Resource {
	return t.Theme.Icon(name)
}

// Size يعيد الحجم المطلوب
func (t *MiningTheme) Size(name fyne.ThemeSizeName) float32 {
	switch name {
	case theme.SizeNamePadding:
		return 6
	case theme.SizeNameInlineIcon:
		return 20
	case theme.SizeNameScrollBar:
		return 12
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
		return 1
	case theme.SizeNameInputRadius:
		return 4
	case theme.SizeNameSelectionRadius:
		return 4
	default:
		return t.Theme.Size(name)
	}
}
