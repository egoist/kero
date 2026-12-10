---
title: 設定
description: Kero の設定ファイルと、そのキーとデフォルト値。
---

# 設定

Kero は設定をひとつのプレーンテキストファイルに保存します。設定ウインドウ（<kbd>⌘</kbd> <kbd>,</kbd>）はコメントと順序を保ったままこのファイルを編集し、手で編集したときは Kero が読み込み直します。

## ファイル

Kero は次の順に優先して読み込みます:

1. `$KERO_CONFIG`
2. `$XDG_CONFIG_HOME/kero/config`
3. `~/.config/kero/config`

構文は Ghostty と同じです: 1 行に 1 つの `key = value`、コメントは `#`、リストを持つキーは行を繰り返します。Ghostty と同じ意味のキーには、Ghostty と同じ名前が付いています。

```ini
# ~/.config/kero/config
font-size = 14
theme = light:GitHub Light Default,dark:Catppuccin Mocha
cursor-style = bar

env = EDITOR=nvim
env = HOMEBREW_NO_AUTO_UPDATE=1

keybind = cmd+shift+d=pane.split.down
```

ファイルには変更したものだけを書けば十分です。それ以外はデフォルトのままです。

```sh
kero config edit              # $VISUAL か $EDITOR で開く
kero config show              # すべてのキーと現在の値
kero config check             # 不明なキー、不正な値、agents.toml の問題を報告
```

## 一般

