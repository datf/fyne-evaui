# EVA-UI Design System

`fyne-evaui` implements a brutalist, function-first interface language inspired by 1995 NERV broadcast instrumentation. Every pixel, border, and color token exists to inform the user clearly and enable immediate, unambiguous action.

---

## 1. Core Principles

### 1.1 Brutalist Full-Viewport Space Utilization
- **Use all available screen space at all times.** Never leave floating centered islands with wide dead margins around window edges.
- Primary content panes (such as a chat log, call stage, or workspace view) must stretch edge-to-edge to claim all available viewport space—even when sparsely populated (e.g., a chat pane with only one message still fills its full allotted region).
- **Zero decorative softness:** `0px` corner radii everywhere (except explicit 45° chamfered status badges), crisp `1px` resting borders (`2px` on keyboard focus or high-emphasis frames), and `0px` drop shadows.
- Prefer `container.NewBorder` and split/grid layouts mounted directly as the window root (`w.SetContent(root)`) rather than wrapping entire screens in outer `container.NewPadded(...)`.

### 1.2 Function-First Navigation
- **Every screen serves a primary function.**
- **Every panel inside a screen serves a clear functional relationship to that screen's primary function.**
- Color is never arbitrary decoration. A user scanning any screen must immediately understand *what helps them complete the mission*, *what supports it*, *what takes an alternative path*, *what exits or warns against it*, and *what is merely stylistic or informational*.

---

## 2. Semantic Role System

All panels, buttons, dialogs, tabs, segmented controls, alerts, and switches share five canonical semantic roles defined by `evaui.Role`:

| Role | Go Constant | Color | Semantic Meaning | Concrete Examples |
|---|---|---|---|---|
| **PRIMARY** | `RolePrimary` | **Amber** | Directly accomplishes the screen's primary function as fast as possible | **Solid:** Create room, Join room, Save.<br>**Tinted:** Apply settings without closing |
| **SECONDARY** | `RoleSecondary` | **Mint** | Indirectly helps the primary function succeed | **Tinted:** Audio/call settings, Signaling config.<br>**Solid:** Enable microphone (primary focus right now) |
| **ALTERNATIVE** | `RoleAlternative` | **Blue** | Takes the user on an alternative route or longer road to accomplish the goal | **Tinted:** Synchronize another device, Settings dialog.<br>**Solid:** Import seed (primary action for returning user) |
| **ALERT** | `RoleAlert` | **Red** | Moves away from the primary function or alerts to something opposing the prime directive | **Tinted:** Cancel dialog, Stand down.<br>**Solid:** Hang up on a call, Sever power |
| **INFORMATION** | `RoleInformation` | **Grey** | Inconsequential / unrelated stylistic choices or useful non-primary context that neither helps nor impedes the primary function | Tweaking UI theme, changing tab orientation, status readouts, informational dialogs |

### Two Button Weights Across Action Roles (`NewButton` vs `NewSolidButton`)
Every semantic role supports two button emphasis weights without mixing roles:
- **Tinted (`evaui.NewButton(label, role, fn)`)** — Colored foreground on black (with low-opacity role alpha tint) and role-colored border. Used for supporting, partial, or non-committal actions within that role:
  - `RolePrimary` tinted (Amber on black): *Apply* settings without closing the dialog (advances the primary goal while staying in place to test mic output, etc.).
  - `RoleSecondary` tinted (Mint on black): Indirect helper actions (signaling config, device tweaks).
  - `RoleAlternative` tinted (Blue on black): Secondary/longer alternative routes (sync another device).
  - `RoleAlert` tinted (Red on black): Actions you generally want to avoid or back out with (*Cancel* settings, *Stand Down*).
  - `RoleInformation` tinted (Grey on black): Unrelated stylistic or informational controls.
