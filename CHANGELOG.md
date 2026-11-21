# Changelog

## 2.1.37

- **End sessions when Kero quits** in Settings › General also ends this
  machine's sessions and stops kerod when you quit, asking first while a
  program still runs (`quit-ends-sessions = true`). Off by default.
  Thanks @joei4cm
- **Keep display on** in Settings › General, under Keep computer awake,
  keeps the display on too while Kero keeps the computer awake, for
  agents that look at the screen (`keep-display-on = true`). macOS and
  Windows. Thanks @jkroso
- Each entry in Settings › Shell › Environment has a switch to turn it off
  without deleting it, so you can keep two values of one variable and
  switch between them (`env-disabled`). Thanks @joei4cm
- <kbd>⌘</kbd>-hovering a `file://` link to an image previews it, as a
  plain image path does, on remote panes too. Thanks @lcolok
- **Image Limit** in Settings › Shell bounds the memory the images a
  pane's programs show can take, 64 MB by default
  (`image-storage-limit`, `0` for no limit). Before, each pane could take
  up to 640 MB for them. Thanks @joei4cm
- A pane whose program exited and closed no longer leaves the keyboard
  nowhere: the pane that takes its place gets it. Thanks @joei4cm
- The app no longer keeps a focused pane's whole scrollback in memory to
  show its screen to screen readers, and typing and mouse reports
  allocate less in the app and in kerod. Thanks @joei4cm
- Settings › Colors names the folder your own Ghostty themes go in, which
  on Windows is `%LOCALAPPDATA%\ghostty\themes`. Thanks @joei4cm
- On Windows, opening a `~` link from a pane no longer crashes the app,
  and a link like `~name` is no longer read as one in your home folder.
  Thanks @joei4cm
- The folder picker no longer shows the last host's folders when you
  switch hosts while a listing is still loading. Thanks @joei4cm
- When kerod restarts and the app reconnects at once, kerod no longer
  can crash, taking every session with it, while it restores them.
  Thanks @joei4cm
- Closing the Changes viewer no longer asks to save, and with Don't Save
  throws away, another session's diff edits. Thanks @joei4cm
- A session whose pane fails to start no longer leaves its new worktree
  behind, so trying the same branch again works. Thanks @joei4cm
- A host's Ended and Archived conversations no longer go missing after
  one failed call to it, as when its link drops. Thanks @joei4cm
- `kero notify <session or pane> <message>` notifies the session or pane
  named, as its help says. Before, the name became part of the message.
  Thanks @joei4cm
- Jumping to a session that needs you opens its group in the sidebar
  when it is a remote host's session of no project. Thanks @joei4cm
- The Changes tab keeps two hosts' worktrees of the same path apart, and
  shows a file's diff after the session it was first opened from closes.
  Thanks @joei4cm
- An unsaved diff edit restored after a relaunch comes back to the diff
  it was made in, not to the same file against another base.
  Thanks @joei4cm
- `kero -H <host> diff` finds a file of a Windows host's worktree given
  as a Windows path. Thanks @joei4cm
- Unsaved viewer edits are backed up a moment after you pause typing
  with several viewers open too, not only when Kero quits, and a backup
  that fails to write, as on a full disk, is tried again.
  Thanks @joei4cm
- Reverting a diff in the Changes viewer updates the pane's changes
  badge at once, also for a pane in a folder of the worktree.
  Thanks @joei4cm
- `kero resume` exits with status 3 when its ref could be several
  conversations, as the help says. Thanks @joei4cm
- `kero skill setup --agent` with a name it doesn't know, a typo say, is
  refused rather than installing the skill for every agent.
  Thanks @joei4cm
- `kero read -n` and `kero split -r` refuse a value that is no number,
  or a ratio outside 0 to 1, rather than reading the whole pane or
  splitting it in half. Thanks @joei4cm
- `kero wait --for` with a status it doesn't know, a typo say, is refused
  rather than waiting forever. Thanks @joei4cm
- A conversation an agent started just before kerod restarted for an
  update, or before the app ended kerod, is no longer missing from
  `kero history` after it. Thanks @joei4cm
- A paste bigger than 16 MB no longer cuts the pane off from the app,
  so it takes no more input. Thanks @joei4cm
- A server update whose archive records no file permissions installs a
  kerod that runs. Thanks @joei4cm
- A shortcut can no longer be the plain F key, which took every `f`
  typed, in terminals too. Thanks @joei4cm
- A pane's scrollback that kerod could not write, as on a full disk, is
  written again later rather than lost. Thanks @joei4cm
- `kero wait --exit` no longer reports exit status 0 for a command whose
  shell did not say how it ended. Thanks @joei4cm
- A browser pane opens `127.1:8080` and the like over http, as a
  browser does, not as an https page that fails. Thanks @joei4cm
- A failed `kero daemon install-service` puts back the service unit that
  was there, rather than removing it. Thanks @joei4cm
- `kero hosts add` refuses a port outside 1 to 65535 at once, rather than
  saving an address ssh cannot use. Thanks @joei4cm
- `kero skill setup --agent agents` no longer writes CodeBuddy Code's
  hook, which has a skill and a hook of its own. Thanks @joei4cm
- A host's color picked in the sidebar is saved, rather than lost when
  Kero quits. Thanks @joei4cm
- Installing an agent's hook keeps its settings file a symlink, as with
  dotfiles, rather than writing a plain file over it. Thanks @joei4cm
- `kero wait -t` refuses a timeout below zero, rather than waiting
  forever. Thanks @joei4cm
- A space typed in the command palette no longer hides what it should
  find, as `new session` for New Session. Thanks @joei4cm
- A shortcut set to keys another action had is kept after Kero restarts,
  rather than leaving both actions with none. Thanks @joei4cm
- When git fails, as on a timeout, the Changes viewer says so, rather than
  showing a file's whole text as new or a clean file as changed.
  Thanks @joei4cm
- With `worktree-dir` set to a folder of the repository, its worktrees
  no longer show as a change of it in every pane. Thanks @joei4cm
- Closing a session whose worktree was already removed no longer says the
  worktree stays, and removes its branch as it should. Thanks @joei4cm
- A call to kerod after its connection dropped fails at once, rather than
  leaving the app or the CLI waiting forever. Thanks @joei4cm
- `kero hook remove` and `kero skill remove` no longer remove a hook of
  another program with "kero" in its name. Thanks @joei4cm
- A full reset right after an unfinished escape sequence clears the
  pane's working status and progress too. Thanks @joei4cm
