package main

import (
	"fmt"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"

	"kero/internal/git"
	"kero/internal/proto"

	"kero/locales"
)

// The right sidebar stands at the window's right edge, on its wash as the
// left sidebar does, with what the session's worktree is about, in tabs:
// Changes, the files the session's agent or the user changed, in their
// folders; Files, the worktree's tree (files.go). A file chosen in either
// opens in the viewer, a card beside the panes: Changes' as the diffs of
// them all, one after the other, scrolled to it; Files' as its text.

// The sidebar's tabs, as prefs.Side holds them, and the viewer's kinds.
const (
	sideChanges = "changes"
	sideFiles   = "files"
)

const (
	defaultSide = 420 // the viewer's width, as it first opens
	minSide     = 300
	minPanes    = 360 // the room the viewer leaves the panes
	splitWidth  = 760 // past which diff-layout auto shows diffs side by side
)

// sideState is the right sidebar's and the viewer's, beside the prefs
// that show them and size them.
type sideState struct {
	drag    float32 // the viewer's width as a drag of its edge began, 0 while none
	barDrag float32 // the sidebar's, as a drag of its edge began
	barW    float32 // the sidebar's width as it shows this frame, 0 while hidden
	// crowded tells that the window is too narrow for the sidebar beside
	// the cards (minCards), which it then leaves to them, shown as it is,
	// unless the user shows it anyway, forced, until the window widens.
	crowded, forced bool
	// rowW is the width of the row of the cards, the panes and the viewer,
	// this frame.
	rowW    float32
	edge    float32 // the cards' column's right padding this frame, none beside the sidebar
	focused bool    // the viewer has the keyboard: its Escape, its find
	changes changesState
	files   filesState
	// views are what the viewer shows, by session; backup what the app
	// keeps of them and of their edits not saved as it quits (backup.go).
	views  map[string]*sideView
	backup backupState
	// cf is the Changes tab's for this frame, which the sidebar's tree
	// and the viewer's diffs share (changesFrameOf).
	cf *changesFrame
	// theme is the diffs' colors, made again only as the window's
	// appearance or the terminals' themes change.
	theme    *editor.Theme
	themeKey string
}

// sideView is what a session's viewer shows: the diffs of Changes, or a
// file of Files; kind is "" while it is closed.
type sideView struct {
	kind string
	file *fileView // the file of Files it shows last
}

// changesState is the Changes tab's: the files changed since a base,
// each with its diff, one after the other in one scroll.
type changesState struct {
	base string // the base chosen: git.BaseTurn, BaseHead or BaseBranch
	// scope is the pane and base the list is of, and stamp what of its
	// worktree it was fetched at; busy while a fetch is under way.
	scope   string
	stamp   string
	busy    bool
	since   time.Time
	fetched time.Time
	res     *proto.GitChanges
	err     string
	// lists are the lists fetched, by scope, which a base shows again at
	// once as the user comes back to it, while it is fetched anew; shown
	// is the scope the view last showed, and switched when it came to.
	lists    map[string]*proto.GitChanges
	shown    string
	switched time.Time
	// files are the files' diffs, by scope and path, kept as the list is
	// fetched anew; collapsed the files the user folded or unfolded, by
	// the same key; focus the file whose diff has the keyboard, for Find.
	files     map[string]*sideFile
	collapsed map[string]bool
	focus     *sideFile
	// places are the diffs' places, by scope.
	places map[string]*ui.ListState
	// tree is the tree of the files of treeOf, the list it was made of
	// (changes_tree.go); treeClosed the folders the user folded in it, by
	// scope and path; treePlaces its places, by scope. picked is the file
	// last chosen in it, and current the one it showed as there, which it
	// scrolls to as that changes; reveal the one the diffs are to scroll
	// to, as they come.
	tree       []*treeNode
	treeOf     *proto.GitChanges
	treeClosed map[string]bool
	treePlaces map[string]*ui.ListState
	picked     string
	current    string
	reveal     string
	// gen counts the times the Changes tab came to show or a file was
	// changed, refreshing discovered sub-repositories and the selected
	// sub-repository's status.
	gen                 int
	shownTab, showedTab bool
	// repos caches nested git repositories under each host+dir; pickedRepo
	// holds the persistent chosen repository root per host+dir (bound
	// directly by SelectBase); subInfo caches the latest GitInfo of a
	// selected sub-repository by host+root.
	repos      map[string]*repoList
	pickedRepo map[string]*repoChoice
	subInfo    map[string]*subGit
	// filtered caches the last list with added sub-repositories hidden so
	// changesTree's treeOf pointer stays stable between frames.
	filteredOf *proto.GitChanges
	filtered   *proto.GitChanges
}

type repoList struct {
	repos   []proto.GitRepo
	busy    bool
	stamp   string
	gen     int
	tried   time.Time // throttle retries even when the scan failed
	fetched time.Time // last successful scan, compared with subGit.fetched
}

type repoChoice struct {
	root   string
	manual bool // selected from the Files tab, kept even if outside scan depth
}

type subGit struct {
	info    *proto.GitInfo
	busy    bool
	gen     int
	tried   time.Time
	fetched time.Time
}

// sideFile is a changed file's diff since a base, whose new side the
// user edits.
type sideFile struct {
	pane, base string
	dir        string // explicit worktree for a nested repository
	scope      string // the list of changes it belongs to: a worktree's, or a turn's
	root       string // the worktree's, on the host
	host       string // the host's name, "" for this machine: as it was asked of
	edits      edited
	f          proto.GitFile     // the file as listed when its text was asked for
	d          *editor.DiffState // nil until its text comes, or for a binary file
	patch      bool              // d shows a patch: a file too large to show whole
	hash       string            // the file's on disk, as d shows it
	text       proto.GitText     // what came of it last, but its text
	stamp      string            // the worktree's stamp it was fetched at
	gen        int               // changesState.gen at the last request
	busy       bool
	writing    bool
	err        string
}

// sideTab is the tab the sidebar shows, or showed last while it hides.
func (a *App) sideTab() string {
	tab := a.prefs.Side
	if tab == "" {
		tab = a.prefs.SideTab
	}
	if tab != sideFiles {
		tab = sideChanges
	}
	return tab
}

// showTab shows a tab of the sidebar.
func (a *App) showTab(tab string) {
	a.prefs.Side, a.prefs.SideTab = tab, tab
	a.savePrefs()
}

// toggleSide shows a tab of the sidebar, and for Changes their diffs; or,
// when the sidebar shows it, hides the sidebar, closing the viewer with
// what the tab opened in it.
func (a *App) toggleSide(tab string) {
	s := a.session(a.selected)
	if a.prefs.Side == tab && a.rightShown() {
		a.prefs.Side, a.prefs.SideTab = "", tab
		a.side.forced = false
		if v := a.viewOf(s); v != nil && v.kind == tab {
			a.closeView(s)
		}
	} else {
		a.prefs.Side, a.prefs.SideTab = tab, tab
		a.side.forced = a.side.crowded
		if tab == sideChanges && s != nil {
			a.openView(s, sideChanges, nil)
			// A program asking through kero do leaves the user's keyboard be.
			if a.from == nil {
				a.focusViewer()
			}
		}
	}
	a.savePrefs()
}

// toggleRight shows the sidebar, on the tab it showed last, or hides it.
func (a *App) toggleRight() {
	if a.rightShown() {
		a.prefs.Side, a.prefs.SideTab = "", a.prefs.Side
		a.side.forced = false
	} else {
		if a.prefs.Side == "" {
			a.prefs.Side = a.sideTab()
		}
		a.side.forced = a.side.crowded
	}
	a.savePrefs()
}

// minCards is the room the right sidebar leaves the cards: in a window
// narrower, it gets out of their way (sideState.crowded).
const minCards = 420

// rightShown tells that the right sidebar shows, or comes: shown, and the
// window wide enough for it, or shown anyway.
func (a *App) rightShown() bool {
	return a.prefs.Side != "" && (!a.side.crowded || a.side.forced)
}

// viewOf is what a session's viewer shows, nil while it is closed.
func (a *App) viewOf(s *proto.Session) *sideView {
	if s == nil {
		return nil
	}
	if v := a.side.views[s.ID]; v != nil && v.kind != "" {
		return v
	}
	return nil
}

// openView opens a session's viewer on the diffs of Changes, or on a file
// of Files, f, or the one it showed last when nil.
func (a *App) openView(s *proto.Session, kind string, f *fileView) {
	if a.side.views == nil {
		a.side.views = map[string]*sideView{}
	}
	v := a.side.views[s.ID]
	if v == nil {
		v = &sideView{}
		a.side.views[s.ID] = v
	}
	v.kind = kind
	if f != nil {
		v.file = f
	}
}

// closeView closes a session's viewer, giving the keyboard back to its
// pane when the viewer had it.
func (a *App) closeView(s *proto.Session) {
	v := a.viewOf(s)
	if v == nil {
		return
	}
	// Asking first to save what the user edited in it.
	a.askToSave(a.viewTargets(v, s), func() {
		v.kind = ""
		if a.side.focused {
			a.side.focused = false
			a.focusTerminal()
		}
	})
}

// focusViewer gives the viewer the keyboard, as it comes if it has yet to:
// a click that opens it leaves the keyboard with no one, where Close would
// take the pane beside it.
func (a *App) focusViewer() { a.paneRef("side-card").Focus() }

// rightWidth is the sidebar's width, shown.
func (a *App) rightWidth() float32 {
	if w := a.prefs.RightWidth; w != 0 {
		return w
	}
	return defaultSidebar
}

