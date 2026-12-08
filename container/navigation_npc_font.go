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
	navigationStairTextColor fyne.ThemeColorName = "navigationStairText"
	navigationNPCTextColor   fyne.ThemeColorName = "navigationNPCText"
	ridingStatusTextColor    fyne.ThemeColorName = "ridingStatusText"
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
	case ridingStatusTextColor:
		return color.White
	case navigationStairTextColor:
		if variant == theme.VariantDark {
			return color.White
		}
	case navigationNPCTextColor:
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
	const chineseSample = "繁體中文"
	const arrows = "↑↗→↘↓↙←↖"
	regular := loadWindowsNavigationFont("msjh.ttc")
	bold := loadWindowsNavigationFont("msjhbd.ttc")
	if navigationFontHasGlyphs(regular, chineseSample+arrows) && navigationFontHasGlyphs(bold, arrows) {
		navigation.npcFont, navigation.stairFont = regular, bold
		application.Settings().SetTheme(navigation)
		return
	}
	if !navigationFontHasGlyphs(current.Font(fyne.TextStyle{Monospace: true}), chineseSample) {
		npcFont := loadWindowsNavigationFont("NotoSansTC-VF.ttf")
		if navigationFontHasGlyphs(npcFont, chineseSample) {
			navigation.npcFont = npcFont
		}
	}
	stairFont := loadWindowsNavigationFont("calibrib.ttf")
	if navigationFontHasGlyphs(stairFont, arrows) {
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
	const headerSize = 12
	const entrySize = 16
	if len(data) < 16 || binary.BigEndian.Uint32(data[8:12]) == 0 {
		return false
	}
	offset := uint64(binary.BigEndian.Uint32(data[12:16]))
	if offset+headerSize > uint64(len(data)) {
		return false
	}
	face := data[offset:]
	tableCount := int(binary.BigEndian.Uint16(face[4:6]))
	directorySize := headerSize + tableCount*entrySize
	if tableCount == 0 || directorySize > len(face) {
		return false
	}
	for i := headerSize; i < directorySize; i += entrySize {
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