- Edits in the Changes viewer are kept when the file grows past what it
  shows whole, rather than lost. Thanks @joei4cm
- A large file whose patch could not be made says so, rather than showing
  an empty change. Thanks @joei4cm
- Reverting a file whose only change is its mode, as `chmod +x`, puts the
  mode back, and on Windows a file whose line endings alone differ is no
  longer taken for changed. Thanks @joei4cm
- Opening the configuration in a text editor from Settings says when the
  editor could not start, rather than doing nothing. Thanks @joei4cm
- Revert works on a file an agent added, which it removes, or deleted,
  which it writes back. Thanks @joei4cm
- kerod lets go of a pane's terminal when its shell exits, rather than
  holding one open for every session that ever ended. Thanks @joei4cm
- `kero daemon uninstall-service` says when systemd could not stop the
  service, rather than saying it is gone while it still runs.
  Thanks @joei4cm
- Settings says when it could not write the configuration it was asked to
  open, rather than opening an editor on a file that is not there.
  Thanks @joei4cm
- A zoomed pane stays zoomed when kerod restarts, as for an update.
  Thanks @joei4cm
- The Changes tab no longer offers to open a remote host's file on this
  machine, where a file of the same path may be another. Thanks @joei4cm
- `--json=false` and the like turn a flag off, rather than on.
  Thanks @joei4cm
- Sessions are no longer lost when two saves of kerod's state happen at
  once, as a change landing just as Kero quits. Thanks @joei4cm
- `kero hosts check` says when it could not read a host's kerod state,
  rather than counting no sessions. Thanks @joei4cm
- A pipeline such as `git log | less` keeps its name in the pane after
  its first program ends. Thanks @joei4cm
- kerod logs a conversations file it could not write or read, and tries
  the write again on the next save, rather than losing the list
  silently. Thanks @joei4cm
- A setting that could not be saved is said in the Settings window,
  where you changed it. Thanks @joei4cm
- `kero -H host daemon status` exits with status 4 when it cannot reach
  the host's kerod, as the local command does. Thanks @joei4cm
- A session started just as kerod stops or restarts is refused, rather
  than said to start and then lost. Thanks @joei4cm
- Settings › Terminal shows a font weight it has no name for, such as
  `font-weight = 700`, as its number rather than a blank. Thanks @joei4cm
- Settings › Advanced says when kerod's sessions could not be read, or
  when a kerod of another version runs, rather than "0 sessions" or "Not
  running". Thanks @joei4cm
- The quick terminal says when its session's pane in focus is a browser,
  rather than spinning for ever. Thanks @joei4cm
- `kero daemon status` exits with status 4 when kerod cannot be reached,
  and names a kerod of another version. Thanks @joei4cm
- kerod logs a pane's history it could not read on restore.
  Thanks @joei4cm
- Settings › General › New sessions start in › Custom… opens its folder
  dialog on the Settings window. Thanks @joei4cm
- An ad-filter list that is there but cannot be read is said, rather
  than ads loading while Settings says they are blocked. Thanks @joei4cm
- A settings change or a new session while a pane's terminal attaches no
  longer can crash the app. Thanks @joei4cm
- Kero says when it could not restore your unsaved edits, rather than
  dropping them without a word. Thanks @joei4cm
- Kero says when it could not read or save the things it remembers
  between runs, such as the open session and the sidebar's width.
  Thanks @joei4cm
- A pasted image's path on another machine is quoted for that machine's
  shell, even when the machine reconnects as the image is sent.
  Thanks @joei4cm
- `kero new --focus` and the like fail when the app could not be told to
  show the session, rather than printing its ID as if it had.
  Thanks @joei4cm
- With **End sessions when Kero quits** on, Kero asks you to try again or
  quit anyway when the sessions could not be ended, rather than quitting
  and leaving them running. Thanks @joei4cm
- Closing a session no longer removes its worktree when the worktree's
  git could not be read: the close is refused, and the changes stay.
  Thanks @joei4cm
- A configuration file that is there but cannot be read is said, and a
  save no longer writes over it with the defaults. Thanks @joei4cm
- Opening a file Kero could not read the path of says why, rather than
  saying the file is not there. Thanks @joei4cm
- `kero report --progress` refuses a value that is not a percentage from
  0 to 100, rather than reporting nothing of it. Thanks @joei4cm
- `kero report` refuses an `--id`, `--kind` or `--app` that kerod would
  drop, and a `--kind` or `--progress` of a state that does not take one,
  rather than exiting 0 while the report, or that part of it, is lost.
  Thanks @joei4cm
- `kero restart` refuses `--remove-worktree` and `--force`, which are
  `kero close`'s, rather than ignoring them. Thanks @joei4cm
- A file dropped on another machine's pane that could not be read is said
  as such, not as a folder. Thanks @joei4cm
- `kero new` run from a directory that was deleted says so, rather than
  starting the session in the home directory. Thanks @joei4cm
- A pane's git branch and changes refresh again after a `git status` that
  failed, rather than keeping the last numbers until something else
  changed. Thanks @joei4cm
- `kero split` refuses more than one of `--right`, `--down`, `--left` and
  `--up`, rather than keeping one of them. Thanks @joei4cm
- Connecting to a host that ends at once (a Windows host's first try, or
  one without Kero) says why, rather than `write |1: broken pipe`.
  Thanks @joei4cm
- Closing a session with its worktree says so when Kero could not tell
  whether the branch was merged (its base branch was deleted, say), rather
  than keeping the branch without a word. Thanks @joei4cm
- `kero daemon install-service` on Linux refuses to go on over a unit file
  it cannot read, rather than overwriting it and, should the install
  fail, removing it. Thanks @joei4cm
- `kero daemon uninstall-service` on Linux says when systemd did not take
  the unit's removal, rather than saying the service is gone while systemd
  still lists it. Thanks @joei4cm
- A backup of unsaved edits that could not be written is said, once per
  trouble, rather than not at all. Thanks @joei4cm
- A configuration file that cannot be read for a moment keeps the settings
  as they were, rather than putting the defaults in their place (and
  taking down the listeners it names). Thanks @joei4cm
- Replacing a file or folder by dropping one on the Files tab keeps what
  was there when the copy fails, rather than losing it. Thanks @joei4cm
- kerod logs a worktree whose git cannot be read, rather than not
  following it without a word. Thanks @joei4cm
- A repository's `info/exclude` that cannot be read keeps its rules,
  rather than being written over with the worktrees' folder alone.
  Thanks @joei4cm
