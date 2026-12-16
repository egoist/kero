package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/egoist/mygo/plugins/terminal"

	"kero/internal/client"
	"kero/internal/proto"
)

func TestTerminalWebOpenTarget(t *testing.T) {
	a := testApp(t)
	calls := make(chan proto.CreateParams, 4)
	cl, stop := projectClient(t, func(method string, raw json.RawMessage) (any, error) {
		if method != "split" {
			return nil, fmt.Errorf("unexpected method %s", method)
		}
		var p proto.CreateParams
		if err := json.Unmarshal(raw, &p); err != nil {
			return nil, err
		}
		calls <- p
		return proto.Session{ID: "s1"}, nil
	})
	defer stop()
	a.local().cl = cl
	for _, link := range []string{"https://example.com/a", "http://localhost:3000"} {
		if a.openLink("b", link) {
			t.Fatal("system default intercepted")
		}
		a.set.LinkOpenTarget = "kero"
		if !a.openLink("b", link) {
			t.Fatal("Kero link not handled")
		}
		select {
		case p := <-calls:
			if p.Split != "b" || p.URL != link || p.Direction != "right" {
				t.Fatalf("wrong split: %+v", p)
			}
		case <-time.After(time.Second):
			t.Fatal("no browser split")
		}
		a.set.LinkOpenTarget = "system"
	}
	a.set.LinkOpenTarget = "kero"
	for _, link := range []string{"mailto:user@example.com", "vscode://file/tmp/a", "https://", "file:///tmp/a"} {
		if a.openLink("b", link) {
			t.Fatalf("unexpectedly intercepted %q", link)
		}
	}
	if a.openLink("missing-pane", "https://example.com") {
		t.Fatal("handled without source")
	}
}

func TestFileLinkPath(t *testing.T) {
	path := "/tmp/hello world.go"
	if runtime.GOOS == "windows" {
		path = "C:/tmp/hello world.go"
	}
	urlPath := path
	if runtime.GOOS == "windows" {
		urlPath = "/" + path
	}
	for _, host := range []string{"", "localhost", "LOCALHOST"} {
		link := (&url.URL{Scheme: "file", Host: host, Path: urlPath}).String()
		got, ok := fileLinkPath(link)
		if !ok || got != filepath.FromSlash(path) {
			t.Fatalf("%s: %q, %v", link, got, ok)
		}
	}
	for _, link := range []string{"file://other/tmp/a", "file://user@localhost/tmp/a", "https://example.com/a", "file:relative", "file:///tmp/%zz", "file:///tmp/a?x=1", "file:///tmp/a#x"} {
		if _, ok := fileLinkPath(link); ok {
			t.Fatalf("accepted %q", link)
		}
	}
}

// Split Right creates a session when there is no pane to split, and
// splits the selected session otherwise.
func TestSplitRightWithoutSessionStartsOne(t *testing.T) {
	a := testApp(t)
	a.st.Sessions, a.selected = nil, ""
	a.local().conn = connReady
	calls := make(chan string, 2)
	cl, stop := projectClient(t, func(method string, raw json.RawMessage) (any, error) {
		switch method {
		case "create":
			var p proto.CreateParams
			if err := json.Unmarshal(raw, &p); err != nil {
				return nil, err
			}
			calls <- method
			return proto.Session{ID: "s2", Project: p.Project}, nil
		case "split":
			var p proto.CreateParams
			if err := json.Unmarshal(raw, &p); err != nil {
				return nil, err
			}
			calls <- method
			return proto.Session{ID: "s1"}, nil
		default:
			return nil, errors.New("unexpected method " + method)
		}
	})
	a.local().cl = cl
	defer stop()

	a.run("pane.split.right", nil)
	select {
	case got := <-calls:
		if got != "create" {
			t.Fatalf("Split Right called %q with no session, want create", got)
		}
	case <-time.After(time.Second):
		t.Fatal("Split Right did not create a session")
	}

	a.st.Sessions = []proto.Session{{ID: "s1"}}
	a.selected = "s1"
	a.focus["s1"] = "a"
	a.run("pane.split.right", nil)
	select {
	case got := <-calls:
		if got != "split" {
			t.Fatalf("Split Right called %q with a session, want split", got)
		}
	case <-time.After(time.Second):
		t.Fatal("Split Right did not split the session")
	}
}

