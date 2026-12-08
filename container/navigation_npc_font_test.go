package container

import (
	"image/color"
	"os"
	"path/filepath"
	"testing"

	"fyne.io/fyne/v2"
	fynetest "fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/theme"
)

func TestNavigationThemeSelectsFontsOnlyForNavigationStyles(t *testing.T) {
	base := theme.DefaultTheme()
	resource := fyne.NewStaticResource("npc-font", nil)
	stairs := fyne.NewStaticResource("stair-font", nil)
	navTheme := navigationTheme{Theme: base, npcFont: resource, stairFont: stairs}
	if got := navTheme.Font(fyne.TextStyle{Monospace: true}); got != resource {
		t.Fatalf("NPC font = %v, want the font resource", got)
	}
	if got := navTheme.Font(fyne.TextStyle{Symbol: true}); got != stairs {
		t.Fatalf("stair font = %v, want the bold font resource", got)
	}
	for _, style := range []fyne.TextStyle{{}, {Bold: true}, {Italic: true}} {
		if navTheme.Font(style) != base.Font(style) {
			t.Fatalf("regular application font changed for style %+v", style)
		}
	}
}

func TestNavigationStairFontReachesFyneRenderer(t *testing.T) {
	app := fynetest.NewApp()
	defer app.Quit()
	app.Settings().SetTheme(navigationTheme{
		Theme:     theme.DefaultTheme(),
		npcFont:   theme.DefaultTextMonospaceFont(),
		stairFont: theme.DefaultTextBoldFont(),
	})

	const sample = "iiiiiiii"
	const size = 16
	stairs := fyne.MeasureText(sample, size, fyne.TextStyle{Symbol: true}).Width
	bold := fyne.MeasureText(sample, size, fyne.TextStyle{Bold: true}).Width
	npcs := fyne.MeasureText(sample, size, fyne.TextStyle{Monospace: true}).Width
	if stairs <= 0 || stairs != bold || stairs == npcs {
		t.Fatalf("rendered widths: stairs=%v, bold=%v, NPCs=%v", stairs, bold, npcs)
	}
}

func TestInstalledNavigationUsesJhengHeiPair(t *testing.T) {
	const regular = "msjh.ttc"
	const bold = "msjhbd.ttc"
	for _, name := range []string{regular, bold} {
		if _, err := os.Stat(filepath.Join(os.Getenv("WINDIR"), "Fonts", name)); os.IsNotExist(err) {
			t.Skipf("Windows font %s is not installed", name)
		}
	}
	app := fynetest.NewApp()
	defer app.Quit()
	setNavigationTheme(app)

	npcFont := theme.TextMonospaceFont()
	stairFont := theme.SymbolFont()
	if npcFont.Name() != regular || stairFont.Name() != bold {
		t.Fatalf("Fyne selected %q and %q, want regular and bold Microsoft JhengHei", npcFont.Name(), stairFont.Name())
	}
	const sample = "↑↗→↘↓↙←↖ 繁體中文"
	if !navigationFontHasGlyphs(npcFont, sample) || !navigationFontHasGlyphs(stairFont, sample) {
		t.Fatal("a Microsoft JhengHei face is missing navigation text glyphs")
	}
}

func TestNavigationTextColors(t *testing.T) {
	base := theme.DefaultTheme()
	navTheme := navigationTheme{Theme: base}
	if got := navTheme.Color(NAVIGATION_STAIR_TEXT_COLOR, theme.VariantDark); got != color.White {
		t.Fatalf("dark-theme stair text color = %v, want white", got)
	}
	if got, want := navTheme.Color(NAVIGATION_NPC_TEXT_COLOR, theme.VariantDark), (color.NRGBA{R: 0xA8, G: 0xA8, B: 0xA8, A: 0xFF}); got != want {
		t.Fatalf("dark-theme NPC text color = %v, want %v", got, want)
	}
	for _, name := range []fyne.ThemeColorName{NAVIGATION_STAIR_TEXT_COLOR, NAVIGATION_NPC_TEXT_COLOR} {
		if got, want := navTheme.Color(name, theme.VariantLight), base.Color(theme.ColorNameForeground, theme.VariantLight); got != want {
			t.Errorf("light-theme %s = %v, want %v", name, got, want)
		}
	}
}
