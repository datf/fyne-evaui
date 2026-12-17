package evaui

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
)

// Semantic EVA-UI color tokens resolved through fyne.Theme.Color.
const (
	ColorNameBorder     fyne.ThemeColorName = "eva.border"
	ColorNameBorderSoft fyne.ThemeColorName = "eva.borderSoft"
	ColorNamePanel      fyne.ThemeColorName = "eva.panel"
	ColorNameSurface2   fyne.ThemeColorName = "eva.surface2"
	ColorNameAmber      fyne.ThemeColorName = "eva.amber"
	ColorNameMint       fyne.ThemeColorName = "eva.mint"
	ColorNameAlert      fyne.ThemeColorName = "eva.alert"
	ColorNameAlertLift  fyne.ThemeColorName = "eva.alertLift"
	ColorNameBlue       fyne.ThemeColorName = "eva.blue"
	ColorNameInfo       fyne.ThemeColorName = "eva.info"
	ColorNameDisabled   fyne.ThemeColorName = "eva.disabled"
	ColorNameMuted      fyne.ThemeColorName = "eva.muted"
	ColorNameTitleStart fyne.ThemeColorName = "eva.titleStart"
	ColorNameTitleEnd   fyne.ThemeColorName = "eva.titleEnd"
)

// Role selects the function-first semantic styling of panels, buttons, dialogs,
// tabs, segmented controls, and switches.
type Role int

const (
	RolePrimary     Role = iota // Amber — directly accomplishes the screen's primary function
	RoleSecondary               // Mint — indirectly assists the primary function
	RoleAlternative             // Blue — alternative route / longer path to the goal
	RoleAlert                   // Red — opposes/leaves primary function or warns against it
	RoleInformation             // Grey — inconsequential/stylistic choice or non-primary info
)

// FontSet holds optional font resources for a Theme.
// Any nil field falls back cleanly to Fyne's built-in default font.
type FontSet struct {
	Regular        fyne.Resource
	SemiBold       fyne.Resource // Mapped to TextStyle{Bold: true}
	Italic         fyne.Resource
	SemiBoldItalic fyne.Resource
	Monospace      fyne.Resource // Mapped to TextStyle{Monospace: true}
	BaseTextSize   float32       // Optional override for theme.SizeNameText (0 uses 13)
}

// Palette holds the color set for an EVA-UI visual preset.
type Palette struct {
	Background color.NRGBA
	Panel      color.NRGBA
	Surface2   color.NRGBA
	InputBg    color.NRGBA
	Foreground color.NRGBA
	Muted      color.NRGBA
	Border     color.NRGBA
	BorderSoft color.NRGBA
	Amber      color.NRGBA
	Mint       color.NRGBA
	Alert      color.NRGBA
	AlertLift  color.NRGBA
	Blue       color.NRGBA
	Info       color.NRGBA
	Disabled   color.NRGBA
	TitleStart color.NRGBA
	TitleEnd   color.NRGBA
}

// PaletteOriginal uses EVA-UI's 1995 NERV broadcast tokens (amber, cel-mint, vermilion).
var PaletteOriginal = Palette{
	Background: color.NRGBA{R: 0x06, G: 0x04, B: 0x05, A: 0xff}, // #060405 --eu-bg
	Panel:      color.NRGBA{R: 0x0b, G: 0x06, B: 0x07, A: 0xff}, // #0b0607 --eu-surface
	Surface2:   color.NRGBA{R: 0x12, G: 0x09, B: 0x0a, A: 0xff}, // #12090a --eu-surface-2
	InputBg:    color.NRGBA{R: 0x09, G: 0x05, B: 0x06, A: 0xff},
	Foreground: color.NRGBA{R: 0xf4, G: 0xe8, B: 0xdc, A: 0xff}, // #f4e8dc --eu-ink
	Muted:      color.NRGBA{R: 0xf4, G: 0xe8, B: 0xdc, A: 0x9e}, // rgba(244,232,220,0.62)
	Border:     color.NRGBA{R: 0xf0, G: 0x87, B: 0x24, A: 0x80}, // rgba(240,135,36,0.50)
	BorderSoft: color.NRGBA{R: 0xf0, G: 0x87, B: 0x24, A: 0x3d}, // rgba(240,135,36,0.24)
	Amber:      color.NRGBA{R: 0xf0, G: 0x87, B: 0x24, A: 0xff}, // #f08724 --eu-accent
	Mint:       color.NRGBA{R: 0x5e, G: 0xe3, B: 0x9b, A: 0xff}, // #5ee39b --eu-mint
	Alert:      color.NRGBA{R: 0xff, G: 0x45, B: 0x3a, A: 0xff}, // #ff453a --eu-alert (WCAG AA >= 4.5:1)
	AlertLift:  color.NRGBA{R: 0x4a, G: 0x07, B: 0x00, A: 0xff}, // #4a0700 --eu-alert-lift
	Blue:       color.NRGBA{R: 0x4c, G: 0x96, B: 0xff, A: 0xff}, // #4c96ff --eu-blue
	Info:       color.NRGBA{R: 0xb8, G: 0xb8, B: 0xc0, A: 0xff}, // #b8b8c0 --eu-info
	Disabled:   color.NRGBA{R: 0x56, G: 0x56, B: 0x5e, A: 0xff}, // #56565e --eu-disabled
	TitleStart: color.NRGBA{R: 0x33, G: 0x1a, B: 0x07, A: 0xff},
	TitleEnd:   color.NRGBA{R: 0x12, G: 0x09, B: 0x0a, A: 0xff},
}