// The quit that ends the sessions does not go through as though it had
// when the sessions could not be ended: the app stays, and says so.
func TestEndFailureIsSaid(t *testing.T) {
	oldQuit := quitApp
	defer func() { quitApp = oldQuit }()
	quits := make(chan struct{}, 4)
	quitApp = func() { quits <- struct{}{} }

	a := testApp(t)
	cl, _ := projectClient(t, func(method string, raw json.RawMessage) (any, error) {
		if method == "shutdown" {
			return nil, errors.New("the daemon is busy")
		}
		return nil, errors.New("unexpected method " + method)
	})
	a.local().cl = cl

	a.endAndQuit()
	select {
	case <-quits:
		t.Fatal("the app quit as though the sessions had ended")
	case <-time.After(500 * time.Millisecond):
	}

	// The failure is said: the app asks what to do.
	a.endFailed(errors.New("the daemon is busy"))
	if a.confirm == nil || !a.confirm.open {
		t.Fatalf("the failure was not said: %+v", a.confirm)
	}
	if !strings.Contains(a.confirm.detail, "the daemon is busy") {
		t.Errorf("the ask says %q, want the error in it", a.confirm.detail)
	}
	if a.ending {
		t.Error("the app is still ending")
	}
	// "Quit anyway" quits, and the sessions keep running.
	a.confirm.altRun()
	select {
	case <-quits:
	case <-time.After(2 * time.Second):
		t.Fatal("the app did not quit")
	}
}

// projectClient speaks the real control protocol without starting the user's daemon.
func projectClient(t *testing.T, handle func(string, json.RawMessage) (any, error)) (*client.Client, func()) {
	t.Helper()
	t.Setenv("KERO_HOME", t.TempDir())
	t.Setenv("KERO_SOCKET", "")
	listener, err := net.Listen("unix", proto.SocketPath())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { listener.Close() })
	done := make(chan struct{})
	go func() {
		defer close(done)
		conn, err := listener.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		dec, enc := json.NewDecoder(conn), json.NewEncoder(conn)
		var hello proto.Hello
		if err := dec.Decode(&hello); err != nil {
			t.Error(err)
			return
		}
		if err := enc.Encode(proto.Welcome{Version: proto.Version}); err != nil {
			t.Error(err)
			return
		}
		for {
			var req struct {
				ID     int64           `json:"id"`
				Method string          `json:"method"`
				Params json.RawMessage `json:"params"`
			}
			if err := dec.Decode(&req); err != nil {
				// A client gone with an answer unread resets the
				// connection, which is no more an error than EOF.
				if !errors.Is(err, io.EOF) && !errors.Is(err, net.ErrClosed) && !errors.Is(err, syscall.ECONNRESET) {
					t.Error(err)
				}
				return
			}
			result, err := handle(req.Method, req.Params)
			msg := proto.Message{ID: req.ID, Result: result}
			if err != nil {
				msg.Error = err.Error()
			}
			if err := enc.Encode(msg); err != nil {
				return
			}
		}
	}()
	cl, err := client.Connect(true)
	if err != nil {
		t.Fatal(err)
	}
	stop := sync.OnceFunc(func() { cl.Close(); listener.Close(); <-done })
	t.Cleanup(stop)
	return cl, stop
}