- `kero daemon uninstall-service` on Linux refuses to go on over a unit it
  cannot look at, rather than saying the service is gone. Thanks @joei4cm
- A backup of edits that could not be removed is said, rather than its
  edits coming back after the next start. Thanks @joei4cm
- Closing a session whose worktree folder cannot be entered says why the
  worktree stays, rather than taking it for gone. Thanks @joei4cm
- A configuration that could not be read for a moment stops being reported
  once it reads again. Thanks @joei4cm
- A drop on the Files tab whose old file could not be taken away names
  where the finished copy is. Thanks @joei4cm
- A setting with a line break in it is refused, rather than written as two
  lines whose second is read as a setting of its own. Thanks @joei4cm
- Zooming a pane that is no longer in the session says so, rather than
  answering success. Thanks @joei4cm
- A setting whose value is in quotes of its own keeps them when saved.
  Thanks @joei4cm
- Resuming a conversation, or `kero new -d`, in a directory that cannot be
  looked into says why, rather than that it is gone. Thanks @joei4cm
- A restart whose shell cannot start says why and keeps the pane as it was,
  rather than saying it restarted. Thanks @joei4cm
- A backup of unsaved edits that cannot be read is kept aside as
  `unsaved.json.broken`, rather than written over. Thanks @joei4cm
- Pi panes show Pi's icon, and Pi conversations take their name or first
  message as their title, rather than "π - <dir>". Thanks @isjiajia01
- Pi syncs with Kero once it settles, after its retries and queued
  messages, rather than only as a run ends. Thanks @isjiajia01
- Installing the background service on macOS or Windows says so when the
  running kerod would not stop, rather than reporting success. Thanks @joei4cm
- A git status whose `core.fsmonitor` hook keeps running returns at its
  deadline, rather than holding every pane's branch and changes. Thanks @joei4cm
- A git status that cannot be read is logged, rather than leaving the pane's
  numbers frozen with nothing said. Thanks @joei4cm
- A filter list that could not be downloaded is said even when other lists
  loaded. Thanks @joei4cm
- Settings kept from before the configuration file that cannot be read are
  said and left in place, rather than dropped silently. Thanks @joei4cm
- `kero send` says so when the input could not reach the pane. Thanks @joei4cm
- Installing the command line tool from Settings shows the result in Settings,
  and refreshes its status once the install finishes. Thanks @joei4cm
- A restored pane whose directory cannot be reached is not started in the home
  directory, and is kept for the next start. Thanks @joei4cm
- Reverting a change to a file the agent renamed puts its content back,
  rather than deleting the file. Thanks @joei4cm
- A pane's history that cannot be removed as the pane closes is logged.
  Thanks @joei4cm
- A kerod service that cannot be checked is logged, and Kero starts its own
  kerod as before. Thanks @joei4cm
- A remote connection refused because Tailscale could not say the machine's
  owner says so, rather than blaming `listen-allow`. Thanks @joei4cm
- In a narrow sidebar, a session's branch gives way so its time and status
  stay in the row. Thanks @isjiajia01
- Uninstalling the background service on macOS or Windows says so when the
  service could not be removed, and keeps its file, rather than reporting it
  gone. Thanks @joei4cm
- An action whose shortcut another action took gets it back when that action
  lets it go, rather than losing it for good. Thanks @joei4cm
- A skill or hook file that cannot be read, or whose hooks are malformed, says
  so in `kero skill status` and Settings, rather than reading as missing.
  Thanks @joei4cm
- `kero daemon stop` says so when a kerod answers without saying hello, rather
  than reporting it stopped. Thanks @joei4cm
- A pane whose directory a file took the place of is not started in the home
  directory. Thanks @joei4cm
- Making a worktree in a repository whose git cannot be read says why, rather
  than that the folder is in no repository. Thanks @joei4cm
- A worktree whose merged check had no answer says the failure, rather than
  showing the branch as unmerged. Thanks @joei4cm
- kerod no longer writes over a state, conversations or history file that is
  there but cannot be read. Thanks @joei4cm
- `kero daemon status` says when kerod is there but cannot be asked, rather
  than that it is not running. Thanks @joei4cm
- `kero config show` says when the configuration cannot be read, rather than
  printing the defaults as the settings. Thanks @joei4cm
- Settings kept from before the configuration file that cannot be migrated
  stay in effect and say why, rather than falling back to the defaults.
  Thanks @joei4cm
- `kero daemon stop` and `restart` say when kerod's service cannot be checked,
  rather than going around a service that may be there. Thanks @joei4cm
- `kero daemon stop` says when kerod is there but cannot be asked, rather than
  saying nothing and leaving it running. Thanks @joei4cm
- A custom folder for new sessions that cannot be looked into is said, rather
  than the session starting in the home folder. Thanks @joei4cm
- Closing the last pane that came back of a session keeps its panes that did
  not, for the next start to try again. Thanks @joei4cm
- Worktrees of a repository reached through a symlink find its git folder,
  rather than one outside the repository. Thanks @joei4cm
- Restarting a pane as it closes no longer leaves a shell running that nothing
  can reach. Thanks @joei4cm
- A conversations file that could not be read at start is no longer written
  over once it can be: the conversations it held come back. Thanks @joei4cm
- A worktree based on `HEAD` no longer reads as merged when its commits are
  not in the main checkout. Thanks @joei4cm
- On Linux, a pane whose foreground program ended but was not yet reaped now
  shows the program still running in its group, an agent among it. Thanks @joei4cm
- On Windows, the daemon no longer holds on to the process and job handles of
  every pane it ever started. Thanks @joei4cm
- On macOS, a pane whose foreground program ended but was not yet reaped now
  shows the program still running in its group, as on Linux. Thanks @joei4cm
- A host that reconnects while its conversations are being fetched no longer
  takes the old connection's answer for its own. Thanks @joei4cm
- A worktree based on `HEAD` now says when the main checkout can't be read,
  rather than reading as merged. Thanks @joei4cm
- A repository whose folder name ends in a space is no longer read as a
  different folder. Thanks @joei4cm
- Two restarts of the same exited pane at once no longer mark its new shell
  as exited. Thanks @joei4cm
- A restart while a pane is closing after a normal exit is now refused, not
  reported as working before the pane goes away. Thanks @joei4cm
- On Windows, the home folder can no longer be deleted from the file browser
  by spelling it with different letter case. Thanks @joei4cm
- `kero help` lists the `--json`, `--timeout` and `--focus` options the
  commands take. Thanks @joei4cm
- `kero split` without `--focus` no longer moves the session's focus to the
  new pane, so Zoom Pane after it acts on the pane you were in. Thanks @joei4cm
