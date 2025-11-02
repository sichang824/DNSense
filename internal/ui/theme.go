package ui

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
)

// GlassTheme implements a modern glass-morphism inspired theme.
type GlassTheme struct {
	variant fyne.ThemeVariant
}

// NewGlassTheme creates a new glass theme.
func NewGlassTheme(variant fyne.ThemeVariant) fyne.Theme {
	return &GlassTheme{variant: variant}
}

func (g *GlassTheme) Color(name fyne.ThemeColorName, variant fyne.ThemeVariant) color.Color {
	v := g.variant
	if variant != theme.VariantDark && variant != theme.VariantLight {
		v = variant
	}

	switch name {
	case theme.ColorNameBackground:
		if v == theme.VariantLight {
			return color.NRGBA{R: 245, G: 245, B: 247, A: 255}
		}
		return color.NRGBA{R: 28, G: 28, B: 30, A: 255}

	case theme.ColorNameButton:
		return color.NRGBA{R: 10, G: 132, B: 255, A: 255} // macOS blue

	case theme.ColorNameDisabledButton:
		if v == theme.VariantLight {
			return color.NRGBA{R: 200, G: 200, B: 200, A: 255}
		}
		return color.NRGBA{R: 60, G: 60, B: 60, A: 255}

	case theme.ColorNameForeground:
		if v == theme.VariantLight {
			return color.NRGBA{R: 0, G: 0, B: 0, A: 230}
		}
		return color.NRGBA{R: 255, G: 255, B: 255, A: 230}

	case theme.ColorNameHover:
		return color.NRGBA{R: 10, G: 132, B: 255, A: 40}

	case theme.ColorNameInputBackground:
		if v == theme.VariantLight {
			return color.NRGBA{R: 255, G: 255, B: 255, A: 200}
		}
		return color.NRGBA{R: 50, G: 50, B: 52, A: 200}

	case theme.ColorNamePlaceHolder:
		if v == theme.VariantLight {
			return color.NRGBA{R: 150, G: 150, B: 150, A: 255}
		}
		return color.NRGBA{R: 120, G: 120, B: 120, A: 255}

	case theme.ColorNamePrimary:
		return color.NRGBA{R: 10, G: 132, B: 255, A: 255}

	case theme.ColorNameSuccess:
		return color.NRGBA{R: 52, G: 199, B: 89, A: 255}

	case theme.ColorNameWarning:
		return color.NRGBA{R: 255, G: 204, B: 0, A: 255}

	case theme.ColorNameError:
		return color.NRGBA{R: 255, G: 59, B: 48, A: 255}

	case theme.ColorNameSelection:
		return color.NRGBA{R: 10, G: 132, B: 255, A: 80}

	default:
		return theme.DefaultTheme().Color(name, v)
	}
}

func (g *GlassTheme) Font(style fyne.TextStyle) fyne.Resource {
	return theme.DefaultTheme().Font(style)
}

func (g *GlassTheme) Icon(name fyne.ThemeIconName) fyne.Resource {
	return theme.DefaultTheme().Icon(name)
}

func (g *GlassTheme) Size(name fyne.ThemeSizeName) float32 {
	switch name {
	case theme.SizeNamePadding:
		return 8
	case theme.SizeNameInlineIcon:
		return 20
	case theme.SizeNameScrollBar:
		return 12
	case theme.SizeNameScrollBarSmall:
		return 8
	case theme.SizeNameSeparatorThickness:
		return 1
	case theme.SizeNameInputBorder:
		return 1
	case theme.SizeNameInputRadius:
		return 6
	default:
		return theme.DefaultTheme().Size(name)
	}
}

// CardBackground returns a semi-transparent card background color.
func CardBackground(variant fyne.ThemeVariant) color.Color {
	if variant == theme.VariantLight {
		return color.NRGBA{R: 255, G: 255, B: 255, A: 180}
	}
	return color.NRGBA{R: 50, G: 50, B: 52, A: 180}
}

// StatusColor returns color for status indicators.
func StatusColor(status string) color.Color {
	switch status {
	case "online", "success":
		return color.NRGBA{R: 52, G: 199, B: 89, A: 255} // Green
	case "slow", "warning":
		return color.NRGBA{R: 255, G: 204, B: 0, A: 255} // Yellow
	case "offline", "error":
		return color.NRGBA{R: 255, G: 59, B: 48, A: 255} // Red
	default:
		return color.NRGBA{R: 150, G: 150, B: 150, A: 255} // Gray
	}
}
