// Package cli is the kero command: sessions driven from a shell or by an
// agent, through the daemon the app shows.
package cli

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"text/tabwriter"
	"time"

	"golang.org/x/term"

	"kero/internal/actions"
	"kero/internal/build"
	"kero/internal/client"
	"kero/internal/proto"
	"kero/internal/service"
	"kero/internal/settings"
	"kero/internal/update"
)

const usage = `kero — terminal sessions that keep running, for you and your agents

Usage:
  kero                          open the app
  kero ls [--json]              list sessions and their panes
      -a, --all                   on this machine and every host of kero
                                  hosts, each under the name -H takes
  kero new [options] [-- cmd…]  start a session, printing its id
      -p, --project <name|id>     project to put it in (default: by directory)
      -n, --name <name>           name it
      -d, --dir <dir>             start it there (default: here)
      -f, --focus                 show it in the app
      -w, --wait                  wait for cmd to end, exit with its status
      -t, --timeout <dur>         how long to wait, with --wait
      -u, --url <url>             a browser showing url, not a shell
      --worktree <branch>         in a git worktree of its own, on a new
                                  branch from the default branch
      --base <ref>                the branch to start it from instead
      --json                      print the session as JSON
  kero split [target] [options] [-- cmd…]
                                start a pane beside a pane, printing its id
      --right (default), --down, --left, --up
      -r, --ratio <0..1>          the new pane's share (default 0.5)
      -d, --dir <dir>             start it there (default: the pane's)
      -f, --focus                 show it in the app
      -w, --wait                  wait for cmd to end, exit with its status
      -t, --timeout <dur>         how long to wait, with --wait
      -u, --url <url>             a browser showing url, not a shell, as
                                  a dev server's page: localhost:3000
      --json                      print the session as JSON
  kero send <target> <text…>    type text into a pane
      -e                          interpret \n \r \t \e \xHH escapes
      --enter                     press Enter after it
  kero key <target> <key…>      press keys: enter, tab, escape, up, down,
                                left, right, backspace, ctrl+c, ctrl+d, …
  kero prompt <target> <text…>  send text and Enter, wait until the pane
                                stops working, then print its screen
  kero read [target] [-a] [-n lines]
                                print the screen (-a with the scrollback)
  kero wait [target] [--for idle,working,waiting,error,exited]
                                [--timeout 10m]
                                wait until the pane stops working (or
                                reaches one of the statuses), print it
      -x, --exit                  instead wait for the command it started
                                  with to end, exit with its status
      --json                      print the pane as JSON
  kero events [target] [-p project] [--for statuses] [--json]
                                print what happens as it does, a line an
                                event: panes changing status, sessions
                                and panes starting and closing, renames,
                                moves to another project, notifications;
                                until the target closes
      --for <statuses>            only panes going to these: idle,
                                  working, waiting, error, exited
      --once                      exit after the first event (1 if the
                                  target closes or the timeout comes first)
      -t, --timeout <dur>         stop watching after this long
  kero status [target] [--json]
  kero diff [target] [--turn | --branch] [path…]
                                the changes in the pane's git worktree, as
                                git diff prints them: since HEAD, untracked
                                files too; --turn since its agent last
                                started working; --branch since it left
                                the default branch
  kero browser [target] <command> [args…]
                                drive a browser pane's page (needs Remote
                                Control, in Settings › Agents); the target
                                is a browser pane, or a session, for its
                                browser (default: this session's)
      open <url>                  go to a page, and wait for it to load
      back, forward, reload       and wait for the page to load
      text [selector]             print the page's text, or an element's
      html [selector]             print the page's HTML, or an element's
      snapshot [selector]         print what the page shows: roles, names,
                                  and a ref for each element
      click <selector>            click an element
      type <selector> <text…>     type text into a field, in place of what
                                  it holds (--enter: press Enter after it)
      wait [selector] [--text t]  wait for an element to show (or the text
                                  to), or without either, the page to load
      eval <js…>                  run JavaScript, print its value
      screenshot [-o file.png]    save a picture of the page, print where
      cookies save [file]         save the browser's cookies (Playwright's
                                  JSON, or cookies.txt for a .txt file)
      cookies load <file>         load cookies from either
      --ref <ref>                 a snapshot's element, in place of a
                                  selector
      --domain <domain>           cookies of a site and its subdomains
      -t, --timeout <dur>         how long to wait (default 10s)
  kero history [query] [-p project] [-n count] [--json]
                                the agents' conversations panes ran, the
                                last to run first, to resume
  kero resume <conversation> [-f] [--json]
                                start a session resuming a conversation
                                (its id, a prefix of it, or its name), or
                                show the one running it, printing its id
  kero rename <session> <name>
  kero focus <target>           show a session (and pane) in the app
  kero close <target>           end a session (or, given a pane, the pane)
      --remove-worktree           remove the session's own worktree too,
                                  and its branch once merged
      --force                     even if that loses changes or commits
  kero restart <target>         start an exited pane's shell again
  kero notify [target] <message>
                                flag the pane as needing you
  kero report <state> [message] [--kind k] [--progress n] [--app a] [--id i]
                                report this program's status (OSC 7501):
                                idle, working, done, blocked, error, clear
                                (--kind is of a blocked report; --progress
                                is 0-100, of a working or blocked one)
  kero do <action> [key=value…]  run an action of the app, as its menus do
                                (needs Remote Control, in Settings › Agents)
  kero actions                  list the actions kero do runs
  kero config path|show|edit|check
                                the configuration file: where it is, every
                                key with its value (--defaults: as kero
                                comes), open it in $VISUAL or $EDITOR, check it
  kero default-terminal [status|set|restore]
                                which app runs scripts opened with Kero,
                                make Kero it, or put Terminal.app back
                                (macOS)
  kero projects [--json]        list projects, in the sidebar's order
  kero projects move <project> <position|top|bottom|up|down>
                                move a project in that order (1 is the
                                top)
  kero skill setup|status|show|remove
                                teach coding agents to use kero
  kero clients [--json]         list who is connected to kerod
  kero hosts [ls] [--json]      the other machines Kero reaches
  kero hosts add <name> <address> [--remote-control]
                                save one: [user@]host or ssh://… over SSH,
                                wsl://distro, http(s)://… for a listener
  kero hosts remove|check <name>
  kero hosts install <name|address> [--version v]
                                install Kero there, over SSH
  kero daemon status|stop|restart
  kero daemon serve [--listen tailnet://:7373]…
                                run kerod in the foreground, never idle,
                                as a service does
  kero daemon install-service|uninstall-service
                                run kerod with the machine (systemd, launchd,
                                Task Scheduler)
  kero daemon update [version]  update the server build of Kero

Global options:
  -H, --host <name|address>     act on kerod on another machine: a host of
                                kero hosts, or an address ($KERO_HOST)

A target is a session or a pane: an id, a prefix of it, or a session's
name; a session stands for its focused pane. Inside kero, $KERO_PANE and
$KERO_SESSION name the pane and session a command runs in, the default
target.

Exit status: 0 ok, 1 failed, 2 bad usage, 3 no such target (or an
ambiguous one), 4 kerod unreachable.
`

// Commands lists the subcommands, which main sends here.
var Commands = []string{"ls", "list", "new", "split", "send", "key", "prompt", "read", "capture", "wait", "events", "status", "diff",
	"history", "resume", "rename", "focus", "close", "kill", "restart", "notify", "report", "projects", "skill", "hook", "daemon", "do", "actions", "config",
	"default-terminal", "browser", "hosts", "clients", "__bridge", "-H", "--host", "help", "--help", "-h", "version", "--version"}