- `kerod.log` says when kerod picks up after a previous kerod: when its
  state was saved, and how many sessions and panes came back. Thanks @joei4cm
- A split whose pane closed while the new pane was starting is refused,
  instead of adding a pane with no place in the layout. Thanks @joei4cm
- Files and folders of the Changes tab can be dragged onto a pane to type
  their path there, as those of the Files tab can. Thanks @Th1nkK1D
- Actions the quick terminal cannot show, such as splitting or starting a
  session, no longer change the main window behind it, and closing hides the
  quick terminal. Thanks @comf4rtnoise
- An `env` line that is not `NAME=value` no longer drops the `env` lines
  after it from every pane's environment. Thanks @joei4cm
- Saving in Settings no longer hides the configuration's problems, such
  as an unknown key, while the line stays wrong in the file.
  Thanks @joei4cm
- A setting with a `#` and a backslash in it, such as a Windows folder,
  no longer gains a backslash each time Settings saves it.
  Thanks @joei4cm
- Saving a diff whose session has ended no longer writes it to this
  machine, at the path of a remote worktree's file. Its edit stays backed
  up, and comes back when the worktree shows the file again.
  Thanks @joei4cm

## 2.1.36

- **New sessions start in** in Settings › General takes a folder of your
  own (Custom…), as `new-session-directory = ~/Developer` does, besides
  current, project and home. A folder that is gone starts sessions in
  home, as do other hosts.
- Drag a file or folder from the Files tab onto a pane to type its path,
  quoted for the pane's shell. A row's menu also has Reveal in Finder,
  Copy Path, Copy Relative Path and Send to the Agent, which types the
  path without pressing Return. Thanks @joei4cm
- Files and folders dropped from Finder or Explorer on the Files tab are
  copied into the folder they land on, asking before replacing a name
  already there. This works on this computer only, for now.
- Double-click the sidebar's empty space to start a session, as
  <kbd>⌘</kbd><kbd>T</kbd> does.
