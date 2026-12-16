package barlow

import (
	_ "embed"

	"fyne.io/fyne/v2"
	evaui "github.com/datf/fyne-evaui"
)

//go:embed BarlowCondensed-Regular.ttf
var regularTTF []byte

//go:embed BarlowCondensed-SemiBold.ttf
var semiBoldTTF []byte

// FontSet returns an evaui.FontSet using Barlow Condensed Regular and SemiBold.
func FontSet() evaui.FontSet {
	return evaui.FontSet{
		Regular:      fyne.NewStaticResource("BarlowCondensed-Regular.ttf", regularTTF),
		SemiBold:     fyne.NewStaticResource("BarlowCondensed-SemiBold.ttf", semiBoldTTF),
		BaseTextSize: 20,
	}
}