// IsCommand reports whether an argument starts a command of the CLI, as
// main tells them from the app's.
func IsCommand(arg string) bool {
	return slices.Contains(Commands, arg) || strings.HasPrefix(arg, "--host=") || strings.HasPrefix(arg, "-H") && len(arg) > 2
}

// Errors of exit statuses other than 1.
var (
	errUsage       = errors.New("usage")
	errNotFound    = errors.New("not found")
	errUnreachable = errors.New("unreachable")
)

// exitStatus is a waited-for program's exit status, which kero exits
// with.
type exitStatus int

func (e exitStatus) Error() string { return fmt.Sprintf("exit status %d", int(e)) }

// Run runs a subcommand, returning the exit code.
func Run(args []string) int {
	SyncSkill()
	host, env, args, err := splitHost(args)
	if err == nil && host != "" && len(args) > 0 && localOnly[args[0]] {
		// $KERO_HOST is for what acts on sessions: the rest is of this
		// machine, as an agent's hook in a shell whose profile sets it.
		if env {
			host = ""
		} else {
			err = usageErr("kero %s is of this machine: run it on the host itself, without -H", args[0])
		}
	}
	if err == nil {
		onHost = host
		err = run(args, host)
	}
	if err == nil {
		return 0
	}
	var es exitStatus
	if errors.As(err, &es) {
		return int(es)
	}
	fmt.Fprintln(os.Stderr, "kero:", err)
	return exitCode(err)
}

// exitCode is the status kero exits with for an error.
func exitCode(err error) int {
	var es exitStatus
	if errors.As(err, &es) {
		return int(es)
	}
	switch {
	case errors.Is(err, errUsage):
		return 2
	case errors.Is(err, errNotFound):
		return 3
	case errors.Is(err, errUnreachable):
		return 4
	}
	return 1
}

func usageErr(format string, args ...any) error {
	return fmt.Errorf("%w: "+format, append([]any{errUsage}, args...)...)
}

// flags parses flags anywhere among the arguments: names that take a
// value, and booleans; the rest are positional, all of them after "--".
type flags struct {
	vals map[string]string
	set  map[string]bool
	pos  []string
	rest []string // after --
}

func parse(args []string, valued, boolean map[string]string) (*flags, error) {
	f := &flags{vals: map[string]string{}, set: map[string]bool{}}
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "--" {
			f.rest = args[i+1:]
			break
		}
		if !strings.HasPrefix(a, "-") || a == "-" {
			f.pos = append(f.pos, a)
			continue
		}
		name, val, hasVal := strings.Cut(strings.TrimLeft(a, "-"), "=")
		if canon, ok := valued[name]; ok {
			if !hasVal {
				if i+1 >= len(args) {
					return nil, usageErr("%s needs a value", a)
				}
				i++
				val = args[i]
			}
			f.vals[canon] = val
			continue
		}
		if canon, ok := boolean[name]; ok {
			if hasVal {
				// --flag=false, as the valued flags take it: false, not
				// the flag.
				b, err := strconv.ParseBool(val)
				if err != nil {
					return nil, usageErr("%s takes true or false, not %q", a, val)
				}
				f.set[canon] = b
				continue
			}
			f.set[canon] = true
			continue
		}
		return nil, usageErr("unknown flag %s", a)
	}
	return f, nil
}

