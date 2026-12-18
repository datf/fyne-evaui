package main

import (
	"fmt"
	"image"
	"image/color"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"

	evaui "github.com/datf/fyne-evaui"
	"github.com/datf/fyne-evaui/fonts/barlow"
)

func main() {
	a := app.New()
	fonts := barlow.FontSet()
	applyPalette := func(p evaui.Palette) {
		a.Settings().SetTheme(evaui.NewTheme(p).WithFonts(fonts))
	}
	applyPalette(evaui.PaletteOriginal)

	w := a.NewWindow("EVA-UI // Gallery")
	w.Resize(fyne.NewSize(960, 620))

	status := widget.NewLabel("STATUS // READY")
	logAction := func(msg string) {
		status.SetText(fmt.Sprintf("STATUS // %s", msg))
	}

	// --- Tab 1: Roles, Buttons & Segmented Controls ---
	disabledBtn := evaui.NewSolidButton("LOCKED", evaui.RolePrimary, nil)
	disabledBtn.Disable()

	solidButtonsRow := container.NewHBox(
		evaui.NewSolidButton("SAVE / CREATE", evaui.RolePrimary, func() { logAction("PRIMARY SOLID // SAVE") }),
		evaui.NewSolidButton("ENABLE MIC", evaui.RoleSecondary, func() { logAction("SECONDARY SOLID // ENABLE MIC") }),
		evaui.NewSolidButton("IMPORT SEED", evaui.RoleAlternative, func() { logAction("ALTERNATIVE SOLID // IMPORT SEED") }),
		evaui.NewSolidButton("HANG UP", evaui.RoleAlert, func() { logAction("ALERT SOLID // HANG UP") }),
		disabledBtn,
	)

	tintedButtonsRow := container.NewHBox(
		evaui.NewButton("APPLY", evaui.RolePrimary, func() { logAction("PRIMARY TINTED // APPLY") }),
		evaui.NewButton("AUDIO SETTINGS", evaui.RoleSecondary, func() { logAction("SECONDARY TINTED // AUDIO SETTINGS") }),
		evaui.NewButton("SYNC DEVICE", evaui.RoleAlternative, func() { logAction("ALTERNATIVE TINTED // SYNC DEVICE") }),
		evaui.NewButton("CANCEL", evaui.RoleAlert, func() { logAction("ALERT TINTED // CANCEL") }),
		evaui.NewButton("INFO", evaui.RoleInformation, func() { logAction("INFORMATION // INFO") }),
	)

	rolePanelsGrid := container.NewGridWithColumns(2,
		evaui.NewPanel("PRIMARY // START COMMUNICATION", evaui.RolePrimary, container.NewVBox(
			widget.NewLabel("Directly accomplishes the screen's primary function."),
			container.NewHBox(
				evaui.NewSolidButton("NEW ROOM", evaui.RolePrimary, func() { logAction("NEW ROOM") }),
				evaui.NewButton("APPLY", evaui.RolePrimary, func() { logAction("APPLY") }),
			),
		)),
		evaui.NewPanel("SECONDARY // SIGNALING & AUDIO", evaui.RoleSecondary, container.NewVBox(
			widget.NewLabel("Indirectly assists the primary function."),
			container.NewHBox(
				evaui.NewSolidButton("ENABLE MIC", evaui.RoleSecondary, func() { logAction("ENABLE MIC") }),
				evaui.NewButton("WEBRTC SERVER", evaui.RoleSecondary, func() { logAction("WEBRTC SERVER") }),
			),
		)),
		evaui.NewPanel("ALTERNATIVE // RECOVERY & SYNC", evaui.RoleAlternative, container.NewVBox(
			widget.NewLabel("Alternative route or longer path to the goal."),
			container.NewHBox(
				evaui.NewSolidButton("IMPORT SEED", evaui.RoleAlternative, func() { logAction("IMPORT SEED") }),
				evaui.NewButton("SYNC DEVICE", evaui.RoleAlternative, func() { logAction("SYNC DEVICE") }),
			),
		)),
		evaui.NewPanel("ALERT // EXIT & TERMINATE", evaui.RoleAlert, container.NewVBox(
			widget.NewLabel("Moves away from or opposes the primary function."),
			container.NewHBox(
				evaui.NewButton("STAND DOWN", evaui.RoleAlert, func() { logAction("STAND DOWN") }),
				evaui.NewSolidButton("HANG UP", evaui.RoleAlert, func() { logAction("HANG UP") }),
			),
		)),
	)

	alertCond := evaui.NewSegmentedControlWithOptions(
		[]evaui.SegmentOption{
			{Label: "NOMINAL", Role: evaui.RoleSecondary},
			{Label: "DIRECTIVE", Role: evaui.RolePrimary},
			{Label: "ALT ROUTE", Role: evaui.RoleAlternative},
			{Label: "CRITICAL", Role: evaui.RoleAlert},
			{Label: "INFO ONLY", Role: evaui.RoleInformation},
		},
		func(val string) {
			logAction("ROLE SEGMENT -> " + val)
		},
	)
	alertCond.SetSelected("DIRECTIVE")

	triadOrder := evaui.NewSegmentedControlWithOptions(
		[]evaui.SegmentOption{
			{Label: "LOCK", Role: evaui.RolePrimary},
			{Label: "RELEASE", Role: evaui.RoleSecondary},
			{Label: "REROUTE", Role: evaui.RoleAlternative},
			{Label: "PURGE", Role: evaui.RoleAlert},
			{Label: "OVERRIDE", Role: evaui.RolePrimary, Disabled: true},
		},
		func(val string) {
			logAction("TRIAD ORDER -> " + val)
		},
	)
	triadOrder.EqualWidth = true
	triadOrder.SetSelected("LOCK")

	buttonsTab := container.NewVScroll(container.NewVBox(
		evaui.NewPanel("01 // BUTTON ROLES (SOLID INVERTED & TINTED ON BLACK)", evaui.RolePrimary, container.NewVBox(
			solidButtonsRow,
			tintedButtonsRow,
		)),
		rolePanelsGrid,
		evaui.NewPanel("02 // SEGMENTED CONTROLS (GREY UNSELECTED + WHITE HOVER)", evaui.RoleInformation, container.NewVBox(
			widget.NewLabel("SEMANTIC ROLES"),
			alertCond,
			widget.NewLabel("TRIAD CONSENSUS ORDER (EQUAL WIDTH + LOCKED ITEM)"),
			triadOrder,
		)),
	))

	// --- Tab 2: Inputs & Select ---
	entry := widget.NewEntry()
	entry.SetPlaceHolder("DIRECTIVE ACCESS CODE")
	entry.SetText("PATTERN BLUE // 380M")
	entry.OnSubmitted = func(s string) {
		logAction("SUBMITTED: " + s)
	}

	inputRow := container.NewBorder(
		nil, nil, nil,
		evaui.NewButton("CLR", evaui.RoleAlert, func() {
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

	attachBtn := evaui.NewButton("+", evaui.RoleInformation, func() {
		logAction("ATTACH FILE")
	})

	composerInput := evaui.NewTextArea("Write to #cabin-october...")
	composerInput.MaxRows = 6

	sendMsg := func(text string) {
		trimmed := strings.TrimSpace(text)
		if trimmed == "" {
			return
		}
		logAction("SEND -> " + trimmed)
		composerInput.SetText("")
	}
	composerInput.OnSubmit = sendMsg

	sendBtn := evaui.NewSolidButton("SEND", evaui.RolePrimary, func() {
		sendMsg(composerInput.Text)
	})

	composer := evaui.NewInputGroup(attachBtn, composerInput, sendBtn)
	composer.LeadingWidth = 44
	composer.TrailingWidth = 84
	composer.MinHeight = 42

	inputsTab := container.NewVScroll(container.NewVBox(
		evaui.NewPanel("NATIVE ENTRY + EVA FRAME", evaui.RolePrimary, inputRow),
		evaui.NewPanel("SELECT DROPDOWN", evaui.RoleSecondary, unitSelect),
		evaui.NewPanel("INPUT GROUP // AUTO-GROWING CHAT COMPOSER", evaui.RolePrimary, composer),
	))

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
		evaui.NewButton("0%", evaui.RoleInformation, func() { setAllMeters(0) }),
		evaui.NewButton("-10%", evaui.RoleSecondary, func() { setAllMeters(cpuMeter.Value - 10) }),
		evaui.NewSolidButton("+10%", evaui.RolePrimary, func() { setAllMeters(cpuMeter.Value + 10) }),
		evaui.NewSolidButton("100%", evaui.RoleAlert, func() { setAllMeters(100) }),
	)

	metersTab := container.NewVScroll(container.NewVBox(
		cpuMeter,
		quadMeter,
		dualMeter,
		bareMeter,
		meterControls,
	))

	// --- Tab 4: Horizontal & Sidebar Tabs Demo ---
	horizTabs := evaui.NewTabs(
		evaui.NewTabItem("01 ANATOMY", widget.NewLabel("UNIT KESTREL-04 // Port shoulder pylon integrity 34%.\nSternal bio-core temperature 139.6°C.")),
		evaui.NewTabItem("02 HARMONICS", widget.NewLabel("A10 NERVE SYNC // Phase variance within 0.04% tolerance.\nHarmonics locked to primary carrier.")),
		evaui.NewTabItem("03 CORE HEX", widget.NewLabel("HEX FIELD // Containment lattice nominal across 64 cells.")),
	)
	horizTabs.SetTabLocation(evaui.TabLocationTop)
	horizTabs.OnSelected = func(it *evaui.TabItem) {
		logAction("INNER TAB -> " + it.Text)
	}

	sharedChatPane := widget.NewLabel("ACTIVE CHANNEL: #CABIN-OCTOBER")

	makeDot := func(c color.Color, filled bool) fyne.CanvasObject {
		dot := canvas.NewRectangle(color.Transparent)
		dot.SetMinSize(fyne.NewSize(8, 8))
		if filled {
			dot.FillColor = c
		} else {
			dot.StrokeColor = c
			dot.StrokeWidth = 1.5
		}
		return dot
	}

	voiceBadge := evaui.NewBadge("2", evaui.BadgeMint)
	voiceBadge.CutCorners = evaui.CornerBottomRight

	unreadBadge := evaui.NewBadge("1", evaui.BadgeAmber)
	unreadBadge.CutCorners = evaui.CornerNone

	sundayTab := evaui.NewTabItem("#SUNDAY-TABLE", sharedChatPane)
	sundayTab.Trailing = voiceBadge

	cabinTab := evaui.NewTabItem("#CABIN-OCTOBER", sharedChatPane)
	cabinTab.TrailingText = "5"

	momTab := evaui.NewTabItem("MOM", sharedChatPane)
	momTab.Leading = makeDot(evaui.Color(nil, evaui.ColorNameMint), true)
	momTab.TrailingText = "18:40"

	samTab := evaui.NewTabItem("SAM RIVERA", sharedChatPane)
	samTab.Leading = makeDot(evaui.Color(nil, evaui.ColorNameAmber), false)
	samTab.Trailing = unreadBadge
	samTab.Highlight = true

	sidebarTabs := evaui.NewTabs(
		evaui.NewTabHeading("01 // GROUP CHATS"),
		cabinTab,
		sundayTab,
		evaui.NewTabHeading("02 // DIRECT 1:1", evaui.RoleSecondary),
		momTab,
		samTab,
	)
	sidebarTabs.Location = evaui.TabLocationLeading
	sidebarTabs.Borderless = true
	sidebarTabs.BarWidth = 240
	sidebarTabs.BarPadding = evaui.TabPadding{Top: 14, Left: 14, Bottom: 14}
	sidebarTabs.OnSelected = func(item *evaui.TabItem) {
		sharedChatPane.SetText("ACTIVE CHANNEL: " + item.Text)
		logAction("CHANNEL -> " + item.Text)
	}

	// Profile/settings footer pinned at the bottom of the leading tab rail.
	epAvatar := evaui.NewBadge("EP", evaui.BadgeAmber)
	epAvatar.CutCorners = evaui.CornerTopRight
	epName := canvas.NewText("ELI PARK", color.White)
	epName.TextStyle = fyne.TextStyle{Bold: true}
	epName.TextSize = 13
	epStatus := canvas.NewText("P2P // ONLINE", evaui.Color(nil, evaui.ColorNameMint))
	epStatus.TextSize = 11
	epSettingsBtn := evaui.NewButton("≡", evaui.RoleAlternative, func() {
		logAction("PROFILE // SETTINGS")
	})
	epSettingsBtn.Compact = true
	epBox := evaui.NewPanel("", evaui.RoleInformation, container.NewBorder(
		nil, nil,
		container.NewCenter(epAvatar),
		container.NewCenter(epSettingsBtn),
		container.NewVBox(layout.NewSpacer(), epName, epStatus, layout.NewSpacer()),
	))
	epBox.Tight = true
	footerRule := canvas.NewRectangle(evaui.Color(nil, evaui.ColorNameBorderSoft))
	footerRule.SetMinSize(fyne.NewSize(1, 1))
	sidebarTabs.BarFooter = container.NewVBox(
		footerRule,
		container.NewPadded(epBox),
	)

	// Forward badge clicks to select their parent tab
	voiceBadge.OnTapped = func() { sidebarTabs.Select(sundayTab) }
	unreadBadge.OnTapped = func() { sidebarTabs.Select(samTab) }

	horizPanel := evaui.NewPanel("HORIZONTAL TABS", evaui.RolePrimary, horizTabs)
	sidebarPanel := evaui.NewPanel("SIDEBAR TABS // HEADINGS, PADDING & SHARED PANE", evaui.RoleSecondary, sidebarTabs)
	sidebarPanel.NoPadding = true

	tabsTab := newOrderedBorder(
		horizPanel,
		nil, nil, nil,
		sidebarPanel,
	)

	// --- Tab 5: Context Menu ---
	peerMuted := false
	buildDemoMenu := func() *fyne.Menu {
		protoMenu := fyne.NewMenu("TRANSPORT",
			fyne.NewMenuItem("DIRECT WEBRTC", func() { logAction("ROUTE -> WEBRTC") }),
			fyne.NewMenuItem("WS RELAY FALLBACK", func() { logAction("ROUTE -> RELAY") }),
		)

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
	openMenuBtn = evaui.NewSolidButton("OPEN CONTEXT MENU", evaui.RolePrimary, func() {
		pos := a.Driver().AbsolutePositionForObject(openMenuBtn)
		evaui.ShowContextMenu(buildDemoMenu(), w.Canvas(), fyne.NewPos(pos.X, pos.Y+openMenuBtn.Size().Height+2))
	})

	rightClickZone := evaui.NewContextMenuArea(
		evaui.NewPanel(
			"RIGHT-CLICK ZONE",
			evaui.RoleInformation,
			widget.NewLabel("Right-click anywhere inside this panel (even near the right/bottom window edges)\nto test multi-level hover submenus, separators, scrolling, and arrow-key navigation."),
		),
		buildDemoMenu,
	)

	contextMenuTab := newOrderedBorder(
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
		applyChanges := func() {
			if nameEntry.Text != "" {
				activeDesignation = nameEntry.Text
				designationLabel.SetText("ACTIVE DESIGNATION: " + activeDesignation)
			}
			logAction("APPLIED: " + activeDesignation + " (" + modeSelect.Selected + ")")
		}
		dlg = evaui.NewDialog(
			"SIGNALING & PLUG SETTINGS",
			evaui.RoleAlternative,
			formBody,
			evaui.NewButton("CANCEL", evaui.RoleAlert, func() {
				dlg.Hide()
				logAction("DIALOG CANCELLED")
			}),
			evaui.NewButton("APPLY", evaui.RolePrimary, func() {
				applyChanges()
			}),
			evaui.NewSolidButton("SAVE", evaui.RolePrimary, func() {
				applyChanges()
				dlg.Hide()
				logAction("SAVED: " + activeDesignation + " (" + modeSelect.Selected + ")")
			}),
		)
		dlg.Eyebrow = "SETTINGS // 16"
		dlg.Subtitle = "Configure entry plug designation and synchronization profile. Cancel discards (Red/Black), Apply commits without closing (Amber/Black), Save commits and exits (Black/Amber)."
		dlg.MinWidth = 480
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

	openInfoDialog := func() {
		var dlg *evaui.Dialog
		dlg = evaui.NewDialog(
			"SYSTEM SPECIFICATION",
			evaui.RoleInformation,
			widget.NewLabel("EVA-UI brutalist function-first design system.\nInformational dialogs use Grey borders and titles so they never compete with primary actions."),
			evaui.NewButton("CLOSE", evaui.RoleInformation, func() {
				dlg.Hide()
				logAction("INFO DIALOG CLOSED")
			}),
		)
		dlg.Eyebrow = "INFORMATION // 00"
		dlg.Show(w.Canvas())
	}

	dialogTab := container.NewVBox(
		evaui.NewPanel("MODAL DIALOGS (ROLE-STYLED BORDER & BOLD TITLE)", evaui.RolePrimary, container.NewVBox(
			designationLabel,
			container.NewHBox(
				evaui.NewSolidButton("OPEN SETTINGS (BLUE)", evaui.RoleAlternative, openConfigDialog),
				evaui.NewSolidButton("OPEN ALERT DIALOG", evaui.RoleAlert, openAlertDialog),
				evaui.NewButton("OPEN INFO DIALOG", evaui.RoleInformation, openInfoDialog),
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
	cbLocked := evaui.NewCheckbox("Magi Override Lock (Disabled)", nil)
	cbLocked.Checked = true
	cbLocked.Disable()

	swDummy := evaui.NewSwitch("DUMMY PLUG OVERRIDE", func(v bool) {
		logAction(fmt.Sprintf("DUMMY PLUG -> %v", v))
	})
	swDummy.SubLabel = "BYPASS PILOT NEURAL FEEDBACK (ALERT)"
	swDummy.Role = evaui.RoleAlert

	swPylon := evaui.NewSwitch("RESTRAINT PYLON LOCKS", func(v bool) {
		logAction(fmt.Sprintf("PYLON LOCKS -> %v", v))
	})
	swPylon.SubLabel = "CAGE LOCK ENGAGED (SECONDARY)"
	swPylon.Role = evaui.RoleSecondary
	swPylon.Checked = true

	swSync := evaui.NewSwitch("MULTI-DEVICE SEED SYNC", func(v bool) {
		logAction(fmt.Sprintf("SEED SYNC -> %v", v))
	})
	swSync.SubLabel = "ALTERNATIVE ROUTE (BLUE)"
	swSync.Role = evaui.RoleAlternative
	swSync.Checked = true

	swBulkhead := evaui.NewSwitch("TERMINAL BULKHEAD SEAL", func(v bool) {
		logAction(fmt.Sprintf("BULKHEAD SEAL -> %v", v))
	})
	swBulkhead.SubLabel = "SECTOR 07 ISOLATION (PRIMARY)"
	swBulkhead.Role = evaui.RolePrimary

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
		evaui.NewPanel("12 // CHECKBOXES", evaui.RolePrimary, container.NewVBox(
			cb1, cb2, cb3, cb4, cbLocked, stageCount,
		)),
		evaui.NewPanel("26 // RADIO GROUP", evaui.RoleSecondary, container.NewVBox(
			routeRadio,
			container.NewHBox(widget.NewLabel("BITRATE PRESET:"), qualityRadio),
		)),
		evaui.NewPanel("30 // SWITCHES", evaui.RoleAlternative, container.NewVBox(
			swDummy, swPylon, swSync, swBulkhead, swLocked,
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
		evaui.NewButton("2x2 GRID", evaui.RoleInformation, func() { setCardLayout(2, 4, "2x2 GRID") }),
		evaui.NewButton("WIDE (2 STACKED)", evaui.RoleInformation, func() { setCardLayout(1, 2, "WIDE RECTANGULAR") }),
		evaui.NewButton("TALL (4 COLS)", evaui.RoleInformation, func() { setCardLayout(4, 4, "TALL COLUMNS") }),
		evaui.NewButton("TOGGLE OUTLINE", evaui.RoleInformation, func() {
			for _, p := range peers {
				p.card.Outlined = !p.card.Outlined
				p.card.Refresh()
			}
			logAction("TOGGLED OUTLINED MONOGRAM")
		}),
	)

	cardsTab := newOrderedBorder(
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

	variantsRow := container.NewHBox(
		evaui.NewBadge("PRIORITY: AAA", evaui.BadgeAmber),
		evaui.NewBadge("PATTERN: BLUE", evaui.BadgeBlue),
		evaui.NewBadge("NOMINAL", evaui.BadgeMint),
		evaui.NewBadge("APPROACHING LIMITS", evaui.BadgeEmergency),
		evaui.NewBadge("REFUSED", evaui.BadgeRedPlate),
		evaui.NewBadge("SOUND ONLY", evaui.BadgeMonolith),
	)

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

	makeChatBubble := func(user, timestamp, body string, avatar image.Image, variant evaui.BadgeVariant, panelRole evaui.Role, timeCorners evaui.CornerMask) fyne.CanvasObject {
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
		msgBox := evaui.NewPanel("", panelRole, msgText)

		return container.New(&zeroGapVBox{}, header, msgBox)
	}

	chatMock := container.NewVBox(
		makeChatBubble("EVA", "13:37", "Hello there! Pattern Blue confirmed on channel 04.", evaAvatar, evaui.BadgeAmber, evaui.RolePrimary, evaui.CornerNone),
		makeChatBubble("KESTREL-04", "13:38", "Copy that. Standing by with counter-field.", blueAvatar, evaui.BadgeBlue, evaui.RoleAlternative, evaui.CornerTopLeft),
	)

	badgesTab := container.NewVScroll(container.NewVBox(
		evaui.NewPanel("09 // STATUS VARIANTS", evaui.RoleInformation, variantsRow),
		evaui.NewPanel("CUT-CORNER CONFIGURATOR", evaui.RoleInformation, container.NewVBox(
			container.NewHBox(cornerPreview),
			cornerToggles,
		)),
		evaui.NewPanel("CHAT MESSAGE HEADER PREVIEW", evaui.RolePrimary, chatMock),
	))

	// --- Tab 10: Alerts ---
	nominalAlert := evaui.NewAlert(
		evaui.AlertNominal,
		"EXTERNAL UMBILICAL NOMINAL",
		"Main energy supply grid synchronized at 99.998% LCL purity. All restraint pylons locked.",
	)
	nominalAlert.Tag = "SECONDARY // NOMINAL"

	warningAlert := evaui.NewAlert(
		evaui.AlertWarning,
		"PRIMARY DIRECTIVE ACTIVE",
		"Unidentified airborne entity approaching Sector 07. Elevate A.T. Field phase scanners.",
	)
	warningAlert.Tag = "PRIMARY // CAUTION"

	altAlert := evaui.NewAlert(
		evaui.AlertAlternative,
		"ALTERNATIVE ROUTE: DEVICE SYNC AVAILABLE",
		"Import your recovery seed or pair a secondary device to mirror encrypted channel keys.",
	)
	altAlert.Tag = "ALTERNATIVE // ROUTE"

	dangerAlert := evaui.NewAlert(
		evaui.AlertDanger,
		"EMERGENCY · INTERNAL BATTERY ONLY",
		"Umbilical conduit severed. Active operational limit 04:58 remaining. Switch to emergency protocol immediately.",
	)
	dangerAlert.Tag = "ALERT // DANGER"

	infoAlert := evaui.NewAlert(
		evaui.AlertInfo,
		"INFORMATIONAL TELEMETRY",
		"Direct peer-to-peer WebRTC transport negotiated over primary signaling endpoint.",
	)
	infoAlert.Tag = "INFORMATION // LOG"

	var dismissibleAlert *evaui.Alert
	dismissibleAlert = evaui.NewAlert(
		evaui.AlertInfo,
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
		evaui.NewButton("RESTORE DISMISSIBLE", evaui.RoleInformation, func() {
			dismissibleAlert.Show()
			logAction("ALERT RESTORED")
		}),
	)

	alertsTab := container.NewVScroll(container.NewVBox(
		nominalAlert,
		warningAlert,
		altAlert,
		dangerAlert,
		infoAlert,
		dismissibleAlert,
		alertControls,
	))

	// --- Main Gallery Tabs (Vertical by default) ---
	mainTabs := evaui.NewTabs(
		evaui.NewTabItem("01 // ROLES", buttonsTab),
		evaui.NewTabItem("02 // INPUTS", inputsTab),
		evaui.NewTabItem("03 // METERS", metersTab),
		evaui.NewTabItem("04 // TABS", tabsTab),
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

	// --- Top Controls Bar (INFORMATION role: stylistic theme & tab orientation choices) ---
	paletteSeg := evaui.NewSegmentedControl(
		[]string{"ORIGINAL", "MODERN", "MONO"},
		evaui.RoleInformation,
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
		evaui.RoleInformation,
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

	topBar := evaui.NewPanel("EVA-UI // DISPLAY PREFERENCES", evaui.RoleInformation, container.NewBorder(
		nil, nil,
		container.NewHBox(widget.NewLabel("THEME:"), paletteSeg),
		container.NewHBox(widget.NewLabel("TABS:"), orientSeg),
	))

	root := newOrderedBorder(
		topBar,
		evaui.NewPanel("", evaui.RoleInformation, status),
		nil, nil,
		mainTabs,
	)

	// Brutalist edge-to-edge layout: no outer padding wasting screen space.
	w.SetContent(root)
	w.ShowAndRun()
}

// newOrderedBorder builds a BorderLayout container whose child slice follows
// visual reading order (top -> left -> center -> right -> bottom) so Fyne's
// keyboard Tab focus traversal moves naturally top-to-bottom.
func newOrderedBorder(top, bottom, left, right fyne.CanvasObject, center ...fyne.CanvasObject) *fyne.Container {
	var objs []fyne.CanvasObject
	if top != nil {
		objs = append(objs, top)
	}
	if left != nil {
		objs = append(objs, left)
	}
	objs = append(objs, center...)
	if right != nil {
		objs = append(objs, right)
	}
	if bottom != nil {
		objs = append(objs, bottom)
	}
	return container.New(layout.NewBorderLayout(top, bottom, left, right), objs...)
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