- **Badge the Dock icon** in Settings › Notifications can also count the
  finished sessions you haven't looked at yet (`dock-badge =
  waiting-and-unread`), or be turned off. `dock-badge = true` and
  `false` keep working. Thanks @joei4cm
- `font-zoom = false` stops <kbd>⌘</kbd>-scroll, <kbd>⌘</kbd><kbd>=</kbd>,
  <kbd>⌘</kbd><kbd>-</kbd>, <kbd>⌘</kbd><kbd>0</kbd> and the View menu
  from changing the font size. Thanks @bwangll
- Kero knows **CodeBuddy Code** and **PiG** as agents: the sidebar shows
  when they work, wait or need you, `kero skill setup` installs their
  hook, and their conversations resume after kerod restarts.
  Thanks @joei4cm
- A wide zsh prompt, such as Powerlevel10k's, no longer leaves copies of
  itself behind when the window is resized.
- <kbd>⌘</kbd>-clicking a link that wraps onto the next row opens the
  whole link.
- On a Linux host with glibc older than 2.28, installing the server
  build stops with a message that says so, rather than installing a
  server whose sessions fail to start. Thanks @joei4cm
- Streaming sessions allocate less memory in the app and in kerod, and
  `KERO_HEAP_PROFILE=1` writes heap profiles to the temporary directory,
  at exit and on `kill -USR1`, for reports of high memory use.
  Thanks @joei4cm

## 2.1.35

- **Wrap long lines** in the viewer's diffs and files, from the Wrap
  Lines button above them or Settings › General (`wrap-lines`), rather
  than scrolling them sideways. Thanks @Th1nkK1D
- Hovering a session in the sidebar shows a close button on it.
  Thanks @bigboss2063
- `window-padding-color` picks what the padding around a terminal's text
  shows: `background`, the terminal's background; `extend`, the default,
  the colors of the cells beside it, but for a row left at the
  background; or `extend-always`, theirs always, as in Ghostty.
- On a pane on a remote host, pasting a JPEG, GIF or WebP image uploads
  it to the host as a PNG already did, and a file dropped on the pane is
  uploaded too, rather than pasting this computer's path.
- On macOS, <kbd>⌥</kbd><kbd>←</kbd> and <kbd>⌥</kbd><kbd>→</kbd> move
  the shell's cursor by a word, as in Ghostty, rather than typing a `D`
  or a `C`.
- Updating Kero while an SSH bridge is connected no longer loses the
  saved sessions, and a session whose panes can't be restored is kept
  rather than dropped. Hosts get it with their next update.
- The Kero skill teaches agents when to run short commands themselves
  and to reuse the panes they already started.

## 2.1.34

- **Reorder projects** in the sidebar: drag a project's header up or
  down, or pick Move Up, Move Down, Move to Top or Move to Bottom in its
  menu. `kero projects move <project> <position|top|bottom|up|down>`
  does it from scripts, and the order stays across restarts.
- Teach Kero an agent it doesn't know, or fix the rules of one whose
  screen changed, in `agents.toml` beside the configuration file: an
  `[[agents]]` table each, with rules as herdr's manifests have them.
  `kero config check` reports an agent that is wrong, and the others
  still load. Hosts read it with their next update.
- **Session count** in Settings › General (`sidebar-session-count`)
  hides the number beside each project's name in the sidebar, for a
  sidebar that shows only what needs you. Thanks @Binaryify
- **Cell width** in Settings › Terminal (`cell-width`) widens or narrows
  the terminal's columns, from 0.8× to 2×, without changing the text's
  size or the rows' height: `1.03` adds a little space between
  characters, `0.95` takes a little away. Cells take whole pixels, so
  small steps can look uneven. Thanks @iFwu
- In shells that mark their prompts (OSC 133), such as fish,
  <kbd>⌥</kbd>/<kbd>Alt</kbd>-click on the prompt moves its cursor to
  the clicked spot.
- On macOS, CJK punctuation stays inside its cells: kerning is off
  unless **Font features** (`font-feature`) names `kern`.
- On Linux, Kero no longer draws its own minimize, maximize and close
  buttons where the desktop's title bars have none: under tiling
  compositors such as Hyprland and Sway, where the button layout
  (`gtk-decoration-layout`) is empty, as on i3, and under KWin on
  Wayland, whose title bar has its own. `KERO_WINDOW_CONTROLS=1` or `0`
  shows or hides them anyway.
- `kerod.log` says why a restored pane came back as a shell rather than
  its agent (no agent session recorded, an agent that can't resume, an
  invalid session ID, or resuming turned off), and notes when the
  previous kerod didn't exit cleanly. Hosts get it with their next
  update. Thanks @gezerui888

## 2.1.33

- **Keep computer awake** stops the computer from sleeping: **Always**,
  or **While agents work** in this computer's panes. Pick it in
  Settings › General, in the tray menu or from the command palette.
  Thanks @missuo
- Each session in the sidebar starts with the icon of the program it
  runs, and a split session shows how many panes it has: click the count
  to list them, each with its program, branch or folder, and status.
- **View › Toggle Dark Mode** (<kbd>⌘</kbd> <kbd>⇧</kbd> <kbd>L</kbd>)
  switches between the light and the dark appearance. Thanks @kgemici
- The Files tab's menu opens a file or folder in the app the system
  opens it with, including files the viewer can't show. Thanks @kgemici
- **Font features** in Settings › Terminal (`font-feature`) turns the
  font's OpenType features on or off, as Ghostty's does.
- OMP (oh-my-pi) is recognized as a coding agent, as Pi is. Thanks
  @frankberliner
- Dictation apps such as Typeless see the terminal as a text field, so
  they no longer leave their "copy this text" panel up after inserting.
  Thanks @missuo
- On macOS, with **Option is Meta** on, Option sends Alt to programs
  without also typing the key's special character or leaving a dead key
  to compose with the next letter. Thanks @iFwu
- On macOS 26, panes no longer exit with code 137 a second after they
  start, leaving them blank. Hosts on macOS get this with their next
  update. Thanks @gascs
- The browser's address bar opens a bracketed public IPv6 address
  instead of searching for it. Thanks @idealistichacker

## 2.1.32

- <kbd>⌘</kbd> <kbd>W</kbd> with the keyboard in the viewer closes the
  viewer, asking first to save its edits, instead of the pane beside it.
  Opening a file, a diff or the branch's changes gives the viewer the
  keyboard.
- `kero ls --all` lists this machine's sessions and each host's, under
  the names `-H` takes, and says why a host is out of reach.
- Kero keeps its agent skill and the Pi and OpenCode plugins current as
  it starts.
- On Windows, Codex's hook runs from every shell, including a Kero
  installed under a path with spaces. Thanks @f1sherb0y
- Filter list rules with `$~document` block every other kind of request
  instead of none. Thanks @kevin9327

## 2.1.31

- The terminal's scroll bar looks as the lists' and the viewer's do: as
  wide, as faint, showing while the pointer is over the terminal rather
  than as it scrolls. The viewer's and the diffs' scroll bars take the
  lists' color too.
- Lines of a diff wider than the viewer come with a scroll bar at the
  bottom of the part of the diff in view, on each side of a split diff.

## 2.1.30

- In a window too narrow for the right sidebar beside the cards, the
  sidebar gets out of their way and comes back as you widen the window,
  and its button at the top right stays to show it when you want it. A
  viewer in a window that narrow shares the room with the panes instead
  of running under the sidebar.
- The viewer kept the last frame's width as the window resized, shaking
  its edge and its text: it takes this frame's now.

## 2.1.29

- The right sidebar has a **Files** tab beside Changes: the pane's
  worktree, or its folder outside a git repository, with what git
  ignores faded and `.git` hidden, and a click opens the file beside
  the panes. **Toggle Files** (⌥⌘E) shows it.
- Files open in the viewer to edit, and <kbd>⌘</kbd> <kbd>S</kbd> saves
  them. A dot in place of the close button marks edits not saved yet,
  which closing the viewer or opening another file asks about first, as
  does saving a file that changed on disk since it was read. Unsaved
  edits and the files open in the viewer come back after a quit.
- **New File…** and **New Folder…** above the tree, and **Rename…** and
  **Delete…** in a file's or a folder's menu. A name with slashes makes
  the folders in it. Deleting asks first, and moves this machine's files
  to the Trash; a host has no trash, so its files go for good.
- Files and folders in the Files and Changes trees show their icons,
  and a changed file its letter at the right of its row.
- The file viewer's scroll bar shows only while the pointer is over the
  text or dragging it.
- A file copied in Finder, or an image copied with its file, pastes as
  its path, as a drop of it sends, instead of nothing.
- On Windows and Linux, the minimize, maximize and close buttons stay in
  the window's corner as the right sidebar comes and goes, instead of
  sliding off the window's edge with it.
- The right sidebar's edge takes the pointer on either side of it, so it
  drags as it did not. A window opened with the sidebar shown shows it
  at once, rather than sliding it in from nothing.
- Editing, making, renaming and deleting files needs the newer host,
  which comes with the app on this machine: hosts get it with their next
  update.

## 2.1.28

- The changes panel shows the changed files' tree beside their diffs, a
  button in its row of controls: a click on a file scrolls the diffs to
  it, one on a folder folds it, and the file whose diff is at the top
  shows as the one there. The button keeps the tree as you left it.
- **Collapse All**, beside it, folds every file's diff, keeping the file
  at the top there, and **Expand All**, in its place once all are
  folded, unfolds them.
- `scrollback-limit` now sets the scrollback the app's copy of a pane
  keeps too: before, it kept the terminal's default of 10 MB whatever
  the setting said, even 0.
- On Windows, text copied from Notepad pastes. Thanks @xli21-code for
  the report
- A quick tap in the settings sidebar is no longer missed. Thanks
  @ClanceyLu

## 2.1.27

- Paper is the theme a window starts with, and `theme` names Kero's
  themes as the tiles under Settings › Appearance › **Theme** do:
  `paper`, `petal`, `mist`, `meadow`, `dusk`, `tide`, `apricot`,
  `aurora`, `dune` or `plain`, a Ghostty theme, or one for each
  appearance, as `light:paper,dark:dusk`. **None** under Settings ›
  Appearance › **Ghostty themes** goes back to it, Paper until you
  choose another of Kero's.
- `background` is gone: a `background = petal` line still picks that
  theme, and `theme = kero` still follows it, while saving from Settings
  writes `theme` in its place.

## 2.1.26

- A theme colors the whole window now, as it does in Ghostty: the panes,
  their text, the accent and the terminals' colors, over its wash,
  instead of only the wash under the cards. Settings › Appearance ›
  **Theme** shows a row of light themes and a row of dark ones, each
  drawn in its own colors: a click picks one for the windows of that
  appearance, and `light:paper,dark:dusk` sets both in the
  configuration.
- New themes: **Paper**, white panes in ink on a flat gray, and
  **Tide**, **Apricot**, **Aurora** and **Dune**. The dark themes no
  longer look alike: each has a hue of its own.
- Each theme tints the programs' colors to its hue, so that they sit
  with the theme rather than look the same in every one.
- In the light, a pane lies flat on the theme with a hairline instead of
  a shadow.
- A Ghostty theme, one of Kero's or your own in ~/.config/ghostty/themes,
  still colors the window, its panes and terminals: Settings ›
  Appearance › **Ghostty themes** picks one for light windows and one
  for dark, in place of the theme above, and Terminal has no Colors
  group anymore. `theme` in the configuration is the window's theme,
  and `background` still picks Kero's theme where it is `kero`.

## 2.1.25

- A session's row in the sidebar has a second line: the message its
  program reported, as with `kero report`, else its branch and its
  changes, else its folder. A long branch no longer gets cut to a few
  characters by the name. Settings › General › **Sidebar rows** keeps
  the one-line rows as **Compact**, and `sidebar-rows` sets it in the
  configuration.
- Settings › Terminal › **Scrolling** sets how far a notch of the mouse
  wheel scrolls, and how fast scrolling with two fingers goes, as
  Ghostty's `mouse-scroll-multiplier` does in the configuration.
- A configuration that is a symlink, as one kept in a dotfiles
  repository, stays a symlink when you save from Settings, and an edit
  to the file it points to applies at once.
- `kero report` works when a program runs it with no terminal, as
  Claude Code's shell tool does: the report reaches the pane's row all
  the same. Hosts get it with their next update.

## 2.1.24

- On macOS, dragging Kero's window by its top no longer makes it
  shake.

## 2.1.23

- On macOS, Kero keeps its place in the Dock after it updates itself.

## 2.1.22

- With no session open, Split Right (⌘D) starts one. Thanks @iamvicliu
- Images a program like Pi showed no longer stay over the screen once
  it clears it, as with Pi's `/new`. Thanks @jorben for the report
- After Kero relaunches to use a newer kerod, quitting it quits it
  instead of leaving it stuck open.

## 2.1.21

- In a narrow sidebar, a session's time, and its ⌘ number while you
  hold ⌘, show whole beside a long name, which ends in an ellipsis
  instead. Thanks @jamdaniels for the report

## 2.1.20

- A quick terminal drops down from the top of the screen over any app
  and goes back up when you press its shortcut again. Give it a
  shortcut in Settings › Keyboard (**Quick Terminal**); **View › Quick
  Terminal** and the menu bar icon open it too. Its session keeps
  running while it's hidden.
- On Windows, an agent finishing in the session you have selected
  shows its notification while another app is in front. Thanks @Maasea
  for the report
- Return presses a confirmation's action, such as Close Pane, as its
  ↩ says. Thanks @iamvicliu
- On a Mac, after Kero updates itself, quitting an app you started in
  a pane no longer ends every pane's shell.

## 2.1.19

- **Session › New Session in Worktree…** (⌘⌥T) starts a session on a
  new branch in a git worktree of its own, so agents working side by
  side don't trip over each other's changes. Closing the session offers
  to remove the worktree. `kero new --worktree <branch>` does the same
  from the command line.
- Kero remembers the conversations of Claude Code, Codex, Pi and
  OpenCode that ran in its panes, so you can resume one after its
  session is closed: ⌘P lists recent ones, and **Session › Resume
  Conversation…** (⌘⇧O) lists them all. Turn on Settings › General ›
  **Session history** to list them at the bottom of the sidebar too,
  under **Ended** and **Archived**. `kero history` and `kero resume` do
  the same from the command line. Thanks @ak4duy
- Drop folders onto the sidebar to open them as projects. Thanks
  @p1xelll
- Dragging the sidebar's empty space moves the window, as the top bar
  does. Thanks @jamdaniels for the request

## 2.1.18

- On a Mac, programs run in Kero can use the microphone and the camera,
  and control other apps: macOS asks first, as it does for other
  terminals. Thanks @jamdaniels for the report
- Kero reaches SSH hosts with the SSH agent your shell sets up, such as
  1Password's, as `ssh` in a terminal does. Thanks @frankittee for the
  report
- **Close All Sessions** in a project's menu ends every session in the
  project and keeps the project. Thanks @netube99
- Pressing Command while a trackpad scroll is still coasting no longer
  changes the font size. Thanks @iamvicliu

## 2.1.17

- Codex 0.164's panes resume their own conversations after kerod
  restarts, now that one Codex app server runs every pane's hooks. On
  another machine, this works once that host gets this update. Thanks
  @voidyuu for the report
- `kero browser snapshot` prints what a page shows as roles and names,
  each element with a ref that `click`, `type` and the rest take with
  `--ref`. `kero browser screenshot` works on a pane not on screen, and
  `kero browser cookies save` and `load` keep a browser's sign-ins, as
  Playwright's storage state or a `cookies.txt`.
- With Kero's icon showing, Command+W and the close button close the
  main window rather than hide it, and Kero keeps running in the menu
  bar or the notification area.
- macOS 27 no longer runs an AutoFill helper process for Kero.

## 2.1.16

- **Settings › General › Show app icon** on a Mac puts Kero in the Dock
  and the menu bar, the Dock only, or the menu bar only. Windows and
  Linux always show it in the notification area. Its menu opens Kero
  and Settings and checks for updates. While the icon shows, closing
  the window keeps Kero running there.
- `kero events` prints what happens to sessions and panes as it
  happens, such as a pane coming to need you, so a script can follow
  every agent without polling `kero status`. On another machine, it
  works once that host gets this update.
- macOS no longer runs an AutoFill helper process for Kero.

## 2.1.15

- yazi's image previews show the image, not a box of placeholder
  characters, locally and over SSH. Thanks @voidyuu for the report

## 2.1.14

- On a Mac, Command+Left and Command+Right go to the start and end of
  the line in the shell, as in Ghostty. Thanks @eliottwantz
- Kero speaks Japanese: pick it under **Language** in Settings.
- Powerline's rounded separators in prompts fill the line's height,
  with no gap when the line height is above 1.
- On Linux, closing Settings no longer closes the app.

## 2.1.13

- Mouse clicks and drags work in herdr and other apps built on
  crossterm, locally and over SSH.
- Programs that change what Backspace or Alt sends, or how the keypad
  works with NumLock, get the keys as they asked for them.

## 2.1.12

- Pasting an image alone, such as a screenshot, into a pane pastes the
  path of a file with it, which agents like Claude Code attach as an
  image. Before, it pasted nothing. Thanks @jorben
- **Settings › Terminal › Font** lists every monospaced font you have
  installed, such as Nerd Font builds, not only the common ones.
  Thanks @smallnest
- The Changes panel no longer closes the app when it shows Python code
  with a single-quoted f-string, such as `f'{x}'`.

## 2.1.11

- You can drag the terminal's scroll bar. It shows when you scroll or
  point at the right edge of a pane, even at the bottom, widens under
  the pointer, and fades out a second after you stop.
- In panes on Windows, Ctrl+C ends programs such as `vite` or
  `ping -t`. Windows hosts get it with their next update.

## 2.1.10

- On Windows, pasting with Ctrl+V into a text field, such as a host's
  address in **Settings › Hosts**, pastes once, not twice.

## 2.1.9

- On a Mac, Command+Backspace clears the line you're typing in the
  shell, as in Ghostty. Thanks @eliottwantz

## 2.1.8

- With the Tailscale app on a Mac, **Settings › Hosts › Let other
  machines connect** no longer says Tailscale isn't running when it is,
  and kerod listens on your tailnet as it should.

## 2.1.7

- Kero can update a host that runs the Kero desktop app, not only the
  server build: turn on **Settings › Hosts › Let them update Kero here**
  on that computer (`remote-updates = true`), and its project in your
  sidebar shows **Update** when it's behind. The app there updates,
  relaunches and restarts kerod. It's off unless you turn it on, and the
  host needs 2.1.7 itself, so update it there once more first.

## 2.1.6

- A session open in Kero on two machines no longer takes the size of a
  machine you've walked away from: Kero sizes it for the one you're at,
  and gives it back to the other as soon as you return there or this one
  quits or sleeps. Hosts get it with their next update.
- Panes and sessions on a Windows host are named by their folder
  (`mygo`), not its whole path (`C:\Users\you\dev\mygo`).

## 2.1.5

- A session open in Kero on two machines takes the size of the one you're
  using, the one you last typed, scrolled or switched to the session in,
  rather than of the last to resize it. Resizing a split on one machine
  no longer cuts off the bottom of the pane on the other. Hosts get it
  with their next update.
- Dragging the divider between panes, or the sidebar's edge, leaves the
  keyboard in the pane you were typing in.
- After an update, Kero offers to restart kerod only when the update
  changed it.

## 2.1.4

- The folder picker and the command palette scroll with the mouse wheel
  and trackpad, rather than snapping back to the highlighted row. Thanks
  @ak4duy.

## 2.1.3

- On Windows, turning on **Let other machines connect** in Settings ›
  Hosts no longer flashes a console window open, nor does Kero on
  another machine connecting to it.
- Settings › Hosts leaves the commands for setting up a host to the guide
  it links to.

## 2.1.2

- Settings › Hosts can share this computer with Kero on your other
  machines: turn on **Let other machines connect**, and copy the address
  it shows to add it there. kerod then listens on your tailnet, and only
  your Tailscale account may connect. kerod now follows `listen` and
  `listen-allow` in the config file as they change, without a restart,
  and a listener turned off drops the connections it took.
- Hosts can be edited in Settings › Hosts: a host renamed keeps its
  connection and sessions, and one given another address connects again.
  The page links to the guide to setting up hosts.
- On Windows, a restored pane's shell starts under its history, rather
  than drawing what you type at the top of the pane.

## 2.1.1

- On Windows, the mouse wheel scrolls full-screen programs that take the
  mouse as they start, such as pi, rather than stepping through their
  prompt history. Kero now runs panes in the newer console Windows
  Terminal uses, which it ships, so programs get the mouse, the wheel and
  what they draw as they would there. Windows hosts get it with their
  next update.

## 2.1.0

- Browser panes show web pages beside your terminals: the dev server an
  agent works on, the docs it reads, the pull request it opened. One
  splits, zooms, moves and closes like any pane, and comes back on the
  same page when Kero restarts. Open one with <kbd>⌘</kbd> <kbd>⇧</kbd>
  <kbd>B</kbd>, by typing an address in the command palette, or with
  `kero split --url localhost:3000`; <kbd>⌘</kbd> <kbd>L</kbd> goes to
  its address bar, which shows the site's icon.
- `kero browser` drives a browser pane's page the way `kero send` and
  `kero read` drive a terminal: it opens pages, clicks, types, waits for
  elements or text, reads the page's text and HTML, runs JavaScript and
  takes screenshots. Like `kero do`, it needs Remote Control.
- Browser panes block ads and trackers, with EasyList and EasyPrivacy to
  begin with. Settings › Browser turns it off or picks other filter
  lists, or `browser-block-ads` and `browser-filter-list` in the config
  file, which takes the URL of any list in Adblock Plus syntax too.
- With `focus-follows-mouse`, the pane the pointer moves into gets the
  focus.
- Dim unfocused terminals, in Settings › Terminal, or
  `dim-unfocused-terminals = false`, keeps the terminals you're not in
  from fading.
- The command palette finds commands and Settings pages by keywords, and
  by their English names in any language.
- Kero shows sessions that run on other machines, such as a Linux dev box,
  a cloud VM or a WSL distribution, in the same sidebar, tagged with each
  host's name, with their statuses and notifications. Add a host in
  Settings › Hosts by the address you'd give ssh, `me@devbox`: Kero
  reaches it over
  SSH with your keys and agent, or through kerod's listener on your
  tailnet (`listen = tailnet://:7373`), which Tailscale tells who
  connects to. One compressed connection carries all of a host's panes,
  and a host whose link drops shows its sessions faded until Kero
  reconnects on its own.