func run(args []string, host string) error {
	cmd, args := args[0], args[1:]
	switch cmd {
	case "__bridge":
		return bridge(args)
	case "hosts":
		return hostsCmd(args)
	case "help", "--help", "-h":
		u := usage
		if build.Server {
			// No app to open.
			u = strings.Replace(u, "  kero                          open the app\n", "", 1)
		}
		fmt.Print(u)
		return nil
	case "version", "--version":
		return versionCmd(host)
	case "daemon":
		return daemonCmd(args, host)
	case "report":
		return report(args)
	case "actions":
		w := tabwriter.NewWriter(os.Stdout, 0, 4, 2, ' ', 0)
		fmt.Fprintln(w, "ACTION\tKEYS\tWHAT")
		for _, a := range actions.All {
			if a.Remote {
				fmt.Fprintf(w, "%s\t%s\t%s\n", a.ID, actions.Glyphs(a.Keys), strings.TrimSuffix(a.Title, "…"))
			}
		}
		return w.Flush()
	case "skill":
		return skillCmd(args)
	case "hook":
		return hookCmd(args)
	case "config":
		return configCmd(args)
	case "default-terminal":
		return defaultTerminalCmd(args)
	}
	if cmd == "ls" || cmd == "list" {
		f, err := parse(args, nil, map[string]string{"json": "json", "j": "json", "all": "all", "a": "all"})
		if err != nil {
			return err
		}
		if f.set["all"] {
			return listAll(f.set["json"])
		}
	}
	c, done, err := connect(host)
	if err != nil {
		if errors.Is(err, client.ErrVersion) {
			return fmt.Errorf("%w: the running kerod is of another version: run `kero daemon restart` (it restarts sessions)", errUnreachable)
		}
		if errors.Is(err, errUnreachable) || errors.Is(err, errNotFound) {
			return err
		}
		return fmt.Errorf("%w: %v", errUnreachable, err)
	}
	defer done()
	if cmd == "clients" {
		return clientsCmd(c, args)
	}
	var st proto.State
	if err := c.Call("state", nil, &st); err != nil {
		return err
	}

	switch cmd {
	case "ls", "list":
		f, err := parse(args, nil, map[string]string{"json": "json", "j": "json", "all": "all", "a": "all"})
		if err != nil {
			return err
		}
		if f.set["json"] {
			return printJSON(st.Sessions)
		}
		listSessions(st)
		return nil

	case "projects":
		f, err := parse(args, nil, map[string]string{"json": "json"})
		if err != nil {
			return err
		}
		switch {
		case len(f.pos) > 0 && f.pos[0] == "move":
			return moveProject(c, st, f.pos[1:])
		case len(f.pos) > 0 && f.pos[0] != "ls" && f.pos[0] != "list":
			return usageErr("kero projects [ls] [--json] | %s", moveUsage)
		}
		if f.set["json"] {
			return printJSON(st.Projects)
		}
		w := tabwriter.NewWriter(os.Stdout, 0, 4, 2, ' ', 0)
		fmt.Fprintln(w, "ID\tNAME\tSESSIONS\tDIR")
		for _, p := range st.Projects {
			n := 0
			for _, s := range st.Sessions {
				if s.Project == p.ID {
					n++
				}
			}
			fmt.Fprintf(w, "%s\t%s\t%d\t%s\n", p.ID, p.Name, n, proto.ShortDir(p.Dir))
		}
		return w.Flush()

	case "new":
		f, err := parse(args,
			map[string]string{"p": "project", "project": "project", "n": "name", "name": "name", "d": "dir", "dir": "dir", "timeout": "timeout", "t": "timeout",
				"u": "url", "url": "url", "worktree": "worktree", "base": "base"},
			map[string]string{"f": "focus", "focus": "focus", "json": "json", "wait": "wait", "w": "wait"})
		if err != nil {
			return err
		}
		command := append(f.pos, f.rest...)
		if f.set["wait"] && len(command) == 0 {
			return usageErr("kero new --wait needs a command: kero new --wait -- cmd…")
		}
		if f.vals["url"] != "" && (len(command) > 0 || f.set["wait"]) {
			return usageErr("kero new --url shows a page, and runs no command")
		}
		if f.vals["base"] != "" && f.vals["worktree"] == "" {
			return usageErr("kero new --base starts a --worktree's branch")
		}
		dir := f.vals["dir"]
		// Here, unless the session is of another machine, whose kerod
		// then starts it in the project's directory, or the home.
		if dir == "" && f.vals["project"] == "" && host == "" {
			var err error
			dir, err = os.Getwd()
			if err != nil {
				// The directory the command ran from is gone: starting
				// the session in the home instead would put it somewhere
				// the user did not pick, with no word about it.
				return fmt.Errorf("the current directory could not be read: %w", err)
			}
		}
		var s proto.Session
		if err := c.Call("create", proto.CreateParams{
			Project: f.vals["project"], Name: f.vals["name"], Dir: dir, Command: command, URL: f.vals["url"],
			After: os.Getenv("KERO_SESSION"), Worktree: f.vals["worktree"], Base: f.vals["base"],
		}, &s); err != nil {
			return err
		}
		if f.set["focus"] {
			if err := c.Call("select", proto.FocusParams{Session: s.ID}, nil); err != nil {
				return err
			}
		}
		if f.set["json"] {
			if err := printJSON(s); err != nil {
				return err
			}
		} else {
			fmt.Println(s.ID)
		}
		if f.set["wait"] {
			return waitExit(c, s.Panes[0].ID, f.vals["timeout"])
		}
		return nil

	case "split":
		f, err := parse(args, map[string]string{"r": "ratio", "ratio": "ratio", "d": "dir", "dir": "dir", "timeout": "timeout", "t": "timeout", "u": "url", "url": "url"},
			map[string]string{"right": "right", "down": "down", "left": "left", "up": "up", "json": "json", "f": "focus", "focus": "focus", "wait": "wait", "w": "wait"})
		if err != nil {
			return err
		}
		t, err := findOrCurrent(st, f.pos)
		if err != nil {
			return err
		}
		dir := ""
		for _, d := range []string{"right", "down", "left", "up"} {
			if f.set[d] {
				if dir != "" {
					return usageErr("kero split: one of --right, --down, --left or --up, not several")
				}
				dir = d
			}
		}
		if dir == "" {
			dir = "right" // the split's own answer
		}
		ratio, err := parseRatio(f.vals["ratio"])
		if err != nil {
			return err
		}
		command := append(f.pos[min(1, len(f.pos)):], f.rest...)
		if f.set["wait"] && len(command) == 0 {
			return usageErr("kero split --wait needs a command: kero split --wait -- cmd…")
		}
		if f.vals["url"] != "" && (len(command) > 0 || f.set["wait"]) {
			return usageErr("kero split --url shows a page, and runs no command")
		}
		var s proto.Session
		if err := c.Call("split", proto.CreateParams{Split: t.ref(), Direction: dir, Ratio: ratio, KeepFocus: !f.set["focus"],
			Dir: f.vals["dir"], Command: command, URL: f.vals["url"]}, &s); err != nil {
			return err
		}
		pane := s.CreatedPane
		if pane == "" {
			pane = s.Focus
		}
		if f.set["focus"] {
			if err := c.Call("select", proto.FocusParams{Session: s.ID, Pane: pane}, nil); err != nil {
				return err
			}
		}
		if f.set["json"] {
			if err := printJSON(s); err != nil {
				return err
			}
		} else {
			fmt.Println(pane)
		}
		if f.set["wait"] {
			return waitExit(c, pane, f.vals["timeout"])
		}
		return nil

	case "send", "prompt":
		f, err := parse(args, map[string]string{"timeout": "timeout", "t": "timeout"},
			map[string]string{"e": "escapes", "enter": "enter", "E": "enter"})
		if err != nil {
			return err
		}
		if len(f.pos) < 1 {
			return usageErr("kero %s <target> <text…>", cmd)
		}
		t, err := find(st, f.pos[0])
		if err != nil {
			return err
		}
		text := strings.Join(append(f.pos[1:], f.rest...), " ")
		if text == "-" {
			b, err := io.ReadAll(os.Stdin)
			if err != nil {
				return err
			}
			text = string(b)
		}
		if f.set["escapes"] {
			text = unescape(text)
		}
		if text != "" {
			if err := c.Call("send", proto.SendParams{ID: t.ref(), Data: text}, nil); err != nil {
				return err
			}
		}
		if f.set["enter"] || cmd == "prompt" {
			// Apart from the text, which a program could take for a paste
			// of a newline.
			time.Sleep(120 * time.Millisecond)
			if err := c.Call("send", proto.SendParams{ID: t.ref(), Data: "\r"}, nil); err != nil {
				return err
			}
		}
		if cmd == "send" {
			return nil
		}
		timeout, err := parseTimeout(f.vals["timeout"])
		if err != nil {
			return err
		}
		var info proto.Pane
		if err := c.Call("wait", proto.WaitParams{ID: t.ref(), Timeout: timeout}, &info); err != nil {
			return err
		}
		var res proto.ReadResult
		if err := c.Call("read", proto.ReadParams{ID: t.ref()}, &res); err != nil {
			return err
		}
		fmt.Print(res.Text)
		return nil

	case "key":
		if len(args) < 2 {
			return usageErr("kero key <target> <key…>")
		}
		t, err := find(st, args[0])
		if err != nil {
			return err
		}
		var data []byte
		for _, k := range args[1:] {
			b, err := keyBytes(k)
			if err != nil {
				return err
			}
			data = append(data, b...)
		}
		return c.Call("send", proto.SendParams{ID: t.ref(), Data: string(data)}, nil)

	case "read", "capture":
		f, err := parse(args, map[string]string{"n": "lines", "lines": "lines"}, map[string]string{"a": "all", "all": "all"})
		if err != nil {
			return err
		}
		t, err := findOrCurrent(st, f.pos)
		if err != nil {
			return err
		}
		lines, err := parseLines(f.vals["lines"])
		if err != nil {
			return err
		}
		var res proto.ReadResult
		if err := c.Call("read", proto.ReadParams{ID: t.ref(), Scrollback: f.set["all"], Lines: lines}, &res); err != nil {
			return err
		}
		fmt.Print(res.Text)
		return nil

	case "wait":
		f, err := parse(args, map[string]string{"for": "for", "timeout": "timeout", "t": "timeout"}, map[string]string{"json": "json", "exit": "exit", "x": "exit"})
		if err != nil {
			return err
		}
		t, err := findOrCurrent(st, f.pos)
		if err != nil {
			return err
		}
		if f.set["exit"] {
			if f.vals["for"] != "" {
				return usageErr("kero wait: --exit or --for, not both")
			}
			return waitExit(c, t.ref(), f.vals["timeout"])
		}
		statuses, err := parseStatuses("wait", f.vals["for"])
		if err != nil {
			return err
		}
		want := make([]proto.Status, len(statuses))
		for i, s := range statuses {
			want[i] = proto.Status(s)
		}
		timeout, err := parseTimeout(f.vals["timeout"])
		if err != nil {
			return err
		}
		var info proto.Pane
		if err := c.Call("wait", proto.WaitParams{ID: t.ref(), Status: want, Timeout: timeout}, &info); err != nil {
			return err
		}
		if f.set["json"] {
			err = printJSON(info)
		} else {
			fmt.Println(info.Status)
		}
		if err == nil && info.Status == proto.Exited && info.ExitCode != 0 {
			return exitStatus(info.ExitCode)
		}
		return err

	case "events":
		return eventsCmd(c, st, args)

	case "status":
		f, err := parse(args, nil, map[string]string{"json": "json"})
		if err != nil {
			return err
		}
		t, err := findOrCurrent(st, f.pos)
		if err != nil {
			return err
		}
		if f.set["json"] {
			if t.pane != "" {
				return printJSON(t.s.PaneByID(t.pane))
			}
			return printJSON(t.s)
		}
		p := t.s.Pane
		if t.pane != "" {
			p = *t.s.PaneByID(t.pane)
		}
		line := fmt.Sprintf("%s\t%s\t%s", t.s.ID, p.Status, t.s.DisplayName(settings.Load().SessionName))
		if p.Message != "" {
			line += "\t" + p.Message
		}
		fmt.Println(line)
		return nil

	case "diff":
		f, err := parse(args, nil, map[string]string{"turn": "turn", "branch": "branch", "base": "branch"})
		if err != nil {
			return err
		}
		if f.set["turn"] && f.set["branch"] {
			return usageErr("kero diff: --turn or --branch, not both")
		}
		// A target first, unless it names none: then every argument is a
		// path, of the pane the command runs in.
		var t target
		paths := f.pos
		if len(f.pos) > 0 {
			if t, err = find(st, f.pos[0]); err == nil {
				paths = f.pos[1:]
			} else if current() == "" {
				return err
			}
		}
		if t.s.ID == "" {
			if t, err = findOrCurrent(st, nil); err != nil {
				return err
			}
		}
		base := "head"
		switch {
		case f.set["turn"]:
			base = "turn"
		case f.set["branch"]:
			base = "branch"
		}
		pane := diffPane(t, base == "turn")
		if pane == nil || pane.Git == nil {
			return errors.New("not in a git repository (or git-status is off)")
		}
		var res proto.ReadResult
		if len(paths) == 0 {
			paths = []string{""}
		}
		for _, p := range paths {
			rel, err := repoPath(pane.Git.Root, p, host != "")
			if err != nil {
				return err
			}
			if err := c.Call("git.diff", proto.GitParams{Pane: pane.ID, Base: base, Path: rel}, &res); err != nil {
				return err
			}
			fmt.Print(res.Text)
		}
		return nil

	case "history":
		f, err := parse(args, map[string]string{"p": "project", "project": "project", "n": "count", "count": "count"}, map[string]string{"json": "json", "j": "json"})
		if err != nil {
			return err
		}
		list, err := conversations(c, st, f.vals["project"], strings.Join(f.pos, " "))
		if err != nil {
			return err
		}
		n := 20
		if v := f.vals["count"]; v != "" {
			if n, err = strconv.Atoi(v); err != nil || n < 0 {
				return usageErr("kero history -n takes a count")
			}
		}
		if n > 0 && len(list) > n && !f.set["json"] {
			list = list[:n]
		}
		if f.set["json"] {
			return printJSON(list)
		}
		listConversations(st, list)
		return nil

	case "resume":
		f, err := parse(args, nil, map[string]string{"f": "focus", "focus": "focus", "json": "json"})
		if err != nil {
			return err
		}
		if len(f.pos) == 0 {
			return usageErr("kero resume <conversation> (see kero history)")
		}
		list, err := conversations(c, st, "", "")
		if err != nil {
			return err
		}
		conv, err := findConversation(list, strings.Join(f.pos, " "))
		if err != nil {
			return err
		}
		var s proto.Session
		if err := c.Call("conversation.resume", proto.ConversationParams{Agent: conv.Agent, ID: conv.ID, After: os.Getenv("KERO_SESSION")}, &s); err != nil {
			return err
		}
		if f.set["focus"] {
			if err := c.Call("select", proto.FocusParams{Session: s.ID}, nil); err != nil {
				return err
			}
		}
		if f.set["json"] {
			return printJSON(s)
		}
		fmt.Println(s.ID)
		return nil

	case "rename":
		if len(args) < 2 {
			return usageErr("kero rename <session> <name>")
		}
		t, err := find(st, args[0])
		if err != nil {
			return err
		}
		return c.Call("rename", proto.RenameParams{ID: t.s.ID, Name: strings.Join(args[1:], " "), By: os.Getenv("KERO_PANE")}, nil)

	case "focus":
		if len(args) < 1 {
			return usageErr("kero focus <target>")
		}
		t, err := find(st, args[0])
		if err != nil {
			return err
		}
		var shown bool
		if err := c.Call("select", proto.FocusParams{Session: t.s.ID, Pane: t.pane}, &shown); err != nil {
			return err
		}
		if !shown {
			return errors.New("the app is not open")
		}
		return nil

	case "close", "kill", "restart":
		f, err := parse(args, nil, map[string]string{"remove-worktree": "remove", "force": "force"})
		if err != nil {
			return err
		}
		if len(f.pos) < 1 {
			return usageErr("kero %s <target>", cmd)
		}
		t, err := find(st, f.pos[0])
		if err != nil {
			return err
		}
		remove := f.set["remove"]
		// A restart starts the pane's shell again, and keeps everything
		// else: it takes none of a close's flags, which it would answer
		// with while doing nothing about them.
		if cmd == "restart" {
			if remove {
				return usageErr("--remove-worktree is close's")
			}
			if f.set["force"] {
				return usageErr("--force is close's")
			}
			return c.Call("restart", proto.IDParams{ID: t.ref()}, nil)
		}
		if remove && t.s.Worktree == nil {
			return fmt.Errorf("session %s has no worktree of its own", t.s.ID)
		}
		if t.pane != "" && len(t.s.Panes) > 1 && !remove {
			return c.Call("pane.close", proto.IDParams{ID: t.pane}, nil)
		}
		return c.Call("close", proto.CloseParams{ID: t.s.ID, RemoveWorktree: remove, Force: f.set["force"]}, nil)

	case "do":
		if len(args) < 1 {
			return usageErr("kero do <action> [key=value…] (see kero actions)")
		}
		a, ok := actions.Find(args[0])
		if !ok || !a.Remote {
			return fmt.Errorf("%w: no action %q (see kero actions)", errNotFound, args[0])
		}
		kv := map[string]string{}
		for _, arg := range args[1:] {
			k, v, ok := strings.Cut(arg, "=")
			if !ok {
				return usageErr("%q is not key=value", arg)
			}
			kv[k] = v
		}
		var delivered bool
		if err := c.Call("do", proto.DoParams{Action: a.ID, Args: kv}, &delivered); err != nil {
			return err
		}
		if !delivered {
			return errors.New("the app is not open")
		}
		return nil

	case "browser":
		return browserCmd(c, st, args)

	case "notify":
		f, err := parse(args, map[string]string{"session": "target", "s": "target", "title": "title"}, nil)
		if err != nil {
			return err
		}
		t, body, err := notifyTarget(st, f)
		if err != nil {
			return err
		}
		return c.Call("notify", proto.NotifyParams{ID: t.ref(), Title: f.vals["title"], Body: body}, nil)
	}
	return usageErr("unknown command %q (see kero help)", cmd)
}

