<p align="center">
  <img src="demo/Icon.png" alt="fyne-evaui" width="96" />
</p>

<h1 align="center">fyne-evaui</h1>

<p align="center">
  A brutalist, function-first UI toolkit and theme for <a href="https://fyne.io/">Fyne</a>.<br/>
  <a href="https://datf.github.io/fyne-evaui/"><strong>Live WASM Demo</strong></a> · <a href="DESIGN.md"><strong>Design System Specification</strong></a>
</p>

---

If you are here, you probably already know the 1995 TV show *Neon Genesis Evangelion*.
Based on a post-apocalyptic Tokyo, it frames the crew of the NERV command and control center.
However, the UI is purely fictional and its main purpose is to transmit what is happening in the surroundings. Hence the interface makes mostly stylistic choices to generate emotion in the viewer.

This UI work looks to turn that idea into something more practical.
The design takes inspiration from the show and tries to turn it into rules.
The main purpose is to be brutal about the intention of the UI.

- **PRIMARY** (`RolePrimary` — Amber) components are meant to bring the user the information they need and take the action that serves the primary intention of the screen.
- **SECONDARY** (`RoleSecondary` — Mint) components help you in your intention while remaining optional.
- **ALTERNATIVE** (`RoleAlternative` — Blue) components are there to give users another choice or a longer path to the same goal.
- **ALERT** (`RoleAlert` — Red) is for anything that is blocking or preventing the user from accomplishing the primary mission of the screen—or taking them away from it.
- **INFORMATION** (`RoleInformation` — Grey) is for things that are distracting: they do not serve the primary purpose, and they do not prevent the user from getting to their goal other than merely distracting them.

The same honesty applies to space and emphasis. Every screen uses all available space at all times—no floating centered cards surrounded by wasted margins, no rounded softness, no drop shadows. Every action role supports both a **tinted** button (`NewButton`, colored text on black with subtle alpha) for supporting or partial steps and a **solid** button (`NewSolidButton`, black text on solid accent fill) for the decisive action of that moment. For the complete set of rules, see [DESIGN.md](DESIGN.md).

---

## Color Schemes

Every screenshot below is generated directly by `go test ./...` using the bundled Barlow Condensed font (`fonts/barlow`) and verified for pixel regressions and **WCAG 2.1 Level AA (`>= 4.5:1`)** contrast across all interactive states.

### Original (`PaletteOriginal` — 1995 NERV)
High-contrast amber, mint, blue, and alert red over deep near-black surfaces.

![Original Palette](screenshots/gallery_original.png)

### Modern (`PaletteModern` — Zinc Dark)
Muted zinc surfaces with gold live accents, mint helpers, cobalt alternatives, and vermilion alerts.

![Modern Palette](screenshots/gallery_modern.png)

### Mono (`PaletteMono` — Zero-Chroma)
Pure luminance hierarchy with zero hue, preserving role separation without color.

![Mono Palette](screenshots/gallery_mono.png)

---

## Components

### Inputs, Selects, Checkboxes, Radios & Switches
Native Fyne entries themed seamlessly alongside sharp-bordered selects, stage checkboxes, radio groups, and role-colored binary switches. Disabled items recede to darker gray while preserving bold labels and ignoring hover.

![Inputs and Toggles](screenshots/components_inputs_toggles.png)

### Segmented Meters & Alert Banners
Continuous or segmented meters with threshold color shifts and interval ticks, paired with thick-bordered alert banners across all five roles—including a 16px diagonal hazard rail on `AlertDanger`.

![Meters and Alerts](screenshots/components_meters_alerts.png)

### Voice Monolith Cards & Chamfered Badges
Reactive-monogram monolith tiles for voice-only participants and status boards, plus 45° chamfered badges whose flush left images clip cleanly along any cut corner.

![Cards and Badges](screenshots/components_cards_badges.png)

### Role-Styled Modal Dialogs
Frameless in-body modal dialogs with role-colored borders and bold titles—for example, a Blue settings dialog pairing `CANCEL` (Red on black), `APPLY` (Amber on black, commits without closing), and `SAVE` (Black on solid Amber, commits and exits).

![Modal Dialog](screenshots/components_dialog.png)

---

## Usage

```bash
go get github.com/datf/fyne-evaui
```

```go
package main

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	evaui "github.com/datf/fyne-evaui"
	"github.com/datf/fyne-evaui/fonts/barlow"
)

func main() {
	a := app.New()
	a.Settings().SetTheme(evaui.NewTheme(evaui.PaletteOriginal).WithFonts(barlow.FontSet()))

	w := a.NewWindow("EVA-UI")
	w.Resize(fyne.NewSize(800, 500))

	primary := evaui.NewPanel("PRIMARY // COMMUNICATION", evaui.RolePrimary, container.NewHBox(
		evaui.NewSolidButton("CREATE ROOM", evaui.RolePrimary, func() {}),
		evaui.NewButton("APPLY", evaui.RolePrimary, func() {}),
	))

	secondary := evaui.NewPanel("SECONDARY // AUDIO", evaui.RoleSecondary, container.NewHBox(
		evaui.NewSolidButton("ENABLE MIC", evaui.RoleSecondary, func() {}),
		evaui.NewButton("SIGNALING SETTINGS", evaui.RoleSecondary, func() {}),
	))

	controls := evaui.NewPanel("DISPLAY PREFERENCES", evaui.RoleInformation,
		evaui.NewSegmentedControl([]string{"ORIGINAL", "MODERN", "MONO"}, evaui.RoleInformation, func(string) {}),
	)

	// Brutalist full-viewport layout: mount directly with no outer dead margins.
	w.SetContent(container.NewBorder(
		controls,
		evaui.NewPanel("", evaui.RoleInformation, widget.NewLabel("STATUS // READY")),
		nil, nil,
		container.NewGridWithColumns(2, primary, secondary),
	))
	w.ShowAndRun()
}
```

### Run the Demo Locally

```bash
go run ./demo
```

---

## Testing, Visual Baselines & Accessibility

Run the full unit, visual regression, and WCAG 2.1 AA contrast suite:

```bash
go test -v ./...
```

What is checked automatically on every run (and before every GitHub Pages deployment):
- **WCAG 2.1 Level AA Contrast ([contrast_test.go](contrast_test.go))** — Verifies `>= 4.5:1` contrast across `Original`, `Modern`, and `Mono` for every button role & state (solid/tinted × resting/hover/pressed/focused), every panel title across its header gradient (`StartColor`, midpoint, `EndColor`), dialogs, tabs, segmented controls, alerts, and badges.
- **Visual Regression & README Assets ([gallery_test.go](gallery_test.go))** — Renders deterministic 2× software screenshots against `screenshots/*.png`. Whenever you intentionally change widget visuals, regenerate the baselines and README screenshots in one step:

```bash
UPDATE_SCREENSHOTS=1 go test ./...
```

---

## License

- Library & demo: [BSD 3-Clause License](LICENSE)
- Bundled font (`fonts/barlow`): Barlow Condensed under the [SIL Open Font License 1.1](fonts/barlow/OFL.txt)
