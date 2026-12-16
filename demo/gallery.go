package main

import (
	"fmt"
	"image"
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	evaui "github.com/datf/fyne-evaui"
	"github.com/datf/fyne-evaui/fonts/barlow"
)

func main1() {
	a := app.New()
	a.Settings().SetTheme(evaui.NewTheme(evaui.PaletteOriginal))

	w := a.NewWindow("EVA-UI // Gallery")
	w.Resize(fyne.NewSize(720, 420))

	status := widget.NewLabel("STATUS // READY")
	logAction := func(msg string) {
		status.SetText(fmt.Sprintf("STATUS // %s", msg))
	}

	// 1. Live palette switcher
	paletteRow := container.NewHBox(
		evaui.NewButton("ORIGINAL", evaui.RolePrimary, func() {
			a.Settings().SetTheme(evaui.NewTheme(evaui.PaletteOriginal))
			logAction("PALETTE -> ORIGINAL")
		}),
		evaui.NewButton("MONO", evaui.RoleDefault, func() {
			a.Settings().SetTheme(evaui.NewTheme(evaui.PaletteMono))
			logAction("PALETTE -> MONO")
		}),
	)

	// 2. Role-colored buttons (hover, press inversion, disabled)
	disabledBtn := evaui.NewButton("LOCKED", evaui.RoleDefault, nil)
	disabledBtn.Disable()

	buttonsRow := container.NewHBox(
		evaui.NewButton("DEFAULT", evaui.RoleDefault, func() { logAction("DEFAULT") }),
		evaui.NewButton("DIRECTIVE", evaui.RolePrimary, func() { logAction("DIRECTIVE") }),
		evaui.NewButton("APPROVE", evaui.RoleConfirm, func() { logAction("APPROVED") }),
		evaui.NewButton("ABORT", evaui.RoleAlert, func() { logAction("ABORTED") }),
		evaui.NewButton("GHOST", evaui.RoleGhost, func() { logAction("GHOST") }),
		disabledBtn,
	)

	// 3. Native Fyne Entry styled by evaui.Theme
	entry := widget.NewEntry()
	entry.SetPlaceHolder("DIRECTIVE ACCESS CODE")
	entry.SetText("PATTERN BLUE // 380M")
	entry.OnSubmitted = func(s string) {
		logAction("SUBMITTED: " + s)
	}

	inputRow := container.NewBorder(
		nil, nil, nil,
		evaui.NewButton("CLR", evaui.RoleGhost, func() {
			entry.SetText("")
			logAction("INPUT CLEARED")
		}),
		entry,
	)

	// 4. Select dropdown
	unitSelect := evaui.NewSelect(
		[]string{
			"UNIT KESTREL-04 · ACTIVE",
			"UNIT EVA-01 · STANDBY",
			"UNIT EVA-02 · DEPLOYED",
			"UNIT EVA-00 · OFFLINE",
		},
		func(val string) {
			logAction("SELECTED: " + val)
		},
	)
	unitSelect.SetSelected("UNIT KESTREL-04 · ACTIVE")

	// 5. Segmented & threshold meters
	cpuMeter := evaui.NewMeter(40)
	cpuMeter.Label = "KESTREL-04 // CPU LOAD"
	cpuMeter.ShowValue = true
	cpuMeter.Segments = 10
	cpuMeter.Ticks = 10
	cpuMeter.Thickness = evaui.MeterLarge
	cpuMeter.Box = true
	cpuMeter.SetThresholds(50, 80, 20) // <50% mint, 50-80% amber, >80% alert red

	quadMeter := evaui.NewMeter(50)
	quadMeter.Label = "4-STAGE SYNC CELL"
	quadMeter.ShowValue = true
	quadMeter.Segments = 4

	dualMeter := evaui.NewMeter(50)
	dualMeter.Label = "DUAL POWER BANK"
	dualMeter.ShowValue = true
	dualMeter.Segments = 2

	bareMeter := evaui.NewMeter(64)
	bareMeter.Thickness = evaui.MeterSmall
	bareMeter.Tone = evaui.MeterToneMint

	setAllMeters := func(v float64) {
		v = max(0, min(100, v))
		cpuMeter.SetValue(v)
		quadMeter.SetValue(v)
		dualMeter.SetValue(v)
		bareMeter.SetValue(v)
		logAction(fmt.Sprintf("METER VALUE -> %.0f%%", v))
	}

	meterControls := container.NewHBox(
		evaui.NewButton("0%", evaui.RoleGhost, func() { setAllMeters(0) }),
		evaui.NewButton("-10%", evaui.RoleDefault, func() { setAllMeters(cpuMeter.Value - 10) }),
		evaui.NewButton("+10%", evaui.RolePrimary, func() { setAllMeters(cpuMeter.Value + 10) }),
		evaui.NewButton("100%", evaui.RoleAlert, func() { setAllMeters(100) }),
	)

	metersBox := container.NewVBox(
		cpuMeter,
		quadMeter,
		dualMeter,
		bareMeter,
		meterControls,
	)


	body := container.NewVBox(
		evaui.NewPanel("00 // PALETTE", paletteRow),
		evaui.NewPanel("01 // BUTTON ROLES", buttonsRow),
		evaui.NewPanel("02 // NATIVE INPUT + EVA FRAME", inputRow),
		evaui.NewPanel("03 // SELECT DROPDOWN", unitSelect),
		evaui.NewPanel("04 // Meters", metersBox),
		evaui.NewPanel("", status),
	)

	w.SetContent(container.NewPadded(body))
	w.ShowAndRun()
}