// PaletteModern uses EVA-UI's zinc-dark Modern tokens (gold live data, red alarm, blue series).
var PaletteModern = Palette{
	Background: color.NRGBA{R: 0x09, G: 0x09, B: 0x0b, A: 0xff}, // #09090b --fx-ink
	Panel:      color.NRGBA{R: 0x18, G: 0x18, B: 0x1b, A: 0xff}, // #18181b --fx-card
	Surface2:   color.NRGBA{R: 0x20, G: 0x20, B: 0x24, A: 0xff},
	InputBg:    color.NRGBA{R: 0x11, G: 0x11, B: 0x14, A: 0xff},
	Foreground: color.NRGBA{R: 0xfa, G: 0xfa, B: 0xfa, A: 0xff}, // #fafafa --fx-white
	Muted:      color.NRGBA{R: 0x9f, G: 0x9f, B: 0xa9, A: 0xff}, // #9f9fa9 --fx-grey
	Border:     color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0x2e},
	BorderSoft: color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0x1a}, // rgba(255,255,255,0.10)
	Amber:      color.NRGBA{R: 0xd5, G: 0xb4, B: 0x65, A: 0xff}, // #d5b465 --fx-yellow
	Mint:       color.NRGBA{R: 0x5e, G: 0xe3, B: 0x9b, A: 0xff}, // #5ee39b nominal
	Alert:      color.NRGBA{R: 0xff, G: 0x6b, B: 0x57, A: 0xff}, // #ff6b57 --fx-red (WCAG AA >= 4.5:1)
	AlertLift:  color.NRGBA{R: 0x3b, G: 0x11, B: 0x0c, A: 0xff},
	Blue:       color.NRGBA{R: 0x82, G: 0x99, B: 0xff, A: 0xff}, // #8299ff --fx-blue (WCAG AA >= 4.5:1)
	Info:       color.NRGBA{R: 0xa8, G: 0xa8, B: 0xb3, A: 0xff}, // #a8a8b3
	Disabled:   color.NRGBA{R: 0x52, G: 0x52, B: 0x5b, A: 0xff}, // #52525b
	TitleStart: color.NRGBA{R: 0x25, G: 0x25, B: 0x2a, A: 0xff},
	TitleEnd:   color.NRGBA{R: 0x18, G: 0x18, B: 0x1b, A: 0xff},
}

// PaletteMono removes chroma completely (zero-hue greys; alarms read as bright white).
var PaletteMono = Palette{
	Background: color.NRGBA{R: 0x09, G: 0x09, B: 0x0b, A: 0xff},
	Panel:      color.NRGBA{R: 0x14, G: 0x14, B: 0x16, A: 0xff},
	Surface2:   color.NRGBA{R: 0x1d, G: 0x1d, B: 0x20, A: 0xff},
	InputBg:    color.NRGBA{R: 0x0e, G: 0x0e, B: 0x10, A: 0xff},
	Foreground: color.NRGBA{R: 0xfa, G: 0xfa, B: 0xfa, A: 0xff},
	Muted:      color.NRGBA{R: 0x8a, G: 0x8a, B: 0x93, A: 0xff},
	Border:     color.NRGBA{R: 0xd4, G: 0xd4, B: 0xd8, A: 0x66},
	BorderSoft: color.NRGBA{R: 0xd4, G: 0xd4, B: 0xd8, A: 0x2b},
	Amber:      color.NRGBA{R: 0xfa, G: 0xfa, B: 0xfa, A: 0xff},
	Mint:       color.NRGBA{R: 0xc8, G: 0xc8, B: 0xcf, A: 0xff},
	Alert:      color.NRGBA{R: 0xfa, G: 0xfa, B: 0xfa, A: 0xff},
	AlertLift:  color.NRGBA{R: 0x27, G: 0x27, B: 0x2a, A: 0xff},
	Blue:       color.NRGBA{R: 0x9a, G: 0x9a, B: 0xa4, A: 0xff},
	Info:       color.NRGBA{R: 0xa1, G: 0xa1, B: 0xaa, A: 0xff},
	Disabled:   color.NRGBA{R: 0x4a, G: 0x4a, B: 0x52, A: 0xff},
	TitleStart: color.NRGBA{R: 0x26, G: 0x26, B: 0x29, A: 0xff},
	TitleEnd:   color.NRGBA{R: 0x14, G: 0x14, B: 0x16, A: 0xff},
}

