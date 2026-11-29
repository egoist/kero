package daemon

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"kero/internal/proto"
)

// kerod remembers the coding agents' conversations that its panes ran, as
// their hooks told it (pane.agentSession), in conversations.json, so that
// one can be picked up again after its pane is gone: the app's palette and
// `kero history` list them, and `kero resume` starts one again in a
// session of its own, with the agent's own resume.

// maxConversations is how many conversations kerod remembers, the last
// to run.
const maxConversations = 200

// convStore is the conversations kerod remembers, the last to run first.
// Its lock comes after d.mu and the panes' own.
type convStore struct {
	mu    sync.Mutex
	list  []proto.Conversation
	dirty bool
	// loadFailed tells that the file's conversations were never read:
	// a save reads it again first, or the write would take them away.
	loadFailed bool
	// gen counts the changes to the list that show in the app's sidebar:
	// a conversation added, forgotten, archived, ended or renamed, not
	// one that runs on (State.Conversations).
	gen uint64
	// titles are agents' titles of their conversations, as read from
	// their transcripts at a modification time, keyed by agent + "\x00" + id.
	titles map[string]transcriptTitle
}

type transcriptTitle struct {
	mod   time.Time
	title string
}

func (d *Daemon) convPath() string { return filepath.Join(d.dir, "conversations.json") }

// loadConversations reads the conversations the last kerod remembered.
func (d *Daemon) loadConversations() {
	data, err := os.ReadFile(d.convPath())
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			// No file is a daemon that remembered none; a file that
			// cannot be read is one that is there and is lost — and a
			// save before it can be read again would write over it.
			d.log.Printf("reading the conversations: %v", err)
			d.convs.mu.Lock()
			d.convs.loadFailed = true
			d.convs.mu.Unlock()
		}
		return
	}
	var list []proto.Conversation
	if err := json.Unmarshal(data, &list); err != nil {
		d.log.Printf("the conversations of the last daemon could not be read: %v", err)
		d.convs.mu.Lock()
		d.convs.loadFailed = true
		d.convs.mu.Unlock()
		return
	}
	list = slices.DeleteFunc(list, func(c proto.Conversation) bool {
		return resumeCommand(&proto.AgentSession{Agent: c.Agent, ID: c.ID}) == nil
	})
	d.convs.mu.Lock()
	// What was noted while the file could not be read is newer than
	// what it holds: the file's conversations it does not have come
	// back, and its own win where both have one.
	d.convs.list = mergeConversations(list, d.convs.list)
	d.convs.loadFailed = false
	d.convs.mu.Unlock()
}

// mergeConversations keeps the file's conversations the in-memory list
// does not have, the in-memory ones winning where both have one, the
// last to run first.
func mergeConversations(file, mem []proto.Conversation) []proto.Conversation {
	if len(mem) == 0 {
		return file
	}
	merged := slices.Clone(mem)
	for _, fc := range file {
		if !slices.ContainsFunc(merged, func(c proto.Conversation) bool {
			return c.Agent == fc.Agent && c.ID == fc.ID
		}) {
			merged = append(merged, fc)
		}
	}
	slices.SortFunc(merged, func(a, b proto.Conversation) int {
		switch {
		case a.Updated > b.Updated:
			return -1
		case a.Updated < b.Updated:
			return 1
		}
		return 0
	})
	if len(merged) > maxConversations {
		merged = merged[:maxConversations]
	}
	return merged
}