func main() {
	a := app.New()
	fonts := barlow.FontSet()
	applyPalette := func(p evaui.Palette) {
		a.Settings().SetTheme(evaui.NewTheme(p).WithFonts(fonts))
	}
	applyPalette(evaui.PaletteOriginal)


	w := a.NewWindow("EVA-UI // Gallery")
	w.Resize(fyne.NewSize(860, 520))

	status := widget.NewLabel("STATUS // READY")
	logAction := func(msg string) {
		status.SetText(fmt.Sprintf("STATUS // %s", msg))
	}

	// --- Tab 1: Buttons ---
	disabledBtn := evaui.NewButton("LOCKED", evaui.RoleDefault, nil)
	disabledBtn.Disable()

	buttonsRow := container.NewHBox(
		evaui.NewButton("DEFAULT", evaui.RoleDefault, func() { logAction("DEFAULT") }),
		evaui.NewButton("DIRECTIVE", evaui.RolePrimary, func() { logAction("DIRECTIVE") }),
		evaui.NewButton("APPROVE", evaui.RoleConfirm, func() { logAction("APPROVED") }),
		evaui.NewButton("ABORT", evaui.RoleAlert, func() { logAction("ABORTED") }),
		evaui.NewButton("GHOST", evaui.RoleGhost, func() { logAction("GHOST") }),
		disabledBtn,
	)
	alertCond := evaui.NewSegmentedControlWithOptions(
		[]evaui.SegmentOption{
			{Label: "STANDBY", Tone: evaui.SegmentToneMint},
			{Label: "PATTERN BLUE", Tone: evaui.SegmentToneDefault},
			{Label: "CRITICAL", Tone: evaui.SegmentToneAlert},
			{Label: "BERSERK 400%", Tone: evaui.SegmentToneAlert},
		},
		func(val string) {
			logAction("ALERT CONDITION -> " + val)
		},
	)
	alertCond.SetSelected("PATTERN BLUE")

	triadOrder := evaui.NewSegmentedControlWithOptions(
		[]evaui.SegmentOption{
			{Label: "LOCK", Tone: evaui.SegmentToneDefault},
			{Label: "RELEASE", Tone: evaui.SegmentToneMint},
			{Label: "PURGE", Tone: evaui.SegmentToneAlert},
			{Label: "OVERRIDE", Disabled: true},
		},
		func(val string) {
			logAction("TRIAD ORDER -> " + val)
		},
	)
	triadOrder.EqualWidth = true
	triadOrder.SetSelected("LOCK")

	buttonsTab := container.NewVBox(
		evaui.NewPanel("10 // BUTTON ROLES", buttonsRow),
		evaui.NewPanel("27 // SEGMENTED CONTROL", container.NewVBox(
			widget.NewLabel("ALERT CONDITION"),
			alertCond,
			widget.NewLabel("TRIAD CONSENSUS ORDER (EQUAL WIDTH)"),
			triadOrder,
		)),
	)


	// --- Tab 2: Inputs & Select ---
	entry := widget.NewEntry()
	entry.SetPlaceHolder("DIRECTIVE ACCESS CODE")
	entry.SetText("PATTERN BLUE // 380M")
	entry.OnSubmitted = func(s string) {
		logAction("SUBMITTED: " + s)
	}

	inputRow := container.NewBorder(
		nil, nil, nil,
		evaui.NewButton("CLR", evaui.RoleGhost, func() {
			entry.SetText("")
			logAction("INPUT CLEARED")
		}),
		entry,
	)

	unitSelect := evaui.NewSelect(
		[]string{
			"UNIT KESTREL-04 · ACTIVE",
			"UNIT EVA-01 · STANDBY",
			"UNIT EVA-02 · DEPLOYED",
			"UNIT EVA-00 · OFFLINE",
		},
		func(val string) {
			logAction("SELECTED: " + val)
		},
	)
	unitSelect.SetSelected("UNIT KESTREL-04 · ACTIVE")

	inputsTab := container.NewVBox(
		evaui.NewPanel("NATIVE ENTRY + EVA FRAME", inputRow),
		evaui.NewPanel("SELECT DROPDOWN", unitSelect),
	)

	// --- Tab 3: Meters ---
	cpuMeter := evaui.NewMeter(40)
	cpuMeter.Label = "KESTREL-04 // CPU LOAD"
	cpuMeter.ShowValue = true
	cpuMeter.Segments = 10
	cpuMeter.Ticks = 10
	cpuMeter.Thickness = evaui.MeterLarge
	cpuMeter.Box = true
	cpuMeter.SetThresholds(50, 80, 20)

	quadMeter := evaui.NewMeter(50)
	quadMeter.Label = "4-STAGE SYNC CELL"
	quadMeter.ShowValue = true
	quadMeter.Segments = 4

	dualMeter := evaui.NewMeter(50)
	dualMeter.Label = "DUAL POWER BANK"
	dualMeter.ShowValue = true
	dualMeter.Segments = 2

	bareMeter := evaui.NewMeter(64)
	bareMeter.Thickness = evaui.MeterSmall
	bareMeter.Tone = evaui.MeterToneMint

	setAllMeters := func(v float64) {
		v = max(0, min(100, v))
		cpuMeter.SetValue(v)
		quadMeter.SetValue(v)
		dualMeter.SetValue(v)
		bareMeter.SetValue(v)
		logAction(fmt.Sprintf("METER VALUE -> %.0f%%", v))
	}

	meterControls := container.NewHBox(
		evaui.NewButton("0%", evaui.RoleGhost, func() { setAllMeters(0) }),
		evaui.NewButton("-10%", evaui.RoleDefault, func() { setAllMeters(cpuMeter.Value - 10) }),
		evaui.NewButton("+10%", evaui.RolePrimary, func() { setAllMeters(cpuMeter.Value + 10) }),
		evaui.NewButton("100%", evaui.RoleAlert, func() { setAllMeters(100) }),
	)

	metersTab := container.NewVScroll(container.NewVBox(
		cpuMeter,
		quadMeter,
		dualMeter,
		bareMeter,
		meterControls,
	))

	// --- Tab 4: Horizontal Tabs Demo ---
	horizTabs := evaui.NewTabs(
		evaui.NewTabItem("01 ANATOMY", widget.NewLabel("UNIT KESTREL-04 // Port shoulder pylon integrity 34%.\nSternal bio-core temperature 139.6°C.")),
		evaui.NewTabItem("02 HARMONICS", widget.NewLabel("A10 NERVE SYNC // Phase variance within 0.04% tolerance.\nHarmonics locked to primary carrier.")),
		evaui.NewTabItem("03 CORE HEX", widget.NewLabel("HEX FIELD // Containment lattice nominal across 64 cells.")),
	)
	horizTabs.SetTabLocation(evaui.TabLocationTop)
	horizTabs.OnSelected = func(it *evaui.TabItem) {
		logAction("INNER TAB -> " + it.Text)
	}

	// --- Tab 5: Context Menu ---
	peerMuted := false
	buildDemoMenu := func() *fyne.Menu {
		// 3rd-level submenu
		protoMenu := fyne.NewMenu("TRANSPORT",
			fyne.NewMenuItem("DIRECT WEBRTC", func() { logAction("ROUTE -> WEBRTC") }),
			fyne.NewMenuItem("WS RELAY FALLBACK", func() { logAction("ROUTE -> RELAY") }),
		)

		// 2nd-level submenu with nested 3rd level
		peerMenu := fyne.NewMenu("PEER OPTIONS",
			fyne.NewMenuItem("INSPECT TELEMETRY", func() { logAction("INSPECT TELEMETRY") }),
			func() *fyne.MenuItem {
				it := fyne.NewMenuItem("ROUTING", nil)
				it.ChildMenu = protoMenu
				return it
			}(),
			fyne.NewMenuItemSeparator(),
			fyne.NewMenuItem("KICK PEER", func() { logAction("KICKED PEER") }),
		)

		// Long scrollable submenu (20 items)
		channels := make([]*fyne.MenuItem, 0, 20)
		for i := 1; i <= 20; i++ {
			ch := fmt.Sprintf("CHANNEL %02d // SEC-%d", i, i*100)
			channels = append(channels, fyne.NewMenuItem(ch, func() {
				logAction("SWITCH -> " + ch)
			}))
		}
		longMenu := fyne.NewMenu("AUDIO CHANNELS", channels...)

		muteItem := fyne.NewMenuItem("MUTE PEER AUDIO", func() {
			peerMuted = !peerMuted
			logAction(fmt.Sprintf("PEER MUTED -> %v", peerMuted))
		})
		muteItem.Checked = peerMuted

		disabledItem := fyne.NewMenuItem("ADMIN OVERRIDE (LOCKED)", nil)
		disabledItem.Disabled = true

		peerSub := fyne.NewMenuItem("PEER ACTIONS", nil)
		peerSub.ChildMenu = peerMenu

		chanSub := fyne.NewMenuItem("ASSIGN CHANNEL (20)", nil)
		chanSub.ChildMenu = longMenu

		return fyne.NewMenu("NODE // KESTREL-04",
			fyne.NewMenuItem("PING NODE", func() { logAction("PING SENT") }),
			muteItem,
			disabledItem,
			fyne.NewMenuItemSeparator(),
			peerSub,
			chanSub,
			fyne.NewMenuItemSeparator(),
			fyne.NewMenuItem("DISCONNECT", func() { logAction("DISCONNECTED") }),
		)
	}

	var openMenuBtn *evaui.Button
	openMenuBtn = evaui.NewButton("OPEN CONTEXT MENU", evaui.RolePrimary, func() {
		pos := a.Driver().AbsolutePositionForObject(openMenuBtn)
		evaui.ShowContextMenu(buildDemoMenu(), w.Canvas(), fyne.NewPos(pos.X, pos.Y+openMenuBtn.Size().Height+2))
	})

	rightClickZone := evaui.NewContextMenuArea(
		evaui.NewPanel(
			"RIGHT-CLICK ZONE",
			widget.NewLabel("Right-click anywhere inside this panel (even near the right/bottom window edges)\nto test multi-level hover submenus, separators, scrolling, and arrow-key navigation."),
		),
		buildDemoMenu,
	)

	contextMenuTab := container.NewBorder(
		container.NewHBox(openMenuBtn),
		nil, nil, nil,
		rightClickZone,
	)

	// --- Tab 6: Dialogs ---
	activeDesignation := "KESTREL-04"
	designationLabel := widget.NewLabel("ACTIVE DESIGNATION: " + activeDesignation)

	openConfigDialog := func() {
		nameEntry := widget.NewEntry()
		nameEntry.SetText(activeDesignation)
		nameEntry.SetPlaceHolder("UNIT DESIGNATION")

		modeSelect := evaui.NewSelect(
			[]string{
				"LCL SYNC // STANDARD",
				"DUMMY PLUG // OVERRIDE",
				"BEAST MODE // UNRESTRICTED",
			},
			nil,
		)
		modeSelect.SetSelected("LCL SYNC // STANDARD")

		syncMeter := evaui.NewMeter(76)
		syncMeter.Label = "A10 NEURAL LINK"
		syncMeter.ShowValue = true
		syncMeter.Segments = 8
		syncMeter.SetThresholds(40, 85, 70)

		formBody := container.NewVBox(
			widget.NewLabel("DESIGNATION CODE"),
			nameEntry,
			widget.NewLabel("OPERATION PROFILE"),
			modeSelect,
			syncMeter,
		)

		var dlg *evaui.Dialog
		dlg = evaui.NewDialog(
			"PLUG CONFIGURATION",
			formBody,
			evaui.NewButton("CANCEL", evaui.RoleGhost, func() {
				dlg.Hide()
				logAction("DIALOG CANCELLED")
			}),
			evaui.NewButton("APPLY DIRECTIVE", evaui.RolePrimary, func() {
				if nameEntry.Text != "" {
					activeDesignation = nameEntry.Text
					designationLabel.SetText("ACTIVE DESIGNATION: " + activeDesignation)
				}
				dlg.Hide()
				logAction("SAVED: " + activeDesignation + " (" + modeSelect.Selected + ")")
			}),
		)
		dlg.Eyebrow = "SETTING WINDOW // 16"
		dlg.Subtitle = "Configure entry plug designation and synchronization profile before launch."
		dlg.MinWidth = 460
		dlg.Show(w.Canvas())
	}

	openAlertDialog := func() {
		dlg := evaui.NewConfirmDialog(
			"TERMINATE UMBILICAL LINK",
			"Severing external power switches UNIT KESTREL-04 to internal battery reserves (04:59 remaining). Confirm immediate disconnect?",
			"SEVER POWER",
			"STAND DOWN",
			evaui.RoleAlert,
			func(confirmed bool) {
				if confirmed {
					logAction("ALERT CONFIRMED // INTERNAL POWER")
				} else {
					logAction("ALERT ABORTED")
				}
			},
		)
		dlg.Eyebrow = "EMERGENCY CONFIRMATION // 03"
		dlg.Show(w.Canvas())
	}

	dialogTab := container.NewVBox(
		evaui.NewPanel("MODAL DIALOGS (BIG TITLE, NO HEADER BAR)", container.NewVBox(
			designationLabel,
			container.NewHBox(
				evaui.NewButton("OPEN PLUG CONFIG", evaui.RolePrimary, openConfigDialog),
				evaui.NewButton("OPEN ALERT DIALOG", evaui.RoleAlert, openAlertDialog),
			),
		)),
	)

	// --- Tab 7: Checkboxes & Switches ---
	stageCount := widget.NewLabel("VERIFIED STAGES: 2 / 4")
	var stageChecks []*evaui.Checkbox
	updateStages := func() {
		n := 0
		for _, cb := range stageChecks {
			if cb.Checked {
				n++
			}
		}
		stageCount.SetText(fmt.Sprintf("VERIFIED STAGES: %d / %d", n, len(stageChecks)))
	}

	makeCheck := func(label, sub string, initial bool) *evaui.Checkbox {
		cb := evaui.NewCheckbox(label, func(v bool) {
			updateStages()
			logAction(fmt.Sprintf("CHECK %s -> %v", label, v))
		})
		cb.SubLabel = sub
		cb.Checked = initial
		stageChecks = append(stageChecks, cb)
		return cb
	}

	cb1 := makeCheck("LCL Pressurization (99.998%)", "STAGE 01", true)
	cb2 := makeCheck("A10 Nerve Synapse Bridge", "STAGE 02", true)
	cb3 := makeCheck("External Umbilical Cable Lock", "STAGE 03", false)
	cb4 := makeCheck("Release Shoulder Restraint Bolts", "STAGE 04", false)
	cbLocked := evaui.NewCheckbox("Maggi Override Lock (Disabled)", nil)
	cbLocked.Checked = true
	cbLocked.Disable()

	swDummy := evaui.NewSwitch("DUMMY PLUG OVERRIDE", func(v bool) {
		logAction(fmt.Sprintf("DUMMY PLUG -> %v", v))
	})
	swDummy.SubLabel = "BYPASS PILOT NEURAL FEEDBACK"
	swDummy.Tone = evaui.SwitchToneAlert

	swPylon := evaui.NewSwitch("RESTRAINT PYLON LOCKS", func(v bool) {
		logAction(fmt.Sprintf("PYLON LOCKS -> %v", v))
	})
	swPylon.SubLabel = "CAGE LOCK ENGAGED"
	swPylon.Tone = evaui.SwitchToneConfirm
	swPylon.Checked = true

	swBulkhead := evaui.NewSwitch("TERMINAL BULKHEAD SEAL", func(v bool) {
		logAction(fmt.Sprintf("BULKHEAD SEAL -> %v", v))
	})
	swBulkhead.SubLabel = "SECTOR 07 ISOLATION"

	swLocked := evaui.NewSwitch("INTERNAL BATTERY RESERVE", nil)
	swLocked.Checked = true
	swLocked.Disable()

	bareSwitch := evaui.NewSwitch("", func(v bool) {
		logAction(fmt.Sprintf("BARE SWITCH -> %v", v))
	})
	bareSwitch.Checked = true

	routeRadio := evaui.NewRadioGroupWithOptions(
		[]evaui.RadioOption{
			{Label: "DIRECT P2P (WEBRTC)", Value: "webrtc", SubLabel: "PRIMARY"},
			{Label: "WEBSOCKET RELAY", Value: "relay", SubLabel: "FALLBACK"},
			{Label: "LOCAL LAN DISCOVERY", Value: "lan", SubLabel: "ISOLATED"},
			{Label: "DUMMY PLUG OVERRIDE", Value: "dummy", SubLabel: "LOCKED", Disabled: true},
		},
		func(val string) {
			logAction("TRANSPORT -> " + val)
		},
	)
	routeRadio.SetSelected("webrtc")

	qualityRadio := evaui.NewRadioGroup([]string{"LOW", "BALANCED", "HIGH"}, func(val string) {
		logAction("QUALITY -> " + val)
	})
	qualityRadio.Horizontal = true
	qualityRadio.SetSelected("BALANCED")

	togglesTab := container.NewVScroll(container.NewVBox(
		evaui.NewPanel("12 // CHECKBOXES", container.NewVBox(
			cb1, cb2, cb3, cb4, cbLocked, stageCount,
		)),
		evaui.NewPanel("26 // RADIO GROUP", container.NewVBox(
			routeRadio,
			container.NewHBox(widget.NewLabel("BITRATE PRESET:"), qualityRadio),
		)),
		evaui.NewPanel("30 // SWITCHES", container.NewVBox(
			swDummy, swPylon, swBulkhead, swLocked,
			container.NewHBox(widget.NewLabel("BARE SWITCH:"), bareSwitch),
		)),
	))

		// --- Tab 8: Voice Monolith Cards ---
	type peerTile struct {
		id       string
		monogram string
		speaking bool
		muted    bool
		card     *evaui.Card
	}

	peers := []*peerTile{
		{id: "COUNCIL // 01", monogram: "01"},
		{id: "0x9A4F...C81E", monogram: "DF", speaking: true},
		{id: "0x3B12...7F04", monogram: "02"},
		{id: "0xE7C0...19AA", monogram: "K4", muted: true},
	}

	syncPeerCard := func(p *peerTile) {
		switch {
		case p.muted:
			p.card.BottomLabel = "MUTED"
			p.card.SetTone(evaui.CardToneMuted)
		case p.speaking:
			p.card.BottomLabel = "SPEAKING"
			p.card.SetTone(evaui.CardToneSpeaking)
		default:
			p.card.BottomLabel = "SOUND ONLY"
			p.card.SetTone(evaui.CardToneDefault)
		}
	}

	cardObjs := make([]fyne.CanvasObject, len(peers))
	for i, peer := range peers {
		p := peer
		c := evaui.NewCard(p.id, p.monogram, "SOUND ONLY")
		p.card = c
		syncPeerCard(p)

		c.OnTapped = func() {
			p.muted = false
			p.speaking = !p.speaking
			syncPeerCard(p)
			logAction(fmt.Sprintf("PEER %s -> %s", p.monogram, p.card.BottomLabel))
		}
		c.OnSecondaryTapped = func(ev *fyne.PointEvent) {
			muteItem := fyne.NewMenuItem("MUTE PEER", func() {
				p.muted = !p.muted
				if p.muted {
					p.speaking = false
				}
				syncPeerCard(p)
				logAction(fmt.Sprintf("PEER %s MUTED -> %v", p.monogram, p.muted))
			})
			muteItem.Checked = p.muted

			outlineItem := fyne.NewMenuItem("OUTLINED MONOGRAM", func() {
				p.card.Outlined = !p.card.Outlined
				p.card.Refresh()
			})
			outlineItem.Checked = p.card.Outlined

			menu := fyne.NewMenu(p.id,
				muteItem,
				outlineItem,
				fyne.NewMenuItemSeparator(),
				fyne.NewMenuItem("PIN SPEAKER (AMBER)", func() {
					p.card.BottomLabel = "PINNED // AUDIO"
					p.card.SetTone(evaui.CardToneAmber)
					logAction("PINNED " + p.monogram)
				}),
			)
			evaui.ShowContextMenu(menu, w.Canvas(), ev.AbsolutePosition)
		}
		cardObjs[i] = c
	}

	cardGrid := container.NewGridWithColumns(2, cardObjs...)
	cardStage := container.NewStack(cardGrid)

	setCardLayout := func(cols int, count int, name string) {
		cardStage.Objects = []fyne.CanvasObject{
			container.NewGridWithColumns(cols, cardObjs[:count]...),
		}
		cardStage.Refresh()
		logAction("CALL VIEW -> " + name)
	}

	cardsControls := container.NewHBox(
		evaui.NewButton("2x2 GRID", evaui.RolePrimary, func() { setCardLayout(2, 4, "2x2 GRID") }),
		evaui.NewButton("WIDE (2 STACKED)", evaui.RoleDefault, func() { setCardLayout(1, 2, "WIDE RECTANGULAR") }),
		evaui.NewButton("TALL (4 COLS)", evaui.RoleDefault, func() { setCardLayout(4, 4, "TALL COLUMNS") }),
		evaui.NewButton("TOGGLE OUTLINE", evaui.RoleGhost, func() {
			for _, p := range peers {
				p.card.Outlined = !p.card.Outlined
				p.card.Refresh()
			}
			logAction("TOGGLED OUTLINED MONOGRAM")
		}),
	)

	cardsTab := container.NewBorder(
		cardsControls,
		nil, nil, nil,
		cardStage,
	)

	// --- Tab 9: Badges & Chat Header Mockup ---
	makeSampleAvatar := func(primary, accent color.NRGBA) image.Image {
		img := image.NewRGBA(image.Rect(0, 0, 24, 24))
		for y := 0; y < 24; y++ {
			for x := 0; x < 24; x++ {
				c := primary
				if (x+y)%6 == 0 || (x >= 7 && x <= 16 && y >= 6 && y <= 17 && (x == 7 || x == 16 || y == 6 || y == 17)) {
					c = accent
				}
				img.Set(x, y, c)
			}
		}
		return img
	}

	evaAvatar := makeSampleAvatar(
		color.NRGBA{R: 0x3b, G: 0x1e, B: 0x54, A: 0xff},
		color.NRGBA{R: 0x5e, G: 0xe3, B: 0x9b, A: 0xff},
	)
	blueAvatar := makeSampleAvatar(
		color.NRGBA{R: 0x10, G: 0x26, B: 0x4a, A: 0xff},
		color.NRGBA{R: 0x4c, G: 0x96, B: 0xff, A: 0xff},
	)

	// 1. All EVA-UI status variants
	variantsRow := container.NewHBox(
		evaui.NewBadge("PRIORITY: AAA", evaui.BadgeAmber),
		evaui.NewBadge("PATTERN: BLUE", evaui.BadgeBlue),
		evaui.NewBadge("NOMINAL", evaui.BadgeMint),
		evaui.NewBadge("APPROACHING LIMITS", evaui.BadgeEmergency),
		evaui.NewBadge("REFUSED", evaui.BadgeRedPlate),
		evaui.NewBadge("SOUND ONLY", evaui.BadgeMonolith),
	)

	// 2. Interactive cut-corner configurator
	cornerPreview := evaui.NewBadge("UNIT-01 // EVA", evaui.BadgeAmber)
	cornerPreview.Image = evaAvatar
	cornerPreview.OnTapped = func() {
		logAction("BADGE CLICKED")
	}

	toggleCorner := func(label string, bit evaui.CornerMask) *evaui.Checkbox {
		cb := evaui.NewCheckbox(label, func(on bool) {
			mask := cornerPreview.CutCorners
			if on {
				mask |= bit
			} else {
				mask &^= bit
			}
			cornerPreview.SetCutCorners(mask)
			logAction(fmt.Sprintf("CORNERS -> 0x%x", mask))
		})
		cb.Checked = cornerPreview.CutCorners&bit != 0
		return cb
	}

	cornerToggles := container.NewHBox(
		toggleCorner("TL", evaui.CornerTopLeft),
		toggleCorner("TR", evaui.CornerTopRight),
		toggleCorner("BR", evaui.CornerBottomRight),
		toggleCorner("BL", evaui.CornerBottomLeft),
	)

	makeChatBubble := func(user, timestamp, body string, avatar image.Image, variant evaui.BadgeVariant, timeCorners evaui.CornerMask) fyne.CanvasObject {
		userBadge := evaui.NewBadge(user, variant)
		userBadge.Image = avatar
		userBadge.CutCorners = evaui.CornerTopRight
		userBadge.OnSecondaryTapped = func(ev *fyne.PointEvent) {
			evaui.ShowContextMenu(
				fyne.NewMenu(user,
					fyne.NewMenuItem("MENTION USER", func() { logAction("MENTION @" + user) }),
					fyne.NewMenuItem("MUTE PEER", func() { logAction("MUTE " + user) }),
				),
				w.Canvas(),
				ev.AbsolutePosition,
			)
		}

		timeBadge := evaui.NewBadge(timestamp, evaui.BadgeMonolith)
		timeBadge.CutCorners = timeCorners

		header := container.NewBorder(nil, nil, userBadge, timeBadge)
		msgText := widget.NewLabel(body)
		msgText.Wrapping = fyne.TextWrapWord
		msgBox := evaui.NewPanel("", msgText)

		// Zero vertical gap so the badges sit flush directly on top of the message box.
		return container.New(&zeroGapVBox{}, header, msgBox)
	}

	chatMock := container.NewVBox(
		makeChatBubble("EVA", "13:37", "Hello there! Pattern Blue confirmed on channel 04.", evaAvatar, evaui.BadgeAmber, evaui.CornerNone),
		makeChatBubble("KESTREL-04", "13:38", "Copy that. Standing by with counter-field.", blueAvatar, evaui.BadgeBlue, evaui.CornerTopLeft),
	)

	badgesTab := container.NewVScroll(container.NewVBox(
		evaui.NewPanel("09 // STATUS VARIANTS", variantsRow),
		evaui.NewPanel("CUT-CORNER CONFIGURATOR", container.NewVBox(
			container.NewHBox(cornerPreview),
			cornerToggles,
		)),
		evaui.NewPanel("CHAT MESSAGE HEADER PREVIEW", chatMock),
	))


	// --- Tab 10: Alerts ---
	nominalAlert := evaui.NewAlert(
		evaui.AlertNominal,
		"EXTERNAL UMBILICAL NOMINAL",
		"Main energy supply grid synchronized at 99.998% LCL purity. All restraint pylons locked.",
	)
	nominalAlert.Tag = "NOMINAL // 01"

	warningAlert := evaui.NewAlert(
		evaui.AlertWarning,
		"BLOOD TYPE: PATTERN BLUE DETECTED",
		"Unidentified airborne entity approaching Sector 07. Elevate A.T. Field phase scanners.",
	)
	warningAlert.Tag = "CAUTION // 02"

	dangerAlert := evaui.NewAlert(
		evaui.AlertDanger,
		"EMERGENCY · INTERNAL BATTERY ONLY",
		"Umbilical conduit severed. Active operational limit 04:58 remaining. Switch to emergency protocol immediately.",
	)
	dangerAlert.Tag = "DANGER // 03"

	infoAlert := evaui.NewAlert(
		evaui.AlertInfo,
		"SIGNALING RELAY CONNECTED",
		"Direct peer-to-peer WebRTC transport negotiated over primary signaling endpoint.",
	)

	var dismissibleAlert *evaui.Alert
	dismissibleAlert = evaui.NewAlert(
		evaui.AlertWarning,
		"DISMISSIBLE SYSTEM NOTICE",
		"Click the top-right X button (or Tab to it and press Space/Enter) to dismiss this banner.",
	)
	dismissibleAlert.OnDismiss = func() {
		dismissibleAlert.Hide()
		logAction("ALERT DISMISSED")
	}

	alertControls := container.NewHBox(
		evaui.NewButton("TOGGLE DANGER HAZARD RAIL", evaui.RoleAlert, func() {
			dangerAlert.SolidRail = !dangerAlert.SolidRail
			dangerAlert.Refresh()
			logAction(fmt.Sprintf("DANGER SOLID RAIL -> %v", dangerAlert.SolidRail))
		}),
		evaui.NewButton("RESTORE DISMISSIBLE", evaui.RoleGhost, func() {
			dismissibleAlert.Show()
			logAction("ALERT RESTORED")
		}),
	)

	alertsTab := container.NewVScroll(container.NewVBox(
		nominalAlert,
		warningAlert,
		dangerAlert,
		infoAlert,
		dismissibleAlert,
		alertControls,
	))


	// --- Main Gallery Tabs (Vertical by default) ---
	mainTabs := evaui.NewTabs(
		evaui.NewTabItem("01 // BUTTONS", buttonsTab),
		evaui.NewTabItem("02 // INPUTS", inputsTab),
		evaui.NewTabItem("03 // METERS", metersTab),
		evaui.NewTabItem("04 // TABS", horizTabs),
		evaui.NewTabItem("05 // MENU", contextMenuTab),
		evaui.NewTabItem("06 // DIALOG", dialogTab),
		evaui.NewTabItem("07 // TOGGLES", togglesTab),
		evaui.NewTabItem("08 // CARDS", cardsTab),
		evaui.NewTabItem("09 // BADGES", badgesTab),
		evaui.NewTabItem("10 // ALERTS", alertsTab),
	)
	mainTabs.SetTabLocation(evaui.TabLocationLeading)
	mainTabs.OnSelected = func(it *evaui.TabItem) {
		logAction("SECTION -> " + it.Text)
	}

	// --- Top Controls Bar (Palette + Main Tab Orientation) ---
	paletteSeg := evaui.NewSegmentedControl(
		[]string{"ORIGINAL", "MODERN", "MONO"},
		func(val string) {
			switch val {
			case "MODERN":
				applyPalette(evaui.PaletteModern)
			case "MONO":
				applyPalette(evaui.PaletteMono)
			default:
				applyPalette(evaui.PaletteOriginal)
			}
			logAction("PALETTE -> " + val)
		},
	)
	paletteSeg.SetSelected("ORIGINAL")

	orientSeg := evaui.NewSegmentedControl(
		[]string{"VERTICAL", "HORIZONTAL"},
		func(val string) {
			if val == "HORIZONTAL" {
				mainTabs.SetTabLocation(evaui.TabLocationTop)
				logAction("TABS -> TOP (HORIZONTAL)")
			} else {
				mainTabs.SetTabLocation(evaui.TabLocationLeading)
				logAction("TABS -> LEADING (VERTICAL)")
			}
		},
	)
	orientSeg.SetSelected("VERTICAL")

	topBar := evaui.NewPanel("EVA-UI // CONTROLS", container.NewBorder(
		nil, nil,
		container.NewHBox(widget.NewLabel("THEME:"), paletteSeg),
		container.NewHBox(widget.NewLabel("TABS:"), orientSeg),
	))


	root := container.NewBorder(
		topBar,
		evaui.NewPanel("", status),
		nil, nil,
		mainTabs,
	)

	w.SetContent(container.NewPadded(root))
	w.ShowAndRun()
}

type zeroGapVBox struct{}

func (l *zeroGapVBox) MinSize(objs []fyne.CanvasObject) fyne.Size {
	var w, h float32
	for i, o := range objs {
		m := o.MinSize()
		w = max(w, m.Width)
		h += m.Height
		if i > 0 {
			h -= 1
		}
	}
	return fyne.NewSize(w, h)
}

func (l *zeroGapVBox) Layout(objs []fyne.CanvasObject, size fyne.Size) {
	var y float32
	for i, o := range objs {
		if i > 0 {
			y -= 1 // Merge the badge bottom border cleanly into the message top border
		}
		h := o.MinSize().Height
		o.Move(fyne.NewPos(0, y))
		o.Resize(fyne.NewSize(size.Width, h))
		y += h
	}
}