// Theme implements fyne.Theme with sharp geometry, thin borders, and EVA color tokens.
type Theme struct {
	palette Palette
	fonts   FontSet
}

// NewTheme returns a Theme configured with the given palette and Fyne's default fonts.
func NewTheme(p Palette) *Theme {
	return &Theme{palette: p}
}

// WithFonts returns a copy of the theme configured with the given FontSet.
func (t *Theme) WithFonts(f FontSet) *Theme {
	cp := *t
	cp.fonts = f
	return &cp
}

// Color resolves an EVA semantic color token against th (or the active app theme if th is nil),
// falling back to PaletteOriginal when a non-EVA theme is installed.
func Color(th fyne.Theme, name fyne.ThemeColorName) color.Color {
	if th == nil {
		if a := fyne.CurrentApp(); a != nil {
			th = a.Settings().Theme()
		}
	}
	fallback := PaletteOriginal.Foreground
	switch name {
	case ColorNameBorder:
		fallback = PaletteOriginal.Border
	case ColorNameBorderSoft:
		fallback = PaletteOriginal.BorderSoft
	case ColorNamePanel:
		fallback = PaletteOriginal.Panel
	case ColorNameSurface2:
		fallback = PaletteOriginal.Surface2
	case ColorNameAmber:
		fallback = PaletteOriginal.Amber
	case ColorNameMint:
		fallback = PaletteOriginal.Mint
	case ColorNameAlert:
		fallback = PaletteOriginal.Alert
	case ColorNameAlertLift:
		fallback = PaletteOriginal.AlertLift
	case ColorNameBlue:
		fallback = PaletteOriginal.Blue
	case ColorNameInfo:
		fallback = PaletteOriginal.Info
	case ColorNameDisabled:
		fallback = PaletteOriginal.Disabled
	case ColorNameMuted:
		fallback = PaletteOriginal.Muted
	case ColorNameTitleStart:
		fallback = PaletteOriginal.TitleStart
	case ColorNameTitleEnd:
		fallback = PaletteOriginal.TitleEnd
	}
	return resolveColor(th, name, fallback)
}

func (t *Theme) Color(name fyne.ThemeColorName, _ fyne.ThemeVariant) color.Color {
	switch name {
	// Custom EVA tokens
	case ColorNameBorder:
		return t.palette.Border
	case ColorNameBorderSoft:
		return t.palette.BorderSoft
	case ColorNamePanel:
		return t.palette.Panel
	case ColorNameSurface2:
		return t.palette.Surface2
	case ColorNameAmber:
		return t.palette.Amber
	case ColorNameMint:
		return t.palette.Mint
	case ColorNameAlert:
		return t.palette.Alert
	case ColorNameAlertLift:
		return t.palette.AlertLift
	case ColorNameBlue:
		return t.palette.Blue
	case ColorNameInfo:
		return t.palette.Info
	case ColorNameDisabled:
		return t.palette.Disabled
	case ColorNameMuted:
		return t.palette.Muted
	case ColorNameTitleStart:
		return t.palette.TitleStart
	case ColorNameTitleEnd:
		return t.palette.TitleEnd

	// Standard Fyne widget colors
	case theme.ColorNameBackground:
		return t.palette.Background
	case theme.ColorNameOverlayBackground:
		return t.palette.Panel
	case theme.ColorNameInputBackground:
		return t.palette.InputBg
	case theme.ColorNameInputBorder:
		return t.palette.Border
	case theme.ColorNameButton:
		return t.palette.Panel
	case theme.ColorNameDisabledButton:
		return t.palette.InputBg
	case theme.ColorNameForeground:
		return t.palette.Foreground
	case theme.ColorNameForegroundOnPrimary:
		return t.palette.Background
	case theme.ColorNamePlaceHolder:
		return t.palette.Muted
	case theme.ColorNameDisabled:
		return t.palette.Disabled
	case theme.ColorNamePrimary, theme.ColorNameFocus:
		return t.palette.Amber
	case theme.ColorNameSuccess:
		return t.palette.Mint
	case theme.ColorNameError:
		return t.palette.Alert
	case theme.ColorNameHover:
		return withAlpha(t.palette.Amber, 0x28)
	case theme.ColorNamePressed:
		return withAlpha(t.palette.Amber, 0x48)
	case theme.ColorNameSelection:
		return withAlpha(t.palette.Amber, 0x40)
	case theme.ColorNameSeparator:
		return t.palette.BorderSoft
	case theme.ColorNameShadow:
		return color.Transparent
	default:
		return theme.DefaultTheme().Color(name, theme.VariantDark)
	}
}

