package main

import (
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/i18n"

	"kero/internal/proto"
	"kero/internal/settings"
	"kero/locales"
)

// The modes of Keep computer awake (settings.KeepAwakeModes): off, the
// system's own sleep; on, kept awake while Kero runs; agents, kept awake
// while an agent of this machine's works.
const (
	awakeOff    = "off"
	awakeOn     = "on"
	awakeAgents = "agents"
)

// keepAwake holds the computer awake, or lets it sleep, as the mode and
// this machine's sessions ask, and its display on while it holds, if Keep
// display on asks, and a Mac awake with its lid closed, if Stay awake
// with the lid closed asks: a session of another host's working keeps
// that machine busy, not this one.
func (a *App) keepAwake() {
	hold := false
	switch a.set.KeepAwake {
	case awakeOn:
		hold = true
	case awakeAgents:
		hold = anyWorking(a.st.Sessions, func(id string) bool { return !a.hostOf(id).remote() })
	}
	a.awake.hold(hold, a.set.KeepDisplayOn)
	a.lid.hold(hold && a.set.KeepAwakeLidClosed)
}

// anyWorking tells whether a pane of the sessions local takes is Working.
// Every pane counts, not only the one the session's status comes from,
// which a pane waiting for the user, or one with output unread, is ahead
// of.
func anyWorking(sessions []proto.Session, local func(id string) bool) bool {
	for i := range sessions {
		s := &sessions[i]
		if !local(s.ID) {
			continue
		}
		for j := range s.Panes {
			if s.Panes[j].Status == proto.Working {
				return true
			}
		}
	}
	return false
}

// awakeModeName names a mode of Keep computer awake.
func awakeModeName(mode string) string { return awakeModeIn(locales.In(i18n.Locale()), mode) }

// awakeModeIn names a mode of Keep computer awake in the language of msgs.
func awakeModeIn(msgs locales.Messages, mode string) string {
	switch mode {
	case awakeOn:
		return msgs.AwakeOn()
	case awakeAgents:
		return msgs.AwakeAgents()
	}
	return msgs.AwakeOff()
}

// dockBadgeName names a mode of Badge the Dock icon.
func dockBadgeName(mode settings.DockBadge) string {
	return dockBadgeIn(locales.In(i18n.Locale()), mode)
}

// dockBadgeIn names a mode of Badge the Dock icon in the language of msgs.
func dockBadgeIn(msgs locales.Messages, mode settings.DockBadge) string {
	switch mode {
	case settings.DockBadgeWaitingUnread:
		return msgs.SetDockBadgeUnread()
	case settings.DockBadgeOff:
		return msgs.SetDockBadgeOff()
	}
	return msgs.SetDockBadgeWaiting()
}

// setKeepAwake chooses a mode of Keep computer awake, and saves it.
func (a *App) setKeepAwake(mode string) {
	s := a.set
	s.KeepAwake = mode
	a.applySettings(s)
}

// setKeepDisplayOn chooses whether the display stays on while the
// computer is kept awake, and saves it.
func (a *App) setKeepDisplayOn(on bool) {
	s := a.set
	s.KeepDisplayOn = on
	a.applySettings(s)
}

// setKeepAwakeLidClosed chooses whether a Mac kept awake stays awake with
// its lid closed on battery, and saves it.
func (a *App) setKeepAwakeLidClosed(on bool) {
	s := a.set
	s.KeepAwakeLidClosed = on
	a.applySettings(s)
}

// installLid installs the lid helper, as Stay awake with the lid closed
// turned on needs: away from the window, as it waits for the user's
// password. Turned down or failed, the setting goes back off.
func (a *App) installLid() {
	a.lidGen++
	gen := a.lidGen
	go func() {
		err := installLidHelper(locales.AwakeLidPrompt())
		a.update(func() { a.lidInstalled(gen, err) })
	}()
}

// lidInstalled takes the lid helper's install's end: the Mac kept awake
// with its lid closed now, or the setting back off, and why, but for a
// password the user didn't give. If the setting was turned off while the
// password dialog was open, a helper that just landed is removed.
func (a *App) lidInstalled(gen uint64, err error) {
	if err == nil {
		if !a.set.KeepAwakeLidClosed {
			removeLidHelper()
			return
		}
		a.keepAwake()
		return
	}
	if gen != a.lidGen || !a.set.KeepAwakeLidClosed {
		return
	}
	a.setKeepAwakeLidClosed(false)
	if err != errCanceled {
		a.ss.toast = locales.AwakeLidFailed(err.Error())
	}
}

// awakeCommands are the palette's commands of Keep computer awake: one for
// each mode but the one it is in.
func (a *App) awakeCommands() []paletteItem {
	en := locales.In("en")
	var cmds []paletteItem
	for _, mode := range settings.KeepAwakeModes {
		if mode == a.set.KeepAwake {
			continue
		}
		cmds = append(cmds, paletteItem{title: locales.AwakeTitle() + ": " + awakeModeName(mode),
			words: en.AwakeTitle() + " " + awakeModeIn(en, mode) + " keep-computer-awake sleep caffeinate", run: func() { a.setKeepAwake(mode) }})
	}
	return cmds
}

// awakeTrayItem is the tray menu's submenu of Keep computer awake, whose
// items pick the mode, and, where a hold can keep the display on, turn
// Keep display on on or off, while a mode keeps the computer awake.
func (a *App) awakeTrayItem() *mygo.MenuItem {
	var modes []*mygo.MenuItem
	for _, mode := range settings.KeepAwakeModes {
		modes = append(modes, &mygo.MenuItem{
			Label:   awakeModeName(mode),
			Type:    mygo.MenuItemRadio,
			Checked: a.set.KeepAwake == mode,
			Click:   func(*mygo.MenuItem, *mygo.Window) { a.update(func() { a.setKeepAwake(mode) }) },
		})
	}
	if awakeDisplay {
		modes = append(modes, mygo.Separator(), &mygo.MenuItem{
			Label:    locales.AwakeDisplay(),
			Type:     mygo.MenuItemCheckbox,
			Checked:  a.set.KeepDisplayOn,
			Disabled: a.set.KeepAwake == awakeOff,
			Click: func(it *mygo.MenuItem, _ *mygo.Window) {
				on := it.Checked
				a.update(func() { a.setKeepDisplayOn(on) })
			},
		})
	}
	return &mygo.MenuItem{Label: locales.AwakeTitle(), Submenu: modes}
}
