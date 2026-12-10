---
title: Configuration
description: Kero's configuration file, its keys and their defaults.
---

# Configuration

Kero keeps its settings in one plain-text file. The Settings window (<kbd>⌘</kbd> <kbd>,</kbd>) edits it for you, keeping your comments and order, and Kero reloads it when you edit it by hand.

## The file

Kero reads, in order of preference:

1. `$KERO_CONFIG`
2. `$XDG_CONFIG_HOME/kero/config`
3. `~/.config/kero/config`

It uses Ghostty's syntax: one `key = value` per line, `#` for comments, and repeated lines for keys that hold lists. Where a key means what it means in Ghostty, it has Ghostty's name.

```ini
# ~/.config/kero/config
font-size = 14
theme = light:GitHub Light Default,dark:Catppuccin Mocha
cursor-style = bar

env = EDITOR=nvim
env = HOMEBREW_NO_AUTO_UPDATE=1

keybind = cmd+shift+d=pane.split.down
```

The file only needs what you change. Everything else keeps its default.

```sh
kero config edit              # open it in $VISUAL or $EDITOR
kero config show              # every key with its current value
kero config check             # report unknown keys and bad values, and agents.toml's
```

## General

| Key                     | Default   | Description                                                   |
| ----------------------- | --------- | ------------------------------------------------------------- |
| `new-session-directory` | `current` | Where a new session starts: `current`, `project`, `home`, or a folder such as `~/Developer` |
| `session-name`          | `focused` | What names a session you haven't: `focused`, `lead` or `folder` ([more](./sessions.md#how-an-unnamed-session-is-named)) |
| `sidebar-rows`          | `detailed` | How the sidebar shows a session: `detailed`, with its status message, else its branch and changes, on a second line; or `compact`, on one line |
| `sidebar-session-count` | `true`    | Show, beside a project's name in the sidebar, how many sessions it holds |
| `focus-follows-mouse`   | `false`   | Focus the pane the pointer moves into                         |
| `confirm-close`         | `true`    | Ask before closing a pane that a program is running in        |
| `quit-ends-sessions`     | `false`   | End this machine's sessions and stop kerod when Kero quits    |
| `restore-sessions`      | `true`    | Start sessions again after kerod restarts, as after a reboot  |
| `resume-agents`         | `true`    | As sessions start again, resume the conversation of the agent each pane ran |
| `session-history`       | `false`   | List the agents' ended conversations in the sidebar, to resume or archive ([more](./sessions.md#ended-sessions)) |
| `macos-show-app-icon`   | `dock-and-menubar` | Where Kero's icon shows on macOS: `dock-and-menubar`, `dock` or `menubar`. While it's in the menu bar, closing the window keeps Kero running there. Windows and Linux always show it in the notification area, where closing the window does the same |
| `keep-computer-awake`   | `off`              | Keep this computer from sleeping: `off`; `on`, as long as Kero runs; or `agents`, while an agent on this machine works. The command palette and the menu of Kero's icon in the menu bar or notification area pick it too. On AC power, a Mac stays awake with its lid closed. On battery, closing the lid still puts it to sleep |
| `keep-display-on`       | `false`            | While `keep-computer-awake` keeps this computer awake, keep its display on too, for agents that look at the screen. macOS and Windows |

## Appearance

| Key                  | Default  | Description                                                     |
| -------------------- | -------- | --------------------------------------------------------------- |
| `window-theme`       | `system` | The app's appearance: `system`, `light` or `dark`               |
| `language`           | `system` | The app's language: `system`, `en`, `ja` or `zh-Hans`           |
| `window-translucent` | `true`   | Let the desktop show through the window                         |

## Terminal