// saveConversations writes the conversations down, when they changed.
func (d *Daemon) saveConversations() {
	cs := &d.convs
	cs.mu.Lock()
	if !cs.dirty {
		cs.mu.Unlock()
		return
	}
	if cs.loadFailed {
		cs.mu.Unlock()
		// The file was never read: read it now, so the write below
		// does not take away what it holds. Still unreadable, the
		// write is refused as an unreadable file is, and the
		// conversations stay dirty for the next save.
		d.loadConversations()
		cs.mu.Lock()
	}
	cs.dirty = false
	data, err := json.MarshalIndent(cs.list, "", "  ")
	cs.mu.Unlock()
	if err != nil {
		d.log.Printf("the conversations: %v", err)
		cs.mu.Lock()
		cs.dirty = true
		cs.mu.Unlock()
		return
	}
	if err := writeAtomic(d.convPath(), data); err != nil {
		// The conversations stay as they were, and are written again
		// on the next save: the ones the last daemon remembered are
		// the ones the next one starts with, and a lost write is
		// lost for good.
		d.log.Printf("writing the conversations: %v", err)
		cs.mu.Lock()
		cs.dirty = true
		cs.mu.Unlock()
	}
}

// note remembers a conversation as it runs, at, keeping what c leaves out
// of what was known, and when it started.
func (cs *convStore) note(c proto.Conversation, at int64) {
	if resumeCommand(&proto.AgentSession{Agent: c.Agent, ID: c.ID}) == nil {
		return
	}
	cs.mu.Lock()
	defer cs.mu.Unlock()
	c.Session, c.Pane = "", ""
	i := slices.IndexFunc(cs.list, func(o proto.Conversation) bool { return o.Agent == c.Agent && o.ID == c.ID })
	if i >= 0 {
		old := cs.list[i]
		c.Started = old.Started
		c.Updated = max(old.Updated, at)
		if c.Dir == "" {
			c.Dir = old.Dir
		}
		if c.Project == "" {
			c.Project = old.Project
		}
		if c.Title == "" {
			c.Title = old.Title
		}
		if c == old {
			return
		}
		// One that runs again is no longer archived. Its title, which an
		// agent may change as it works, shows anew as it ends (noteEnded):
		// a change to it would only have the app ask again and again.
		was, now := old, c
		was.Updated, now.Updated, was.Title, now.Title = 0, 0, "", ""
		if was != now {
			cs.gen++
		}
		cs.list = slices.Delete(cs.list, i, i+1)
	} else {
		c.Started, c.Updated = at, at
		cs.gen++
	}
	// The last to run first.
	j, _ := slices.BinarySearchFunc(cs.list, c.Updated, func(o proto.Conversation, t int64) int {
		switch {
		case o.Updated > t:
			return -1
		case o.Updated < t:
			return 1
		}
		return 0
	})
	cs.list = slices.Insert(cs.list, j, c)
	if len(cs.list) > maxConversations {
		cs.list = cs.list[:maxConversations]
	}
	cs.dirty = true
}

// forget drops a conversation, reporting whether it was known.
func (cs *convStore) forget(agent, id string) bool {
	cs.mu.Lock()
	defer cs.mu.Unlock()
	n := len(cs.list)
	cs.list = slices.DeleteFunc(cs.list, func(o proto.Conversation) bool { return o.Agent == agent && o.ID == id })
	if len(cs.list) == n {
		return false
	}
	cs.dirty = true
	cs.gen++
	return true
}

// archive moves a conversation to the sidebar's Archived, or back,
// reporting whether it was known.
func (cs *convStore) archive(agent, id string, archived bool) bool {
	cs.mu.Lock()
	defer cs.mu.Unlock()
	i := slices.IndexFunc(cs.list, func(o proto.Conversation) bool { return o.Agent == agent && o.ID == id })
	if i < 0 {
		return false
	}
	if cs.list[i].Archived != archived {
		cs.list[i].Archived = archived
		cs.dirty = true
		cs.gen++
	}
	return true
}

// generation is the count of the list's changes (gen).
func (cs *convStore) generation() uint64 {
	cs.mu.Lock()
	defer cs.mu.Unlock()
	return cs.gen
}

func (cs *convStore) find(agent, id string) (proto.Conversation, bool) {
	cs.mu.Lock()
	defer cs.mu.Unlock()
	for _, c := range cs.list {
		if c.Agent == agent && c.ID == id {
			return c, true
		}
	}
	return proto.Conversation{}, false
}

