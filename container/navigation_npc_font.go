package container

import (
	"bytes"
	"encoding/binary"
	"image/color"
	"os"
	"path/filepath"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
	"github.com/go-text/typesetting/font"
)

const (
	NAVIGATIO1_2TAI1_2EX1_2OLOR fyne.ThemeColorName = "navigationStairText"
	NAVIGATION1_2X1_2OLOR       fyne.ThemeColorName = "navigationNPCText"
	RIDIN1_2TATU1_2EX1_2OLOR    fyne.ThemeColorName = "ridingStatusText"
)

// Fyne 2.4 ignores Bold for monospace text, so stair rows select their bold font with Symbol.
type navigationTheme struct {
	fyne.Theme
	npcFont   fyne.Resource
	stairFont fyne.Resource
}

func (t navigationTheme) Font(style fyne.TextStyle) fyne.Resource {
	if style.Symbol && t.stairFont != nil {
		return t.stairFont
	}
	if style.Monospace || style.Symbol {
		if t.npcFont != nil {
			return t.npcFont
		}
		return t.Theme.Font(fyne.TextStyle{Monospace: true})
	}
	return t.Theme.Font(style)
}

func (t navigationTheme) Color(name fyne.ThemeColorName, variant fyne.ThemeVariant) color.Color {
	switch name {
	case RIDIN1_2TATU1_2EX1_2OLOR:
		return color.White
	case NAVIGATIO1_2TAI1_2EX1_2OLOR:
		if variant == theme.VariantDark {
			return color.White
		}
	case NAVIGATION1_2X1_2OLOR:
		if variant == theme.VariantDark {
			return color.NRGBA{R: 0xA8, G: 0xA8, B: 0xA8, A: 0xFF}
		}
	default:
		return t.Theme.Color(name, variant)
	}
	return t.Theme.Color(theme.ColorNameForeground, variant)
}

func setNavigationTheme(application fyne.App) {
	current := application.Settings().Theme()
	if current == nil {
		current = theme.DefaultTheme()
	}
	navigation := navigationTheme{Theme: current}
	const CHINES1_2AMPLE = "繁體中文"
	const ARROWS = "↑↗→↘↓↙←↖"
	regular := loadWindowsNavigationFont("msjh.ttc")
	bold := loadWindowsNavigationFont("msjhbd.ttc")
	if navigationFontHasGlyphs(regular, CHINES1_2AMPLE+ARROWS) && navigationFontHasGlyphs(bold, ARROWS) {
		navigation.npcFont, navigation.stairFont = regular, bold
		application.Settings().SetTheme(navigation)
		return
	}
	if !navigationFontHasGlyphs(current.Font(fyne.TextStyle{Monospace: true}), CHINES1_2AMPLE) {
		npcFont := loadWindowsNavigationFont("NotoSansTC-VF.ttf")
		if navigationFontHasGlyphs(npcFont, CHINES1_2AMPLE) {
			navigation.npcFont = npcFont
		}
	}
	stairFont := loadWindowsNavigationFont("calibrib.ttf")
	if navigationFontHasGlyphs(stairFont, ARROWS) {
		navigation.stairFont = stairFont
	}
	application.Settings().SetTheme(navigation)
}

func loadWindowsNavigationFont(name string) fyne.Resource {
	windowsDir := os.Getenv("WINDIR")
	if windowsDir == "" {
		return nil
	}
	data, err := os.ReadFile(filepath.Join(windowsDir, "Fonts", name))
	if err != nil {
		return nil
	}
	if bytes.HasPrefix(data, []byte("ttcf")) && !selectFirstNavigationFont(data) {
		return nil
	}
	return fyne.NewStaticResource(name, data)
}

// Fyne expects a single font. The collection's table offsets already refer to
// the start of the file, so moving the first directory leaves its tables intact.
func selectFirstNavigationFont(data []byte) bool {
	const HEADE1_2IZE = 12
	const ENTR1_2IZE = 16
	if len(data) < 16 || binary.BigEndian.Uint32(data[8:12]) == 0 {
		return false
	}
	offset := uint64(binary.BigEndian.Uint32(data[12:16]))
	if offset+HEADE1_2IZE > uint64(len(data)) {
		return false
	}
	face := data[offset:]
	tableCount := int(binary.BigEndian.Uint16(face[4:6]))
	directorySize := HEADE1_2IZE + tableCount*ENTR1_2IZE
	if tableCount == 0 || directorySize > len(face) {
		return false
	}
	for i := HEADE1_2IZE; i < directorySize; i += ENTR1_2IZE {
		start := uint64(binary.BigEndian.Uint32(face[i+8 : i+12]))
		size := uint64(binary.BigEndian.Uint32(face[i+12 : i+16]))
		if start < uint64(directorySize) || start+size > uint64(len(data)) {
			return false
		}
	}
	copy(data, face[:directorySize])
	return true
}

func navigationFontHasGlyphs(resource fyne.Resource, glyphs string) bool {
	if resource == nil {
		return false
	}
	face, err := font.ParseTTF(bytes.NewReader(resource.Content()))
	if err != nil {
		return false
	}
	for _, letter := range glyphs {
		if glyph, ok := face.NominalGlyph(letter); !ok || glyph == 0 {
			return false
		}
	}
	return true
}