// target is what a command acts on: a session, or one of its panes.
type target struct {
	s    proto.Session
	pane string // "" for the session, which stands for its focused pane
}

func (t target) ref() string {
	if t.pane != "" {
		return t.pane
	}
	return t.s.ID
}

func find(st proto.State, ref string) (target, error) {
	for _, s := range st.Sessions {
		if s.ID == ref {
			return target{s: s}, nil
		}
		for _, p := range s.Panes {
			if p.ID == ref {
				return target{s: s, pane: p.ID}, nil
			}
		}
	}
	var matches []target
	for _, s := range st.Sessions {
		if strings.HasPrefix(s.ID, ref) || strings.EqualFold(s.Name, ref) || strings.EqualFold(s.DisplayName(settings.Load().SessionName), ref) {
			matches = append(matches, target{s: s})
			continue
		}
		for _, p := range s.Panes {
			if strings.HasPrefix(p.ID, ref) {
				matches = append(matches, target{s: s, pane: p.ID})
			}
		}
	}
	switch len(matches) {
	case 1:
		return matches[0], nil
	case 0:
		return target{}, fmt.Errorf("%w: no session or pane %q", errNotFound, ref)
	}
	ids := make([]string, len(matches))
	for i, m := range matches {
		ids[i] = m.ref()
	}
	slices.Sort(ids)
	return target{}, fmt.Errorf("%w: %q names several: %s", errNotFound, ref, strings.Join(ids, ", "))
}