// paneConversation is what a pane tells of the conversation its agent
// runs, nil for none; p.mu is held. name is its session's.
func paneConversation(p *pane, project, name string) *proto.Conversation {
	as := p.info.AgentSession
	if as == nil {
		return nil
	}
	c := &proto.Conversation{Agent: as.Agent, ID: as.ID, Dir: p.info.WorkDir(), Project: project, Name: name}
	if t := proto.CleanTitle(p.info.Title); t != "" && !genericTitle(t, as.Agent, c.Dir) {
		c.Title = t
	}
	return c
}

// genericTitle tells a title that says only which agent runs, as Claude
// Code's before its conversation has one, or Pi's "π - <dir>".
func genericTitle(t, agent, dir string) bool {
	if strings.EqualFold(t, agent) || strings.EqualFold(t, proto.AgentNames[agent]) {
		return true
	}
	if agent == "pi" {
		return t == "π" || (dir != "" && t == "π - "+proto.DirName(dir))
	}
	return false
}

// noteConversations remembers what the panes' agents run now, with their
// sessions' names and titles. With ended, they end, as their panes close.
func (d *Daemon) noteConversations() {
	now := time.Now().UnixMilli()
	type seen struct {
		c  proto.Conversation
		at int64
	}
	var all []seen
	d.mu.Lock()
	for _, s := range d.sessions {
		for _, p := range s.panes {
			p.mu.Lock()
			if c := paneConversation(p, s.project, s.name); c != nil {
				// When it last wrote: a conversation left at its prompt
				// for a day ran a day ago.
				all = append(all, seen{*c, min(max(p.info.Activity, p.info.Created), now)})
			}
			p.mu.Unlock()
		}
	}
	d.mu.Unlock()
	for _, s := range all {
		d.convs.note(s.c, s.at)
	}
}

// noteEnded remembers the conversation of a pane whose agent ends, or
// whose pane closes, now; p.mu is held.
func (d *Daemon) noteEnded(p *pane) {
	if c := paneConversation(p, "", ""); c != nil {
		// The session's name and project stay as last noted.
		old, ok := d.convs.find(c.Agent, c.ID)
		if ok {
			c.Name = old.Name
		}
		d.convs.note(*c, time.Now().UnixMilli())
		// Ended, it moves to the sidebar's Ended, if it shows.
		d.convs.mu.Lock()
		d.convs.gen++
		d.convs.mu.Unlock()
		d.changed()
	}
}

// conversations lists the conversations kerod remembers, the last to run
// first, with the panes that run them now.
func (d *Daemon) conversations() []proto.Conversation {
	d.noteConversations()
	d.convs.mu.Lock()
	list := slices.Clone(d.convs.list)
	d.convs.mu.Unlock()
	type where struct{ session, pane string }
	running := map[proto.AgentSession]where{}
	d.mu.Lock()
	for _, s := range d.sessions {
		for _, p := range s.panes {
			p.mu.Lock()
			if as := p.info.AgentSession; as != nil {
				running[*as] = where{s.id, p.info.ID}
			}
			p.mu.Unlock()
		}
	}
	d.mu.Unlock()
	for i := range list {
		c := &list[i]
		if w, ok := running[proto.AgentSession{Agent: c.Agent, ID: c.ID}]; ok {
			c.Session, c.Pane = w.session, w.pane
		}
		if genericTitle(c.Title, c.Agent, c.Dir) {
			c.Title = ""
		}
		switch c.Agent {
		case "claude":
			if t := d.convs.claudeTitle(c.ID); t != "" {
				c.Title = t
			}
		case "pi":
			if t := d.convs.piTitle(c.ID); t != "" {
				c.Title = t
			}
		}
	}
	return list
}