func (t *Theme) Font(style fyne.TextStyle) fyne.Resource {
	if style.Symbol {
		return theme.DefaultTheme().Font(style)
	}
	if style.Monospace {
		if t.fonts.Monospace != nil {
			return t.fonts.Monospace
		}
		return theme.DefaultTheme().Font(style)
	}
	switch {
	case style.Bold && style.Italic && t.fonts.SemiBoldItalic != nil:
		return t.fonts.SemiBoldItalic
	case style.Bold && t.fonts.SemiBold != nil:
		return t.fonts.SemiBold
	case style.Italic && t.fonts.Italic != nil:
		return t.fonts.Italic
	case t.fonts.Regular != nil:
		return t.fonts.Regular
	default:
		return theme.DefaultTheme().Font(style)
	}
}

func (t *Theme) Icon(name fyne.ThemeIconName) fyne.Resource {
	return theme.DefaultTheme().Icon(name)
}

func (t *Theme) WithBaseTextSize(size float32) *Theme {
	cp := *t
	cp.fonts.BaseTextSize = size
	return &cp
}

func (t *Theme) Size(name fyne.ThemeSizeName) float32 {
	scale := float32(1)
	if t.fonts.BaseTextSize > 0 {
		scale = t.fonts.BaseTextSize / 14
	}

	switch name {
	case theme.SizeNameInputRadius, theme.SizeNameSelectionRadius:
		return 0
	case theme.SizeNameInputBorder, theme.SizeNameSeparatorThickness:
		return 1
	case theme.SizeNamePadding:
		return 6
	case theme.SizeNameInnerPadding:
		return 8
	case theme.SizeNameText:
		if t.fonts.BaseTextSize > 0 {
			return t.fonts.BaseTextSize
		}
		return 14
	case theme.SizeNameCaptionText:
		return 11 * scale
	case theme.SizeNameSubHeadingText:
		return 18 * scale
	case theme.SizeNameHeadingText:
		return 24 * scale
	default:
		return theme.DefaultTheme().Size(name)
	}
}

func resolveColor(th fyne.Theme, name fyne.ThemeColorName, fallback color.NRGBA) color.Color {
	if th != nil {
		if c := th.Color(name, theme.VariantDark); c != nil {
			if _, _, _, a := c.RGBA(); a > 0 {
				return c
			}
		}
	}
	return fallback
}

func withAlpha(c color.Color, a uint8) color.NRGBA {
	n := color.NRGBAModel.Convert(c).(color.NRGBA)
	n.A = a
	return n
}

// RoleColor resolves the canonical accent color for a semantic Role under th.
func RoleColor(th fyne.Theme, role Role) color.Color {
	if th == nil {
		if a := fyne.CurrentApp(); a != nil {
			th = a.Settings().Theme()
		}
	}
	return roleColor(th, role)
}

func roleColor(th fyne.Theme, role Role) color.Color {
	switch role {
	case RoleSecondary:
		return resolveColor(th, ColorNameMint, PaletteOriginal.Mint)
	case RoleAlternative:
		return resolveColor(th, ColorNameBlue, PaletteOriginal.Blue)
	case RoleAlert:
		return resolveColor(th, ColorNameAlert, PaletteOriginal.Alert)
	case RoleInformation:
		return resolveColor(th, ColorNameInfo, PaletteOriginal.Info)
	default: // RolePrimary
		return resolveColor(th, ColorNameAmber, PaletteOriginal.Amber)
	}
}
