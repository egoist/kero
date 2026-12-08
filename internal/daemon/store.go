package daemon

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sync"
	"time"

	"kero/internal/proto"
	"kero/internal/settings"
)

// The daemon keeps its projects and sessions in state.json, and each
// session's screen and scrollback in sessions/<id>.vt, so that after the
// daemon itself ends, as when the Mac restarts, the next one starts every
// session again where it was, with what it showed.

type savedState struct {
	Version  int             `json:"version"`
	Projects []proto.Project `json:"projects"`
	Sessions []savedSession  `json:"sessions"`
	Saved    int64           `json:"saved"`
}

type savedSession struct {
	ID         string          `json:"id"`
	Project    string          `json:"project"`
	Name       string          `json:"name,omitempty"`
	AgentNamed bool            `json:"agentNamed,omitempty"`
	Created    int64           `json:"created"`
	Layout     *proto.Layout   `json:"layout,omitempty"`
	Focus      string          `json:"focus,omitempty"`
	Zoomed     string          `json:"zoomed,omitempty"`
	Panes      []savedPane     `json:"panes"`
	Worktree   *proto.Worktree `json:"worktree,omitempty"`
}

type savedPane struct {
	ID      string   `json:"id"`
	Dir     string   `json:"dir,omitempty"`
	Command []string `json:"command,omitempty"`
	// URL and Title are a browser pane's page.
	URL   string `json:"url,omitempty"`
	Title string `json:"title,omitempty"`
	// Agent is the agent's session that ran in it, to resume, and Turn
	// where its last turn started.
	Agent   *proto.AgentSession `json:"agent,omitempty"`
	Turn    *proto.Turn         `json:"turn,omitempty"`
	Created int64               `json:"created"`
	Cols    int                 `json:"cols"`
	Rows    int                 `json:"rows"`
}

func (d *Daemon) statePath() string { return filepath.Join(d.dir, "state.json") }

// historyPath is where a pane's history is kept, for a restore.
func (d *Daemon) historyPath(id string) string { return filepath.Join(d.dir, "sessions", id+".vt") }

func (d *Daemon) saveLoop() {
	snaps := time.NewTicker(10 * time.Second)
	defer snaps.Stop()
	for {
		select {
		case <-d.saveCh:
			time.Sleep(300 * time.Millisecond)
			d.saveSerialized(func() {
				d.saveState()
				d.noteConversations()
				d.saveConversations()
			})
		case <-snaps.C:
			d.saveSerialized(func() {
				d.saveHistories(false)
				d.noteConversations()
				d.saveConversations()
			})
		case <-d.quit:
			return
		}
	}
}

func (d *Daemon) saveState() {
	d.mu.Lock()
	st := savedState{Version: 2, Projects: d.projects, Saved: time.Now().UnixMilli()}
	for _, s := range d.sessions {
		st.Sessions = append(st.Sessions, s.saved())
	}
	st.Sessions = append(st.Sessions, d.unrestored...)
	data, err := json.MarshalIndent(st, "", "  ")
	d.mu.Unlock()
	if err != nil {
		d.log.Printf("the state: %v", err)
		return
	}
	if err := writeAtomic(d.statePath(), data); err != nil {
		// The state stays as it was: the sessions it holds are the
		// ones the next daemon starts again, and a failure to write
		// them is said, not swallowed.
		d.log.Printf("writing the state: %v", err)
	}
}

// saved returns the session's on-disk form: its live panes and any
// panes that did not come back this start. d.mu is held.
func (s *session) saved() savedSession {
	ss := savedSession{
		ID: s.id, Project: s.project, Name: s.name, AgentNamed: s.agentNamed,
		Created: s.created, Layout: s.layout, Focus: s.focus, Zoomed: s.zoomed, Worktree: s.worktree,
	}
	for _, p := range s.panes {
		p.mu.Lock()
		sp := savedPane{ID: p.info.ID, Dir: p.info.Dir, Command: p.info.Command, URL: p.info.URL,
			Agent: p.info.AgentSession, Turn: p.info.Turn, Created: p.info.Created, Cols: p.info.Cols, Rows: p.info.Rows}
		if p.info.Browser() {
			sp.Title = p.info.Title
		}
		ss.Panes = append(ss.Panes, sp)
		p.mu.Unlock()
	}
	// A pane that did not come back this start is still the
	// session's: saved again so the next daemon can try it.
	ss.Panes = append(ss.Panes, s.lost...)
	return ss
}