// resumeConversation shows the session running a conversation, or starts
// one that resumes it, in the directory and project it ran in.
func (d *Daemon) resumeConversation(p proto.ConversationParams) (proto.Session, error) {
	c, ok := d.convs.find(p.Agent, p.ID)
	if !ok {
		return proto.Session{}, fmt.Errorf("no conversation %s of %s", p.ID, p.Agent)
	}
	as := proto.AgentSession{Agent: c.Agent, ID: c.ID}
	d.mu.Lock()
	for _, s := range d.sessions {
		for _, pn := range s.panes {
			pn.mu.Lock()
			runs := pn.info.AgentSession != nil && *pn.info.AgentSession == as
			pn.mu.Unlock()
			if runs {
				s.focus, s.zoomed = pn.info.ID, ""
				info := d.sessionInfo(s)
				d.mu.Unlock()
				d.changed()
				return info, nil
			}
		}
	}
	project := ""
	for _, pr := range d.projects {
		if pr.ID == c.Project {
			project = pr.ID
		}
	}
	d.mu.Unlock()
	if c.Dir != "" {
		st, err := os.Stat(c.Dir)
		if err != nil {
			if os.IsNotExist(err) {
				return proto.Session{}, fmt.Errorf("the conversation's directory %s is gone", proto.ShortDir(c.Dir))
			}
			// It is there but cannot be looked into — no permission, a
			// parent of a kind that is no folder — which is not "gone",
			// and the files in it are not lost: the look says what it is.
			return proto.Session{}, err
		}
		if !st.IsDir() {
			return proto.Session{}, fmt.Errorf("the conversation's directory %s is gone", proto.ShortDir(c.Dir))
		}
	}
	info, err := d.create(proto.CreateParams{
		Project: project, Name: c.Name, Dir: c.Dir, Command: resumeCommand(&as), After: p.After, Cols: p.Cols, Rows: p.Rows,
	})
	if err != nil {
		return info, err
	}
	d.mu.Lock()
	if s := d.findSessionLocked(info.ID); s != nil {
		// The name was the agent's, or the user's: either way, the
		// conversation's, not a name for the session to keep for the next.
		s.agentNamed = s.name != ""
		for _, pn := range s.panes {
			pn.mu.Lock()
			pn.info.AgentSession = &as
			pn.mu.Unlock()
		}
		info = d.sessionInfo(s)
	}
	d.mu.Unlock()
	d.convs.note(c, time.Now().UnixMilli())
	d.changed()
	d.log.Printf("session %s resumes %s conversation %s", info.ID, c.Agent, c.ID)
	return info, nil
}

// errNoTranscript: the agent keeps no transcript of the conversation.
var errNoTranscript = errors.New("no transcript")

// claudeTitle is Claude Code's title of one of its conversations: the one
// the user gave it (/rename), else Claude's own; "" when it has none.
func (cs *convStore) claudeTitle(id string) string {
	return cs.transcriptTitle("claude", id, claudeTranscript, readClaudeTitle)
}

// piTitle is Pi's title of one of its conversations: the latest name
// (/name / session_info), else the first user message; "" when it has none.
func (cs *convStore) piTitle(id string) string {
	return cs.transcriptTitle("pi", id, piTranscript, readPiTitle)
}

func (cs *convStore) transcriptTitle(agent, id string, find func(string) (string, time.Time, error), read func(string) string) string {
	path, mod, err := find(id)
	if err != nil {
		return ""
	}
	key := agent + "\x00" + id
	cs.mu.Lock()
	t, ok := cs.titles[key]
	cs.mu.Unlock()
	if ok && t.mod.Equal(mod) {
		return t.title
	}
	title := read(path)
	cs.mu.Lock()
	if cs.titles == nil {
		cs.titles = map[string]transcriptTitle{}
	}
	cs.titles[key] = transcriptTitle{mod, title}
	cs.mu.Unlock()
	return title
}

func findTranscript(id, pattern string) (string, time.Time, error) {
	// id is a session's, as resumeCommand takes it: no pattern's letters.
	if !agentSessionRe.MatchString(id) {
		return "", time.Time{}, errNoTranscript
	}
	matches, _ := filepath.Glob(pattern)
	for _, m := range matches {
		if st, err := os.Stat(m); err == nil && st.Mode().IsRegular() {
			return m, st.ModTime(), nil
		}
	}
	return "", time.Time{}, errNoTranscript
}