| Key                   | Default | Description                                                              |
| --------------------- | ------- | ------------------------------------------------------------------------ |
| `theme`               | `paper` | The theme of the window, its panes and terminals: one of Kero's (`petal`, `mist`, `meadow`, `dusk`, `tide`, `apricot`, `aurora`, `dune`, `paper` or `plain`), any Ghostty theme, or one for each appearance, as `light:paper,dark:dusk` |
| `font-family`         |         | Empty for JetBrains Mono Nerd Font, which Kero includes; `monospace` for the system's; or any installed family |
| `font-size`           | `13`    | In points                                                                |
| `font-weight`         | `400`   | `100` to `900`                                                           |
| `line-height`         | `1.22`  | A multiple of the font's                                                 |
| `cell-width`          | `1`     | The width of cells, a multiple of the font's, from `0.8` to `2`; the text keeps its size |
| `font-ligatures`      | `true`  | Join characters the way the font draws them                              |
| `font-feature`        |         | The font's OpenType features, as in Ghostty: `ss01` turns one on, `-calt` turns one off, `cv05=2` picks an alternate; comma-separated or repeated, and applied after `font-ligatures` |
| `font-thicken`        | `false` | A heavier stroke, as in Ghostty                                          |
| `minimum-contrast`    | `3`     | The least contrast text keeps with its background, from `1` (none) to `21`, so that colors meant for a dark background stay readable on a light one, as in Ghostty |
| `window-padding-color` | `extend` | What the padding around a terminal's text shows: `background`, the terminal's background; `extend`, the colors of the cells beside it, but for a row left at the background; or `extend-always`, theirs always, as in Ghostty. With `background`, a program's bottom bar stays one row tall |
| `dim-unfocused-terminals` | `true` | Fade the terminals you're not in, when a session has several panes |
| `cursor-style`        | `block` | `block`, `bar` or `underline`; programs may change it                    |
| `cursor-style-blink`  | `true`  | Blink the cursor                                                         |
| `macos-option-as-alt` | `false` | Option sends Alt (Meta) to programs                                      |
| `copy-on-select`      | `false` | Copy what you select to the clipboard                                    |
| `font-zoom`           | `true`  | The wheel with Command held and Command+= / - change the font size       |
| `clipboard-read`      | `ask`   | Programs reading the clipboard (OSC 52): `ask`, `allow` or `deny`        |
| `right-click-action`  | `context-menu` | `context-menu`, `paste` or `copy-or-paste`                        |
| `mouse-scroll-multiplier` | `precision:1,discrete:3` | How far scrolling goes, as in Ghostty: `precision:` scales a touchpad's, `discrete:` is the rows a notch of a mouse wheel scrolls (on Windows, a notch at its 3-line setting); one number sets both, from `0.01` to `10000` |

`cell-width = 1.03` adds a little space between characters, and `0.95` takes a
little away; below `1`, wide letters can touch. Cells take whole pixels, so
values close together can look the same or differ by a pixel.

## Shell

| Key                | Default | Description                                                    |
| ------------------ | ------- | -------------------------------------------------------------- |
| `command`          |         | The shell of new panes; empty for your login shell             |
| `env`              |         | Added to every pane's environment as `NAME=value`; repeat it   |
| `env-disabled`     |         | Retained `NAME=value` entries that are not added to panes; repeat it |
| `scrollback-limit` | `4`     | The output each pane keeps, in megabytes; `0` for none         |
| `image-storage-limit` | `64` | The most the images a pane's programs show take, in megabytes; `0` for no limit |
| `quick-history`    | `false` | In zsh, suggest commands from your history as you type, and list them on ↑ |
| `syntax-highlighting` | `true` | With `quick-history`, color the command as you type               |

zsh starts with a `.zshenv` of Kero's, which sets `ZDOTDIR` back to yours (or
unsets it) and runs your startup files as zsh would. It then marks where each
prompt starts and ends, so that the terminal can clear the prompt when it
resizes before zsh draws it again. Without this, a prompt as wide as the
terminal, such as Powerlevel10k's, would leave a copy behind at each width.

With `quick-history = true`, the newest command of your history that starts
with what you type shows after it, dimmed: → or Tab takes it. ↑ lists the
commands that have what you typed in them under the prompt, the newest at the
bottom: ↑ and ↓ go through them, Tab takes one, Enter runs it, and Esc
dismisses the list. Typing on narrows it, and what you typed shows bold in it.
If zsh-autosuggestions is loaded, its suggestion shows instead of Kero's.

With `syntax-highlighting`, the command is colored as you type, in your theme's
colors: its name green, or underlined when there is no such command, its options
yellow and its variables magenta. If zsh-syntax-highlighting is loaded, its
colors show instead.

## Notifications

