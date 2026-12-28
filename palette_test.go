package main

import (
	"testing"

	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/ui"

	"kero/internal/proto"
	"kero/locales"
)

// The palette finds commands by their keywords and English names, in a
// language whose titles have neither.
func TestPaletteKeywords(t *testing.T) {
	a := testApp(t)
	tt := ui.NewTester(a.view, 1100, 640)
	i18n.SetLocaleFunc(func() string { return "zh-Hans" })
	t.Cleanup(func() { i18n.SetLocaleFunc(nil) })
	a.openPalette()
	tt.Frame()
	for query, want := range map[string]string{
		"browser":  locales.In("zh-Hans").ActionNewBrowser(),
		"adblock":  locales.In("zh-Hans").PaletteSettingsPage(locales.In("zh-Hans").PageBrowser()),
		"maximize": locales.In("zh-Hans").ActionZoomPane(),
	} {
		a.pal.query = ""
		tt.Frame()
		tt.Type(query)
		tt.Frame()
		if !tt.HasText(want) {
			t.Errorf("%q finds no %q; texts %q", query, want, tt.Texts())
		}
	}
	// Keywords match by their starts, not as letters strewn through them.
	if keywords("bsr", actionWords["pane.browser"]) >= 0 {
		t.Error("keywords matched letters in order")
	}
}

// The palette offers the modes of Keep computer awake, found by their
// English names in any language, but for the one it is in.
func TestPaletteKeepAwake(t *testing.T) {
	a := testApp(t)
	tt := ui.NewTester(a.view, 1100, 640)
	i18n.SetLocaleFunc(func() string { return "zh-Hans" })
	t.Cleanup(func() { i18n.SetLocaleFunc(nil) })
	zh := locales.In("zh-Hans")
	title := func(mode string) string { return zh.AwakeTitle() + ": " + awakeModeIn(zh, mode) }
	offers := func(mode string) *paletteItem {
		for _, it := range a.paletteItems() {
			if it.title == title(mode) {
				return &it
			}
		}
		return nil
	}
	a.openPalette()
	tt.Frame()
	tt.Type("while agents")
	tt.Frame()
	if !tt.HasText(title(awakeAgents)) {
		t.Errorf("no %q found; texts %q", title(awakeAgents), tt.Texts())
	}
	if offers(awakeOff) != nil {
		t.Error("the palette offers the mode it is in")
	}
	offers(awakeAgents).run()
	if a.set.KeepAwake != awakeAgents {
		t.Errorf("the mode is %q, want %q", a.set.KeepAwake, awakeAgents)
	}
	if offers(awakeAgents) != nil || offers(awakeOff) == nil {
		t.Error("the palette's modes did not follow the choice")
	}
}

// The wheel scrolls the palette's list away from the one chosen.
func TestPaletteScrolls(t *testing.T) {
	a := testApp(t)
	tt := ui.NewTester(a.view, 1100, 900)
	a.openPalette()
	tt.Frame()
	r, ok := tt.Find(a.paletteItems()[3].title)
	if !ok {
		t.Fatalf("no commands shown; texts %q", tt.Texts())
	}
	tt.Scroll(r.X+20, r.Y, 0, 300)
	tt.Frame()
	tt.Frame()
	if y := a.pal.scroll.Y; y < 100 {
		t.Errorf("the wheel scrolled the palette to %g, want 300", y)
	}
}

// Return presses the action of a confirmation, though Cancel comes first.
func TestConfirmReturnRunsAction(t *testing.T) {
	a := testApp(t)
	tt := ui.NewTester(a.view, 1100, 640)
	ran := false
	a.confirm = &confirmation{
		open:   true,
		title:  "Close this pane?",
		detail: "claude is still running in it.",
		action: "Close Pane",
		run:    func() { ran = true },
	}
	tt.Frame()
	if !tt.Focused("Close Pane") {
		t.Fatal("the action button does not have the focus")
	}
	tt.Key(0, ui.KeyEnter)
	if !ran || a.confirm != nil {
		t.Fatalf("Return ran the action %v and left the confirmation %v", ran, a.confirm)
	}
}

// Escape cancels a confirmation.
func TestConfirmEscapeCancels(t *testing.T) {
	a := testApp(t)
	tt := ui.NewTester(a.view, 1100, 640)
	ran := false
	a.confirm = &confirmation{
		open:   true,
		title:  "Close this pane?",
		detail: "claude is still running in it.",
		action: "Close Pane",
		run:    func() { ran = true },
	}
	tt.Frame()
	tt.Key(0, ui.KeyEscape)
	if ran || a.confirm != nil {
		t.Fatalf("Escape ran the action %v and left the confirmation %v", ran, a.confirm)
	}
}

