package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/ui"

	"kero/internal/actions"
	"kero/internal/settings"

	"kero/locales"
)

func TestOpenTargetSettingsUI(t *testing.T) {
	a := testApp(t)
	a.ss.draft = map[string]string{}
	a.ss.page = "general"
	tt := ui.NewTester(a.settingsView, 900, 1000)
	tt.Frame()
	shot(t, tt, "settings-open-targets")
	for _, label := range []string{locales.SetLinkOpenTarget(), locales.SetFileOpenTarget()} {
		if !tt.HasText(label) {
			t.Fatalf("missing setting %s", label)
		}
	}
	for _, query := range []string{"link-open-target", "file-open-target"} {
		if len(searchResults(query, a.set.Shortcuts)["general"]) == 0 {
			t.Fatalf("not searchable: %s", query)
		}
	}
	tt.Frame()
}

// Each opening preference is independently selectable and survives reload.
func TestOpenTargetSettingsChoices(t *testing.T) {
	a := testApp(t)
	a.ss.draft = map[string]string{}
	a.ss.page = "general"
	tt := ui.NewTester(a.settingsView, 900, 1000)
	choose := func(query, label string, key ui.Key) {
		t.Helper()
		a.ss.query = query
		for range 3 {
			tt.Frame()
		}
		r, ok := tt.Find(label)
		if !ok {
			t.Fatalf("missing %s", label)
		}
		// The popup sits at the right edge of the setting's row.
		tt.ClickAt(800, r.Y+r.H/2)
		tt.Frame()
		tt.Key(0, key)
		tt.Key(0, ui.KeyEnter)
		for range 3 {
			tt.Frame()
		}
	}
	check := func(link, file string) {
		t.Helper()
		if a.set.LinkOpenTarget != link || a.set.FileOpenTarget != file {
			t.Fatalf("current targets: %s, %s; want %s, %s", a.set.LinkOpenTarget, a.set.FileOpenTarget, link, file)
		}
		saved := settings.Load()
		if saved.LinkOpenTarget != link || saved.FileOpenTarget != file {
			t.Fatalf("saved targets: %s, %s; want %s, %s", saved.LinkOpenTarget, saved.FileOpenTarget, link, file)
		}
	}
	choose("link-open-target", locales.SetLinkOpenTarget(), ui.KeyDown)
	check("kero", "system")
	choose("file-open-target", locales.SetFileOpenTarget(), ui.KeyDown)
	check("kero", "kero")
	choose("link-open-target", locales.SetLinkOpenTarget(), ui.KeyUp)
	check("system", "kero")
	// A new app reads the choices from disk, not the old UI's state.
	reloaded := newApp()
	if reloaded.set.LinkOpenTarget != "system" || reloaded.set.FileOpenTarget != "kero" {
		t.Fatal("opening preferences did not survive a new app")
	}
	choose("file-open-target", locales.SetFileOpenTarget(), ui.KeyUp)
	check("system", "system")
}

// Every page builds, and shows its settings.
func TestSettingsPages(t *testing.T) {
	a := testApp(t)
	a.ss.draft = map[string]string{}
	tt := ui.NewTester(a.settingsView, 820, 900)
	want := map[string]string{
		"general": "Restore sessions after a restart", "appearance": "Translucent window", "terminal": "Line height",
		"shell": "Scrollback", "notifications": "A session needs me", "keyboard": "Split Right",
		"agents": "Let commands drive this window", "hosts": "Experimental", "advanced": "Background service",
	}
	for _, p := range settingsPages {
		if p.id == "notifications" {
			continue // asks the system whether it can notify: needs the app
		}
		a.ss.page = p.id
		tt.Frame()
		if !tt.HasText(want[p.id]) {
			t.Errorf("page %s: no %q; texts %q", p.id, want[p.id], tt.Texts())
		}
		if p.id != "hosts" && tt.HasText("Experimental") {
			t.Errorf("page %s is tagged experimental", p.id)
		}
		shot(t, tt, "settings-"+p.id)
	}
}