| キー                    | デフォルト | 説明                                                          |
| ----------------------- | ---------- | ------------------------------------------------------------- |
| `new-session-directory` | `current`  | 新規セッションの開始場所: `current`、`project`、`home`、または `~/Developer` のようなフォルダ |
| `session-name`          | `focused`  | 名前を付けていないセッションの名前の付け方: `focused`、`lead`、`folder`（[詳しく](./sessions.md#how-an-unnamed-session-is-named)） |
| `sidebar-rows`          | `detailed` | サイドバーでのセッションの表示: `detailed` はステータスメッセージ、なければブランチと変更を 2 行目に表示、`compact` は 1 行で表示 |
| `sidebar-session-count` | `true`    | サイドバーのプロジェクト名の横に、含まれるセッションの数を表示 |
| `focus-follows-mouse`   | `false`    | ポインタが入ったペインにフォーカスを移す                      |
| `confirm-close`         | `true`     | プログラムが実行中のペインを閉じる前に確認する                |
| `quit-ends-sessions`     | `false`    | 終了時にこのマシンのセッションをすべて終え、kerod を停止する  |
| `restore-sessions`      | `true`     | 再起動のあとなど kerod が再起動したら、セッションを再び開始する |
| `resume-agents`         | `true`     | セッションの再開時に、各ペインで動いていたエージェントの会話を再開する |
| `session-history`       | `false`    | 終了したエージェントの会話をサイドバーに一覧し、再開やアーカイブができるようにする（[詳細](./sessions.md#ended-sessions)） |
| `macos-show-app-icon`   | `dock-and-menubar` | macOS で Kero のアイコンを表示する場所: `dock-and-menubar`、`dock`、`menubar`。メニューバーに表示している間は、ウインドウを閉じても Kero はそこで動き続ける。Windows と Linux では常に通知領域に表示し、ウインドウを閉じても同じく動き続ける |
| `keep-computer-awake`   | `off`              | このコンピュータをスリープさせない: `off`、`on`(Kero の実行中ずっと)、`agents`(このマシンでエージェントが作業している間)。コマンドパレットや、メニューバーまたは通知領域の Kero アイコンのメニューからも選べる。電源アダプタ接続中は、蓋を閉じても Mac はスリープしない。バッテリー駆動中は、蓋を閉じるとスリープする |
| `keep-display-on`       | `false`            | `keep-computer-awake` がこのコンピュータをスリープさせない間、ディスプレイもオンのままにする。画面を見るエージェントのため。macOS と Windows |

## 外観

| キー                 | デフォルト | 説明                                                            |
| -------------------- | ---------- | --------------------------------------------------------------- |
| `window-theme`       | `system`   | アプリの外観: `system`、`light`、`dark`                         |
| `language`           | `system`   | アプリの言語: `system`、`en`、`ja`、`zh-Hans`                   |
| `window-translucent` | `true`     | ウインドウからデスクトップを透けて見せる                        |

## ターミナル

| キー                  | デフォルト | 説明                                                                     |
| --------------------- | ---------- | ------------------------------------------------------------------------ |
| `theme`               | `paper`    | ウインドウ、ペイン、ターミナルのテーマ: Kero のテーマ（`petal`、`mist`、`meadow`、`dusk`、`tide`、`apricot`、`aurora`、`dune`、`paper`、`plain`）、任意の Ghostty テーマ、または `light:paper,dark:dusk` のように外観ごとに |
| `font-family`         |            | 空欄なら Kero に付属の JetBrains Mono Nerd Font、`monospace` ならシステムのもの、またはインストール済みの任意のファミリー |
| `font-size`           | `13`       | ポイント単位                                                             |
| `font-weight`         | `400`      | `100` から `900`                                                         |
| `line-height`         | `1.22`     | フォントの行の高さに対する倍率                                           |
| `cell-width`          | `1`        | セルの幅。フォントの幅に対する倍率で、`0.8` から `2`。文字の大きさは変わらない |
| `font-ligatures`      | `true`     | フォントが描くとおりに文字をつなげる                                     |
| `font-feature`        |            | フォントの OpenType 特徴、Ghostty と同じ形: `ss01` でオン、`-calt` でオフ、`cv05=2` で代替を選ぶ。カンマ区切りか繰り返しで複数指定、`font-ligatures` の後に適用 |
| `font-thicken`        | `false`    | Ghostty と同じく、線を太くする                                           |
| `minimum-contrast`    | `3`        | テキストが背景に対して保つ最小のコントラスト。`1`（なし）から `21`。Ghostty と同じく、暗い背景向けの色が明るい背景でも読めるようにする |
| `window-padding-color` | `extend` | ターミナルの文字の周りの余白に表示するもの。`background` はターミナルの背景、`extend` は隣のセルの色（背景のままの行を除く）、`extend-always` は常に隣のセルの色。Ghostty と同じ。`background` にすると、プログラムの下部のバーは 1 行の高さのままになる |
| `dim-unfocused-terminals` | `true` | セッションに複数のペインがあるとき、使用中でないターミナルを薄くする |
| `cursor-style`        | `block`    | `block`、`bar`、`underline`。プログラムが変更することがある              |
| `cursor-style-blink`  | `true`     | カーソルを点滅させる                                                     |
| `macos-option-as-alt` | `false`    | Option でプログラムに Alt（メタ）を送る                                  |
| `copy-on-select`      | `false`    | 選択したものをクリップボードにコピーする                                 |
| `font-zoom`           | `true`     | Command を押しながらのホイールと Command+= / - で文字サイズを変える      |
| `clipboard-read`      | `ask`      | プログラムによるクリップボードの読み取り（OSC 52）: `ask`、`allow`、`deny` |
| `right-click-action`  | `context-menu` | `context-menu`、`paste`、`copy-or-paste`                             |
| `mouse-scroll-multiplier` | `precision:1,discrete:3` | スクロールの量。Ghostty と同じく、`precision:` はトラックパッドのスクロールの倍率、`discrete:` はマウスホイール 1 ノッチでスクロールする行数（Windows では 3 行設定のときの 1 ノッチ）。数値を 1 つだけ書くと両方に適用。`0.01` から `10000` |

`cell-width = 1.03` で文字の間隔が少し広がり、`0.95` で少し狭まります。`1` 未満では
幅の広い文字どうしが接することがあります。セルの幅はピクセル単位に丸められるため、
近い値では見た目が同じになったり、1 ピクセル違ったりします。

## シェル

| キー               | デフォルト | 説明                                                           |
| ------------------ | ---------- | -------------------------------------------------------------- |
| `command`          |            | 新しいペインのシェル。空欄ならログインシェル                   |
| `env`              |            | `NAME=value` として、すべてのペインの環境変数に追加する。繰り返して指定する |
| `env-disabled`     |            | ペインに追加せずに保持する `NAME=value`。繰り返して指定できる |
| `scrollback-limit` | `4`        | 各ペインが保持する出力（メガバイト単位）。`0` で保持しない     |
| `image-storage-limit` | `64`   | 各ペインでプログラムが表示する画像が占める最大量（メガバイト単位）。`0` で無制限 |
| `quick-history`    | `false`    | zsh で、入力中に履歴からコマンドを提案し、↑ で一覧表示する     |
| `syntax-highlighting` | `true`  | `quick-history` が有効なとき、入力中のコマンドを色分けする     |

zsh は Kero の `.zshenv` から始まり、これが `ZDOTDIR` をあなたのものへ戻す（または解除する）とともに、zsh と同じように起動ファイルを実行します。さらに各プロンプトの開始位置と終了位置を記すので、ターミナルはリサイズのとき、zsh が描き直す前にプロンプトを消せます。これがないと、Powerlevel10k のようにターミナル幅いっぱいのプロンプトが、幅ごとにコピーを残します。

`quick-history = true` にすると、入力した内容で始まる最新のコマンドが薄い色で続けて表示され、→ または Tab で確定できます。↑ を押すと、入力した内容を含むコマンドがプロンプトの下に一覧表示され、最新のものが一番下に来ます。↑ と ↓ で移動し、Tab で選び、Enter で実行し、Esc で閉じます。入力を続けると一覧が絞り込まれ、入力した部分が太字で表示されます。zsh-autosuggestions を読み込んでいる場合は、Kero の提案の代わりにその提案が表示されます。

`syntax-highlighting` を有効にすると、入力中のコマンドがテーマの色で色分けされます。コマンド名は緑、存在しないコマンドは下線、オプションは黄、変数はマゼンタです。zsh-syntax-highlighting を読み込んでいる場合は、その色が表示されます。

## 通知

| キー                | デフォルト | 説明                                           |
| ------------------- | ---------- | ---------------------------------------------- |
| `notify-on-waiting` | `true`     | セッションが対応を求めたとき                   |
| `notify-on-done`    | `true`     | エージェントが完了したとき                     |
| `notify-on-error`   | `true`     | プログラムが失敗を報告したとき                 |
| `notify-sound`      | `false`    | 通知とともにサウンドを再生する                 |
| `dock-badge`        | `waiting` | Dock アイコンのバッジに何を数えるか: `waiting`、`waiting-and-unread`、`off` |
| `dock-bounce`       | `false`    | セッションが対応を求めたときに Dock アイコンを 1 回弾ませる |

## エージェント

| キー             | デフォルト | 説明                                                |
| ---------------- | ---------- | --------------------------------------------------- |
| `remote-control` | `true`     | `kero do`、`kero focus`、`kero browser` によるアプリの操作を許可する |

## ホスト

アプリにセッションを表示し、`kero -H` で接続する、ほかのマシン。[リモートホスト](./remote.md)を参照してください。

| キー           | デフォルト | 説明 |
| -------------- | ---------- | ---- |
| `host`         |            | `name=address` 形式のホスト: SSH なら `me@devbox` や `ssh://…`、WSL なら `wsl://distro`、kerod の tailnet リスナーなら `http(s)://…`。後ろに ` remote-control` を付けるとそのプログラムにアプリの操作を許可し、` color=teal`（red、orange、amber、green、teal、blue、purple、pink）を付けるとそのセッションに色を付けられる。ホストごとに繰り返して指定する |
| `listen`       |            | ほかのマシンの Kero からこのマシンへの接続を許可する: Tailscale アドレスで待ち受けるなら `tailnet://:7373`、Tailscale Serve なら `tailnet-serve://`。それぞれ繰り返して指定する |
| `listen-allow` |            | マシンの所有者以外に接続を許可する相手: tailnet のログイン、`tag:name`、または tailnet 上の誰でもなら `*`。それぞれ繰り返して指定する |
| `remote-updates` | `false`  | ほかのマシンの Kero が、ここの Kero アプリをそのバージョンにアップデートすることを許可する（アプリは再起動する） |

## Git

| キー          | デフォルト | 説明                                                                                              |
| ------------- | ---------- | ------------------------------------------------------------------------------------------------- |
| `git-status`  | `true`     | 各セッションのブランチと[変更](./changes.md)を表示する                                            |
| `diff-layout` | `auto`     | 変更タブの差分: `unified`、`split`（左右に並べる）、または広くなると左右に並べる `auto`            |
| `wrap-lines`  | `false`    | 差分とファイルタブで開いたファイルの長い行を、横にスクロールせずに折り返す                           |
| `worktree-base` | `default` | [セッション専用のワークツリー](./changes.md#sessions-in-their-own-worktree)の起点: リポジトリのデフォルトブランチ `default`、または今いるセッションのブランチ `current` |
| `worktree-dir` |           | セッション専用のワークツリーを置く場所。それぞれリポジトリ名の下に置かれます。空ならリポジトリ内の `.kero/worktrees` |

<a id="browser"></a>

## ブラウザ

| キー                  | デフォルト                 | 説明                                                                                |
| --------------------- | -------------------------- | ----------------------------------------------------------------------------------- |
| `browser-block-ads`   | `true`                     | ブラウザペインで[広告とトラッカーをブロック](./panes.md#blocking-ads)する           |
| `browser-filter-list` | `easylist`、`easyprivacy`  | ブロックに使うフィルタリスト。リストごとに繰り返す。空欄ならなし                    |

`browser-filter-list` には、Kero が提供するリストの名前か、Adblock Plus 構文の任意のリストの `https://` か `http://` URL を指定します:

| 名前               | リスト                                                              |
| ------------------ | ------------------------------------------------------------------- |
| `easylist`         | EasyList: 広告                                                      |
| `easyprivacy`      | EasyPrivacy: トラッカーとアクセス解析                               |
| `peter-lowe`       | Peter Lowe's list: 広告とトラッカーのサーバー                       |
| `easylist-china`   | EasyList China: 中国語サイトの広告                                  |
| `fanboy-cookie`    | EasyList Cookie List: Cookie の通知と同意バナー                     |
| `fanboy-social`    | Fanboy's Social Blocking List: ソーシャルメディアのボタンと埋め込み |
| `fanboy-annoyance` | Fanboy's Annoyance List: ポップアップと勧誘。上の 2 つも含む        |

```ini
browser-filter-list = easylist
browser-filter-list = easyprivacy
browser-filter-list = fanboy-cookie
browser-filter-list = https://example.com/my-filters.txt
```

<a id="keyboard"></a>

## キーボード

`keybind` は `<keys>=<action>` の形でアクションの割り当てを変えます。割り当てごとに繰り返します。キーを空けるには、アクションに `unbind` を使います。

```ini
keybind = cmd+shift+d=pane.split.down
keybind = cmd+k=palette.open
keybind = cmd+b=unbind
```

すべてのアクション ID は `kero actions` で確認できます。デフォルトは[キーボードショートカット](./shortcuts.md)を参照してください。