// saveHistories writes the panes' histories that changed, or all.
func (d *Daemon) saveHistories(force bool) {
	d.mu.Lock()
	panes := make([]*pane, 0, len(d.panes))
	for _, p := range d.panes {
		panes = append(panes, p)
	}
	d.mu.Unlock()
	for _, p := range panes {
		if h := p.history(force); h != nil {
			if err := writeAtomic(d.historyPath(p.info.ID), h); err != nil {
				// The scrollback is the pane's still: a write that
				// failed does not take it away, and it is saved
				// again the next time.
				d.log.Printf("the history of %s: %v", p.info.ID, err)
				p.keepHistory()
			}
		}
	}
}

func writeAtomic(path string, data []byte) error {
	// A file that is there but cannot be read is not written over: the
	// rename needs only the folder's permission, and the file it
	// replaces is the only copy of what the user had — the state they
	// could have taken back with a chmod is gone for good instead. One
	// that is not there is no news.
	if f, err := os.Open(path); err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			return err
		}
	} else {
		f.Close()
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// saveMu serializes the writes of the state, the conversations and the
// panes' histories: the save loop, a stop's signal and the shutdown and
// restart calls all save, and two of them writing one file's .tmp at
// once would leave it half of each, which the rename then keeps.
var saveMu sync.Mutex

// saveSerialized runs one save of the daemon's files, one at a time.
func (d *Daemon) saveSerialized(fn func()) {
	saveMu.Lock()
	defer saveMu.Unlock()
	fn()
}

// restore starts again the sessions of the last daemon, which ended
// without closing them.
func (d *Daemon) restore() {
	// The daemon's lock: the network listeners are up already, and a
	// remote client that connects now must not read the state as it is
	// restored.
	d.mu.Lock()
	defer d.mu.Unlock()
	data, err := os.ReadFile(d.statePath())
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			// No state file is a daemon that never ran; a file that
			// cannot be read is one that is there and is lost.
			d.log.Printf("reading the state: %v", err)
		}
		return
	}
	var st savedState
	if err := json.Unmarshal(data, &st); err != nil {
		d.log.Printf("the state of the last daemon could not be read: %v", err)
		return
	}
	set := settings.Load()
	if !set.RestoreSessions {
		// The projects stay; the sessions of the last daemon do not.
		d.projects = st.Projects
		return
	}
	d.projects = st.Projects
	when := time.UnixMilli(st.Saved).Format("Mon Jan 2 15:04")
	sessions, panes := 0, 0
	for _, ss := range st.Sessions {
		s := &session{id: ss.ID, project: ss.Project, name: ss.Name, agentNamed: ss.AgentNamed, created: ss.Created, restored: true, focus: ss.Focus, worktree: ss.Worktree}
		for _, sp := range ss.Panes {
			if p := d.restorePane(s.id, sp, when, set.ResumeAgents); p != nil {
				s.panes = append(s.panes, p)
				d.panes[p.info.ID] = p
			} else {
				s.lost = append(s.lost, sp)
			}
		}
		if len(s.panes) == 0 {
			if len(ss.Panes) > 0 {
				d.unrestored = append(d.unrestored, ss)
				d.log.Printf("session %s not restored; kept for the next start", ss.ID)
			}
			continue
		}
		if sameLeaves(ss.Layout, s.panes) {
			s.layout = ss.Layout
		} else {
			for _, p := range s.panes[1:] {
				if s.layout == nil {
					s.layout = &proto.Layout{Pane: s.panes[0].info.ID}
				}
				s.layout = s.layout.Split(s.panes[0].info.ID, p.info.ID, "right", 0.5)
			}
		}
		// The zoomed pane, when it is one that came back: a pane that did
		// not (an agent's shell that failed, a browser's page not loaded)
		// is no pane to zoom.
		if ss.Zoomed != "" && slices.ContainsFunc(s.panes, func(p *pane) bool { return p.info.ID == ss.Zoomed }) {
			s.zoomed = ss.Zoomed
		}
		d.sessions = append(d.sessions, s)
		sessions++
		panes += len(s.panes)
		d.log.Printf("session %s restored, %d panes", s.id, len(s.panes))
	}
	// The one line a restart after a crash is found by: what the
	// predecessor left and what came back with it.
	d.log.Printf("picked up after a previous kerod (state saved %s): %d sessions, %d panes restored", when, sessions, panes)
}