| Key                 | Default | Description                                    |
| ------------------- | ------- | ---------------------------------------------- |
| `notify-on-waiting` | `true`  | When a session needs you                       |
| `notify-on-done`    | `true`  | When an agent finishes                         |
| `notify-on-error`   | `true`  | When a program reports it failed               |
| `notify-sound`      | `false` | Play a sound with notifications                |
| `dock-badge`        | `waiting` | What the Dock icon's badge counts: `waiting`, `waiting-and-unread` or `off` |
| `dock-bounce`       | `false` | Bounce the Dock icon once when a session comes to need you |

## Agents

| Key              | Default | Description                                         |
| ---------------- | ------- | --------------------------------------------------- |
| `remote-control` | `true`  | Let `kero do`, `kero focus` and `kero browser` drive the app |

## Hosts

Other machines whose sessions the app shows, and `kero -H` reaches. See [Remote Hosts](./remote.md).

| Key            | Default | Description |
| -------------- | ------- | ----------- |
| `host`         |         | A host, as `name=address`: `me@devbox` or `ssh://…` over SSH, `wsl://distro`, `http(s)://…` for kerod's tailnet listener. Add ` remote-control` after it to let its programs drive the app, and ` color=teal` (red, orange, amber, green, teal, blue, purple or pink) to mark its sessions. Repeat it for each host |
| `listen`       |         | Let Kero on other machines reach this one: `tailnet://:7373` on its Tailscale addresses, `tailnet-serve://` for Tailscale Serve. Repeat it for each |
| `listen-allow` |         | Who besides the machine's owner may connect: a tailnet login, `tag:name`, or `*` for anyone on the tailnet. Repeat it for each |
| `remote-updates` | `false` | Let Kero on your other machines update the Kero app here to its version, which relaunches it |

## Git

| Key           | Default | Description                                                                                       |
| ------------- | ------- | ------------------------------------------------------------------------------------------------- |
| `git-status`  | `true`  | Show each session's branch and [changes](./changes.md)                                            |
| `diff-layout` | `auto`  | Diffs of the Changes tab: `unified`, `split` (side by side), or `auto`, side by side once they're wide |
| `wrap-lines`  | `false` | Wrap the long lines of diffs and of files from Files rather than scrolling them sideways          |
| `worktree-base` | `default` | What a [session's own worktree](./changes.md#sessions-in-their-own-worktree) branches from: `default`, the repository's default branch, or `current`, the branch of the session you're in |
| `worktree-dir` |        | Where sessions' own worktrees go, each under its repository's name; empty for `.kero/worktrees` in the repository |

## Browser

| Key                   | Default                    | Description                                                                         |
| --------------------- | -------------------------- | ----------------------------------------------------------------------------------- |
| `browser-block-ads`   | `true`                     | [Block ads and trackers](./panes.md#blocking-ads) in browser panes                  |
| `browser-filter-list` | `easylist`, `easyprivacy`  | A filter list to block with. Repeat it for each list; leave it empty for none       |

`browser-filter-list` takes the lists Kero offers by name, or the `https://` or `http://` URL of any list in Adblock Plus syntax:

| Name               | List                                                                |
| ------------------ | ------------------------------------------------------------------- |
| `easylist`         | EasyList: ads                                                       |
| `easyprivacy`      | EasyPrivacy: trackers and analytics                                 |
| `peter-lowe`       | Peter Lowe's list: ad and tracker servers                           |
| `easylist-china`   | EasyList China: ads on Chinese sites                                |
| `fanboy-cookie`    | EasyList Cookie List: cookie notices and consent banners            |
| `fanboy-social`    | Fanboy's Social Blocking List: social media buttons and embeds      |
| `fanboy-annoyance` | Fanboy's Annoyance List: pop-ups and prompts, with the two above    |

```ini
browser-filter-list = easylist
browser-filter-list = easyprivacy
browser-filter-list = fanboy-cookie
browser-filter-list = https://example.com/my-filters.txt
```

## Keyboard

`keybind` rebinds an action, as `<keys>=<action>`. Repeat it for each binding. Use `unbind` as the action to free keys.

```ini
keybind = cmd+shift+d=pane.split.down
keybind = cmd+k=palette.open
keybind = cmd+b=unbind
```

Run `kero actions` for every action id, and see [Keyboard Shortcuts](./shortcuts.md) for the defaults.