func TestEnvironmentCanBeDisabledAndEnabled(t *testing.T) {
	a := testApp(t)
	a.ss.draft = map[string]string{}
	a.ss.page = "shell"
	a.set.Env = []string{"EXAMPLE=first", "OTHER=second"}
	tt := ui.NewTester(a.settingsView, 820, 1200)
	tt.Frame()
	if err := tt.Click(locales.SetEnvironment() + ": EXAMPLE=first"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !slices.Equal(a.set.Env, []string{"OTHER=second"}) || !slices.Equal(a.set.DisabledEnv, []string{"EXAMPLE=first"}) {
		t.Fatalf("env %q, disabled %q", a.set.Env, a.set.DisabledEnv)
	}
	if err := tt.Click(locales.SetEnvironment() + ": EXAMPLE=first"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !slices.Equal(a.set.Env, []string{"OTHER=second", "EXAMPLE=first"}) || len(a.set.DisabledEnv) != 0 {
		t.Fatalf("after enabling: env %q, disabled %q", a.set.Env, a.set.DisabledEnv)
	}

	// Two entries of one name are told apart by their value, so each
	// switch moves its own entry and not the first of the name.
	a.set.Env = []string{"API=old", "OTHER=second"}
	a.set.DisabledEnv = []string{"API=new"}
	tt.Frame()
	if err := tt.Click(locales.SetEnvironment() + ": API=new"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !slices.Equal(a.set.Env, []string{"API=old", "OTHER=second", "API=new"}) || len(a.set.DisabledEnv) != 0 {
		t.Fatalf("after enabling API=new: env %q, disabled %q", a.set.Env, a.set.DisabledEnv)
	}
	if err := tt.Click(locales.SetEnvironment() + ": API=old"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !slices.Equal(a.set.Env, []string{"OTHER=second", "API=new"}) || !slices.Equal(a.set.DisabledEnv, []string{"API=old"}) {
		t.Fatalf("after disabling API=old: env %q, disabled %q", a.set.Env, a.set.DisabledEnv)
	}
}

// Identical entries share a value, so their labels are told apart by a
// count of which one this is.
func TestEnvironmentLabelsIdenticalEntriesApart(t *testing.T) {
	a := testApp(t)
	a.ss.draft = map[string]string{}
	a.ss.page = "shell"
	a.set.Env = []string{"DUP=x"}
	a.set.DisabledEnv = []string{"DUP=x"}
	tt := ui.NewTester(a.settingsView, 820, 1200)
	tt.Frame()
	if err := tt.Click(locales.SetEnvironment() + ": DUP=x (2)"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !slices.Equal(a.set.Env, []string{"DUP=x", "DUP=x"}) || len(a.set.DisabledEnv) != 0 {
		t.Fatalf("env %q, disabled %q", a.set.Env, a.set.DisabledEnv)
	}
}

func TestFontWeightShowsTheCurrentValue(t *testing.T) {
	a := testApp(t)
	a.ss.draft = map[string]string{}
	a.ss.page = "terminal"
	a.set.FontWeight = 700
	tt := ui.NewTester(a.settingsView, 820, 900)
	tt.Frame()
	if !tt.HasText("700") {
		t.Errorf("weight 700 is not named; texts %q", tt.Texts())
	}
}

// A shortcut is typed into its chip, saved, and takes the keys from the
// action that had them.
func TestRecordShortcut(t *testing.T) {
	a := testApp(t)
	a.ss.draft = map[string]string{}
	a.ss.page = "keyboard"
	tt := ui.NewTester(a.settingsView, 820, 1100)
	tt.Frame()
	if err := tt.Click("Shortcut for Split Right"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	// Split Down's keys.
	mods, key, accel := ui.Super|ui.Shift, ui.KeyD, "CmdOrCtrl+Shift+D"
	if runtime.GOOS != "darwin" {
		mods, key, accel = ui.Alt|ui.Shift, ui.KeyMinus, "Alt+Shift+-"
	}
	tt.Key(mods, key)
	tt.Frame()
	tt.Frame()
	if got := a.set.Shortcuts["pane.split.right"]; got != accel {
		t.Fatalf("Split Right's shortcut %q", got)
	}
	down, _ := actions.Find("pane.split.down")
	if got := actions.Keys(down, a.set.Shortcuts); got != "" {
		t.Errorf("Split Down kept its keys: %q", got)
	}
	// The keys are not written down as unbound: Split Right holds them
	// now, and Split Down has them again when it lets them go.
	if got, ok := a.set.Shortcuts["pane.split.down"]; ok {
		t.Errorf("Split Down's keys are written down: %q", got)
	}
	if !tt.HasText(actions.Glyphs(accel) + " was Split Down’s: it has none now.") {
		t.Errorf("no word of the conflict; texts %q", tt.Texts())
	}
	if saved := settings.Load(); saved.Shortcuts["pane.split.right"] != accel {
		t.Errorf("not saved: %v", saved.Shortcuts)
	}
	if got, ok := settings.Load().Shortcuts["pane.split.down"]; ok {
		t.Errorf("Split Down's keys are saved: %q", got)
	}
	shot(t, tt, "settings-keyboard-recorded")
}

// The action that took the keys takes them for as long as it holds them:
// when it lets them go, the other action has its own again.
func TestShortcutTakenComesBack(t *testing.T) {
	a := testApp(t)
	down, _ := actions.Find("pane.split.down")
	right, _ := actions.Find("pane.split.right")
	a.setShortcut(right.ID, down.Keys)
	if got := actions.Keys(down, a.set.Shortcuts); got != "" {
		t.Fatalf("Split Down kept its keys: %q", got)
	}
	// Split Right lets the keys go: it has its own default now.
	a.setShortcut(right.ID, right.Keys)
	if got := actions.Keys(down, a.set.Shortcuts); got != down.Keys {
		t.Errorf("Split Down did not get its keys back: %q", got)
	}
}

// The keys the user gave an action away with are its own: the action has
// none, and takes none back when the action that holds them lets them go.
func TestShortcutUnboundStaysUnbound(t *testing.T) {
	a := testApp(t)
	down, _ := actions.Find("pane.split.down")
	right, _ := actions.Find("pane.split.right")
	a.setShortcut(down.ID, "")
	if got := actions.Keys(down, a.set.Shortcuts); got != "" {
		t.Fatalf("Split Down has keys: %q", got)
	}
	// Another action takes the keys Split Down had.
	a.setShortcut(right.ID, down.Keys)
	if got := actions.Keys(down, a.set.Shortcuts); got != "" {
		t.Errorf("Split Down got keys: %q", got)
	}
	// The taker lets them go: Split Down, which the user unbound, has none.
	a.setShortcut(right.ID, right.Keys)
	if got := actions.Keys(down, a.set.Shortcuts); got != "" {
		t.Errorf("Split Down got its keys back: %q", got)
	}
}

// A shortcut needs a modifier, unless it is a function key: the letter
// F is not one, and a shortcut of it would take the plain F keypress
// everywhere, as a menu's accelerator does.
func TestRecordShortcutLetterFNeedsAModifier(t *testing.T) {
	a := &App{}
	act, ok := actions.Find("session.new")
	if !ok {
		t.Fatal("no such action")
	}
	a.recordKey(act, 0, ui.KeyF)
	if got := a.set.Shortcuts["session.new"]; got != "" {
		t.Errorf("the letter F was recorded as a shortcut: %q", got)
	}
	if a.ss.notice == "" {
		t.Error("no word that the shortcut needs a modifier")
	}
	// A function key is one.
	a.recordKey(act, 0, ui.KeyF1)
	if got := a.set.Shortcuts["session.new"]; got != "F1" {
		t.Errorf("F1 was recorded as %q", got)
	}
}

// A choice made in a segmented control stays, and is saved.
func TestSegmentedChoiceSticks(t *testing.T) {
	a := testApp(t)
	a.ss.page = "appearance"
	tt := ui.NewTester(a.settingsView, 820, 640)
	tt.Frame()
	if err := tt.Click("Light"); err != nil {
		t.Fatal(err)
	}
	for range 3 {
		tt.Frame()
	}
	if a.set.Appearance != "light" {
		t.Fatalf("appearance %q after choosing Light", a.set.Appearance)
	}
	if got := settings.Load().Appearance; got != "light" {
		t.Fatalf("saved appearance %q", got)
	}
	if err := tt.Click("System"); err != nil {
		t.Fatal(err)
	}
	for range 3 {
		tt.Frame()
	}
	if a.set.Appearance != "system" || settings.Load().Appearance != "system" {
		t.Fatalf("appearance %q, saved %q, after choosing System", a.set.Appearance, settings.Load().Appearance)
	}
}

// A theme is chosen for light windows and for dark ones apart, colors
// each, and is saved.
func TestThemePerAppearance(t *testing.T) {
	a := testApp(t)
	a.ss.draft = map[string]string{}
	a.ss.page = "appearance"
	tt := ui.NewTester(a.settingsView, 820, 1400)
	tt.Frame()
	for _, tile := range []string{"Paper, Light windows", "Dusk, Dark windows"} {
		if err := tt.Click(tile); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
	}
	if a.set.LightTheme != "paper" || a.set.DarkTheme != "dusk" {
		t.Fatalf("themes %q and %q, want paper and dusk", a.set.LightTheme, a.set.DarkTheme)
	}
	if light, dark := a.termThemes(); light != keroLook("paper", false).term || dark != keroLook("dusk", true).term {
		t.Error("the terminals do not take the themes chosen")
	}
	if saved := settings.Load(); saved.LightTheme != "paper" || saved.DarkTheme != "dusk" {
		t.Errorf("saved %q and %q", saved.LightTheme, saved.DarkTheme)
	}
	shot(t, tt, "theme-per-appearance")
}

// Dark pages, and the plain background, for a look ($KERO_SHOTS).
func TestDarkShots(t *testing.T) {
	a := testApp(t)
	tt := ui.NewTester(a.settingsView, 820, 640)
	tt.SetDark(true)
	for _, p := range []string{"advanced", "terminal", "appearance"} {
		a.ss.page = p
		tt.Frame()
		shot(t, tt, "dark-"+p)
	}
	a.set.LightTheme, a.set.DarkTheme = "plain", "plain"
	a.applied = a.set.Clone()
	main := ui.NewTester(a.view, 1000, 560)
	main.SetDark(true)
	main.Frame()
	main.Advance(time.Second) // colors ease from the light frame's
	main.Frame()
	shot(t, main, "dark-plain-main")
}

// The segmented control, light and dark, for a look ($KERO_SHOTS).
func TestSegmentedShots(t *testing.T) {
	for _, dark := range []bool{false, true} {
		a := testApp(t)
		a.ss.page = "appearance"
		a.set.Appearance = "light"
		a.applied = a.set.Clone()
		tt := ui.NewTester(a.settingsView, 820, 240)
		tt.SetDark(dark)
		tt.Frame()
		tt.Advance(time.Second)
		tt.Frame()
		name := "segmented-light"
		if dark {
			name = "segmented-dark"
		}
		shot(t, tt, name)
	}
}

// The pop-up button with its menu open, and a focused field, light and
// dark ($KERO_SHOTS).
func TestControlShots(t *testing.T) {
	for _, dark := range []bool{false, true} {
		a := testApp(t)
		a.ss.page = "shell"
		tt := ui.NewTester(a.settingsView, 820, 520)
		tt.SetDark(dark)
		tt.Frame()
		tt.Advance(time.Second)
		if err := tt.Click("4 MB"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		tt.Advance(time.Second)
		tt.Frame()
		if !tt.HasText("64 MB") {
			t.Fatalf("the scrollback menu did not open; texts %q", tt.Texts())
		}
		name := map[bool]string{false: "light", true: "dark"}[dark]
		shot(t, tt, "controls-menu-"+name)
		tt.Key(0, ui.KeyDown)
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		if a.set.Scrollback != 16 {
			t.Errorf("chose scrollback %d, want 16", a.set.Scrollback)
		}
		if err := tt.Click("NAME=value"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		tt.Advance(time.Second)
		tt.Frame()
		shot(t, tt, "controls-field-"+name)
	}
}

// The line height slider: a click on its track sets it ($KERO_SHOTS).
func TestSlider(t *testing.T) {
	for _, dark := range []bool{false, true} {
		a := testApp(t)
		a.ss.page = "terminal"
		tt := ui.NewTester(a.settingsView, 820, 640)
		tt.SetDark(dark)
		tt.Frame()
		tt.Advance(time.Second)
		tt.Frame()
		shot(t, tt, "slider-"+map[bool]string{false: "light", true: "dark"}[dark])
		label, ok := tt.Find("1.22×")
		if !ok {
			t.Fatalf("no line height; texts %q", tt.Texts())
		}
		// The slider ends 8 DIPs left of its label: near its end, 2×.
		tt.ClickAt(label.X-16, label.Y+label.H/2)
		tt.Frame()
		tt.Frame()
		if a.set.LineHeight < 1.85 {
			t.Errorf("line height %v after a click near the slider's end", a.set.LineHeight)
		}
		// Held, the knob is a lens of glass. (The taller lines moved
		// the slider down.)
		label, _ = tt.Find("2.00×")
		tt.Press(label.X-16, label.Y+label.H/2)
		tt.Frame()
		tt.Advance(400 * time.Millisecond)
		tt.Frame()
		shot(t, tt, "slider-held-"+map[bool]string{false: "light", true: "dark"}[dark])
		tt.Release(label.X-16, label.Y+label.H/2)
		tt.Frame()
	}
}

// kero's font registers from the source tree, and the terminals take it
// by default ($KERO_SHOTS shows the preview in it).
func TestBundledFont(t *testing.T) {
	loadFonts()
	if !fontsLoaded {
		t.Fatal("the bundled fonts did not register")
	}
	a := testApp(t)
	if got := a.termFont().Family; got != bundledFont {
		t.Errorf("default terminal font %q, want %q", got, bundledFont)
	}
	a.set.FontFamily = "monospace"
	if got := a.termFont().Family; got != "monospace" {
		t.Errorf("System picked, terminal font %q", got)
	}
	a.set.FontFamily = ""
	a.ss.page = "terminal"
	tt := ui.NewTester(a.settingsView, 820, 320)
	tt.Frame()
	if !tt.HasText("JetBrains Mono Nerd Font") {
		t.Errorf("the picker does not show the bundled font; texts %q", tt.Texts())
	}
	shot(t, tt, "font-preview")
}

// A page scrolled under its header frosts there ($KERO_SHOTS).
func TestScrollEdgeShots(t *testing.T) {
	for _, dark := range []bool{false, true} {
		a := testApp(t)
		a.ss.page = "keyboard"
		tt := ui.NewTester(a.settingsView, 820, 520)
		tt.SetDark(dark)
		tt.Frame()
		tt.Advance(time.Second)
		tt.Frame()
		// The bar's bottom edge, over the card: no hairline at the top of
		// the page, one once scrolled.
		edgeRow := func() [3]uint8 {
			c := tt.Image().RGBAAt(600, cardGap+headerH-1)
			return [3]uint8{c.R, c.G, c.B}
		}
		top := edgeRow()
		card := tt.Image().RGBAAt(600, cardGap+headerH+2)
		if top != [3]uint8{card.R, card.G, card.B} {
			t.Errorf("dark %v: a hairline at the top of the page: %v over a card of %v", dark, top, card)
		}
		tt.Scroll(500, 300, 0, 130)
		tt.Frame()
		tt.Advance(time.Second)
		tt.Frame()
		if edgeRow() == top {
			t.Errorf("dark %v: no edge once scrolled", dark)
		}
		shot(t, tt, "scroll-edge-"+map[bool]string{false: "light", true: "dark"}[dark])
	}
}

// The sidebar's search finds settings by label, by their keys in the
// configuration file, and by other words; it shows only the pages with
// finds, the first of them when the page shown has none.
func TestSettingsSearch(t *testing.T) {
	a := testApp(t)
	a.ss.draft = map[string]string{}
	a.ss.page = "general"
	tt := ui.NewTester(a.settingsView, 820, 640)
	tt.Frame()
	tt.Key(ui.Cmd, ui.KeyF)
	tt.Frame()
	tt.Type("font-size")
	for range 3 {
		tt.Frame()
	}
	if a.ss.query != "font-size" {
		t.Fatalf("⌘F then typing: query %q", a.ss.query)
	}
	if a.ss.page != "terminal" || !searchHits["Size"] || searchHits["Font"] {
		t.Errorf("font-size: page %s, hits %v", a.ss.page, searchHits)
	}
	if tt.HasText("General") || !tt.HasText("Terminal") {
		t.Errorf("sidebar of pages without finds; texts %q", tt.Texts())
	}
	shot(t, tt, "settings-search-font-size")

	// Not the notifications page: it asks the system, which needs the app.
	for q, page := range map[string]string{"vibrancy": "appearance", "osc 52": "terminal", "split right": "keyboard", "kerod": "advanced", "remote-control": "agents", "fish": "shell"} {
		a.ss.query = q
		tt.Frame()
		if a.ss.page != page {
			t.Errorf("%q: page %s, want %s", q, a.ss.page, page)
		}
	}
	a.ss.query = "split right"
	tt.Frame()
	if !tt.HasText("Split Right") || tt.HasText("Split Down") {
		t.Errorf("keyboard page unfiltered; texts %q", tt.Texts())
	}
	shot(t, tt, "settings-search-keyboard")

	a.ss.query = "zzzz"
	tt.Frame()
	if !tt.HasText("No Results") {
		t.Errorf("no word of no results; texts %q", tt.Texts())
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if a.ss.query != "" || !tt.HasText("General") {
		t.Errorf("Escape: query %q", a.ss.query)
	}
}

// Pop-up buttons open their menu over themselves; the font and theme
// pickers search theirs ($KERO_SHOTS).
func TestPopupButtons(t *testing.T) {
	for _, dark := range []bool{false, true} {
		name := map[bool]string{false: "light", true: "dark"}[dark]
		a := testApp(t)
		a.ss.page = "terminal"
		tt := ui.NewTester(a.settingsView, 820, 900)
		tt.SetDark(dark)
		tt.Frame()
		tt.Advance(time.Second)
		shot(t, tt, "popup-rest-"+name)
		r, ok := tt.Find("Regular")
		if !ok {
			t.Fatalf("no weight button; texts %q", tt.Texts())
		}
		tt.Move(r.X+r.W/2, r.Y+r.H/2)
		tt.Advance(time.Second)
		tt.Frame()
		shot(t, tt, "popup-hover-"+name)
		tt.ClickAt(r.X+r.W/2, r.Y+r.H/2)
		tt.Frame()
		tt.Advance(time.Second)
		tt.Frame()
		if !tt.HasText("Semibold") {
			t.Fatalf("the weight menu did not open; texts %q", tt.Texts())
		}
		// The current item lies on the button.
		if got, ok := tt.Find("Medium"); !ok || got.Y > r.Y+r.H+menuItemH || got.Y < r.Y-r.H {
			t.Errorf("Medium at %v, the button at %v: the menu is not over it", got, r)
		}
		shot(t, tt, "popup-open-"+name)
		tt.Key(0, ui.KeyDown)
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		if a.set.FontWeight != 500 {
			t.Errorf("chose weight %d, want 500", a.set.FontWeight)
		}

		// The theme picker, under Appearance: typing filters, Return
		// chooses.
		a.ss.page = "appearance"
		tt.SetSize(820, 1400) // under both rows of themes
		tt.Frame()
		if err := tt.Click("None"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		tt.Advance(time.Second)
		tt.Frame()
		tt.Type("catppuccin mocha")
		tt.Frame()
		shot(t, tt, "popup-search-"+name)
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		if a.set.LightTheme != "Catppuccin Mocha" {
			t.Errorf("light theme %q, want Catppuccin Mocha", a.set.LightTheme)
		}
		if a.ss.menus["light"].open {
			t.Error("the theme menu stayed open")
		}

		// The font picker takes a font it does not list.
		a.ss.page = "terminal"
		tt.SetSize(820, 900)
		tt.Frame()
		if err := tt.Click("JetBrains Mono Nerd Font"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		tt.Type("Iosevka Term, Symbols Nerd Font")
		tt.Frame()
		if !tt.HasText("Use “Iosevka Term, Symbols Nerd Font”") {
			t.Errorf("no custom font offered; texts %q", tt.Texts())
		}
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		if a.set.FontFamily != "Iosevka Term, Symbols Nerd Font" {
			t.Errorf("font %q", a.set.FontFamily)
		}
	}
}

// A pop-up button's menu opens over it, its current item on the button,
// and stays in the window: near the window's bottom it moves up, where
// it once went above the button, and further up, cut off by the top.
func TestPopupMenuStaysInWindow(t *testing.T) {
	for _, h := range []int{900, 400} {
		a := testApp(t)
		a.ss.page = "terminal"
		a.set.FontSize = 15
		tt := ui.NewTester(a.settingsView, 820, h)
		tt.Frame()
		r, ok := tt.Find("15 pt")
		if !ok {
			t.Fatalf("h %d: no size button; texts %q", h, tt.Texts())
		}
		tt.ClickAt(r.X+r.W/2, r.Y+r.H/2)
		tt.Frame()
		tt.Advance(time.Second)
		tt.Frame()
		shot(t, tt, fmt.Sprintf("popup-size-%d", h))
		for _, item := range []string{"10 pt", "28 pt"} {
			got, ok := tt.Find(item)
			if !ok || got.Y < 0 || got.Y+got.H > float32(h) {
				t.Errorf("h %d: %s at %v, out of the window", h, item, got)
			}
		}
		items := 0
		for _, txt := range tt.Texts() {
			if txt == "15 pt" {
				items++
			}
		}
		if items < 2 {
			t.Fatalf("h %d: the menu did not open; texts %q", h, tt.Texts())
		}
		at, _ := tt.Find("12 pt")
		if h == 900 {
			// Room enough: 15 pt lies on the button, three items under 12 pt.
			if d := r.Y - (at.Y + 3*menuItemH); d < -4 || d > 4 {
				t.Errorf("h %d: 12 pt at %v, the button at %v: 15 pt is not on the button", h, at, r)
			}
		}
		tt.Key(0, ui.KeyEscape)
		tt.Frame()
	}
}

// The font menu offers every monospaced family installed, so a font
// installed with the system is there to pick.
func TestFontOptionsInstalled(t *testing.T) {
	opts := fontOptions()
	for _, want := range []string{fontChoices[0], locales.SetFontSystem(), "Monaco"} {
		if !slices.Contains(opts, want) {
			t.Errorf("%q is not offered", want)
		}
	}
	n := 0
	for _, f := range ui.FontFamilies() {
		if !f.Monospaced || f.Name == bundledFont {
			continue
		}
		n++
		if !slices.Contains(opts, f.Name) {
			t.Errorf("the installed monospaced family %q is not offered", f.Name)
		}
	}
	if n == 0 {
		t.Log("no system monospaced fonts to check")
	}
}

// The font menu names the system's font in the language the app shows
// now, as the menu's choice is read back, after the language changes.
func TestFontOptionsFollowLanguage(t *testing.T) {
	en := fontOptions()[1]
	i18n.SetLocaleFunc(func() string { return "zh-Hans" })
	t.Cleanup(func() { i18n.SetLocaleFunc(nil) })
	if got, want := fontOptions()[1], locales.SetFontSystem(); got != want || got == en {
		t.Errorf("the system's font is offered as %q, want %q", got, want)
	}
}

// The font menu stays in the window, however little room the window has
// below its button.
func TestSearchMenuStaysInWindow(t *testing.T) {
	for _, h := range []int{900, 420} {
		a := testApp(t)
		a.ss.page = "terminal"
		tt := ui.NewTester(a.settingsView, 820, h)
		tt.Frame()
		if err := tt.Click("JetBrains Mono Nerd Font"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		tt.Advance(time.Second)
		tt.Frame()
		shot(t, tt, fmt.Sprintf("search-menu-%d", h))
		for _, txt := range []string{"Search", "System"} {
			r, ok := tt.Find(txt)
			if !ok || r.Y < 0 || r.Y+r.H > float32(h) {
				t.Errorf("h %d: %s at %v, out of the window", h, txt, r)
			}
		}
		// The menu's bottom: the last item shown is inside the window.
		var low float32
		for _, f := range fontChoices {
			if r, ok := tt.Find(f); ok && r.Y > low {
				low = r.Y + r.H
			}
		}
		if low > float32(h) {
			t.Errorf("h %d: the menu runs to %g, past the window", h, low)
		}
	}
}

// Moving the pointer along a search menu highlights one item at a time,
// on the line between two items too.
func TestSearchMenuOneHighlight(t *testing.T) {
	a := testApp(t)
	a.ss.page = "terminal"
	tt := ui.NewTester(a.settingsView, 820, 900)
	tt.Frame()
	if err := tt.Click("JetBrains Mono Nerd Font"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()
	for _, f := range []string{"Monaco", "JetBrains Mono", "Fira Code", "Cascadia Code", "SF Mono"} {
		r, ok := tt.Find(f)
		if !ok {
			t.Fatalf("no %s; texts %q", f, tt.Texts())
		}
		// On the line between f and the item above it, which both rows
		// take for theirs.
		tt.Move(r.X+r.W/2, r.Y-(menuItemH-r.H)/2)
		for range 3 {
			tt.Frame()
		}
		if tt.FramePending() {
			t.Errorf("pointer by %s: the menu keeps building", f)
		}
		// One accent row: count the accent's pixels down the menu's left.
		lit, in := 0, false
		img := tt.Image()
		x := int(r.X) - 8
		for y := 0; y < img.Bounds().Dy(); y++ {
			cr, cg, cb, _ := img.At(x, y).RGBA()
			acc := cb>>8 > 200 && cr>>8 < 140 && cg>>8 < 160
			if acc && !in {
				lit++
			}
			in = acc
		}
		if lit != 1 {
			t.Errorf("pointer on %s: %d rows lit", f, lit)
		}
	}
}

// A search menu holds the window as macOS's do: the page does not scroll
// under it, and a press outside it closes it, going no further.
func TestSearchMenuIsModal(t *testing.T) {
	a := testApp(t)
	a.ss.page = "terminal"
	tt := ui.NewTester(a.settingsView, 820, 600)
	tt.Frame()
	open := func() {
		t.Helper()
		if err := tt.Click("JetBrains Mono Nerd Font"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		tt.Advance(time.Second)
		tt.Frame()
		if !a.ss.menus["font"].open {
			t.Fatal("the font menu did not open")
		}
	}
	open()
	tt.Scroll(400, 500, 0, 120)
	tt.Frame()
	if y := a.ss.scrolls["terminal"].Y; y != 0 {
		t.Errorf("the page scrolled %g under the menu", y)
	}
	if !a.ss.menus["font"].open {
		t.Error("the wheel closed the menu")
	}
	// The menu's own list still scrolls.
	before, _ := tt.Find("System")
	tt.Scroll(before.X+20, before.Y, 0, 120)
	tt.Frame()
	if after, ok := tt.Find("System"); ok && after.Y == before.Y {
		t.Error("the menu's list does not scroll")
	}
	// A press on the sidebar's General: the menu closes, the page stays.
	r, _ := tt.Find("General")
	tt.ClickAt(r.X+r.W/2, r.Y+r.H/2)
	tt.Frame()
	if a.ss.menus["font"].open {
		t.Error("a press outside left the menu open")
	}
	if a.ss.page != "terminal" {
		t.Errorf("the press outside the menu went on: page %s", a.ss.page)
	}
	// Closed, the page scrolls again.
	tt.Scroll(400, 500, 0, 120)
	tt.Frame()
	if a.ss.scrolls["terminal"].Y == 0 {
		t.Error("the page does not scroll once the menu closed")
	}
}

// A form's button stands as high as the field beside it, as Hosts' Add
// ($KERO_SHOTS).
func TestFieldButtonHeight(t *testing.T) {
	a := testApp(t)
	a.ss.page = "hosts"
	tt := ui.NewTester(a.settingsView, 820, 900)
	tt.Frame()
	shot(t, tt, "hosts-add")
	add, ok := tt.Find(locales.CommonAdd())
	if !ok {
		t.Fatalf("no Add; texts %q", tt.Texts())
	}
	name, ok := tt.Find(locales.SetHostNamePlaceholder("devbox"))
	if !ok {
		t.Fatal("no name field")
	}
	if add.H != controlH+2 || abs32(add.Y+add.H/2-(name.Y+name.H/2)) > 0.5 {
		t.Errorf("Add %+v beside the field %+v", add, name)
	}
	// The input is the whole field: 130 wide, as high as Add.
	if name.W != 130 || name.H != add.H {
		t.Errorf("the name's input is %+v, in a field of 130×%v", name, add.H)
	}
}

func abs32(f float32) float32 {
	if f < 0 {
		return -f
	}
	return f
}

// The filter lists under Block ads add up and save, and hide with it.
func TestAdListToggles(t *testing.T) {
	a := testApp(t)
	a.ss.page = "browser"
	tt := ui.NewTester(a.settingsView, 820, 1500)
	tt.Frame()
	flip := func(label string) {
		t.Helper()
		r, ok := tt.Find(label)
		if !ok {
			t.Fatalf("no row %q", label)
		}
		tt.ClickAt(752, r.Y+r.H/2) // its switch, at the row's end
		tt.Frame()
		tt.Frame()
	}
	flip("Peter Lowe's Ad and tracking server list")
	flip("EasyList")
	if want := []string{"easyprivacy", "peter-lowe"}; !slices.Equal(a.set.AdLists, want) || !slices.Equal(settings.Load().AdLists, want) {
		t.Fatalf("lists %q, saved %q, want %q", a.set.AdLists, settings.Load().AdLists, want)
	}
	flip("EasyPrivacy")
	flip("Peter Lowe's Ad and tracking server list")
	if got := settings.Load().AdLists; len(got) != 0 {
		t.Fatalf("no lists saved as %q", got)
	}
	a.set.BlockAds = false
	tt.Frame()
	if tt.HasText("EasyPrivacy") {
		t.Error("the lists show while Block ads is off")
	}
}

// The font features field keeps what it can read as it is submitted, and
// leaves a tag it can't in the field, unapplied ($KERO_SHOTS).
func TestFontFeaturesField(t *testing.T) {
	for _, dark := range []bool{false, true} {
		a := testApp(t)
		a.ss.page = "terminal"
		tt := ui.NewTester(a.settingsView, 820, 760)
		tt.SetDark(dark)
		tt.Frame()
		if err := tt.Click("ss01, cv05=2, -calt"); err != nil {
			t.Fatalf("no font features field: %v; texts %q", err, tt.Texts())
		}
		tt.Frame()
		tt.Type("ss01, cv05=2")
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		if want := []string{"ss01", "cv05=2"}; !slices.Equal(a.set.FontFeatures, want) {
			t.Fatalf("font-feature %q, want %q", a.set.FontFeatures, want)
		}
		tt.Advance(time.Second)
		tt.Frame()
		name := map[bool]string{false: "light", true: "dark"}[dark]
		shot(t, tt, "font-features-"+name)
		tt.Type(", ligatures")
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		if want := []string{"ss01", "cv05=2"}; !slices.Equal(a.set.FontFeatures, want) {
			t.Errorf("after a bad tag, font-feature %q, want %q", a.set.FontFeatures, want)
		}
		shot(t, tt, "font-features-bad-"+name)
	}
}

// With Custom, the general page names the folder new sessions start in,
// with a button to choose another.
func TestNewSessionFolderRow(t *testing.T) {
	a := testApp(t)
	a.ss.draft = map[string]string{}
	a.ss.page = "general"
	a.set.NewSessionDir, a.set.NewSessionPath = "custom", "~/Developer"
	tt := ui.NewTester(a.settingsView, 820, 420)
	tt.Frame()
	if !tt.HasText("Custom…") || !tt.HasText("~/Developer") || !tt.HasText("Choose…") {
		t.Errorf("texts %q", tt.Texts())
	}
	shot(t, tt, "settings-new-session-custom")
	a.set.NewSessionDir = "home"
	tt.Frame()
	if tt.HasText("Choose…") {
		t.Error("the folder row shows with home")
	}
}

// The Colors row names the directory mygo reads the user's Ghostty
// themes from: $XDG_CONFIG_HOME, on Windows %LOCALAPPDATA% when that is
// unset, else the home's .config, as Ghostty finds them.
func TestThemesDir(t *testing.T) {
	home, win := filepath.Join("/home", "me"), filepath.Join("C:", "Users", "me")
	themes := func(dir string) string {
		if dir == "" {
			return ""
		}
		return filepath.Join(dir, "ghostty", "themes")
	}
	// atHome is a path under home, shown from it.
	atHome := func(dir string) string { return "~" + strings.TrimPrefix(themes(dir), home) }
	for _, tt := range []struct {
		name                    string
		goos                    string
		xdg, localappdata, home string
		want                    string
	}{
		{"XDG_CONFIG_HOME", "linux", "/etc/xdg", win, home, themes("/etc/xdg")},
		{"XDG_CONFIG_HOME on Windows", "windows", "/etc/xdg", win, win, themes("/etc/xdg")},
		{"no XDG_CONFIG_HOME", "linux", "", win, home, atHome(filepath.Join(home, ".config"))},
		{"no XDG_CONFIG_HOME on macOS", "darwin", "", win, home, atHome(filepath.Join(home, ".config"))},
		{"LOCALAPPDATA on Windows", "windows", "", win, win, "~" + strings.TrimPrefix(themes(win), win)},
		{"LOCALAPPDATA unset on Windows", "windows", "", "", win, "~" + strings.TrimPrefix(themes(filepath.Join(win, ".config")), win)},
		{"a sibling of the home", "linux", filepath.Join("/home", "melissa", ".config"), win, home, themes(filepath.Join("/home", "melissa", ".config"))},
		{"no home", "linux", "", "", "", ""},
		{"no home on Windows", "windows", "", "", "", ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := themesDirFor(tt.goos, tt.xdg, tt.localappdata, tt.home); got != tt.want {
				t.Errorf("themes dir = %q, want %q", got, tt.want)
			}
		})
	}
	// themesDir takes the machine's own: its environment and its home.
	t.Setenv("XDG_CONFIG_HOME", filepath.Join("/etc", "xdg"))
	if got, want := themesDir(), themes(filepath.Join("/etc", "xdg")); got != want {
		t.Errorf("with XDG_CONFIG_HOME: %q, want %q", got, want)
	}
	t.Setenv("XDG_CONFIG_HOME", "")
	t.Setenv("HOME", home)
	if got, want := themesDir(), atHome(filepath.Join(home, ".config")); got != want {
		t.Errorf("without XDG_CONFIG_HOME: %q, want %q", got, want)
	}
}

// A setting that could not be saved is said in the Settings window,
// where the change was made: the main window's toast is behind it.
func TestSettingsSaveFailureIsSaidInTheSettingsWindow(t *testing.T) {
	a := testApp(t)
	a.ss.draft = map[string]string{}
	// A file where the configuration's folder should be: there is no
	// folder to write the configuration in.
	blocker := filepath.Join(t.TempDir(), "blocker")
	if err := os.WriteFile(blocker, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("KERO_CONFIG", filepath.Join(blocker, "config"))
	// A setting the window applies: the controls edit a.set, and what
	// changed applies and saves.
	a.set.Scrollback = 8
	tt := ui.NewTester(a.settingsView, 820, 900)
	tt.Frame()
	tt.Frame()
	if !tt.HasText("save the settings") {
		t.Errorf("the setting could not be saved, and the Settings window said nothing: %q", tt.Texts())
	}
}