// rightHandle is the sidebar's edge, which a drag moves: in the window,
// over the edge between the cards and the sidebar, right wide.
func (a *App) rightHandle(c *ui.Context, right float32) {
	// A drag leaves the keyboard in the pane the user is in, unless that
	// pane is a browser: its page cannot hold it while the button is down.
	h := ui.Box(c.Key("resize-right")).Absolute().Right(right - 5).Top(0).Bottom(0).Width(9).Cursor(ui.CursorResizeColumn)
	if a.keepsFocus() {
		h.KeepFocus()
	}
	if dx, _, ok := h.Dragged(); ok {
		if a.side.barDrag == 0 {
			a.side.barDrag = a.rightWidth()
		}
		a.side.barDrag -= dx
		a.prefs.RightWidth = min(max(a.side.barDrag, minSidebar), maxSidebar)
	} else if a.side.barDrag != 0 && !h.Pressed() {
		a.side.barDrag = 0
		a.savePrefs()
	}
	// The handle has the pointer, or had it and let it go: the pane the
	// user is in takes the keyboard back, which the press took from it
	// (#398).
	a.handlePress("resize-right", h)
	if h.DoubleClicked() {
		a.prefs.RightWidth = 0
		a.savePrefs()
	}
}

// rightSidebar is the sidebar at the window's right: its tabs, in a
// title bar as the left sidebar's, then the tab's view.
func (a *App) rightSidebar(c *ui.Context, pal *palette, s *proto.Session) {
	tab := a.sideTab()
	// The bar's tabs and button slide in from the window's edge with the
	// sidebar, under the window controls, which stay in the window's
	// corner (mainControls): they show up to the controls, not under them.
	w := a.rightWidth() - 10
	shown := w
	if showControls && a.win != nil {
		w -= controlsW + 8
		shown = min(max(a.side.barW-a.side.edge-10-(controlsW+8), 0), w)
	}
	ui.Row(c.Key("right-bar")).Height(topBar).Shrink(0).AlignItems(ui.Stretch).DragWindow().Children(func() {
		ui.Row(c.Key("shown")).Width(shown).Shrink(0).AlignItems(ui.Stretch).ClipX().Children(func() {
			ui.Row(c.Key("tabs")).Width(w).Shrink(0).AlignItems(ui.Center).Padding(0, 0, 0, 10).Gap(2).Children(func() {
				a.tabButton(c, pal, sideChanges, locales.SideChanges(), tab)
				a.tabButton(c, pal, sideFiles, locales.SideFiles(), tab)
				ui.Spacer(c)
				iconButton(c, "hide-right", sidebarRightIcon, a.tip(locales.RightSidebarHide(), "rightSidebar.toggle"), pal, a.toggleRight)
			})
		})
	})
	ui.Column(c.Key("tab-" + tab)).Grow(1).MinHeight(0).AlignItems(ui.Stretch).Children(func() {
		if tab == sideFiles {
			a.filesSide(c, pal, s)
		} else {
			a.changesSide(c, pal, s)
		}
	})
}

// tabButton is a tab of the sidebar, its own chosen as a session's row is,
// in the same weight as the others.
func (a *App) tabButton(c *ui.Context, pal *palette, id, label, tab string) {
	b := ui.ButtonBase(c.Key("tab-"+id)).Height(26).Padding(0, 10).Radius(7).Center().Label(label)
	if pal.dark {
		// Room for the chosen tab's edge in every tab.
		b.Border(1, ui.Transparent)
	}
	bg, fg := ui.Transparent, pal.textMuted
	switch {
	case id == tab:
		bg, fg = pal.rowSelected, pal.text
		chosen(b, pal)
	case b.Hovered():
		bg, fg = pal.rowHover, pal.text
	}
	b.Background(b.AnimateColor("bg", bg, ui.Animation{Duration: 110 * time.Millisecond}))
	b.Children(func() {
		ui.Text(c, label).FontSize(13).FontWeight(500).TextColor(fg).SingleLine()
	})
	if b.Clicked() {
		a.showTab(id)
	}
}

// sideWidth is the viewer's width in a row of width w, leaving the panes
// their room, or half of a row too narrow for both.
func (a *App) sideWidth(w float32) float32 {
	sw := a.prefs.SideWidth
	if sw == 0 {
		sw = defaultSide
	}
	switch {
	case w <= 0:
	case w < minPanes+minSide+paneGap:
		// Too narrow for either's least: they share it, the viewer never
		// running past the row, under the right sidebar.
		return (w - paneGap) / 2
	default:
		sw = min(sw, w-minPanes)
	}
	return max(sw, minSide)
}

// sideEdge is the gap between the panes and the viewer, which a drag
// moves.
func (a *App) sideEdge(c *ui.Context, pal *palette, row float32) {
	d := ui.Box(c.Key("side-edge")).Width(paneGap).Shrink(0).Cursor(ui.CursorResizeColumn)
	if d.Hovered() || d.Pressed() {
		d.Draw(func(p *ui.Painter, r ui.Rect) {
			p.Fill(ui.Rect{X: r.X + r.W/2 - 1.5, Y: r.Y + r.H/2 - 18, W: 3, H: 36}, pal.textFaint.Alpha(0.7), 1.5)
		})
	}
	if dx, _, ok := d.Dragged(); ok {
		if a.side.drag == 0 {
			a.side.drag = a.sideWidth(row)
		}
		a.side.drag -= dx
		a.prefs.SideWidth = min(max(a.side.drag, minSide), max(row-minPanes, minSide))
	} else if a.side.drag != 0 && !d.Pressed() {
		a.side.drag = 0
		a.savePrefs()
	}
	if d.DoubleClicked() {
		a.prefs.SideWidth = defaultSide
		a.savePrefs()
	}
}

// viewerCard is the viewer, a card beside the panes as theirs: a header
// saying what it shows, then the diffs or the file. It is the card at
// the window's right edge, whose header keeps room for the window's
// controls (controlsRoom).
func (a *App) viewerCard(c *ui.Context, pal *palette, s *proto.Session, v *sideView, width float32) {
	card := paned(ui.Column(c.Key("side")).Width(width).Shrink(0).MinHeight(0).Radius(14).Clip().Background(pal.card), pal).
		Focusable().Bind(a.paneRef("side-card"))
	a.side.focused = card.FocusWithin()
	card.Children(func() {
		if v.kind == sideFiles && v.file != nil {
			a.fileViewer(c, pal, s, v.file)
		} else {
			a.changesViewer(c, pal, s, width)
		}
	})
	if card.Shortcut(0, ui.KeyEscape) {
		a.focusTerminal()
	}
	if card.Shortcut(ui.Cmd, ui.KeyS) {
		a.saveFocused(v)
	}
}

// viewerHeader is the viewer's header: an icon and a title, as a pane's
// header shows its program, what follows it, then the viewer's buttons.
func (a *App) viewerHeader(c *ui.Context, pal *palette, s *proto.Session, svg *ui.SVG, title string, dirty bool, after, buttons func()) {
	ui.Row(c.Key("hdr")).Height(headerH).Shrink(0).AlignItems(ui.Center).Padding(0, 10, 0, 16).Gap(8).Children(func() {
		ui.Icon(c, svg).Size(14, 14).TextColor(pal.textFaint).Shrink(0)
		ui.Text(c, title).FontSize(14).FontWeight(600).TextColor(pal.text).SingleLine().Ellipsis("…").Shrink(1).MinWidth(0)
		if after != nil {
			after()
		}
		ui.Box(c.Key("drag")).Grow(1).AlignSelf(ui.Stretch).DragWindow()
		if buttons != nil {
			buttons()
		}
		sid := s.ID
		closeButton(c, pal, locales.SideClose(), dirty, func() { a.defer_(func() { a.closeView(a.session(sid)) }) })
		a.showRightButton(c, pal)
		a.controlsRoom(c, 8)
	})
}

// showRightButton shows the right sidebar, at the right of the header at
// the window's top right while the sidebar hides, as the left sidebar's
// shows it.
func (a *App) showRightButton(c *ui.Context, pal *palette) {
	if !a.rightShown() {
		iconButton(c, "show-right", sidebarRightIcon, a.tip(locales.RightSidebarShow(), "rightSidebar.toggle"), pal, a.toggleRight)
	}
}

// --- the Changes tab ---

// changesTurn prefers the focused pane's turn, then the most recent one
// in the selected worktree. With no repository, a turn can stand alone.
func changesTurn(h *host, s *proto.Session, here *proto.Pane, root string) *proto.Pane {
	var turn *proto.Pane
	for i := range s.Panes {
		p := &s.Panes[i]
		if p.Turn == nil || root != "" && !sameHostPath(h, p.Turn.Root, root) {
			continue
		}
		if p.ID == here.ID {
			return here
		}
		if turn == nil || p.Turn.At > turn.Turn.At {
			turn = p
		}
	}
	return turn
}

// withGit is a pane with its worktree, as kerod last told it; for one it
// has yet to look at, as a pane just split from another, the worktree of
// another pane of the session that holds its directory, so that the
// sidebar keeps showing it rather than no repository for that moment.
func withGit(s *proto.Session, p *proto.Pane) *proto.Pane {
	if p == nil || p.Git != nil {
		return p
	}
	dir := p.WorkDir()
	if dir == "" {
		return p
	}
	for i := range s.Panes {
		if g := s.Panes[i].Git; g != nil && withinDir(dir, g.Root) {
			cp := *p
			cp.Git = g
			return &cp
		}
	}
	return p
}

