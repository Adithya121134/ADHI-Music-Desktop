package m3

import (
	_ "embed"
	"sync"

	"github.com/egoist/mygo/ui"
)

//go:embed assets/adhi_logo_gold.png
var adhiLogoGoldPNG []byte

var decodedADHILogo = sync.OnceValue(func() ui.ImageSource {
	src, err := ui.DecodeImage(adhiLogoGoldPNG)
	if err != nil {
		return nil
	}
	return src
})

// Logo renders the official ADHI Music A + treble-clef emblem without stretching or cropping.
func Logo(c *ui.Context, size float32) ui.Element {
	if src := decodedADHILogo(); src != nil {
		return ui.Image(c, src).Size(size, size).Shrink(0)
	}
	return EmphasizedText(c, TitleMedium, "A").TextColor(Of(c).Scheme.Primary)
}