// A space of the query is no letter of the item's: it takes none, which
// it did, so a query with a space of its own found nothing.
func TestFuzzySkipsQuerySpaces(t *testing.T) {
	for _, c := range []struct{ query, s string }{
		{"a b", "ab"},
		{"new  session", "New Session"},
		{"split right", "Split Right"},
		{"my file", "myfile"},
	} {
		if got := fuzzy(c.query, c.s); got < 0 {
			t.Errorf("fuzzy(%q, %q) = %d, want a match", c.query, c.s, got)
		}
	}
	// What is no letter of the query in the item is still no match.
	if got := fuzzy("a b", "ac"); got != -1 {
		t.Errorf("fuzzy(%q, %q) = %d, want no match", "a b", "ac", got)
	}
}

// The palette finds the files of the Files tab's folder once the user
// types, by name before path, and opens one in the viewer, with the
// keyboard.
func TestPaletteFiles(t *testing.T) {
	a := testApp(t)
	tt := ui.NewTester(a.view, 1280, 720)
	long := "backend/src/main/java/com/example/enterprise/application/build/module/internal"
	open := func(query string) {
		t.Helper()
		a.openPalette()
		a.pal.files = paletteFiles{host: a.local(), session: "s1", pane: "a", root: "/tmp",
			list: []string{"auth/session.txt", "cmd/main.go", "internal/auth.go", "main.go", "vendor/github.com/a.go", long + "/UI.java"}}
		tt.Frame()
		if tt.HasText("auth.go") {
			t.Fatal("files show before the user types")
		}
		tt.Type(query)
		tt.Frame()
	}
	open("auth")
	if got := a.fileItems(); len(got) != 2 || got[0].title != "auth.go" || got[0].detail != "internal" {
		t.Fatalf("auth finds %+v", got)
	}
	if !tt.HasText("auth.go") {
		t.Fatalf("auth.go doesn't show; texts %q", tt.Texts())
	}
	shot(t, tt, "palette-files")

	open("ui")
	if got := a.fileItems(); len(got) == 0 || got[0].title != "UI.java" {
		t.Errorf("ui doesn't find UI.java in a long path: %+v", got)
	}
	open("github.com")
	file, _ := tt.Find("a.go")
	if browser, ok := tt.Find(locales.PaletteOpenInBrowser()); !ok || browser.Y > file.Y {
		t.Errorf("a folder named as the address comes before the browser: %v, %v", file, browser)
	}

	open("main.go")
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	tt.Frame()
	v := a.viewOf(a.session("s1"))
	if v == nil || v.file == nil || v.file.path != "/tmp/main.go" || v.file.rel != "main.go" {
		t.Fatalf("main.go opened %+v", v)
	}
	if a.pal.open || !a.side.focused {
		t.Errorf("the palette stayed open %v, the viewer has the keyboard %v", a.pal.open, a.side.focused)
	}
}

// A file of a Windows host opens by its path there.
func TestPaletteFilesWindows(t *testing.T) {
	a := testApp(t)
	w := &host{name: "win", info: proto.HostInfo{OS: "windows"}}
	a.pal.query = "auth"
	a.pal.files = paletteFiles{host: w, session: "s1", pane: "a", root: `C:\src`, list: []string{"internal/auth.go"}}
	a.fileItems()[0].run()
	if f := a.viewOf(a.session("s1")).file; f.path != `C:\src\internal\auth.go` || f.rel != "internal/auth.go" {
		t.Errorf("opened %q, %q", f.path, f.rel)
	}
}

// Return waits for the files, unless pressed again or on a row the user
// went to.
func TestPaletteReturnWaitsForFiles(t *testing.T) {
	for _, c := range []struct {
		name, query string
		keys        []ui.Key
		waits       bool
	}{
		{"once", "main.go", []ui.Key{ui.KeyEnter}, true},
		{"twice", "demo", []ui.Key{ui.KeyEnter, ui.KeyEnter}, false},
		{"on another row", "demo", []ui.Key{ui.KeyDown, ui.KeyEnter}, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			a := testApp(t)
			tt := ui.NewTester(a.view, 1280, 720)
			a.openPalette()
			a.pal.loading = true
			tt.Frame()
			tt.Type(c.query)
			tt.Frame()
			for _, k := range c.keys {
				tt.Key(0, k)
				tt.Frame()
			}
			if a.pal.open != c.waits {
				t.Fatalf("the palette is open: %v", a.pal.open)
			}
			if !c.waits {
				return
			}
			a.pal.loading = false
			a.pal.files = paletteFiles{host: a.local(), session: "s1", pane: "a", root: "/tmp", list: []string{"main.go"}}
			tt.Frame()
			tt.Frame()
			if v := a.viewOf(a.session("s1")); a.pal.open || v == nil || v.file == nil || v.file.rel != "main.go" {
				t.Errorf("Return didn't open the file as it came: %+v", v)
			}
		})
	}
}