// claudeTranscript finds the transcript of a Claude Code conversation, in
// the folder of the project it ran in, and when it last changed.
func claudeTranscript(id string) (string, time.Time, error) {
	dir := os.Getenv("CLAUDE_CONFIG_DIR")
	if dir == "" {
		dir = filepath.Join(proto.Home(), ".claude")
	}
	return findTranscript(id, filepath.Join(dir, "projects", "*", id+".jsonl"))
}

// piTranscript finds the transcript of a Pi conversation and when it last
// changed.
func piTranscript(id string) (string, time.Time, error) {
	dir := os.Getenv("PI_CODING_AGENT_DIR")
	if dir == "" {
		dir = filepath.Join(proto.Home(), ".pi", "agent")
	}
	return findTranscript(id, filepath.Join(dir, "sessions", "*", "*_"+id+".jsonl"))
}

// readClaudeTitle reads a Claude Code transcript's title: its last
// custom-title, else its last ai-title. Claude writes them again as the
// conversation goes on, so its end has them.
func readClaudeTitle(path string) string {
	f, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer f.Close()
	const tail = 256 << 10
	if st, err := f.Stat(); err == nil && st.Size() > tail {
		f.Seek(st.Size()-tail, io.SeekStart)
	}
	custom, ai := "", ""
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 64<<10), 4<<20)
	for sc.Scan() {
		line := sc.Bytes()
		if !bytes.Contains(line, []byte(`-title"`)) {
			continue
		}
		var e struct {
			Type        string `json:"type"`
			CustomTitle string `json:"customTitle"`
			AITitle     string `json:"aiTitle"`
		}
		if json.Unmarshal(line, &e) != nil {
			continue
		}
		switch e.Type {
		case "custom-title":
			custom = e.CustomTitle
		case "ai-title":
			ai = e.AITitle
		}
	}
	if t := strings.TrimSpace(custom); t != "" {
		return titleLine(t)
	}
	return titleLine(strings.TrimSpace(ai))
}

// readPiTitle reads a Pi transcript's title: its latest session_info name,
// else the first user message.
func readPiTitle(path string) string {
	f, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer f.Close()
	name, firstUser := "", ""
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 64<<10), 4<<20)
	for sc.Scan() {
		line := sc.Bytes()
		switch {
		case bytes.Contains(line, []byte(`"session_info"`)):
			var e struct {
				Type string `json:"type"`
				Name string `json:"name"`
			}
			if json.Unmarshal(line, &e) == nil && e.Type == "session_info" {
				name = strings.TrimSpace(e.Name)
			}
		case firstUser == "" && bytes.Contains(line, []byte(`"user"`)):
			var e struct {
				Type    string `json:"type"`
				Message struct {
					Role    string          `json:"role"`
					Content json.RawMessage `json:"content"`
				} `json:"message"`
			}
			if json.Unmarshal(line, &e) == nil && e.Type == "message" && e.Message.Role == "user" {
				firstUser = titleLine(strings.Join(strings.Fields(piMessageText(e.Message.Content)), " "))
			}
		}
	}
	if name != "" {
		return titleLine(name)
	}
	return firstUser
}

func piMessageText(raw json.RawMessage) string {
	var s string
	if json.Unmarshal(raw, &s) == nil {
		return s
	}
	var parts []struct {
		Type string `json:"type"`
		Text string `json:"text"`
	}
	if json.Unmarshal(raw, &parts) == nil {
		var b strings.Builder
		for _, p := range parts {
			if p.Type == "text" && p.Text != "" {
				if b.Len() > 0 {
					b.WriteByte(' ')
				}
				b.WriteString(p.Text)
			}
		}
		return b.String()
	}
	return ""
}

// titleLine keeps a title to a line, and to 200 bytes.
func titleLine(t string) string {
	t, _, _ = strings.Cut(t, "\n")
	if len(t) > 200 {
		t = strings.ToValidUTF8(t[:200], "")
	}
	return t
}