- **Solid Inverted (`evaui.NewSolidButton(label, role, fn)`)** — Black foreground on solid role-colored fill. Used for the decisive, immediate action of that role:
  - `RolePrimary` solid (Black on Amber): *Save*, *Create Room*, *Join Room* (completes the primary directive).
  - `RoleSecondary` solid (Black on Mint): *Enable Microphone* (a secondary helper that is the exact action the user wants right now).
  - `RoleAlternative` solid (Black on Blue): *Import Seed* (an alternative path that is decisive for a user already holding a seed).
  - `RoleAlert` solid (Black on Red): *Hang Up*, *Sever Power* (prominent exit or highest-impact destructive action).

---

## 3. Color Palette Tokens

`fyne-evaui` ships three palettes implementing the same semantic token contract:

| Token | `PaletteOriginal` (1995 NERV) | `PaletteModern` (Zinc Dark) | `PaletteMono` (Zero-Chroma) | Usage |
|---|---|---|---|---|
| `Background` | `#060405` | `#09090b` | `#09090b` | Window canvas, inverted button foreground, resting tab/segment fill |
| `Panel` | `#0b0607` | `#18181b` | `#141416` | Panel & dialog interiors |
| `Surface2` | `#12090a` | `#202024` | `#1d1d20` | Elevated strips / subtle inset surfaces |
| `InputBg` | `#090506` | `#111114` | `#0e0e10` | Text inputs, tracks, checkboxes |
| `Foreground` | `#f4e8dc` | `#fafafa` | `#fafafa` | Body copy, primary readable text |
| `Amber` (`RolePrimary`) | `#f08724` | `#d5b465` | `#fafafa` | Primary actions, primary panels |
| `Mint` (`RoleSecondary`) | `#5ee39b` | `#5ee39b` | `#c8c8cf` | Secondary helpers, nominal status |
| `Blue` (`RoleAlternative`) | `#4c96ff` | `#8299ff` | `#9a9aa4` | Alternative paths, secondary routes |
| `Alert` (`RoleAlert`) | `#ff453a` | `#ff6b57` | `#fafafa` | Alerts, exits, cancellations, hazards |
| `Info` (`RoleInformation`) | `#b8b8c0` | `#a8a8b3` | `#a1a1aa` | Information panels/buttons, unselected tab/segment labels |
| `Disabled` | `#56565e` | `#52525b` | `#4a4a52` | Disabled buttons, borders, and text |
| `Muted` | `rgba(244,232,220,0.62)` | `#9f9fa9` | `#8a8a93` | Sublabels, placeholders, captions |

---

## 4. Component Visual Rules

### 4.1 Panels (`evaui.Panel`)
Every panel requires an explicit `Role`: `evaui.NewPanel(title, role, content)`.
- **Border (`1px`):** Role color (`Amber`, `Mint`, `Blue`, `Red`, or `Grey`).
- **Title bar:** Bold text in the role color, `1px` bottom divider in the role color, and a subtle horizontal header wash derived from the role color over `Panel` (`14%` role tint fading to `Panel`).
- **Body background:** `Panel` dark surface.

### 4.2 Buttons (`evaui.Button`)
All button labels are **Bold**.

| Style | Resting Fill | Resting Border | Resting FG | Hover | Pressed |
|---|---|---|---|---|---|
| **Solid** (`NewSolidButton`, any role) | Solid role accent | Role accent | Black (`Background`) | Brightened fill (`18%` white), White border, Black FG | Inverted: Black fill, accent border & FG |
| **Tinted** (`NewButton`, `Primary` / `Secondary` / `Alternative` / `Alert`) | Black + accent alpha (`0x1c`) | Role accent | Role accent | Accent alpha (`0x38`), accent border & FG | Solid accent, Black FG |
| **Tinted** (`NewButton`, `RoleInformation`) | Black + grey alpha (`0x14`) | Grey (`Info`) | Grey (`Info`) | White alpha (`0x24`), White border & FG | Solid Grey (`Info`), Black FG |
| **Disabled (any)** | Darkened panel (`0x80`) | `Disabled` (`0x88`) | `Disabled` (**still Bold**) | **None** | **None** |

- **Keyboard Focus:** Increases border stroke width from `1px` to `2px` in the button's role color.