// diffPane is the pane whose worktree kero diff shows: the target's, or
// for a turn, the pane of its session whose agent started one, the
// target first.
func diffPane(t target, turn bool) *proto.Pane {
	p := t.s.PaneByID(t.pane)
	if p == nil {
		p = t.s.FocusPane()
	}
	if !turn || p == nil || p.Turn != nil {
		return p
	}
	for i := range t.s.Panes {
		if t.s.Panes[i].Turn != nil {
			return &t.s.Panes[i]
		}
	}
	return p
}

// repoPath writes a path given on the command line, relative to the
// current directory, as one from a worktree's root, slash-separated; ""
// stays "", for every file. A path of another machine's worktree
// (remote) is from its root already, unless absolute.
func repoPath(root, p string, remote bool) (string, error) {
	if p == "" {
		return "", nil
	}
	if remote {
		// A Windows host's worktree root has backslashes, as a path
		// given of it may: write both as slashes before comparing them.
		p = strings.ReplaceAll(p, `\`, "/")
		root = strings.TrimSuffix(strings.ReplaceAll(root, `\`, "/"), "/")
		if p == root {
			return "", nil // the worktree itself: every file of it
		}
		if rel, ok := strings.CutPrefix(p, root+"/"); ok {
			p = rel
		} else if strings.HasPrefix(p, "/") || drivePath(p) {
			// An absolute path of another machine is of its own tree,
			// and the worktree's root is the only one here.
			return "", fmt.Errorf("%s is not in the worktree %s", p, root)
		}
		return strings.TrimPrefix(path.Clean("/"+p), "/"), nil
	}
	abs, err := filepath.Abs(p)
	if err != nil {
		return "", err
	}
	rel, err := filepath.Rel(root, abs)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("%s is not in the worktree %s", p, proto.ShortDir(root))
	}
	if rel == "." {
		return "", nil
	}
	return filepath.ToSlash(rel), nil
}

// drivePath tells whether a path is of a Windows drive, as "C:/x" is:
// an absolute path of a Windows machine, which is not of the worktree
// unless it is under it.
func drivePath(p string) bool {
	return len(p) >= 2 && p[1] == ':'
}

// current is the pane a command runs in, inside kero.
func current() string {
	// A pane of this machine names nothing on another.
	if onHost != "" {
		return ""
	}
	if p := os.Getenv("KERO_PANE"); p != "" {
		return p
	}
	return os.Getenv("KERO_SESSION")
}

func findOrCurrent(st proto.State, pos []string) (target, error) {
	if len(pos) > 0 {
		return find(st, pos[0])
	}
	if ref := current(); ref != "" {
		return find(st, ref)
	}
	return target{}, usageErr("which session? (outside kero, name one)")
}

// notifyTarget is the pane a notification is for, and the message it
// carries: the target given, or the first word naming a session or a
// pane, else the pane the command runs in.
func notifyTarget(st proto.State, f *flags) (target, string, error) {
	body := strings.Join(append(f.pos, f.rest...), " ")
	if ref := f.vals["target"]; ref != "" {
		t, err := find(st, ref)
		return t, body, err
	}
	// A first word naming a session or a pane is the target, as the help
	// says, and the message is what follows it. A word naming none is
	// part of the message, as it is with no target at all; so is a word
	// alone, which would leave the message empty, and which may be a
	// session's name a message happens to spell.
	if len(f.pos) > 1 {
		if t, err := find(st, f.pos[0]); err == nil {
			return t, strings.Join(append(f.pos[1:], f.rest...), " "), nil
		}
	}
	ref := current()
	if ref == "" {
		return target{}, "", usageErr("which pane? run it in Kero, or give --session")
	}
	t, err := find(st, ref)
	return t, body, err
}

func installedServiceForControl() (bool, error) {
	installed, err := service.CheckInstalled()
	if err != nil {
		return false, fmt.Errorf("checking kerod's service: %w", err)
	}
	return installed, nil
}

func daemonCmd(args []string, host string) error {
	sub := "status"
	if len(args) > 0 {
		sub = args[0]
	}
	if host != "" {
		return remoteDaemonCmd(sub, args[min(1, len(args)):], host)
	}
	switch sub {
	case "status":
		svc := service.Get()
		c, err := client.Connect(true)
		var connErr error
		if err != nil {
			// A kerod the CLI cannot talk to fails the command, as a
			// host's does: a script sees the same exit status either way.
			if errors.Is(err, client.ErrVersion) {
				fmt.Println("kerod is running, of another version: `kero daemon restart` runs this one")
			} else if errors.Is(err, client.ErrNotRunning) {
				fmt.Println("kerod is not running")
			} else {
				// A dial or handshake can fail without establishing whether
				// kerod is running. Say the failure rather than its absence.
				fmt.Printf("kerod cannot be asked: %v\n", err)
			}
			connErr = exitStatus(4)
		} else {
			defer c.Close()
			running := fmt.Sprintf("kerod %d running (Kero %s, pid %d) for %s", c.Welcome.Version, orDash(c.Welcome.App), c.Welcome.PID,
				time.Since(time.UnixMilli(c.Welcome.Started)).Round(time.Second))
			var st proto.State
			if err := c.Call("state", nil, &st); err != nil {
				// No state is no sessions: saying of none would tell
				// the user their sessions were gone.
				fmt.Printf("%s\nits state: %v\n", running, err)
			} else {
				panes := 0
				for _, s := range st.Sessions {
					panes += len(s.Panes)
				}
				fmt.Printf("%s: %d sessions, %d panes\n", running, len(st.Sessions), panes)
			}
		}
		fmt.Println("socket:", proto.SocketPath())
		if svc.Installed {
			fmt.Printf("service: %s (%s)\n", orDash(svc.Detail), svc.File)
			if !svc.Linger {
				fmt.Println("  it stops as you log out: loginctl enable-linger keeps it running")
			}
		}
		if l := settings.Load().Listen; len(l) > 0 {
			fmt.Println("listening:", strings.Join(l, ", "))
		}
		return connErr
	case "stop", "restart":
		// The service's manager stops and restarts it, but Task
		// Scheduler, whose kerod stops as any, and starts with the task.
		if installed, err := installedServiceForControl(); err != nil {
			return err
		} else if installed {
			var err error
			if sub == "stop" {
				err = service.Stop()
			} else {
				err = service.Restart()
			}
			if !errors.Is(err, service.ErrUnsupported) {
				if err == nil && sub == "restart" {
					fmt.Println("kerod restarted")
				}
				return err
			}
		}
		if err := StopDaemon(); err != nil {
			return err
		}
		if sub == "restart" {
			c, err := client.Connect(false)
			if err != nil {
				return err
			}
			c.Close()
			fmt.Println("kerod restarted")
		}
		return nil
	case "serve":
		return serveCmd(args[1:])
	case "install-service":
		f, err := parse(args[1:], nil, map[string]string{"no-linger": "no-linger"})
		if err != nil {
			return err
		}
		exe, err := os.Executable()
		if err != nil {
			return err
		}
		if real, err := filepath.EvalSymlinks(exe); err == nil {
			exe = real
		}
		// A user's services stop as they log out, unless they linger: a
		// service would then end kerod as an SSH bridge does, which a kerod
		// of its own outlives. --no-linger takes it as it is.
		if !f.set["no-linger"] {
			if err := service.EnableLinger(); err != nil {
				return fmt.Errorf("%v; without it kerod would stop as you log out (kero daemon install-service --no-linger installs it all the same)", err)
			}
		}
		if err := service.Install(exe, StopDaemon); err != nil {
			return err
		}
		fmt.Printf("kerod runs as a service: %s\n", service.Get().File)
		return nil
	case "uninstall-service":
		if err := service.Uninstall(); err != nil {
			return err
		}
		fmt.Println("kerod no longer runs as a service: the app, or a bridge, starts it")
		return nil
	case "update":
		if !build.Server {
			return errors.New("this is Kero's desktop app, which updates itself: kero daemon update is of the server build")
		}
		version := ""
		if len(args) > 1 {
			version = args[1]
		}
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
		defer cancel()
		if version == "" {
			v, err := update.Latest(ctx)
			if err != nil {
				return err
			}
			version = v
		}
		if strings.TrimPrefix(version, "v") == build.Version() {
			fmt.Printf("Kero %s is installed\n", build.Version())
			return nil
		}
		// A version named is the user's to go back to.
		if err := update.Install(ctx, version, update.InstallDir(), build.Version(), len(args) > 1); err != nil {
			return err
		}
		fmt.Printf("installed Kero %s: kerod runs it as it restarts (kero daemon restart), its sessions with it\n", strings.TrimPrefix(version, "v"))
		return nil
	}
	return usageErr("unknown daemon command %q", sub)
}

// remoteDaemonConnect opens the connection to the kerod on the host: a
// daemon that cannot be talked to is said, and the command fails, as
// the local one does. The connection is given as a function, so that a
// test can drive it.
func remoteDaemonConnect(connect func() (*client.Client, error), host string) (*client.Client, error) {
	c, err := connect()
	if err == nil {
		return c, nil
	}
	if errors.Is(err, client.ErrVersion) {
		return nil, fmt.Errorf("%w: the running kerod is of another version: run `kero -H %s daemon restart` (it restarts sessions)", errUnreachable, host)
	}
	return nil, fmt.Errorf("%w: %v", errUnreachable, err)
}

// remoteDaemonStatus says how the kerod c reached stands: a state it
// could not read is said, not counted as none — no sessions would tell
// the user theirs were gone.
func remoteDaemonStatus(c *client.Client) {
	running := fmt.Sprintf("kerod %d running (Kero %s, pid %d) for %s", c.Welcome.Version, orDash(c.Welcome.App), c.Welcome.PID,
		time.Since(time.UnixMilli(c.Welcome.Started)).Round(time.Second))
	var st proto.State
	if err := c.Call("state", nil, &st); err != nil {
		fmt.Printf("%s\nits state: %v\n", running, err)
		return
	}
	fmt.Printf("%s: %d sessions\n", running, len(st.Sessions))
}

// remoteDaemonCmd is kero -H <host> daemon …: how kerod on the host is,
// and restarting it, or updating Kero there, as the app does.
func remoteDaemonCmd(sub string, args []string, host string) error {
	rc, err := dialHost(host)
	if err != nil {
		return err
	}
	defer rc.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	switch sub {
	case "status":
		h := rc.Welcome.Host
		fmt.Printf("%s: %s (%s/%s), Kero %s (protocol %d)\n", host, h.Hostname, h.OS, h.Arch, orDash(h.Kero), h.Version)
		c, err := remoteDaemonConnect(func() (*client.Client, error) { return client.ConnectVia(rc) }, host)
		if err != nil {
			return err
		}
		defer c.Close()
		remoteDaemonStatus(c)
		return nil
	case "restart":
		if err := rc.Host(ctx, proto.HostRequest{Kind: proto.KindRestart}); err != nil {
			return err
		}
		fmt.Printf("kerod on %s restarted\n", host)
		return nil
	case "update":
		version := releasedVersion()
		if len(args) > 0 {
			version = strings.TrimPrefix(args[0], "v")
		}
		if version == "" {
			v, err := update.Latest(ctx)
			if err != nil {
				return err
			}
			version = v
		}
		fmt.Printf("updating Kero on %s to %s…\n", host, version)
		if err := rc.Host(ctx, proto.HostRequest{Kind: proto.KindUpdate, App: version}); err != nil {
			return err
		}
		fmt.Printf("installed: kerod on %s runs it as it restarts (kero -H %s daemon restart), its sessions with it\n", host, host)
		return nil
	}
	return usageErr("kero -H <host> daemon status|restart|update [version]")
}

// StopDaemon stops the running daemon, which saves its sessions to start
// them again, whatever its version.
func StopDaemon() error {
	pid, err := client.DaemonPID()
	if err != nil {
		if errors.Is(err, client.ErrNotAsked) {
			// The socket is there, but it could not be asked: another
			// user's kerod, or one whose folder the user may not look
			// into. It is there, so saying it stopped would be a lie.
			return err
		}
		// The socket answered, but no hello came: a daemon is there, and
		// it did not say hello — its pid is unknown, so it cannot be
		// stopped, and saying it stopped would be a lie.
		return fmt.Errorf("kerod did not say hello: %w", err)
	}
	if pid == 0 {
		return nil
	}
	p, err := os.FindProcess(pid)
	if err != nil {
		return err
	}
	if client.Interrupt(p) != nil {
		p.Kill()
	}
	var lastErr error
	for range 100 {
		pid, err := client.DaemonPID()
		if err == nil && pid == 0 {
			return nil
		}
		if err != nil {
			// It still answers, and it did not say hello: a kerod that is
			// shutting down can still accept and close. Keep waiting for
			// the socket to go quiet, and say the last trouble if it never
			// does.
			lastErr = err
		}
		time.Sleep(30 * time.Millisecond)
	}
	if lastErr != nil {
		return fmt.Errorf("kerod did not stop: %w", lastErr)
	}
	return errors.New("kerod did not stop")
}

// conversations lists the conversations kerod remembers, of a project
// (by id or name) when one is named, matching query when there is one.
func conversations(c *client.Client, st proto.State, project, query string) ([]proto.Conversation, error) {
	var list []proto.Conversation
	if err := c.Call("conversations", nil, &list); err != nil {
		if strings.Contains(err.Error(), "unknown method") {
			return nil, errors.New("this kerod remembers no conversations: update it, or run `kero daemon restart`")
		}
		return nil, err
	}
	if project != "" {
		id := ""
		for _, p := range st.Projects {
			if p.ID == project || strings.EqualFold(p.Name, project) {
				id = p.ID
			}
		}
		if id == "" {
			return nil, fmt.Errorf("%w: no project %q", errNotFound, project)
		}
		list = slices.DeleteFunc(list, func(cv proto.Conversation) bool { return cv.Project != id })
	}
	if q := strings.ToLower(strings.TrimSpace(query)); q != "" {
		list = slices.DeleteFunc(list, func(cv proto.Conversation) bool {
			for _, w := range strings.Fields(q) {
				if !strings.Contains(strings.ToLower(cv.Name+" "+cv.Title+" "+cv.Dir+" "+cv.Agent+" "+cv.ID), w) {
					return true
				}
			}
			return false
		})
	}
	return list, nil
}

// findConversation finds a conversation by its id, a unique prefix of
// it, or its name.
func findConversation(list []proto.Conversation, ref string) (proto.Conversation, error) {
	var found []proto.Conversation
	for _, cv := range list {
		if cv.ID == ref {
			return cv, nil
		}
		if strings.HasPrefix(cv.ID, ref) || strings.EqualFold(cv.Label(), ref) {
			found = append(found, cv)
		}
	}
	switch len(found) {
	case 0:
		return proto.Conversation{}, fmt.Errorf("%w: no conversation %q (see kero history)", errNotFound, ref)
	case 1:
		return found[0], nil
	}
	return proto.Conversation{}, fmt.Errorf("%w: %q could be %d conversations: give more of its id (see kero history)", errNotFound, ref, len(found))
}

func listConversations(st proto.State, list []proto.Conversation) {
	if len(list) == 0 {
		fmt.Println("no conversations yet (agents' conversations show here once Kero's skill is set up: kero skill setup)")
		return
	}
	names := map[string]string{}
	for _, p := range st.Projects {
		names[p.ID] = p.Name
	}
	now := time.Now()
	w := tabwriter.NewWriter(os.Stdout, 0, 4, 2, ' ', 0)
	fmt.Fprintln(w, "ID\tAGENT\tPROJECT\tNAME\tLAST RAN\tDIR")
	for _, cv := range list {
		when := proto.Ago(cv.Updated, now)
		if cv.Session != "" {
			when = "running in " + cv.Session
		}
		fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\t%s\n", cv.ID, cv.Agent, orDash(names[cv.Project]), cv.Label(), when, proto.ShortDir(cv.Dir))
	}
	w.Flush()
}

func listSessions(st proto.State) {
	if len(st.Sessions) == 0 {
		fmt.Println("no sessions (start one with kero new)")
		return
	}
	names := map[string]string{}
	for _, p := range st.Projects {
		names[p.ID] = p.Name
	}
	now := time.Now()
	w := tabwriter.NewWriter(os.Stdout, 0, 4, 2, ' ', 0)
	fmt.Fprintln(w, "ID\tPROJECT\tNAME\tSTATUS\tPROGRAM\tSINCE\tDIR")
	status := func(p proto.Pane) string {
		s := string(p.Status)
		if p.Progress >= 0 {
			s += fmt.Sprintf(" %d%%", p.Progress)
		}
		if p.Unread {
			s += "*"
		}
		return s
	}
	// A browser's program is the browser, and its place its page.
	program := func(p proto.Pane) string {
		if p.Browser() {
			return "browser"
		}
		return orDash(p.Process)
	}
	where := func(p proto.Pane) string {
		if p.Browser() {
			return p.URL
		}
		return proto.ShortDir(p.WorkDir())
	}
	for _, s := range st.Sessions {
		fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\t%s\t%s\n", s.ID, names[s.Project], s.DisplayName(settings.Load().SessionName), status(s.Pane),
			program(s.Pane), proto.Ago(s.Since, now), where(s.Pane))
		if len(s.Panes) > 1 {
			for _, p := range s.Panes {
				mark := " "
				if p.ID == s.Focus {
					mark = "›"
				}
				fmt.Fprintf(w, "  %s %s\t\t%s\t%s\t%s\t%s\t%s\n", mark, p.ID, p.PaneName(), status(p),
					program(p), proto.Ago(p.Since, now), where(p))
			}
		}
	}
	w.Flush()
}

func orDash(s string) string {
	if s == "" {
		return "-"
	}
	return s
}

// parseTimeout is a timeout in milliseconds: a duration ("5s", "1m30s"),
// or a number of seconds. A timeout of less than none is a usage error:
// the daemon takes a timeout of none for "wait till it ends", so a
// negative one would wait for ever, which is no timeout at all.
func parseTimeout(s string) (int64, error) {
	if s == "" {
		return 0, nil
	}
	d, err := time.ParseDuration(s)
	if err != nil {
		n, err2 := strconv.Atoi(s)
		if err2 != nil {
			return 0, usageErr("bad timeout %q", s)
		}
		d = time.Duration(n) * time.Second
	}
	if d < 0 {
		return 0, usageErr("bad timeout %q: less than none", s)
	}
	return d.Milliseconds(), nil
}

// parseLines is a count of lines: a number, and not fewer than none.
// A count that is no number is a usage error: taken for none, it read
// the pane whole, as though the count had been said.
func parseLines(s string) (int, error) {
	if s == "" {
		return 0, nil
	}
	n, err := strconv.Atoi(s)
	if err != nil || n < 0 {
		return 0, usageErr("kero read -n takes a count of lines, not %q", s)
	}
	return n, nil
}

// parseRatio is a share of the space: a number between none and all, as
// the help says. A ratio that is no number is a usage error, and one out
// of the room's share too: kerod takes either for half the room, and
// splits it as though the ratio had been said. NaN is neither less than
// none nor more than all, and is no share of anything.
func parseRatio(s string) (float64, error) {
	if s == "" {
		return 0, nil
	}
	r, err := strconv.ParseFloat(s, 64)
	if err != nil || math.IsNaN(r) || r <= 0 || r >= 1 {
		return 0, usageErr("kero split -r takes a ratio between 0 and 1, not %q", s)
	}
	return r, nil
}

// parseStatuses are the statuses a wait is for: the ones a pane has, and
// none other. A status that is none of them is a usage error: kerod
// waits for a pane to have it, and a pane never has it, so the wait
// never ends.
func parseStatuses(cmd, v string) ([]string, error) {
	valid := []proto.Status{proto.Idle, proto.Working, proto.Waiting, proto.Failed, proto.Exited}
	var want []string
	for _, w := range strings.Split(v, ",") {
		w = strings.TrimSpace(w)
		if w == "" {
			continue
		}
		ok := false
		for _, s := range valid {
			ok = ok || string(s) == w
		}
		if !ok {
			return nil, usageErr("kero %s: no status %q (idle, working, waiting, error, exited)", cmd, w)
		}
		want = append(want, w)
	}
	return want, nil
}

// parseProgress is a percentage of the work a report is of: a number
// between none and all. A progress that is no number is a usage error,
// and one out of the share a report can have too: kerod takes only a
// number between 0 and 100, and drops the rest, so the report would say
// nothing of the work it is of.
func parseProgress(s string) (int, error) {
	if s == "" {
		return 0, nil
	}
	n, err := strconv.Atoi(s)
	if err != nil || n < 0 || n > 100 {
		return 0, usageErr("kero report --progress takes a percentage between 0 and 100, not %q", s)
	}
	return n, nil
}

// reportNameRe is a segment of a report's id, and its app's name, as
// kerod reads them (internal/daemon/osc.go): at most 32 letters, digits
// and . _ + -.
var reportNameRe = regexp.MustCompile(`^[A-Za-z0-9_.+-]{1,32}$`)

// reportValues checks a report's values by the rule kerod reads them with
// (internal/daemon/osc.go). A value that breaks the rule is dropped
// there: an id loses the whole report with it, and a kind, an app or a
// progress of the wrong state loses only its own value — and the report
// says less than the program meant, with nothing said where it was
// written.
func reportValues(state string, vals map[string]string) error {
	if p := vals["progress"]; p != "" {
		if _, err := parseProgress(p); err != nil {
			return err
		}
		// A progress is of the work a report is of, and kerod reads one
		// only where there is work to be part way through.
		if state != "working" && state != "blocked" {
			return usageErr("kero report --progress is of a report that is working or blocked, not one that is %s", state)
		}
	}
	if k := vals["kind"]; k != "" {
		switch k {
		case "permission", "question", "auth":
		default:
			return usageErr("kero report --kind takes permission, question or auth, not %q", k)
		}
		// A kind is what the program waits for, and it waits only when it
		// is blocked.
		if state != "blocked" {
			return usageErr("kero report --kind is of a report that is blocked, not one that is %s", state)
		}
	}
	if id := vals["id"]; id != "" {
		// kerod splits the id on "/" and keeps eight segments of at most
		// 32 each, 128 in all: an id past that is not read as a shorter
		// one, the whole report is dropped.
		if len(id) > 128 || strings.Count(id, "/") > 7 {
			return usageErr("kero report --id takes up to 8 segments and 128 characters, not %q", id)
		}
		for _, seg := range strings.Split(id, "/") {
			if !reportNameRe.MatchString(seg) {
				return usageErr("kero report --id takes segments of at most 32 letters, digits and . _ + -, not %q", id)
			}
		}
	}
	if app := vals["app"]; app != "" && !reportNameRe.MatchString(app) {
		return usageErr("kero report --app takes at most 32 letters, digits and . _ + -, not %q", app)
	}
	return nil
}

func printJSON(v any) error {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}

// keys are the names kero key takes, as the bytes a terminal sends.
var keys = map[string]string{
	"enter": "\r", "return": "\r", "tab": "\t", "escape": "\x1b", "esc": "\x1b", "space": " ",
	"backspace": "\x7f", "delete": "\x1b[3~", "up": "\x1b[A", "down": "\x1b[B", "right": "\x1b[C",
	"left": "\x1b[D", "home": "\x1b[H", "end": "\x1b[F", "pageup": "\x1b[5~", "pagedown": "\x1b[6~",
	"shift+tab": "\x1b[Z",
}

func keyBytes(name string) ([]byte, error) {
	n := strings.ToLower(name)
	if b, ok := keys[n]; ok {
		return []byte(b), nil
	}
	if rest, ok := strings.CutPrefix(n, "ctrl+"); ok && len(rest) == 1 {
		c := rest[0]
		switch {
		case c >= 'a' && c <= 'z':
			return []byte{c - 'a' + 1}, nil
		case c >= '@' && c <= '_':
			return []byte{c - '@'}, nil
		}
	}
	if rest, ok := strings.CutPrefix(n, "alt+"); ok {
		b, err := keyBytes(rest)
		if err != nil {
			return nil, err
		}
		return append([]byte{0x1b}, b...), nil
	}
	if len([]rune(name)) == 1 {
		return []byte(name), nil
	}
	return nil, usageErr("unknown key %q", name)
}

// waitExit waits for the command a pane started with to end, and exits
// with its status: or its shell's, if that ended first.
func waitExit(c *client.Client, pane, timeout string) error {
	ms, err := parseTimeout(timeout)
	if err != nil {
		return err
	}
	var info proto.Pane
	if err := c.Call("wait", proto.WaitParams{ID: pane, Exit: true, Timeout: ms}, &info); err != nil {
		return err
	}
	code := info.ExitCode
	if info.CommandExit != nil {
		code = *info.CommandExit
	}
	if code != 0 {
		return exitStatus(code)
	}
	return nil
}

// report writes an OSC 7501 report of the program's status to the
// terminal, as a script reports what it does: kero shows it, and so do
// other terminals that read the protocol.
func report(args []string) error {
	f, err := parse(args, map[string]string{"kind": "kind", "progress": "progress", "app": "app", "id": "id", "title": "title"}, nil)
	if err != nil {
		return err
	}
	if len(f.pos) < 1 {
		return usageErr("kero report <idle|working|done|blocked|error|clear> [message]")
	}
	state := f.pos[0]
	if !slices.Contains([]string{"idle", "working", "done", "blocked", "error", "clear"}, state) {
		return usageErr("unknown state %q", state)
	}
	if err := reportValues(state, f.vals); err != nil {
		return err
	}
	pairs := []string{"state=" + state}
	for _, k := range []string{"id", "kind", "progress", "app"} {
		if v := f.vals[k]; v != "" {
			pairs = append(pairs, k+"="+v)
		}
	}
	if t := f.vals["title"]; t != "" {
		pairs = append(pairs, "title="+base64.StdEncoding.EncodeToString([]byte(t)))
	}
	if msg := strings.Join(append(f.pos[1:], f.rest...), " "); msg != "" {
		pairs = append(pairs, "msg="+base64.StdEncoding.EncodeToString([]byte(msg)))
	}
	body := strings.Join(pairs, ":")
	seq := "\x1b]7501;" + body + "\x1b\\"
	// To the terminal, even when the output goes elsewhere.
	if tty, err := os.OpenFile("/dev/tty", os.O_WRONLY, 0); err == nil {
		defer tty.Close()
		_, err = tty.WriteString(seq)
		return err
	}
	// No terminal, as under an agent's shell tool, which captures the
	// output: in Kero, kerod takes the report for the pane instead.
	if pane := current(); pane != "" && !term.IsTerminal(int(os.Stdout.Fd())) {
		c, err := client.Connect(true)
		if err != nil {
			return fmt.Errorf("no terminal to report to, and kerod: %w", err)
		}
		defer c.Close()
		return c.Call("pane.report", proto.ReportParams{ID: pane, Report: body}, nil)
	}
	_, err = os.Stdout.WriteString(seq)
	return err
}

// unescape interprets the escapes of echo -e: \n \r \t \e \a \b \\ \xHH.
func unescape(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] != '\\' || i+1 >= len(s) {
			b.WriteByte(s[i])
			continue
		}
		i++
		switch s[i] {
		case 'n':
			b.WriteByte('\n')
		case 'r':
			b.WriteByte('\r')
		case 't':
			b.WriteByte('\t')
		case 'e':
			b.WriteByte(0x1b)
		case 'a':
			b.WriteByte(7)
		case 'b':
			b.WriteByte(8)
		case '\\':
			b.WriteByte('\\')
		case 'x':
			if i+2 < len(s) {
				if v, err := strconv.ParseUint(s[i+1:i+3], 16, 8); err == nil {
					b.WriteByte(byte(v))
					i += 2
					continue
				}
			}
			b.WriteString(`\x`)
		default:
			b.WriteByte('\\')
			b.WriteByte(s[i])
		}
	}
	return b.String()
}
