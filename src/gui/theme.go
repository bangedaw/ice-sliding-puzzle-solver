package gui

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
)

type darkTheme struct {
	base fyne.Theme
}

func newDarkTheme() fyne.Theme {
	return &darkTheme{base: theme.DarkTheme()}
}

func (t *darkTheme) Color(name fyne.ThemeColorName, _ fyne.ThemeVariant) color.Color {
	switch name {
	case theme.ColorNameBackground:
		return color.NRGBA{R: 14, G: 16, B: 22, A: 255}
	case theme.ColorNameHeaderBackground, theme.ColorNameMenuBackground:
		return color.NRGBA{R: 18, G: 21, B: 29, A: 255}
	case theme.ColorNameOverlayBackground:
		return color.NRGBA{R: 20, G: 24, B: 34, A: 245}
	case theme.ColorNameInputBackground:
		return color.NRGBA{R: 24, G: 28, B: 38, A: 255}
	case theme.ColorNameButton:
		return color.NRGBA{R: 32, G: 38, B: 51, A: 255}
	case theme.ColorNameDisabledButton:
		return color.NRGBA{R: 25, G: 29, B: 38, A: 255}
	case theme.ColorNameHover:
		return color.NRGBA{R: 49, G: 58, B: 77, A: 255}
	case theme.ColorNamePressed:
		return color.NRGBA{R: 69, G: 85, B: 116, A: 255}
	case theme.ColorNamePrimary:
		return color.NRGBA{R: 92, G: 142, B: 255, A: 255}
	case theme.ColorNameSelection:
		return color.NRGBA{R: 77, G: 115, B: 181, A: 125}
	case theme.ColorNameSeparator, theme.ColorNameInputBorder:
		return color.NRGBA{R: 62, G: 71, B: 90, A: 255}
	case theme.ColorNameForeground:
		return color.NRGBA{R: 231, G: 237, B: 247, A: 255}
	case theme.ColorNamePlaceHolder, theme.ColorNameDisabled:
		return color.NRGBA{R: 126, G: 139, B: 158, A: 255}
	case theme.ColorNameSuccess:
		return color.NRGBA{R: 76, G: 194, B: 138, A: 255}
	case theme.ColorNameWarning:
		return color.NRGBA{R: 232, G: 177, B: 76, A: 255}
	case theme.ColorNameError:
		return color.NRGBA{R: 240, G: 91, B: 103, A: 255}
	}
	return t.base.Color(name, theme.VariantDark)
}

func (t *darkTheme) Font(style fyne.TextStyle) fyne.Resource {
	return t.base.Font(style)
}

func (t *darkTheme) Icon(name fyne.ThemeIconName) fyne.Resource {
	return t.base.Icon(name)
}

func (t *darkTheme) Size(name fyne.ThemeSizeName) float32 {
	switch name {
	case theme.SizeNamePadding:
		return 6
	case theme.SizeNameInnerPadding:
		return 5
	case theme.SizeNameInlineIcon:
		return 18
	case theme.SizeNameText:
		return 14
	case theme.SizeNameCaptionText:
		return 12
	case theme.SizeNameInputRadius, theme.SizeNameSelectionRadius:
		return 6
	case theme.SizeNameScrollBar:
		return 8
	case theme.SizeNameScrollBarSmall:
		return 3
	}
	return t.base.Size(name)
}