- On a host, New Session, Open Project (which lists the host's folders),
  Command-clicking a path (which opens it in the host's `$EDITOR`) and
  pasting an image or files (which copies them to the host) all act on
  the host. Its programs drive the app with `kero focus` and `kero do`
  only once you turn on its Remote Control.
- The sidebar stays flat with hosts: their projects follow yours, each
  tagged with its host's name, so the same repository on two machines
  sits side by side. A host has a row of its own only when it needs you,
  as when it can't be reached; one with no sessions doesn't show. Its
  menu is in its projects'. Each host wears a color, picked from its name or set
  with `color=`, on its tag and its name in a pane's header. With hosts,
  Open Project lists any machine's folders in Kero, with a switch
  between them.
- The server build of Kero runs kerod and the CLI on Linux, macOS and
  Windows with no app, display or GTK: `curl -fsSL
  https://github.com/egoist/kero/releases/latest/download/install-server.sh
  | sh`, or on Windows `irm .../install-server.ps1 | iex`. The app offers
  to install it on a host that has no Kero, and to update it to the app's
  version, signed as the app's updates are. Windows hosts are reached
  over OpenSSH, whose shell may be cmd or PowerShell.
- `kero -H <host>` and `$KERO_HOST` run commands on a host's sessions; `kero
  hosts` adds, checks and installs hosts; `kero clients` lists who is
  connected to kerod; `kero daemon install-service` runs kerod as a
  systemd user service, a launchd agent or a Task Scheduler task, and
  `kero daemon serve` in the foreground.
- kerod's socket is its user's from the moment it is made, and kerod
  refuses connections of other users' processes. The login shell is
  looked up through NSS, so LDAP and SSSD accounts get theirs.

## 2.0.11

- The changes panel no longer jumps to the bottom of the list the first
  time a long file's diff scrolls into view, and the header of the file at
  the top of the list stays there as a file is folded, rather than
  vanishing for a moment. Only the diffs in view are built, so a long list
  of changes scrolls as quickly as a short one.
- On Windows 11 24H2 and later, clearing a pane clears the console's screen
  too, so PowerShell's inline predictions no longer draw on the line the
  prompt was on before.

## 2.0.10

- Each pane's title shows the branch it works on and the lines its changes
  add and remove since the last commit, `fix-login +40 −2`, and a merge or
  rebase in progress; click it to open the changes panel. A session on a
  branch other than the repository's default shows that branch in the
  sidebar, and its tooltip how far it is ahead of or behind its upstream
  and how many files changed.
- The changes panel (Option-Command-G, Ctrl+Shift+G on Windows and Linux)
  lists the files a session changed since its agent's last turn, since the
  last commit, or since the branch left the default one, each with its diff
  below it, which follows the file as it changes. Fold a file, resize the
  panel, switch between unified and side-by-side diffs, and in Last Turn
  revert a change or mark it kept.
- `kero diff` prints a pane's changes as `git diff` does, untracked files
  included; `--turn` and `--branch` choose what to compare against. `kero
  status --json` and `kero ls --json` include each pane's branch and
  changes.
- Sessions in a worktree outside its repository join the repository's
  project instead of starting one of their own.
- `git-status = false` stops Kero running git in your repositories, and
  `diff-layout` keeps the changes panel's diffs unified or side by side.

## 2.0.9

- Only agents that show their work with a progress bar, as Kiro and
  Qwen, turn their pane working by it: Neovim's language-server progress
  no longer marks its pane as working.

## 2.0.8

- Agents no longer rename the session they start in: an unnamed session
  keeps showing its agent's own title, as "Duplicate spinner in pane
  header", not a name in words joined by dashes.
- Files dropped on a pane paste their paths quoted for the program's
  shell, newlines and PowerShell's included.
- Find in a pane highlights a match that wraps in from above the view.
- A pane's scrollback stays whole as it reaches its limit, and a restored
  pane keeps the blank rows at the bottom of its screen.

## 2.0.7

- A split pane's title leads with its program's logo: Claude Code's,
  Codex's and other agents', Node.js's for a script node runs, as vite,
  and those of bun, deno, python, vim, git and docker; a shell's is a
  bolder terminal icon.
- A split pane shows its status once, by its title, not again in the
  chip beside it.
- An unnamed session takes its name from the program in the pane you're
  in, else in the one that most needs you; `session-name` chooses
  between these and the first pane's folder.
- Clear Scrollback in a pane's context menu clears as Cmd+K does, the
  screen too, and works on a full-screen program's.

## 2.0.6

- Images programs show appear in their panes, as grok's preview of a
  pasted image, through the Kitty graphics protocol, as in Ghostty.
- Command-hovering an image's path in a pane previews the image.
- Files dropped on a pane paste their paths, escaped for the shell, as in
  Ghostty: an agent takes a dropped image as a file it attaches.
- The mouse lands where it points in programs that take it in pixels:
  Claude Code's "Jump to bottom" lights up and takes a click, and dragging
  selects its text again.
- Programs asking the terminal's colors get the theme's: Copilot CLI's
  input box is light on a light theme. Colors a program sets for the
  terminal show, and programs that follow the appearance, as Claude Code
  and Copilot CLI, change with it when it goes from light to dark.
- Box drawing and blocks keep their colors under `minimum-contrast`, and
  only rows a program fills extend into a pane's padding, as in Ghostty:
  Copilot CLI's input box and tabs draw as they should.
- A name an agent gave its session with `kero rename` goes when a new
  conversation starts in the session's first pane.
- After updating, Kero asks to restart kerod, whose sessions restore as
  after a restart of the Mac.

## 2.0.5

- Find in a pane's scrollback with Cmd+F (Ctrl+F on Windows).
- Text stays readable on a light background: colors meant for a dark one,
  as Claude Code's near-white grays, get enough contrast with it. The new
  `minimum-contrast` setting sets how much, as in Ghostty.
- Command-hovering a link in a terminal underlines it.
- A pane shows where its agent works: the worktree Claude Code went into,
  rather than the folder its shell started in. Links, Copy Directory and
  Reveal follow it.
- Codex sessions are told to the pane that runs them, for resuming after
  kerod restarts, rather than to the pane that first started Codex's
  background service.

## 2.0.4

- Terminals show the cursor chosen in Settings, its shape and whether it
  blinks, rather than always a blinking block.

## 2.0.3

- An agent sitting at its prompt no longer shows as needing you, as Claude
  Code did a while after answering. A bell or a program's desktop
  notification leaves its status alone; programs' notifications show as
  they are.

## 2.0.2

- Installing the command line tool on macOS asks for an administrator's
  password instead of failing.

## 2.0.1

- Kero speaks Simplified Chinese; pick the language in Settings.
- Rename a project from its menu in the sidebar.
- `kero skill setup` hooks Claude Code, Codex, Pi and OpenCode into Kero as
  they start: an agent learns its session and pane, names an unnamed session
  after its task, and resumes when kerod restarts.
- `kero new|split --wait` and `kero wait --exit` exit with the command's
  status.
- When kerod runs another version of Kero, a Restart Service chip offers to
  restart it. Settings shows updates on its General page.
- A home directory pane shows `~` once in its header.

## 2.0.0

Kero, rewritten from the ground up: sessions grouped by project in a sidebar
that shows which are working, which need you and which are done. Sessions run
in kerod, a daemon of their own, so quitting Kero leaves them running.

- Runs on macOS, Windows and Linux.
- The `kero` CLI drives sessions from a shell or an agent.
- Updates itself from Kero's releases.
