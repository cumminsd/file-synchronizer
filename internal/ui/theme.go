package ui

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
)

// SyncTheme implements a custom Fyne theme matching the previous Svelte design.
type SyncTheme struct{}

var _ fyne.Theme = (*SyncTheme)(nil)

// Colors matching the dark mode variables from app.css
var (
	bgBase     = color.NRGBA{R: 0x02, G: 0x06, B: 0x17, A: 0xff} // slate-950
	bgSurface  = color.NRGBA{R: 0x0f, G: 0x17, B: 0x2a, A: 0xff} // slate-900
	textPri    = color.NRGBA{R: 0xf8, G: 0xfa, B: 0xfc, A: 0xff} // slate-50
	textSec    = color.NRGBA{R: 0x94, G: 0xa3, B: 0xb8, A: 0xff} // slate-400
	borderColor = color.NRGBA{R: 0x33, G: 0x41, B: 0x55, A: 0xff} // slate-700
	accentBase = color.NRGBA{R: 0x3b, G: 0x82, B: 0xf6, A: 0xff} // blue-500
	successText = color.NRGBA{R: 0x34, G: 0xd3, B: 0x99, A: 0xff} // emerald-400
	dangerText  = color.NRGBA{R: 0xf8, G: 0x71, B: 0x71, A: 0xff} // red-400
	warningText = color.NRGBA{R: 0xfb, G: 0xbf, B: 0x24, A: 0xff} // amber-400
)

func (m SyncTheme) Color(name fyne.ThemeColorName, variant fyne.ThemeVariant) color.Color {
	// For this initial port, we enforce the dark theme palette to match the user's preference
	switch name {
	case theme.ColorNameBackground:
		return bgBase
	case theme.ColorNameOverlayBackground, theme.ColorNameMenuBackground:
		return bgSurface
	case theme.ColorNamePrimary:
		return accentBase
	case theme.ColorNameForeground:
		return textPri
	case theme.ColorNameDisabled:
		return textSec
	case theme.ColorNameButton:
		return bgSurface
	case theme.ColorNameInputBackground:
		return bgBase
	case theme.ColorNameFocus:
		return accentBase
	case theme.ColorNameSelection:
		return color.NRGBA{R: 0x3b, G: 0x82, B: 0xf6, A: 0x40} // accent-glass
	case theme.ColorNameSuccess:
		return successText
	case theme.ColorNameError:
		return dangerText
	case theme.ColorNameWarning:
		return warningText
	case theme.ColorNameSeparator:
		return borderColor
	}

	// Fallback to default dark theme
	return theme.DefaultTheme().Color(name, theme.VariantDark)
}

func (m SyncTheme) Icon(name fyne.ThemeIconName) fyne.Resource {
	return theme.DefaultTheme().Icon(name)
}

func (m SyncTheme) Font(style fyne.TextStyle) fyne.Resource {
	return theme.DefaultTheme().Font(style)
}

func (m SyncTheme) Size(name fyne.ThemeSizeName) float32 {
	return theme.DefaultTheme().Size(name)
}