### 4.3 Optional Unselected Items: Tabs & Segmented Controls
- **Resting unselected items (`Tabs` and `SegmentedControl`):**
  - Foreground: Light Grey (`Info`).
  - Background: Black (`Background` / `Panel`).
  - No stray amber wash on unselected items.
- **Hover on unselected items:**
  - Foreground raises to **pure White (`#ffffff`)**.
  - Background applies a brighter translucent white wash over black (decreasing white-alpha transparency, e.g., `rgba(255, 255, 255, 0.14)`).
- **Selected / Active item:**
  - `Tabs`: Bold label and border in the tab container's `Role` color, connected seamlessly to the content pane.
  - `SegmentedControl`: Solid fill in the active option's `Role` color with **Bold Black (`Background`)** foreground; outer frame and dividers match the active role color.
- **Disabled items:**
  - Rendered in darker gray (`Disabled`) with **no hover effects**. Segment labels remain **Bold** so locked choices stay visually legible.

### 4.4 Dialogs (`evaui.Dialog`)
- Border, optional eyebrow tag, and large bold in-body title all adopt the dialog's `Role` color.
- **Action button conventions:**
  - **Settings / Configuration dialog** (e.g., Blue `RoleAlternative` frame):
    - *Cancel* → `NewButton("CANCEL", RoleAlert)` (Red on black — discards changes).
    - *Apply* → `NewButton("APPLY", RolePrimary)` (Amber on black — applies settings without closing the dialog).
    - *Save* → `NewSolidButton("SAVE", RolePrimary)` (Black on solid Amber — saves and closes the dialog).
  - **Alert confirmation dialog** (Red `RoleAlert` frame, e.g., *Terminate Umbilical Link*):
    - *Stand Down* → `NewButton("STAND DOWN", RoleAlert)` (Red on black — still an action you don't want to take).
    - *Sever Power* → `NewSolidButton("SEVER POWER", RoleAlert)` (Black on solid Red — the highest-impact destructive choice).

### 4.5 Alerts (`evaui.Alert`)
Thick `2px` outer border, solid `8px` left rail (or `16px` diagonal hazard rail on `AlertDanger`), bold title in the variant's semantic color, and normal `Foreground` body text:
- `AlertWarning` → Amber (`RolePrimary`)
- `AlertNominal` → Mint (`RoleSecondary`)
- `AlertAlternative` → Blue (`RoleAlternative`)
- `AlertDanger` → Red (`RoleAlert`, 16px hazard rail)
- `AlertInfo` → Grey (`RoleInformation`)

### 4.6 Disabled Controls (Global Rule)
Across `Button`, `Checkbox`, `RadioGroup`, `Switch`, `Select`, `SegmentedControl`, `Card`, `Tabs` nav buttons, and `ContextMenu`:
- Disabled text, glyphs, and borders use `ColorNameDisabled` (darker gray, visibly distinct from `Info` light grey).
- Hover, press, and focus feedback are completely suppressed.
- **Bold weight is preserved** on disabled buttons, segment buttons, and titles so disabled controls read as *visibly locked* rather than washed out.

---

## 5. Accessibility & Contrast Guarantees
All enabled interactive controls, button states (resting, hover, pressed, focused), panel titles across both ends of their header gradients, dialog titles, alerts, tabs, segmented controls, and badges are enforced by automated unit tests ([contrast_test.go](contrast_test.go)) to meet **WCAG 2.1 Level AA (`>= 4.5:1` contrast ratio)** across all three palettes (`PaletteOriginal`, `PaletteModern`, `PaletteMono`).

Disabled controls are exempt from `4.5:1` under WCAG 2.1 SC 1.4.3 so they visually recede as locked, while still keeping bold weight on buttons/titles and remaining legible (`>= 2.0:1`).

---

## 6. Typography
- **Font Family:** Barlow Condensed (`fonts/barlow`), Regular for body text and SemiBold for Bold styles.
- **Hierarchy:**
  - Titles, panel headers, dialog headings, buttons, active tabs, and badges use **Bold** uppercase or high-clarity directive casing.
  - Body text, chat messages, form values, and alert descriptions use Regular weight in `Foreground` for maximum legibility over dark surfaces.