func TestOpenProjectDirectories(t *testing.T) {
	a := testApp(t)
	first, second, alias, failed := t.TempDir(), t.TempDir(), t.TempDir(), t.TempDir()
	invalid := filepath.Join(t.TempDir(), "file.txt")
	packaged := filepath.Join(t.TempDir(), "Application.app")
	var opened []string
	cl, stop := projectClient(t, func(method string, raw json.RawMessage) (any, error) {
		switch method {
		case "project.create":
			var p proto.ProjectParams
			if err := json.Unmarshal(raw, &p); err != nil {
				return nil, err
			}
			switch p.Dir {
			case first, alias:
				return proto.Project{ID: "first", Dir: first}, nil
			case second:
				return proto.Project{ID: "second", Dir: second}, nil
			case failed:
				return proto.Project{ID: "failed", Dir: failed}, nil
			case invalid:
				return nil, errors.New("not a directory")
			case packaged:
				return nil, errors.New("cannot open a file package as a project")
			default:
				t.Errorf("project.create received unsupported drop %q", p.Dir)
				return nil, errors.New("unsupported drop")
			}
		case "create":
			var p proto.CreateParams
			if err := json.Unmarshal(raw, &p); err != nil {
				return nil, err
			}
			if p.Project == "failed" {
				return nil, errors.New("shell could not start")
			}
			opened = append(opened, p.Dir)
			return proto.Session{ID: "session-" + p.Project, Project: p.Project, Dir: p.Dir}, nil
		default:
			t.Errorf("unexpected method %q", method)
			return nil, errors.New("unexpected method")
		}
	})
	a.local().cl = cl
	a.openProjectDirs(a.local(), cl, []string{first, invalid, alias, "", "relative", "file:///tmp/project", failed, packaged, second}, true)
	stop()
	if want := []string{first, second}; !slices.Equal(opened, want) {
		t.Errorf("sessions opened in %q, want %q", opened, want)
	}
}

