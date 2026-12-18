package evaui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

const focusScrollMargin float32 = 12

// scrollFocusedIntoView scrolls any ancestor container.Scroll so that obj is
// visible within its viewport when focused via keyboard navigation.
func scrollFocusedIntoView(obj fyne.CanvasObject) {
	if obj == nil {
		return
	}
	a := fyne.CurrentApp()
	if a == nil {
		return
	}
	drv := a.Driver()
	if drv == nil {
		return
	}
	cnv := drv.CanvasForObject(obj)
	if cnv == nil {
		return
	}

	var scrolls []*container.Scroll
	found := false

	// Check overlays top-down first (e.g. dialogs), then main canvas content.
	overlays := cnv.Overlays().List()
	for i := len(overlays) - 1; i >= 0 && !found; i-- {
		scrolls, found = findAncestorScrolls(overlays[i], obj)
	}
	if !found && cnv.Content() != nil {
		scrolls, found = findAncestorScrolls(cnv.Content(), obj)
	}
	if !found || len(scrolls) == 0 {
		return
	}

	// Adjust from innermost scroll container outward so each outer check sees updated positions.
	for i := len(scrolls) - 1; i >= 0; i-- {
		sc := scrolls[i]
		scPos := drv.AbsolutePositionForObject(sc)
		scSize := sc.Size()
		objPos := drv.AbsolutePositionForObject(obj)
		objSize := obj.Size()

		if scSize.Width <= 0 || scSize.Height <= 0 {
			continue
		}

		next := sc.Offset

		if sc.Direction == container.ScrollBoth || sc.Direction == container.ScrollVerticalOnly {
			margin := min(focusScrollMargin, max((scSize.Height-objSize.Height)/2, 0))
			relTop := objPos.Y - scPos.Y
			relBot := relTop + objSize.Height

			if relTop < margin {
				next.Y = max(sc.Offset.Y-(margin-relTop), 0)
			} else if relBot > scSize.Height-margin {
				next.Y = max(sc.Offset.Y+(relBot-(scSize.Height-margin)), 0)
			}
		}

		if sc.Direction == container.ScrollBoth || sc.Direction == container.ScrollHorizontalOnly {
			margin := min(focusScrollMargin, max((scSize.Width-objSize.Width)/2, 0))
			relLeft := objPos.X - scPos.X
			relRight := relLeft + objSize.Width

			if relLeft < margin {
				next.X = max(sc.Offset.X-(margin-relLeft), 0)
			} else if relRight > scSize.Width-margin {
				next.X = max(sc.Offset.X+(relRight-(scSize.Width-margin)), 0)
			}
		}

		if next != sc.Offset {
			sc.ScrollToOffset(next)
		}
	}
}

func findAncestorScrolls(root, target fyne.CanvasObject) ([]*container.Scroll, bool) {
	if root == nil {
		return nil, false
	}
	if root == target {
		return nil, true
	}

	switch n := root.(type) {
	case *container.Scroll:
		if scrolls, ok := findAncestorScrolls(n.Content, target); ok {
			return append([]*container.Scroll{n}, scrolls...), true
		}
	case *fyne.Container:
		for _, child := range n.Objects {
			if scrolls, ok := findAncestorScrolls(child, target); ok {
				return scrolls, true
			}
		}
	case *container.Clip:
		return findAncestorScrolls(n.Content, target)
	case *container.ThemeOverride:
		return findAncestorScrolls(n.Content, target)
	case *InputGroup:
		if scrolls, ok := findAncestorScrolls(n.Leading, target); ok {
			return scrolls, true
		}
		if scrolls, ok := findAncestorScrolls(n.centerWrap, target); ok {
			return scrolls, true
		}
		return findAncestorScrolls(n.Trailing, target)
	case *container.Split:
		if scrolls, ok := findAncestorScrolls(n.Leading, target); ok {
			return scrolls, true
		}
		return findAncestorScrolls(n.Trailing, target)
	case *container.AppTabs:
		if sel := n.Selected(); sel != nil {
			return findAncestorScrolls(sel.Content, target)
		}
	case *container.DocTabs:
		if sel := n.Selected(); sel != nil {
			return findAncestorScrolls(sel.Content, target)
		}
	case *Panel:
		return findAncestorScrolls(n.Content, target)
	case *Tabs:
		if scrolls, ok := findAncestorScrolls(n.barClip, target); ok {
			return scrolls, true
		}
		if sel := n.Selected(); sel != nil {
			return findAncestorScrolls(sel.Content, target)
		}
	case *ContextMenuArea:
		return findAncestorScrolls(n.Content, target)
	case *widget.Card:
		return findAncestorScrolls(n.Content, target)
	case *widget.Accordion:
		for _, item := range n.Items {
			if item.Open {
				if scrolls, ok := findAncestorScrolls(item.Detail, target); ok {
					return scrolls, true
				}
			}
		}
	case *widget.Form:
		for _, item := range n.Items {
			if scrolls, ok := findAncestorScrolls(item.Widget, target); ok {
				return scrolls, true
			}
		}
	}

	return nil, false
}