// withinDir tells that dir is root or a directory in it, with the paths
// of any host.
func withinDir(dir, root string) bool {
	root = strings.TrimRight(root, `/\`)
	if dir == root {
		return true
	}
	return strings.HasPrefix(dir, root+"/") || strings.HasPrefix(dir, root+`\`)
}

// sameHostPath reports whether two non-empty paths on h are the same.
func sameHostPath(h *host, a, b string) bool {
	if a == "" || b == "" {
		return false
	}
	if h != nil && h.windows() {
		windowsPath := func(p string) string {
			return strings.TrimRight(strings.ReplaceAll(p, `\`, "/"), "/")
		}
		return strings.EqualFold(windowsPath(a), windowsPath(b))
	}
	return strings.TrimRight(a, "/") == strings.TrimRight(b, "/")
}

// relHostPath writes target relative to base with slashes, or its basename
// when outside base.
func relHostPath(h *host, base, target string) string {
	b := strings.TrimRight(base, `/\`)
	if len(target) > len(b) && (target[len(b)] == '/' || target[len(b)] == '\\') {
		head := target[:len(b)]
		if head == b || h != nil && h.windows() && strings.EqualFold(head, b) {
			return strings.ReplaceAll(target[len(b)+1:], `\`, "/")
		}
	}
	return proto.DirName(target)
}

// changesRepos returns the selectable git repositories for a pane on h: the
// pane's own worktree first (when in one), then discovered nested repositories,
// plus an explicit selection from the Files tab if outside the scan depth.
func (a *App) changesRepos(h *host, here *proto.Pane, baseRoot string) []proto.GitRepo {
	ch := &a.side.changes
	var repos []proto.GitRepo
	if here != nil && here.Git != nil && here.Git.Root != "" {
		repos = append(repos, proto.GitRepo{Root: here.Git.Root, Branch: here.Git.Branch, Default: here.Git.Default})
	}
	if h.cl != nil && !h.cl.Welcome.NestedGit {
		return repos
	}
	add := func(r proto.GitRepo, scanned time.Time) {
		if r.Root == "" || slices.ContainsFunc(repos, func(o proto.GitRepo) bool { return sameHostPath(h, o.Root, r.Root) }) {
			return
		}
		// A scan can be newer than the last time the user selected this
		// repo. A newer status can also clear a branch on detached HEAD.
		if sg := ch.subInfo[filesKey(h, r.Root)]; sg != nil && sg.info != nil && sg.fetched.After(scanned) {
			r.Branch, r.Default = sg.info.Branch, sg.info.Default
		} else if scanned.IsZero() {
			// A manual selection outside the scan can have a list before
			// its first status arrives.
			if list := ch.lists[changesScopeRoot(h.name, r.Root, git.BaseHead)]; list != nil {
				r.Branch, r.Default = list.Branch, list.Default
			}
		}
		repos = append(repos, r)
	}
	key := filesKey(h, baseRoot)
	rl := ch.repos[key]
	if rl != nil {
		for _, r := range rl.repos {
			add(r, rl.fetched)
		}
	}
	if pick := ch.pickedRepo[key]; pick != nil && pick.root != "" {
		// Keep a selection picked from Files, or while the scan has not yet
		// finished; once a finished scan no longer lists it, fall back.
		if pick.manual || rl == nil || rl.busy || rl.fetched.IsZero() {
			rel := relHostPath(h, baseRoot, pick.root)
			if sameHostPath(h, baseRoot, pick.root) {
				rel = ""
			}
			add(proto.GitRepo{Root: pick.root, Rel: rel}, time.Time{})
		}
	}
	return repos
}

// activeRepo resolves the Changes tab's panes, selectable repositories, and
// active repository for s.
func (a *App) activeRepo(s *proto.Session) (here, turn *proto.Pane, h *host, baseRoot, repoKey string, repos []proto.GitRepo, active proto.GitRepo, isSub bool) {
	here, baseRoot = a.filesRoot(s)
	if here == nil {
		return
	}
	h = a.hostOf(here.ID)
	repoKey = filesKey(h, baseRoot)
	repos = a.changesRepos(h, here, baseRoot)
	if pick := a.side.changes.pickedRepo[repoKey]; pick != nil && pick.root != "" {
		if i := slices.IndexFunc(repos, func(r proto.GitRepo) bool { return sameHostPath(h, r.Root, pick.root) }); i >= 0 {
			active = repos[i]
		}
	}
	if active.Root == "" && len(repos) > 0 {
		active = repos[0]
	}
	isSub = active.Root != "" && (here.Git == nil || !sameHostPath(h, active.Root, here.Git.Root))
	turn = changesTurn(h, s, here, active.Root)
	return
}

// selectChangesRepo picks dir in the Changes tab for s and switches to it.
func (a *App) selectChangesRepo(s *proto.Session, dir string) {
	here, baseRoot := a.filesRoot(s)
	if here == nil || baseRoot == "" || dir == "" {
		return
	}
	h := a.hostOf(here.ID)
	if h.cl != nil && !h.cl.Welcome.NestedGit {
		return
	}
	key := filesKey(h, baseRoot)
	ch := &a.side.changes
	if ch.pickedRepo == nil {
		ch.pickedRepo = map[string]*repoChoice{}
	}
	ch.pickedRepo[key] = &repoChoice{root: dir, manual: true}
	a.invalidateChanges()
	a.showTab(sideChanges)
}

// invalidateChanges marks discovered repositories and selected sub-repository
// state stale so the next frame refreshes them.
func (a *App) invalidateChanges() {
	a.side.changes.gen++
}

// changesDir is the selected worktree, or the turn's when it stands alone.
func (a *App) changesDir(s *proto.Session) string {
	_, turn, _, _, _, _, active, _ := a.activeRepo(s)
	if active.Root == "" && turn != nil {
		return turn.Turn.Root
	}
	return active.Root
}

// changesScopeRoot names the Changes list for a repository root on a host.
func changesScopeRoot(host, root, base string) string {
	scope := root + "|" + base
	if host == "" {
		return scope
	}
	return host + "|" + scope
}

// changesScope names what the Changes tab lists for a pane since a base:
// its worktree's changes, or its turn's, which the list, its files'
// diffs, folds and scroll position are kept by.
func changesScope(p *proto.Pane, base string) string {
	if base == git.BaseTurn && p.Turn != nil {
		return p.Turn.Root + "|" + p.Turn.Tree + "|" + base
	}
	if p.Git != nil {
		return p.Git.Root + "|" + base
	}
	return p.ID + "|" + base
}

// changesScopeOn names what the Changes tab lists for a pane on a host: a
// remote host's name is in it, as two hosts may have a worktree of the
// same path, and their changes are not each other's.
func changesScopeOn(host string, p *proto.Pane, base string) string {
	if host == "" {
		return changesScope(p, base)
	}
	return host + "|" + changesScope(p, base)
}

// changesScopeOf is the list of changes the Changes tab shows for a
// session: its worktree's changes, a selected sub-repository's, or its turn's.
func (a *App) changesScopeOf(s *proto.Session) string {
	_, turn, h, _, _, _, active, _ := a.activeRepo(s)
	base := a.side.changes.base
	if turn != nil && (base == git.BaseTurn || active.Root == "") {
		return changesScopeOn(h.name, turn, git.BaseTurn)
	}
	if active.Root == "" {
		return ""
	}
	if base == git.BaseTurn {
		base = git.BaseHead
	}
	return changesScopeRoot(h.name, active.Root, base)
}

// gitStamp is what of a worktree's status changes its changes.
func gitStamp(g *proto.GitInfo) string {
	if g == nil {
		return ""
	}
	if g.AddedSubrepos > 0 {
		return fmt.Sprint(g.Root, g.Head, g.Branch, g.Files, g.Added, g.Removed, g.AddedSubrepos)
	}
	return fmt.Sprint(g.Root, g.Head, g.Branch, g.Files, g.Added, g.Removed)
}

func isAddedSubrepo(f proto.GitFile) bool { return f.Subrepo && f.Status == "added" }

func (ch *changesState) filterSubrepos(list *proto.GitChanges) *proto.GitChanges {
	if ch.filteredOf == list && ch.filtered != nil {
		return ch.filtered
	}
	cp := *list
	cp.Files = make([]proto.GitFile, 0, len(list.Files))
	for _, f := range list.Files {
		if !isAddedSubrepo(f) {
			cp.Files = append(cp.Files, f)
		}
	}
	ch.filteredOf, ch.filtered = list, &cp
	return &cp
}

// sessionWorking tells that an agent of the session works.
func sessionWorking(s *proto.Session) bool {
	for _, p := range s.Panes {
		if p.Status == proto.Working {
			return true
		}
	}
	return false
}

// changesFrame is the Changes tab for a frame: what it lists, made once
// for the sidebar's tree and the viewer's diffs both.
type changesFrame struct {
	title, detail       string // why it lists nothing: git is off, no repository
	bases, labels, tips []string
	pane                *proto.Pane // whose worktree, or turn, it lists
	dir                 string      // selected sub-repository root, "" for the pane's own
	scope               string
	fileStamp           string // worktree stamp for syncFiles (HEAD changes)
	repoKey             string
	repos               []proto.GitRepo
	active              proto.GitRepo
	isSub               bool
	hasAddedSubrepos    bool
	remote              bool              // the worktree is another machine's
	list                *proto.GitChanges // nil until one comes
	held                bool              // list is another base's, faded for a moment
	// rows are the viewer's rows this frame, heads the row of each file's
	// header, and ls their list: nil while the viewer shows no diffs.
	rows  []changeRow
	heads []int
	ls    *ui.ListState
}

// changesFrameOf makes the Changes tab's frame, once a frame: the bases
// the worktree offers and the list of the one chosen, fetched as the
// worktree changes.
func (a *App) changesFrameOf(c *ui.Context, s *proto.Session) *changesFrame {
	if a.side.cf != nil {
		return a.side.cf
	}
	cf := &changesFrame{}
	a.side.cf = cf
	ch := &a.side.changes
	if !ch.showedTab {
		ch.gen++
	}
	ch.shownTab, ch.showedTab = true, true
	if !a.set.GitStatus {
		cf.title, cf.detail = locales.ChangesGitOff(), locales.ChangesGitOffDetail()
		return cf
	}
	here, turn, h, baseRoot, repoKey, repos, active, isSub := a.activeRepo(s)
	if here == nil {
		cf.title, cf.detail = locales.ChangesNoRepo(), locales.ChangesNoRepoDetail()
		return cf
	}
	working := sessionWorking(s)
	if baseRoot != "" && h.gitClient(baseRoot) != nil {
		parentStamp := gitStamp(here.Git)
		rl := ch.repos[repoKey]
		reposStep := 60 * time.Second
		if working {
			reposStep = 10 * time.Second
		}
		if rl == nil || !rl.busy && (rl.stamp != parentStamp || rl.gen != ch.gen || time.Since(rl.tried) > reposStep) {
			a.fetchRepos(h, baseRoot, parentStamp)
		}
	}
	if active.Root == "" && turn == nil {
		cf.title, cf.detail = locales.ChangesNoRepo(), locales.ChangesNoRepoDetail()
		return cf
	}
	cf.repoKey, cf.repos, cf.active, cf.isSub = repoKey, repos, active, isSub

	activeGit := here.Git
	if isSub {
		activeGit = nil
		subKey := filesKey(h, active.Root)
		sg := ch.subInfo[subKey]
		subStep := 10 * time.Second
		if working {
			subStep = 4 * time.Second
		}
		if h.gitClient(active.Root) != nil && (sg == nil || !sg.busy && (sg.gen != ch.gen || time.Since(sg.tried) > subStep)) {
			a.fetchSubStatus(h, active.Root)
		}
		c.After(subStep)
		if sg != nil {
			activeGit = sg.info
		}
	}

	// The bases this worktree offers, and the one shown: the agent's turn
	// first, as the tab opens.
	if turn != nil {
		cf.bases, cf.labels, cf.tips = append(cf.bases, git.BaseTurn), append(cf.labels, locales.ChangesTurn()), append(cf.tips, locales.ChangesTurnTip())
	}
	if active.Root != "" {
		cf.bases, cf.labels, cf.tips = append(cf.bases, git.BaseHead), append(cf.labels, locales.ChangesUncommitted()), append(cf.tips, locales.ChangesUncommittedTip())
		if def := active.Default; def != "" {
			cf.bases, cf.labels, cf.tips = append(cf.bases, git.BaseBranch), append(cf.labels, locales.ChangesBranch()), append(cf.tips, locales.ChangesBranchTip(def))
		}
	}
	if !slices.Contains(cf.bases, ch.base) {
		ch.base = cf.bases[0]
	}
	pane := here
	root := active.Root
	scope := changesScopeRoot(h.name, root, ch.base)
	if ch.base == git.BaseTurn {
		pane, root = turn, turn.Turn.Root
		scope = changesScopeOn(h.name, turn, ch.base)
	}
	dir := ""
	fileStamp := gitStamp(activeGit)
	if isSub {
		dir = active.Root
		fileStamp = fmt.Sprintf("%d|%s", ch.gen, fileStamp)
	} else if active.Root == "" {
		fileStamp = gitStamp(pane.Git)
	}
	stamp := fileStamp
	if ch.base == git.BaseTurn {
		stamp += "|" + pane.Turn.Tree
	}
	// The list follows the worktree: as its status changes, and every few
	// seconds while an agent works in the session, as a file can change
	// without its count of lines.
	stale := scope != ch.scope || stamp != ch.stamp || working && time.Since(ch.fetched) > 5*time.Second
	if stale && !ch.busy {
		a.fetchChanges(scope, stamp, root, proto.GitParams{Pane: pane.ID, Base: ch.base, Dir: dir})
	}
	if working {
		c.After(5 * time.Second)
	}

	// The list of the base shown, else the one fetched last of it; one of
	// another base stays, faded, for the moment this one takes to come,
	// rather than blink away.
	if scope != ch.shown {
		ch.shown, ch.switched = scope, c.Now()
		ch.focus = nil // Save and Find only act on the current list.
	}
	list, current := ch.res, ch.res != nil && ch.scope == scope
	if !current && ch.lists[scope] != nil {
		list, current = ch.lists[scope], true
	}
	held := !current && list != nil && sameHostPath(h, list.Root, root) && c.Now().Sub(ch.switched) < 400*time.Millisecond
	if !current && !held {
		list = nil
	}
	if held {
		c.After(400 * time.Millisecond)
	}
	if list != nil && !held {
		cf.hasAddedSubrepos = slices.ContainsFunc(list.Files, isAddedSubrepo)
	}
	if list != nil && a.set.HideAddedSubrepos && slices.ContainsFunc(list.Files, isAddedSubrepo) {
		list = ch.filterSubrepos(list)
	}
	cf.pane, cf.dir, cf.scope, cf.fileStamp, cf.list, cf.held = pane, dir, scope, fileStamp, list, held
	cf.remote = pane != nil && a.hostOf(pane.ID).remote()
	return cf
}

// changesNone shows why the Changes tab lists no files, a spinner while
// they come, and tells whether it showed one.
func (a *App) changesNone(c *ui.Context, pal *palette, cf *changesFrame) bool {
	ch := &a.side.changes
	res := cf.list
	switch {
	case cf.title != "":
		a.sideMessage(c, pal, cf.title, cf.detail)
	case res == nil:
		if ch.err != "" && !ch.busy && ch.scope == cf.scope {
			a.sideMessage(c, pal, locales.ChangesCantRead(), ch.err)
		} else if c.Now().Sub(ch.switched) > 250*time.Millisecond {
			ui.Column(c).Grow(1).Center().Children(func() { ui.Spinner(c) })
		} else {
			c.After(260 * time.Millisecond)
		}
	case len(res.Files) == 0 && cf.held:
		// Another base's "no changes" would say the wrong thing.
	case len(res.Files) == 0:
		detail := map[string]string{git.BaseTurn: locales.ChangesNoneTurn(), git.BaseHead: locales.ChangesNoneUncommitted()}[a.side.changes.base]
		if a.side.changes.base == git.BaseBranch {
			detail = locales.ChangesNoneBranch(res.BaseName)
		}
		a.sideMessage(c, pal, locales.ChangesNone(), detail)
	default:
		return false
	}
	return true
}

// changesSide is the Changes tab: the bases to choose from, what changed
// since the one chosen, and the tree of the files, a click on one of
// which opens the diffs in the viewer, scrolled to it.
func (a *App) changesSide(c *ui.Context, pal *palette, s *proto.Session) {
	cf := a.changesFrameOf(c, s)
	ch := &a.side.changes
	if cf.title != "" {
		a.sideMessage(c, pal, cf.title, cf.detail)
		return
	}
	list := cf.list
	showPicker := len(cf.repos) > 1 || len(cf.repos) == 1 && cf.isSub
	showHide := cf.hasAddedSubrepos || !cf.isSub && len(cf.repos) > 1 && a.set.HideAddedSubrepos
	ui.Column(c.Key("bases")).Shrink(0).Padding(0, 12, 6, 12).Gap(6).AlignItems(ui.Stretch).Children(func() {
		if showPicker {
			ui.Row(c.Key("repo-bar")).Height(28).Gap(4).AlignItems(ui.Center).Children(func() {
				if len(cf.repos) > 1 {
					a.repoPopup(c, pal, cf)
				} else {
					a.repoTag(c, pal, cf)
				}
				if showHide {
					a.hideSubreposButton(c, pal)
				}
				if cf.isSub {
					iconButton(c, "refresh-changes", reloadIcon, locales.ChangesRefresh(), pal, a.invalidateChanges)
				}
			})
		}
		if len(cf.bases) > 1 {
			segmentedIn(c, "base", &ch.base, cf.bases, cf.labels, true)
		}
		i := slices.Index(cf.bases, ch.base)
		ui.Row(c).Height(28).Gap(8).AlignItems(ui.Center).Children(func() {
			if list == nil || len(list.Files) == 0 {
				ui.Text(c, cf.tips[i]).FontSize(12.5).TextColor(pal.textFaint).SingleLine().Ellipsis("…").Grow(1).MinWidth(0).Tooltip(cf.tips[i])
				if !showPicker && showHide {
					a.hideSubreposButton(c, pal)
				}
				return
			}
			added, removed := 0, 0
			for _, f := range list.Files {
				added, removed = added+f.Added, removed+f.Removed
			}
			ui.Text(c, locales.ChangesFiles(len(list.Files))).FontSize(12.5).TextColor(pal.textMuted).SingleLine().Shrink(0)
			a.lineCounts(c, pal, added, removed, 12.5)
			if ch.base == git.BaseBranch && list.BaseName != "" {
				ui.Text(c, locales.ChangesSince(list.BaseName)).FontSize(12.5).TextColor(pal.textFaint).SingleLine().Ellipsis("…").MinWidth(0)
			}
			ui.Spacer(c)
			if !showPicker && showHide {
				a.hideSubreposButton(c, pal)
			}
			if v := a.viewOf(s); v == nil || v.kind != sideChanges {
				iconButton(c, "show-diffs", diffIcon, locales.ChangesShowDiffs(), pal, func() {
					a.openView(s, sideChanges, nil)
					a.focusViewer()
				})
			}
		})
	})
	if a.changesNone(c, pal, cf) {
		return
	}
	box := ui.Column(c.Key("tree-" + cf.scope)).Grow(1).MinHeight(0).AlignItems(ui.Stretch)
	box.Opacity(box.Animate("held", 1-0.45*b2f(cf.held), 120*time.Millisecond))
	box.Children(func() { a.changesTree(c, pal, s, cf) })
}

// changesViewer is the viewer of Changes: the diffs of the files the tab
// lists, one after the other, scrolled to the one chosen in the tree.
func (a *App) changesViewer(c *ui.Context, pal *palette, s *proto.Session, width float32) {
	cf := a.changesFrameOf(c, s)
	ch := &a.side.changes
	files := cf.list != nil && len(cf.list.Files) > 0
	dirty := false
	for _, sf := range ch.files {
		if sf.scope != cf.scope {
			// Another worktree's diff, which this viewer does not show.
			continue
		}
		dirty = dirty || a.diffTarget(sf).dirty()
	}
	a.viewerHeader(c, pal, s, diffIcon, locales.SideChanges(), dirty, func() {
		if dir := a.changesDir(s); dir != "" {
			ui.Text(c, a.hostOf(s.ID).shortDir(dir)).FontSize(13).TextColor(pal.textFaint).SingleLine().Ellipsis("…").Shrink(2).MinWidth(0).Tooltip(dir)
		}
	}, func() {
		a.wrapButton(c, pal)
		if files {
			a.foldAllButton(c, pal, cf.scope, cf.list.Files)
		}
		split := a.diffSplit(width)
		layoutIcon, layoutTip := splitRightIcon, locales.ChangesSplit()
		if split {
			layoutIcon, layoutTip = splitDownIcon, locales.ChangesUnified()
		}
		iconButton(c, "layout", layoutIcon, layoutTip, pal, func() {
			set := a.set
			set.DiffLayout = "split"
			if split {
				set.DiffLayout = "unified"
			}
			a.applySettings(set)
		})
	})
	if a.changesNone(c, pal, cf) {
		return
	}
	res, scope := cf.list, cf.scope
	if !cf.held {
		a.syncFiles(c, scope, cf.pane, cf.dir, cf.fileStamp, res.Root, res.Files)
	}
	if ch.places == nil {
		ch.places = map[string]*ui.ListState{}
	}
	ls := ch.places[scope]
	if ls == nil {
		ls = &ui.ListState{}
		ch.places[scope] = ls
	}
	// A file is two rows: its header, then its diff while unfolded,
	// which scrolls under the header as the list pins it at the top,
	// until the next file's header pushes it out, as the files of a
	// pull request do.
	var rows []changeRow
	heads := make([]int, len(res.Files)) // the row of each file's header
	for i, f := range res.Files {
		heads[i] = len(rows)
		rows = append(rows, changeRow{f: f})
		if ch.files[scope+"|"+f.Path] != nil && !a.fileCollapsed(scope, f) {
			rows = append(rows, changeRow{f: f, diff: true})
		}
	}
	cf.rows, cf.heads, cf.ls = rows, heads, ls
	// The file chosen in the tree, as the viewer opens on it.
	if ch.reveal != "" {
		if i := slices.IndexFunc(res.Files, func(f proto.GitFile) bool { return f.Path == ch.reveal }); i >= 0 {
			ls.ScrollTo(heads[i], ui.Start)
		}
		ch.reveal = ""
	}
	ls.Header = func(i int) bool { return !rows[i].diff }
	ls.Key = func(i int) any { return changeKey{rows[i].f.Path, rows[i].diff} }
	box := ui.Row(c.Key("files-" + scope)).Grow(1).MinHeight(0).AlignItems(ui.Stretch)
	box.Opacity(box.Animate("held", 1-0.45*b2f(cf.held), 120*time.Millisecond))
	box.Children(func() {
		// The scroll bar runs below the header pinned at the top, not
		// under it.
		ui.List(c.Key("rows"), ls, len(rows), func(i int) {
			r := rows[i]
			if r.diff {
				a.fileDiff(c, pal, s, scope, r.f, width)
				return
			}
			// Opaque, over the diff scrolling under it; a folded file's
			// with the room below its section.
			gap := float32(sectionGap)
			if i+1 < len(rows) && rows[i+1].diff {
				gap = 0
			}
			ui.Column(c).FillWidth().AlignItems(ui.Stretch).Padding(0, 0, gap, 0).Background(pal.card).Children(func() {
				a.fileHeader(c, pal, scope, res.Root, r.f, func() {
					// Folding it as the list pins it brings it back where
					// it stays: at the top.
					ls.ScrollIntoView(i)
				}, cf.remote)
			})
		}).Grow(1).MinWidth(0).MinHeight(0).Padding(0, 0, 16, 0).ScrollbarInsets(stickyH, 0, 0, 0)
	})
}

// changeRow is a row of the list of changes: a file's header, or its
// diff; changeKey what it is, as the list keeps a row's state by.
type changeRow struct {
	f    proto.GitFile
	diff bool
}

type changeKey struct {
	path string
	diff bool
}

// stickyH is the height of a file's header, which the list pins at its
// top; sectionGap the room below each file's section.
const (
	stickyH    = 32
	sectionGap = 6
)

// syncFiles keeps the diffs of a list's files: it asks for the text of
// each file shown that has none yet, a few at a time, and again of one
// whose change the list counts anew or on refresh (Known, so that kerod
// sends only what changed), or of every one as the worktree's HEAD moves.
// The new side keeps the user's edits (showText).
func (a *App) syncFiles(c *ui.Context, scope string, pane *proto.Pane, dir, stamp, root string, files []proto.GitFile) {
	ch := &a.side.changes
	if ch.files == nil || len(ch.files) > 400 {
		// Keeping those with edits to save.
		kept := map[string]*sideFile{}
		for k, sf := range ch.files {
			if a.diffTarget(sf).dirty() {
				kept[k] = sf
			}
		}
		ch.files = kept
	}
	asking := 0
	for _, sf := range ch.files {
		if sf.busy {
			asking++
		}
	}
	for _, f := range files {
		key := scope + "|" + f.Path
		sf := ch.files[key]
		if sf == nil {
			sf = &sideFile{pane: pane.ID, base: ch.base, dir: dir, scope: scope, f: f}
			ch.files[key] = sf
		}
		// The pane of the list now: the one it was asked for before may
		// be gone, with the session it was in, and the diff is asked of
		// the pane that is in the worktree now.
		sf.pane, sf.dir, sf.host, sf.root = pane.ID, dir, a.hostOf(pane.ID).name, root
		if a.fileCollapsed(scope, f) || sf.busy || sf.writing || a.hostOf(pane.ID).gitClient(dir) == nil {
			continue
		}
		known := sf.hash
		switch {
		case sf.d == nil && !sf.text.Binary && !sf.text.Large && sf.err == "":
			known = "" // never shown
		case sf.stamp != stamp && sf.base != git.BaseTurn:
			known = "" // HEAD moved: the base's text too
		case sf.f != f || sf.gen != ch.gen:
		default:
			continue
		}
		if asking >= 4 {
			c.After(50 * time.Millisecond)
			return
		}
		asking++
		sf.f, sf.stamp, sf.gen = f, stamp, ch.gen
		a.fetchFile(sf, known)
	}
}

// fileCollapsed tells whether a file's diff is folded: as the user left
// it, else folded for a binary file or one of very many lines changed.
func (a *App) fileCollapsed(scope string, f proto.GitFile) bool {
	if v, ok := a.side.changes.collapsed[scope+"|"+f.Path]; ok {
		return v
	}
	return f.Binary || f.Added+f.Removed > 600
}

// wrapButton wraps the viewer's long lines, of diffs and files, or stops
// wrapping them, as wrap-lines keeps.
func (a *App) wrapButton(c *ui.Context, pal *palette) {
	svg, tip := wrapIcon, locales.ViewerWrap()
	if a.set.WrapLines {
		svg, tip = unwrapIcon, locales.ViewerNoWrap()
	}
	iconButton(c, "wrap", svg, tip, pal, func() {
		set := a.set
		set.WrapLines = !set.WrapLines
		a.applySettings(set)
	})
}

// foldAllButton folds every file's diff while any shows, else unfolds
// them all, keeping the file at the top of the list there.
func (a *App) foldAllButton(c *ui.Context, pal *palette, scope string, files []proto.GitFile) {
	ch := &a.side.changes
	fold := slices.ContainsFunc(files, func(f proto.GitFile) bool { return !a.fileCollapsed(scope, f) })
	svg, label := collapseIcon, locales.ChangesCollapseFiles()
	if !fold {
		svg, label = expandIcon, locales.ChangesExpandFiles()
	}
	iconButton(c, "fold-all", svg, label, pal, func() {
		// The file at the top, whose header stays there: folded, each
		// file is a row, its header.
		top := -1
		if ls := ch.places[scope]; ls != nil && fold {
			if first, _ := ls.Visible(); first >= 0 {
				for i, n := 0, 0; i < len(files) && n <= first; i++ {
					top = i
					n++
					if ch.files[scope+"|"+files[i].Path] != nil && !a.fileCollapsed(scope, files[i]) {
						n++
					}
				}
			}
		}
		if ch.collapsed == nil {
			ch.collapsed = map[string]bool{}
		}
		for _, f := range files {
			ch.collapsed[scope+"|"+f.Path] = fold
		}
		if top >= 0 {
			ch.places[scope].ScrollTo(top, ui.Start)
		}
	})
}

// fileDiff is a changed file's diff, under its header, or why it shows
// none.
func (a *App) fileDiff(c *ui.Context, pal *palette, s *proto.Session, scope string, f proto.GitFile, width float32) {
	ch := &a.side.changes
	sf := ch.files[scope+"|"+f.Path]
	ui.Column(c).FillWidth().AlignItems(ui.Stretch).Padding(4, 0, sectionGap, 0).Children(func() {
		switch {
		case sf.err != "" && sf.d == nil:
			a.sectionNote(c, pal, locales.ChangesCantRead()+": "+sf.err)
		case sf.text.Binary:
			a.sectionNote(c, pal, locales.ChangesBinary())
		case sf.text.Large && sf.d == nil:
			a.sectionNote(c, pal, locales.ChangesTooLarge())
		case sf.d == nil:
			ui.Column(c.Key("loading")).Height(48).Center().Children(func() { ui.Spinner(c) })
		default:
			a.diffOptions(c, pal, s, sf, width)
			diff := editor.DiffView(c.Key("diff"), sf.d)
			if diff.FocusWithin() {
				ch.focus = sf
			}
		}
	})
}

// fileHeader is a changed file's header: its change, its name and folder
// and the lines it adds and removes, which a click folds or unfolds,
// running folding first when set. remote tells whether the list is of
// another machine's worktree, whose paths this machine cannot open.
func (a *App) fileHeader(c *ui.Context, pal *palette, scope, root string, f proto.GitFile, folding func(), remote bool) {
	ch := &a.side.changes
	key := scope + "|" + f.Path
	collapsed := a.fileCollapsed(scope, f)
	// Across the viewer, edge to edge.
	hdr := ui.Row(c.Key("hdr")).Height(stickyH).Padding(0, 10, 0, 12).Gap(8).AlignItems(ui.Center).Background(pal.chip)
	if hdr.Hovered() {
		hdr.Background(pal.rowHover.Mix(pal.chip, 0.5))
	}
	tip := f.Path
	if f.OldPath != "" {
		tip = f.OldPath + " → " + f.Path
	}
	hdr.Tooltip(tip)
	if hdr.Clicked() {
		if folding != nil {
			folding()
		}
		if ch.collapsed == nil {
			ch.collapsed = map[string]bool{}
		}
		ch.collapsed[key] = !collapsed
	}
	hdr.Children(func() {
		chev := ui.Icon(c, chevronIcon).Size(10, 10).TextColor(pal.textFaint).Shrink(0)
		chev.Rotate(chev.AnimateTo("turn", 90*(1-b2f(collapsed)), ui.Snappy))
		a.statusBadge(c, pal, f.Status)
		dir, name := path.Split(f.Path)
		fg := pal.text
		if f.Status == "deleted" {
			fg = pal.textMuted
		}
		ui.Text(c, name).FontSize(13).FontWeight(600).TextColor(fg).SingleLine().Ellipsis("…").Shrink(0).MaxWidth(260)
		if sf := ch.files[key]; sf != nil && a.diffTarget(sf).dirty() {
			ui.Box(c).Size(7, 7).Radius(3.5).Shrink(0).Background(pal.textMuted).Description(locales.ViewerUnsaved())
		}
		ui.Text(c, strings.TrimSuffix(dir, "/")).FontSize(12).TextColor(pal.textFaint).SingleLine().Ellipsis("…").Grow(1).MinWidth(0)
		if f.Binary {
			ui.Text(c, locales.ChangesBinary()).FontSize(11.5).TextColor(pal.textFaint).SingleLine()
		} else {
			a.lineCounts(c, pal, f.Added, f.Removed, 12)
		}
		if f.Status != "deleted" && !remote {
			full := filepath.Join(root, filepath.FromSlash(f.Path))
			iconButton(c, "open", openFileIcon, locales.ChangesOpenFile(), pal, func() { openPath(full) })
		}
	})
}

// sectionNote says why a file shows no diff.
func (a *App) sectionNote(c *ui.Context, pal *palette, text string) {
	ui.Text(c, text).FontSize(12.5).TextColor(pal.textMuted).Padding(10, 12).LineHeight(1.4)
}

// repoLabel names a repository entry in the Changes sidebar's picker.
func repoLabel(r proto.GitRepo) string {
	if r.Rel == "" {
		return locales.ChangesRootRepo(proto.DirName(r.Root))
	}
	return r.Rel
}

// repoPopup chooses which git repository the Changes tab displays, binding a
// persistent repoChoice entry per workspace root.
func (a *App) repoPopup(c *ui.Context, pal *palette, cf *changesFrame) {
	ch := &a.side.changes
	if ch.pickedRepo == nil {
		ch.pickedRepo = map[string]*repoChoice{}
	}
	h := a.hostOf(cf.pane.ID)
	pick := ch.pickedRepo[cf.repoKey]
	if pick == nil {
		pick = &repoChoice{root: cf.active.Root}
		ch.pickedRepo[cf.repoKey] = pick
	} else if pick.root == "" || !slices.ContainsFunc(cf.repos, func(r proto.GitRepo) bool { return sameHostPath(h, r.Root, pick.root) }) {
		pick.root = cf.active.Root
	}
	key := "repo-" + cf.repoKey
	sel := ui.SelectBase(c.Key(key), &pick.root)
	open := sel.Open()
	if sel.Trigger.Changed() {
		pick.manual = false
	}
	tint := pal.text.Alpha(0.055)
	if pal.dark {
		tint = ui.RGBA(255, 255, 255, 0.07)
	}
	bg := tint
	if open || sel.Trigger.Pressed() {
		bg = tint.Mix(pal.text, 0.07)
	} else if sel.Trigger.Hovered() {
		bg = tint.Mix(pal.text, 0.035)
	}
	tip := h.shortDir(cf.active.Root)
	if cf.active.Branch != "" {
		tip += " (" + cf.active.Branch + ")"
	}
	trig := sel.Trigger.Grow(1).MinWidth(0).Height(26).Padding(0, 6, 0, 8).Gap(6).Radius(7).
		AlignItems(ui.Center).Cursor(ui.CursorDefault).Label(locales.ChangesRepo()).Tooltip(tip)
	trig.Background(trig.AnimateColor("bg", bg, ui.Animation{Duration: 110 * time.Millisecond}))
	trig.Children(func() {
		ui.Icon(c, branchIcon).Size(12, 12).TextColor(pal.textFaint).Shrink(0)
		ui.Text(c, repoLabel(cf.active)).FontSize(12.5).TextColor(pal.text).SingleLine().Ellipsis("…").MinWidth(0).Grow(1)
		ui.Icon(c, updownIcon).Size(14, 14).TextColor(pal.textMuted).Shrink(0)
	})
	const menuKey = "changes-repo"
	var spot ui.Element
	maxH := float32(0)
	if open {
		at := max(slices.IndexFunc(cf.repos, func(r proto.GitRepo) bool { return sameHostPath(h, r.Root, pick.root) }), 0)
		spot, maxH = menuSpot(c, menuKey, trig.Bounds(), at, len(cf.repos))
	}
	sel.Popup(func(panel ui.Element) {
		menuPanel(panel, pal).AttachTo(spot, ui.AnchorTopLeft, ui.AnchorTopLeft).MaxWidth(340)
		menuWidths[menuKey] = panel.Bounds().W
		over := panel.Hovered()
		ui.Scroll(c.Key("items")).MaxHeight(maxH - 2*menuPad).Children(func() {
			for _, r := range cf.repos {
				item := sel.Item(r.Root)
				cur := sameHostPath(h, r.Root, pick.root)
				hi := item.Highlighted() && (item.Hovered() || !over && !cur)
				repoMenuRow(c, item, repoLabel(r), r.Branch, cur, hi, pal)
			}
		})
	})
}

func repoMenuRow(c *ui.Context, item ui.Element, label, branch string, current, highlighted bool, pal *palette) {
	item.Height(menuItemH).Padding(0, 10, 0, 6).Gap(6).Radius(7).AlignItems(ui.Center)
	fg, sub := pal.text, pal.textFaint
	if highlighted {
		item.Background(pal.accent)
		fg = ui.Hex("#ffffff")
		sub = fg.Alpha(0.8)
	}
	item.TextColor(fg).Children(func() {
		mark := ui.Icon(c, checkIcon).Size(12, 12).Shrink(0)
		if !current {
			mark.Opacity(0)
		}
		ui.Text(c, label).FontSize(12.5).SingleLine().Ellipsis("…").MinWidth(0).Grow(1)
		if branch != "" {
			ui.Text(c, branch).FontSize(11.5).TextColor(sub).SingleLine().Ellipsis("…").Shrink(1).MaxWidth(96)
		}
	})
}

// repoTag shows the single discovered sub-repository when the workspace folder
// itself is not a git repository.
func (a *App) repoTag(c *ui.Context, pal *palette, cf *changesFrame) {
	h := a.hostOf(cf.pane.ID)
	tip := h.shortDir(cf.active.Root)
	if cf.active.Branch != "" {
		tip += " (" + cf.active.Branch + ")"
	}
	ui.Row(c.Key("repo-tag")).Grow(1).MinWidth(0).Height(26).Padding(0, 4).Gap(6).AlignItems(ui.Center).Tooltip(tip).Children(func() {
		ui.Icon(c, branchIcon).Size(12, 12).TextColor(pal.textFaint).Shrink(0)
		ui.Text(c, repoLabel(cf.active)).FontSize(12.5).TextColor(pal.textMuted).SingleLine().Ellipsis("…").MinWidth(0).Grow(1)
	})
}

// hideSubreposButton toggles HideAddedSubrepos directly from the Changes tab.
func (a *App) hideSubreposButton(c *ui.Context, pal *palette) {
	hide := a.set.HideAddedSubrepos
	svg, label := eyeIcon, locales.ChangesHideAddedSubrepos()
	if hide {
		svg, label = eyeOffIcon, locales.ChangesShowAddedSubrepos()
	}
	b := ui.ButtonBase(c.Key("hide-subrepos")).Size(28, 26).Radius(6).Center().Label(label).Tooltip(label)
	fg := pal.textMuted
	switch {
	case hide:
		fg = pal.text
		b.Background(pal.rowSelected)
		if b.Hovered() {
			b.Background(pal.rowHover)
		}
	case b.Pressed():
		b.Background(pal.rowHover.Alpha(0.12))
	case b.Hovered():
		b.Background(pal.rowHover)
		fg = pal.text
	}
	b.TextColor(fg).Children(func() { ui.Icon(c, svg).Size(15, 15) })
	if b.Clicked() {
		set := a.set
		set.HideAddedSubrepos = !hide
		a.applySettings(set)
	}
}

// fetchRepos asks kerod for nested git repositories under dir.
func (a *App) fetchRepos(h *host, dir, stamp string) {
	ch := &a.side.changes
	if ch.repos == nil || len(ch.repos) > 64 {
		ch.repos = map[string]*repoList{}
	}
	key := filesKey(h, dir)
	rl := ch.repos[key]
	if rl == nil {
		rl = &repoList{}
		ch.repos[key] = rl
	}
	rl.busy = true
	gen, cl, started := ch.gen, h.cl, time.Now()
	go func() {
		var res proto.GitRepos
		err := cl.Call("git.repos", proto.GitReposParams{Dir: dir}, &res)
		a.update(func() {
			rl.busy = false
			if h.cl != cl || ch.gen != gen {
				return
			}
			rl.tried, rl.stamp, rl.gen = time.Now(), stamp, gen
			if err != nil {
				return
			}
			rl.repos, rl.fetched = res.Repos, started
			if pick := ch.pickedRepo[key]; pick != nil && pick.manual {
				if i := slices.IndexFunc(res.Repos, func(r proto.GitRepo) bool { return sameHostPath(h, r.Root, pick.root) }); i >= 0 {
					pick.root = res.Repos[i].Root
					pick.manual = false
				}
			}
		})
	}()
}

// fetchSubStatus asks kerod for the latest GitInfo of a selected sub-repository.
func (a *App) fetchSubStatus(h *host, dir string) {
	ch := &a.side.changes
	if ch.subInfo == nil || len(ch.subInfo) > 64 {
		ch.subInfo = map[string]*subGit{}
	}
	key := filesKey(h, dir)
	sg := ch.subInfo[key]
	if sg == nil {
		sg = &subGit{}
		ch.subInfo[key] = sg
	}
	sg.busy = true
	gen, cl, started := ch.gen, h.cl, time.Now()
	go func() {
		var info proto.GitInfo
		err := cl.Call("git.status", proto.GitParams{Dir: dir}, &info)
		a.update(func() {
			sg.busy = false
			if h.cl != cl || ch.gen != gen {
				return
			}
			sg.tried, sg.gen = time.Now(), gen
			if err == nil && sameHostPath(h, dir, info.Root) {
				sg.info, sg.fetched = &info, started
			} else {
				sg.info = nil
			}
		})
	}()
}

// fetchChanges asks kerod for the list of a pane's changes since a base.
func (a *App) fetchChanges(scope, stamp, root string, params proto.GitParams) {
	h := a.hostOf(params.Pane)
	cl := h.gitClient(params.Dir)
	if cl == nil {
		return
	}
	ch := &a.side.changes
	ch.busy, ch.since = true, time.Now()
	if ch.scope != scope {
		ch.err = ""
	}
	go func() {
		var res proto.GitChanges
		err := cl.Call("git.changes", params, &res)
		a.update(func() {
			ch.busy = false
			if h.cl == cl {
				ch.fetched, ch.scope, ch.stamp = time.Now(), scope, stamp
				ch.storeChanges(h, root, &res, err)
			}
		})
	}()
}

// storeChanges only caches the worktree requested. A mismatched list
// would also give the diff editor the wrong root for saving files.
func (ch *changesState) storeChanges(h *host, root string, res *proto.GitChanges, err error) {
	if err == nil && !sameHostPath(h, root, res.Root) {
		err = fmt.Errorf("git.changes returned worktree %q, expected %q", res.Root, root)
	}
	if err != nil {
		ch.res, ch.err = nil, err.Error()
		delete(ch.lists, ch.scope)
		return
	}
	ch.res, ch.err = res, ""
	if ch.lists == nil || len(ch.lists) > 12 {
		ch.lists = map[string]*proto.GitChanges{}
	}
	ch.lists[ch.scope] = res
}

// statusBadge is a file's change as a letter in its color: A added, M
// modified, D deleted, R renamed, T a change of type.
func (a *App) statusBadge(c *ui.Context, pal *palette, status string) {
	letter, col := a.statusLetter(pal, status)
	ui.Box(c).Size(18, 18).Radius(5).Shrink(0).Center().Background(col.Alpha(0.14)).Children(func() {
		ui.Text(c, letter).FontSize(11).FontWeight(650).TextColor(col).SingleLine()
	})
}

// statusLetter is a file's change as a letter, and its color.
func (a *App) statusLetter(pal *palette, status string) (string, ui.Color) {
	added, removed, modified := a.diffColors(pal)
	switch status {
	case "added":
		return "A", added
	case "deleted":
		return "D", removed
	case "renamed":
		return "R", modified
	case "type":
		return "T", modified
	}
	return "M", modified
}

// lineCounts shows lines added and removed, as +12 −3, in the diffs'
// colors; nothing for none.
func (a *App) lineCounts(c *ui.Context, pal *palette, added, removed int, size float32) {
	if added == 0 && removed == 0 {
		return
	}
	plus, minus, _ := a.diffColors(pal)
	ui.Row(c).Gap(5).Shrink(0).Children(func() {
		if added > 0 {
			ui.Text(c, "+"+itoa(added)).FontSize(size).FontFeatures("tnum").TextColor(plus).SingleLine()
		}
		if removed > 0 {
			ui.Text(c, "−"+itoa(removed)).FontSize(size).FontFeatures("tnum").TextColor(minus).SingleLine()
		}
	})
}

// diffColors are the colors of lines added, removed and modified: the
// terminals' green, red and yellow, so that a diff reads as one printed in
// the pane beside it.
func (a *App) diffColors(pal *palette) (added, removed, modified ui.Color) {
	light, dark := a.termThemes()
	t := light
	if pal.dark {
		t = dark
	}
	return t.Palette[2], t.Palette[1], t.Palette[3]
}

// codeTheme is the diffs' colors: the card's, with the diff colors.
func (a *App) codeTheme(c *ui.Context, pal *palette) *editor.Theme {
	added, removed, modified := a.diffColors(pal)
	key := fmt.Sprint(pal.dark, added, removed, modified)
	if a.side.theme == nil || a.side.themeKey != key {
		t := editor.DefaultTheme(c.Theme())
		t.Background, t.Text = pal.card, pal.text
		t.Added, t.Deleted, t.Modified = added, removed, modified
		a.side.theme, a.side.themeKey = t, key
	}
	return a.side.theme
}

// sideMessage says why the view shows nothing.
func (a *App) sideMessage(c *ui.Context, pal *palette, title, detail string) {
	ui.Column(c).Grow(1).Center().Gap(6).Padding(24).Children(func() {
		ui.Text(c, title).FontSize(14).FontWeight(600).TextColor(pal.text).TextAlign(ui.Center)
		if detail != "" {
			ui.Text(c, detail).FontSize(12.5).TextColor(pal.textMuted).MaxWidth(300).TextAlign(ui.Center).LineHeight(1.4)
		}
	})
}

// --- a file's diff ---

// fetchFile asks kerod for a file's text in the base and now; known is
// the hash of the text shown, which kerod then sends again only when it
// changed.
func (a *App) fetchFile(sf *sideFile, known string) {
	h := a.hostOf(sf.pane)
	cl := h.gitClient(sf.dir)
	if cl == nil {
		return
	}
	// syncFiles may rebind this diff to another pane on the next frame.
	params := proto.GitParams{
		Pane: sf.pane, Base: sf.base, Dir: sf.dir,
		Path: sf.f.Path, OldPath: sf.f.OldPath, Known: known,
	}
	sf.busy = true
	go func() {
		var t proto.GitText
		err := cl.Call("git.file", params, &t)
		a.update(func() {
			sf.busy = false
			if h.cl != cl {
				sf.gen = -1 // ask the new connection
				return
			}
			if err != nil {
				sf.err = err.Error()
				return
			}
			sf.err = ""
			if !t.Same {
				a.showText(sf, t)
			}
		})
	}()
}

// showText puts a file's text in its diff: anew for its first, else as
// edits, so that the diff keeps where it was scrolled; the new side not
// while the user has edits of it to write.
func (a *App) showText(sf *sideFile, t proto.GitText) {
	if sf.d != nil && !sf.patch && (sf.d.New.Modified() || sf.edits.saving) {
		// The user has edits of their own in this text: they stay as
		// they are, and the file is as it was read, whether it grew too
		// big to show or is no text at all. The hash stays as it was
		// too, so that saving asks before it writes over a file that
		// has changed.
		if !t.Binary && !t.Large {
			replaceText(sf.d.Old, t.Old)
		}
		return
	}
	sf.text = proto.GitText{Binary: t.Binary, Large: t.Large}
	sf.hash = t.Hash
	switch {
	case t.Binary || t.Large && t.Patch == "":
		sf.d, sf.patch = nil, false
	case t.Large:
		sf.d, sf.patch = &editor.DiffState{}, true
		if files, err := editor.ParsePatch(t.Patch); err == nil && len(files) > 0 {
			sf.d.SetPatch(files[0])
		}
	case sf.d == nil || sf.patch:
		lang := editor.LanguageFor(path.Base(sf.f.Path))
		old, now := editor.NewBuffer(t.Old), editor.NewBuffer(t.New)
		old.SetLanguage(lang)
		now.SetLanguage(lang)
		sf.d, sf.patch = &editor.DiffState{Old: old, New: now}, false
		h := a.hostOf(sf.pane)
		a.restoreEdit(sideChanges, h, sf.scope, h.joinPath(sf.root, sf.f.Path), now, &sf.hash)
	default:
		replaceText(sf.d.Old, t.Old)
		replaceText(sf.d.New, t.New)
		sf.d.New.MarkSaved()
	}
}

// replaceText makes a buffer's text text by one edit of what differs
// between them, on whole characters.
func replaceText(b *editor.Buffer, text string) {
	// A buffer keeps its lines' \r\n as \n.
	text = strings.ReplaceAll(text, "\r\n", "\n")
	cur := b.String()
	if cur == text {
		return
	}
	p := 0
	for p < len(cur) && p < len(text) && cur[p] == text[p] {
		p++
	}
	for p > 0 && p < len(cur) && !utf8.RuneStart(cur[p]) {
		p--
	}
	q := 0
	for q < len(cur)-p && q < len(text)-p && cur[len(cur)-1-q] == text[len(text)-1-q] {
		q++
	}
	for q > 0 && !utf8.RuneStart(cur[len(cur)-q]) {
		q--
	}
	b.Edit(editor.Edit{Start: p, End: len(cur) - q, Text: text[p : len(text)-q]})
}

// diffSplit tells whether diffs show side by side in a viewer this wide.
func (a *App) diffSplit(width float32) bool {
	switch a.set.DiffLayout {
	case "split":
		return true
	case "unified":
		return false
	}
	return width >= splitWidth
}

// diffOptions sets a file's diff's looks and actions for this frame: its
// new side edits (edits.go), and in a turn, while no agent of the session
// works, Revert and Keep show on each change, as the user reviews what
// the agent did.
func (a *App) diffOptions(c *ui.Context, pal *palette, s *proto.Session, sf *sideFile, width float32) {
	d := sf.d
	d.FitContent = true
	d.Wrap = a.set.WrapLines
	d.Font = ui.Font{Family: a.termFamily(), Size: max(a.set.FontSize-1, 10)}
	d.Theme = a.codeTheme(c, pal)
	d.Layout = editor.DiffUnified
	if a.diffSplit(width) {
		d.Layout = editor.DiffSplit
	}
	working := sessionWorking(s)
	// The new side, the file now, edits.
	d.Editable = !sf.patch && !sf.writing && sf.f.Status != "deleted"
	d.RenderSeparator = func(c *ui.Context, sep ui.Element, s *editor.DiffSeparator) { a.separator(c, pal, sep, s) }
	d.HunkActions = sf.base == git.BaseTurn && !sf.patch && !working && !sf.writing
	d.RenderHunkActions = func(c *ui.Context, bar ui.Element, h *editor.DiffHunkActions) {
		floating(bar.Gap(2).Padding(3).Radius(8).Background(pal.popover).AlignItems(ui.Center), pal)
		bar.Children(func() {
			if hunkButton(c, "revert", revertIcon, locales.ChangesRevert(), locales.ChangesRevertTip(), pal) {
				h.Revert()
				a.writeBack(sf)
			}
			if hunkButton(c, "keep", checkIcon, locales.ChangesKeep(), locales.ChangesKeepTip(), pal) {
				h.Keep()
			}
		})
	}
}

// separator is a diff's unchanged lines collapsed between its changes:
// chevrons that show more of them, up or down, and "N unmodified lines",
// which shows them all, on the diff's own background, with no bar; or a
// patch's hunk's header. Shift shows them all from any of them.
func (a *App) separator(c *ui.Context, pal *palette, sep ui.Element, s *editor.DiffSeparator) {
	sep.Children(func() {
		// Its chevron under the file's header's: the header's starts 12 in,
		// 10 wide, and the button's icon, 11 wide, sits in 24.
		ui.Row(c).Grow(1).AlignSelf(ui.Stretch).AlignItems(ui.Center).Gap(2).Padding(0, 12, 0, 5).Children(func() {
			if s.Lines == 0 {
				ui.Text(c, s.Header).Font(s.Font().Family).FontSize(s.Font().Size-1).TextColor(pal.textFaint).SingleLine().Shrink(1).Padding(0, 7)
				return
			}
			expand := func(fn func()) func() {
				return func() {
					if c.Modifiers()&ui.Shift != 0 {
						fn = s.ExpandAll
					}
					fn()
				}
			}
			chevron := func(key string, svg *ui.SVG, label string, fn func()) {
				b := ui.ButtonBase(c.Key(key)).Size(24, 24).Radius(6).Center().TextColor(pal.textMuted).Label(label).Tooltip(label)
				if b.Hovered() || b.Pressed() {
					b.Background(pal.rowHover).TextColor(pal.text)
				}
				b.Children(func() { ui.Icon(c, svg).Size(11, 11) })
				if b.Clicked() {
					expand(fn)()
				}
			}
			switch {
			case s.First:
				chevron("up", chevronUpIcon, locales.ChangesExpandUp(), s.ExpandUp)
			case s.Last:
				chevron("down", chevronDownIcon, locales.ChangesExpandDown(), s.ExpandDown)
			case s.Lines <= s.Step:
				chevron("all", chevronIcon, locales.ChangesExpandAll(), s.ExpandAll)
			default:
				chevron("down", chevronDownIcon, locales.ChangesExpandDown(), s.ExpandDown)
				chevron("up", chevronUpIcon, locales.ChangesExpandUp(), s.ExpandUp)
			}
			label := locales.ChangesUnmodified(s.Lines)
			b := ui.ButtonBase(c.Key("lines")).Height(24).Padding(0, 4).Radius(6).AlignItems(ui.Center).Label(label).Tooltip(locales.ChangesExpandAll())
			b.Children(func() {
				fg := pal.textFaint
				if b.Hovered() {
					fg = pal.textMuted
				}
				ui.Text(c, label).FontSize(12).TextColor(fg).SingleLine()
			})
			if b.Clicked() {
				s.ExpandAll()
			}
		})
	})
}

// hunkButton is a small button of a change's actions, an icon and a
// label.
func hunkButton(c *ui.Context, key string, svg *ui.SVG, label, tip string, pal *palette) bool {
	b := ui.ButtonBase(c.Key(key)).Height(24).Padding(0, 8).Gap(5).Radius(6).AlignItems(ui.Center).
		TextColor(pal.textMuted).Label(label).Tooltip(tip)
	if b.Hovered() || b.Pressed() {
		b.Background(pal.rowHover).TextColor(pal.text)
	}
	b.Children(func() {
		ui.Icon(c, svg).Size(13, 13)
		ui.Text(c, label).FontSize(12).FontWeight(500).SingleLine()
	})
	return b.Clicked()
}

// writeBack writes a file's diff's new text, which a change reverted
// changed, to the file, through kerod, which writes it only as the file
// was shown: one changed meanwhile is shown anew instead.
func (a *App) writeBack(sf *sideFile) {
	cl := a.hostOf(sf.pane).gitClient(sf.dir)
	if cl == nil {
		return
	}
	params := proto.GitWriteParams{
		Pane: sf.pane, Base: sf.base, Dir: sf.dir,
		Path: sf.f.Path, OldPath: sf.f.OldPath, Hash: sf.hash, Text: bufferText(sf.d.New),
	}
	v := sf.d.New.Version()
	sf.writing, sf.edits.saving = true, true
	go func() {
		var hash string
		err := cl.Call("git.revert", params, &hash)
		a.update(func() {
			sf.writing, sf.edits.saving = false, false
			if err != nil {
				a.toast(locales.ChangesRevertFailed(err.Error()))
				sf.d.New.MarkSaved()
				a.fetchFile(sf, "")
				return
			}
			sf.hash = hash
			if sf.d.New.Version() == v {
				sf.d.New.MarkSaved()
			}
			a.invalidateChanges()
		})
	}()
}