// A custom directory that cannot be inspected is sent to the daemon to
// report; it does not start the user's shell in home instead.
func TestNewSessionKeepsAnUnlookableCustomDirectory(t *testing.T) {
	a := testApp(t)
	parent := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(parent, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(parent, "session")
	a.set.NewSessionDir, a.set.NewSessionPath = "custom", want
	created := make(chan string, 1)
	cl, stop := projectClient(t, func(method string, raw json.RawMessage) (any, error) {
		if method != "create" {
			return nil, errors.New("unexpected method " + method)
		}
		var p proto.CreateParams
		if err := json.Unmarshal(raw, &p); err != nil {
			return nil, err
		}
		created <- p.Dir
		return nil, errors.New("no directory")
	})
	a.local().cl = cl
	a.newSessionOn(a.local(), "")
	select {
	case got := <-created:
		if got != want {
			t.Fatalf("new session directory %q, want configured path %q", got, want)
		}
	case <-time.After(time.Second):
		t.Fatal("new session was not sent to the daemon")
	}
	stop()
}

func TestOpenProjectRemotePaths(t *testing.T) {
	for _, dir := range []string{`C:\Projects\日本語 project`, `/srv/project`} {
		t.Run(dir, func(t *testing.T) {
			a := testApp(t)
			var opened []string
			cl, stop := projectClient(t, func(method string, raw json.RawMessage) (any, error) {
				switch method {
				case "project.create":
					var p proto.ProjectParams
					if err := json.Unmarshal(raw, &p); err != nil {
						return nil, err
					}
					if p.Dir != dir {
						t.Errorf("remote directory = %q, want %q", p.Dir, dir)
					}
					return proto.Project{ID: "remote-project", Dir: p.Dir}, nil
				case "create":
					var p proto.CreateParams
					if err := json.Unmarshal(raw, &p); err != nil {
						return nil, err
					}
					opened = append(opened, p.Dir)
					return proto.Session{ID: "remote-session", Project: p.Project, Dir: p.Dir}, nil
				default:
					return nil, errors.New("unexpected method")
				}
			})
			h := &host{name: "remote", cl: cl, conn: connReady}
			a.hosts = append(a.hosts, h)
			a.openProjectDirs(h, cl, []string{dir}, false)
			stop()
			if !slices.Equal(opened, []string{dir}) {
				t.Errorf("remote sessions opened in %q, want [%q]", opened, dir)
			}
		})
	}
}

// window-padding-color picks what the padding shows, extending the cells'
// colors by default, as before it.
func TestTermPaddingColor(t *testing.T) {
	a := testApp(t)
	if got := a.termOptions("a", nil).PaddingColor; got != terminal.PaddingExtend {
		t.Errorf("by default the padding is %v, want PaddingExtend", got)
	}
	for v, want := range map[string]terminal.PaddingColor{"background": terminal.PaddingBackground, "extend": terminal.PaddingExtend, "extend-always": terminal.PaddingExtendAlways} {
		a.set.PaddingColor = v
		if got := a.termOptions("a", nil).PaddingColor; got != want {
			t.Errorf("window-padding-color = %s gives %v, want %v", v, got, want)
		}
	}
}

// The app's copy of a pane keeps the scrollback-limit, as kerod's does,
// not the terminal's default of 10 MB.
func TestTermScrollback(t *testing.T) {
	a := testApp(t)
	for _, c := range []struct{ mb, want int }{{4, 4 << 20}, {16, 16 << 20}, {0, -1}} {
		a.set.Scrollback = c.mb
		if got := a.termOptions("a", nil).Scrollback; got != c.want {
			t.Errorf("scrollback-limit %d: the terminal keeps %d, want %d", c.mb, got, c.want)
		}
	}
}

// The app's copy of a pane keeps the image-storage-limit, as kerod's
// does, not the terminal's default of 320 MB.
func TestTermImageLimit(t *testing.T) {
	a := testApp(t)
	for _, c := range []struct {
		mb   int
		want int64
	}{{64, 64 << 20}, {256, 256 << 20}, {1024, 1024 << 20}, {0, math.MaxInt64}} {
		a.set.ImageLimit = c.mb
		if got := a.termOptions("a", nil).ImageLimit; got != c.want {
			t.Errorf("image-storage-limit %d: the terminal takes %d, want %d", c.mb, got, c.want)
		}
	}
}

// font-feature reaches the terminals after font-ligatures, and wins over
// it for the tags it names.
func TestTermFontFeatures(t *testing.T) {
	a := testApp(t)
	for _, c := range []struct {
		liga bool
		user []string
		want []string
	}{
		{true, nil, nil},
		{false, nil, []string{"-calt", "-liga", "-dlig"}},
		{true, []string{"ss01", "cv05=2"}, []string{"ss01", "cv05=2"}},
		{false, []string{"+calt", "ss02"}, []string{"-liga", "-dlig", "+calt", "ss02"}},
		{true, []string{"-calt"}, []string{"-calt"}},
	} {
		a.set.Ligatures, a.set.FontFeatures = c.liga, c.user
		got := a.termOptions("a", nil).Font.Features
		if !slices.Equal(got, c.want) {
			t.Errorf("ligatures %v, font-feature %q: the terminal has %q, want %q", c.liga, c.user, got, c.want)
		}
	}
}

// quit-ends-sessions off quits as Kero always did; on, it ends this
// machine's sessions and kerod first, asking while a program runs, and
// asks once: a quit after it began asks nothing.
func TestQuitEndsSessions(t *testing.T) {
	oldQuit := quitApp
	defer func() { quitApp = oldQuit }()
	quits := make(chan struct{}, 4)
	quitApp = func() { quits <- struct{}{} }
	waitQuit := func(t *testing.T) {
		t.Helper()
		select {
		case <-quits:
		case <-time.After(2 * time.Second):
			t.Fatal("the app did not quit")
		}
	}
	// shutdowns are the shutdowns kerod was asked for, over a fake.
	shutdowns := make(chan struct{}, 4)
	withKerod := func(t *testing.T) *App {
		t.Helper()
		a := testApp(t)
		cl, _ := projectClient(t, func(method string, raw json.RawMessage) (any, error) {
			if method == "shutdown" {
				shutdowns <- struct{}{}
				return nil, nil
			}
			return nil, errors.New("unexpected method " + method)
		})
		a.local().cl = cl
		return a
	}

	t.Run("off", func(t *testing.T) {
		a := testApp(t)
		a.quit()
		waitQuit(t)
		if a.confirm != nil && a.confirm.open {
			t.Error("quit-ends-sessions is off: quit asked first")
		}
		if a.ending {
			t.Error("quit-ends-sessions is off: quit ended sessions")
		}
	})

	t.Run("on with nothing running", func(t *testing.T) {
		a := withKerod(t)
		a.set.QuitEndsSessions = true
		a.quit()
		waitQuit(t)
		select {
		case <-shutdowns:
		default:
			t.Error("quit did not stop kerod")
		}
		if a.confirm != nil && a.confirm.open {
			t.Error("nothing ran: quit asked first")
		}
	})

	t.Run("on with a program running", func(t *testing.T) {
		a := withKerod(t)
		a.set.QuitEndsSessions = true
		a.st.Sessions[0].Process = "claude"
		// The last window's close is what quits, and it is closed: the
		// ask goes to a window made anew, which the harness has none of.
		a.winOpen = false
		a.quit()
		if a.confirm == nil || !a.confirm.open || a.confirm.run == nil {
			t.Fatalf("a program runs: quit asked nothing: %+v", a.confirm)
		}
		select {
		case <-quits:
			t.Fatal("quit before the answer")
		default:
		}
		a.confirm.run()
		waitQuit(t)
		select {
		case <-shutdowns:
		default:
			t.Error("quit did not stop kerod")
		}
		// The teardown runs: a quit asked again asks nothing and stops
		// kerod no more.
		a.quit()
		select {
		case <-quits:
			t.Error("quit twice")
		default:
		}
		select {
		case <-shutdowns:
			t.Error("shut kerod down twice")
		default:
		}
	})
}

// The preferences that could not be read or written are said: the app
// forgets what it remembered, and the user is told so. Preferences that
// are not there are no news: there was nothing to remember.
func TestPrefsUnreadableAndUnwritableAreSaid(t *testing.T) {
	// The preferences cannot be read: the file is not what the app wrote.
	home := t.TempDir()
	t.Setenv("KERO_HOME", home)
	t.Setenv("KERO_CONFIG", filepath.Join(home, "config"))
	if err := os.WriteFile(filepath.Join(home, "app.json"), []byte(`{"selected":`), 0o600); err != nil {
		t.Fatal(err)
	}
	a := newApp()
	if !strings.Contains(a.pendingToast, "read") {
		t.Errorf("the preferences that could not be read were not said: %q", a.pendingToast)
	}

	// And they cannot be written: where they go is a folder, not a file.
	home = t.TempDir()
	t.Setenv("KERO_HOME", home)
	t.Setenv("KERO_CONFIG", filepath.Join(home, "config"))
	if err := os.MkdirAll(filepath.Join(home, "app.json"), 0o700); err != nil {
		t.Fatal(err)
	}
	a = newApp()
	a.pendingToast = ""
	a.savePrefs()
	if !strings.Contains(a.pendingToast, "save") {
		t.Errorf("the preferences that could not be written were not said: %q", a.pendingToast)
	}

	// And no preferences at all are no news.
	home = t.TempDir()
	t.Setenv("KERO_HOME", home)
	t.Setenv("KERO_CONFIG", filepath.Join(home, "config"))
	a = newApp()
	a.savePrefs()
	if a.pendingToast != "" {
		t.Errorf("the preferences were said: %q", a.pendingToast)
	}
}