// restorePane starts a pane of the last daemon again, under its
// scrollback, in its directory, with the agent it ran resumed; a browser
// pane comes back on its page, which the app loads.
func (d *Daemon) restorePane(sid string, sp savedPane, when string, resumeAgents bool) *pane {
	now := time.Now().UnixMilli()
	if sp.URL != "" {
		p, _ := newPane(d, sid, proto.Pane{
			ID: sp.ID, Dir: sp.Dir, URL: sp.URL, Title: sp.Title, Status: proto.Idle, Since: now,
			Created: sp.Created, Restored: true,
		})
		return p
	}
	var command []string
	var reason string
	if resumeAgents || sp.Agent == nil {
		command, reason = resumeCommandWithReason(sp.Agent)
	} else {
		sp.Agent = nil
		reason = "agent resumption disabled"
	}
	p, err := newPane(d, sid, proto.Pane{
		ID: sp.ID, Dir: sp.Dir, Command: sp.Command, Status: proto.Idle, Since: now,
		Created: sp.Created, Cols: sp.Cols, Rows: sp.Rows, Restored: true, AgentSession: sp.Agent, Turn: sp.Turn,
	})
	if err != nil {
		d.log.Printf("restoring %s: %v", sp.ID, err)
		return nil
	}
	// What the session showed, down to where its cursor was, with the
	// new shell under it: what a program drew below the cursor, as an
	// agent's status bar, goes, rather than show under the new shell's
	// prompt. History carries no modes and no cursor to undo.
	h, err := os.ReadFile(d.historyPath(sp.ID))
	if err == nil && len(h) > 0 {
		p.term.Feed(h)
		p.term.Feed([]byte("\x1b[2m── restored · session ended " + when + " ──\x1b[0m\r\n"))
	} else if err != nil && !os.IsNotExist(err) {
		// The pane restores without its scrollback, and the log says so.
		d.log.Printf("restoring the history of %s: %v", sp.ID, err)
	}
	// Marked for the history's save before the shell starts: the pump
	// that reads its output marks the pane under its lock, and a mark
	// written after the start would race the pump's.
	p.dirty = true
	// The shell alone: what ran in it may not want to run again unasked.
	// But an agent's conversation, which only waits for the user.
	if err := p.start(command, nil); err != nil {
		d.log.Printf("restoring %s: %v", sp.ID, err)
		p.term.Close()
		return nil
	}
	if reason != "" {
		d.log.Printf("pane %s restored as shell: %s", sp.ID, reason)
	}
	return p
}

// resumeCommand is the command that resumes an agent's session, nil for
// none.
func resumeCommand(a *proto.AgentSession) []string {
	command, _ := resumeCommandWithReason(a)
	return command
}

// resumeCommandWithReason also explains a shell fallback without including
// the agent's name or conversation ID in the diagnostic.
func resumeCommandWithReason(a *proto.AgentSession) ([]string, string) {
	if a == nil {
		return nil, "no agent session recorded"
	}
	if !agentSessionRe.MatchString(a.ID) {
		return nil, "invalid agent session ID"
	}
	switch a.Agent {
	case "claude":
		return []string{"claude", "--resume", a.ID}, ""
	case "codebuddy":
		return []string{"codebuddy", "--resume", a.ID}, ""
	case "codex":
		return []string{"codex", "resume", a.ID}, ""
	case "pi", "omp", "opencode", "pig":
		return []string{a.Agent, "--session", a.ID}, ""
	}
	return nil, "unsupported agent"
}

var agentSessionRe = regexp.MustCompile(`^[A-Za-z0-9_-]{1,128}$`)
