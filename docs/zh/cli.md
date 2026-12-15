---
title: 命令行
description: 用 kero 命令行，从 shell 或脚本中操控 Kero 的会话和窗格。
---

# 命令行

`kero` 命令可以在任何 shell 中操控会话：你自己的、脚本的，或者智能体的。通过 **Kero › 安装命令行工具…** 安装它。

## 目标

大多数命令都接受一个**目标**：一个会话或一个窗格。目标可以是：

- 一个 id，或它任意一个唯一的前缀
- 会话的名称
- 一个会话，此时指它当前聚焦的窗格

在 Kero 中，`$KERO_SESSION` 和 `$KERO_PANE` 指向命令所在的会话和窗格，也是默认的目标。

## 会话和窗格

```sh
kero ls                          # 列出所有会话及其窗格
kero new -n api -d ~/code/api    # 新建会话，并打印它的 id
kero new -- npm run dev          # 新建一个运行某条命令的会话
kero split --down -- npm test    # 在当前窗格旁新建一个窗格
kero split --url localhost:3000  # 新建一个显示网页的浏览器窗格
kero rename api backend          # 重命名会话
kero focus backend               # 在 app 中显示它
kero close backend               # 结束会话（如果给的是窗格，则关闭该窗格）
kero close fix-login --remove-worktree   # 同时删除它专属的工作树
kero restart <pane>              # 重新启动已退出窗格的 shell
```

`kero new` 的选项：

| 参数                        | 含义                                            |
| --------------------------- | ----------------------------------------------- |
| `-p`, `--project <name\|id>` | 放入哪个项目（默认按目录决定）                  |
| `-n`, `--name <name>`       | 为会话命名                                      |
| `-d`, `--dir <dir>`         | 在该目录启动（默认为当前目录）                  |
| `-f`, `--focus`             | 在 app 中显示它                                 |
| `-w`, `--wait`              | 等待它的命令结束，并以该命令的退出码退出        |
| `-t`, `--timeout <dur>`     | 配合 `--wait` 使用的等待时长上限（默认：不限） |
| `-u`, `--url <url>`         | 打开显示该网页的浏览器，而不是 shell            |
| `--worktree <branch>`       | 在专属的 git 工作树中、以新分支启动（[详情](./changes.md#sessions-in-their-own-worktree)） |
| `--base <ref>`              | 工作树分支的起点（默认：默认分支）              |
| `--json`                    | 以 JSON 输出该会话                              |

## 输入与读取

```sh
kero send api "npm run migrate" --enter   # 输入文本，然后按回车
kero send api -e 'y\n'                    # 解析 \n \r \t \e \xHH 转义
kero key api ctrl+c                       # 按键
kero read api -n 40                       # 屏幕上最后 40 行
kero read api -a                          # 屏幕内容连同回滚缓冲
```

`kero key` 支持 `enter`、`tab`、`escape`、`up`、`down`、`left`、`right`、`backspace`，以及 `ctrl+c`、`ctrl+d` 这类带修饰键的组合。

## 等待

```sh
kero wait api                             # 等到它不再工作
kero wait api --for waiting,error --timeout 10m
kero prompt review "summarize the diff"   # 发送并回车，等待，然后打印屏幕
```

`kero wait` 返回时会打印窗格的状态。`kero prompt` 发送文本并回车，等到窗格不再工作，再打印它的屏幕。这是向另一个智能体提问最快的方式。

### 等待命令结束

像 `make test` 这样的命令不会显示为*工作中*，所以要等它跑完，就用 `--wait` 启动它。`kero` 随后会以该命令自身的退出码退出：

```sh
if kero split --down --wait -- make test; then
  echo "tests passed"
fi
```

对于一个已经在运行启动时所带命令的窗格，`kero wait --exit` 起同样的作用：

```sh
pane=$(kero split --down -- go test ./...)
# … 做些别的事 …
kero wait "$pane" --exit --timeout 10m
echo "go test exited with $?"
```

命令结束后，窗格连同输出会保留下来，你可以用 `kero read` 读取。如果 shell 是 `cmd`，则无法等待命令结束，因为它判断不出命令何时结束。

## 监听事件

`kero events` 会在会话和窗格发生变化时立即打印出来，每个事件一行，直到你停止它。脚本可以借此同时跟踪所有智能体，而不必轮询 `kero status`。

```sh
kero events                               # 所有会话
kero events api                           # 一个会话，或一个窗格
kero events -p kero                       # 一个项目的会话
kero events --for waiting,error           # 只看进入这些状态的窗格
kero events --json | jq -r .name          # 每行一个 JSON 对象
kero events --for waiting --once          # 第一个事件之后就退出
```

```
12:04:31  api x78n9ss  working → waiting  Allow Bash: rm -rf dist?
12:04:40  api  renamed api → backend
```

| 事件 | 何时 | 字段 |
| --- | --- | --- |
| `pane.status` | 窗格的状态改变 | `pane`、`from`、`to`、`message`、`kind`、`agent`；变为 exited 时还有 `exitCode` |
| `command.exited` | 窗格启动时所带的命令结束，shell 继续运行 | `pane`、`exitCode` |
| `pane.created`、`pane.closed` | 窗格启动或关闭 | `pane` |
| `session.created`、`session.closed` | 会话启动或关闭 | |
| `session.renamed` | 会话改名 | `from`、`to` |
| `session.moved` | 会话移到另一个项目 | `from`、`to`（项目的 ID） |
| `notice` | 会话中的程序发出桌面通知 | `pane`、`title`、`body` |

加上 `--json` 时，每个事件还带有 `event`、`time`（unix 毫秒）、`session`、`project` 和 `name`（会话在侧边栏中显示的名字）。

`kero events` 只报告从现在开始的变化；已有的内容请用 `kero ls --json` 查看。指定目标时，目标关闭后它就会停止。`--once` 在第一个匹配的事件之后退出；如果目标先关闭或超过 `--timeout`，则以 `1` 退出。kerod 在状态稳定后才发送它，所以只持续一瞬间的状态（比如短暂的工作中）可能不会出现。

<a id="browsing"></a>
## 浏览网页

`kero browser` 操控浏览器窗格中的网页，就像 `kero send` 和 `kero read` 操控终端一样：点击、输入、读取页面、截图。它的目标是一个浏览器窗格，或者一个会话（指其中的浏览器）。不指定目标时，它操控所在会话的浏览器。

```sh
kero split --url localhost:3000            # 打开网页，并打印窗格的 id
kero browser open localhost:3000/todos     # 前往某个网页，并等待加载完成
kero browser snapshot                      # 页面显示的内容，每个元素带一个 ref
kero browser type --ref e3 "Buy milk" --enter
kero browser click --ref e5
kero browser wait '.todo-list li'          # 等到某个元素出现
kero browser wait --text "1 item left"     # 等到某段文本出现
kero browser text                          # 页面的文本
kero browser text h1                       # 某个元素的文本
kero browser click 'button[type=submit]'
kero browser screenshot -o page.png
kero browser eval 'document.title'
```

| 命令                            | 作用 |
| ------------------------------- | ---- |
| `open <url>`                    | 前往某个网页，并等待加载完成 |
| `back`, `forward`, `reload`     | 后退、前进或重新加载页面，并等待完成 |
| `text [selector]`               | 打印页面的可见文本，或第一个匹配元素的文本 |
| `html [selector]`               | 打印页面的 HTML，或该元素的 HTML |
| `snapshot [selector]`           | 把页面显示的内容打印为角色和名称的树（`button "Add"`、`textbox "Email"`），每个元素带一个 ref；指定选择器时只打印该元素的部分 |
| `click <selector>`              | 像鼠标一样点击该元素 |
| `type <selector> <text…>`       | 向输入框输入文本，替换原有内容；`--enter` 会在之后按回车，从而提交所在表单 |
| `wait [selector] [--text text]` | 等到元素或文本出现；两者都不给时，等到页面加载完成 |
| `eval <js…>`                    | 在页面中运行 JavaScript 并打印结果：字符串原样输出，其他值输出为 JSON |
| `screenshot [-o file.png]`      | 保存页面截图，并打印保存位置；`-o -` 会写到标准输出 |
| `cookies save [file]`           | 把浏览器的 Cookie 保存到文件，未指定文件则打印；`--domain` 只保存某个站点的 |
| `cookies load <file>`           | 从文件加载 Cookie；`--domain` 只加载某个站点的 |

选择器是 CSS 选择器，在 shell 中记得加引号。凡是命令接受选择器的地方，都可以用 `--ref` 传入 `snapshot` 给出的 ref（`kero browser click --ref e5`）。元素在页面跳转前一直保留它的 ref；元素已消失的 ref 会直接失败，而不是去猜另一个元素。需要元素的命令会等它出现，`--timeout`（默认 `10s`）设定这些命令以及页面加载最多等多久。`type` 和 `eval` 接受 `-`，表示从标准输入读取文本。

点击和输入发送的是真实鼠标和键盘会产生的事件，所以 React 等框架构建的页面也能收到。每个命令对任何浏览器窗格都有效，无论是否显示：对未显示在屏幕上的窗格截图，也不会夺走你手头工作的焦点。

浏览器窗格共享 Cookie，并在 Kero 重启后保留。`cookies` 以 Playwright 的 storage state（JSON）保存；文件名以 `.txt` 结尾时，保存为 curl 和浏览器扩展通用的 Netscape `cookies.txt`。`load` 两者都能读。Cookie 意味着登录态：只把这个文件交给信得过你登录态的对象。Cookie 只留在这台机器上，主机上的程序无法保存或读取。

和 `kero do` 一样，`kero browser` 需要开启 **设置 › 智能体** 中的 **远程控制**，并且 app 处于打开状态。

## 过去的对话

```sh
kero history                     # 窗格中运行过的智能体对话，最近运行的在前
kero history -p kero -n 50       # 某个项目的对话，最多 50 个
kero history login --json        # 与 “login” 匹配的对话，输出 JSON
kero resume 13b9                 # 恢复一个对话：用 ID、ID 的前缀或名字
kero resume fix-login -f         # 恢复并在 app 中显示
```

`kero resume` 会在对话的目录和项目中启动一个恢复该对话的会话，并打印会话的 ID。如果某个窗格仍在运行这个对话，则返回那个会话。参见 [过去的对话](./sessions.md#past-conversations)。

## 状态

```sh
kero status api --json                    # 状态、程序、目录
kero report working "Running migrations"  # 报告自己的状态
kero notify "Need your input"             # 将此窗格标记为需要你处理
```

各状态的含义见 [状态与通知](./status.md)。

## 改动

```sh
kero diff                                 # 窗格中未提交的改动，格式同 git diff
kero diff --turn                          # 它的智能体在上一轮中改了什么
kero diff review --branch                 # 自默认分支以来的改动
```

见 [改动](./changes.md)。

## 配置与设置

```sh
kero config path                 # 配置文件所在位置
kero config show                 # 每个配置项及其值
kero config show --defaults      # 每个配置项的默认值
kero config edit                 # 在 $VISUAL 或 $EDITOR 中打开它
kero config check                # 报告未知的配置项、无效的值和agents.toml 的问题
kero projects                    # 按边栏的顺序列出项目
kero projects move <project> top # 移动：top、bottom、up、down 或位置（1 为顶部）
kero skill setup                 # 教编程智能体使用 kero
kero daemon status|stop|restart  # 管理 kerod
kero daemon install-service      # 让 kerod 随系统启动（systemd、launchd、任务计划程序）
kero daemon serve                # 在前台运行 kerod，供服务管理器使用
kero clients                     # 查看谁连接着 kerod
kero default-terminal status|set|restore  # 打开脚本时使用的应用
                                # （macOS）：查看、将 Kero 设为默认，
                                # 或改回 Terminal.app
```

## 其他机器

在命令前加 `-H <host>`，或设置 `$KERO_HOST`，可以让操作会话的命令指向另一台机器上的 kerod：可以是你添加过的主机，也可以是 `me@devbox`、`wsl://Ubuntu` 这样的地址。见 [远程主机](./remote.md)。

```sh
kero hosts                       # 你添加过的主机
kero hosts add devbox me@devbox  # 添加一台，app 中也会显示
kero hosts check devbox          # 尝试连接，并报告结果
kero hosts install devbox        # 通过 SSH 在那里安装 Kero
kero ls --all                    # 本机和每台主机上的会话
kero -H devbox ls
kero -H devbox new -n review -- claude
kero -H devbox daemon update     # 将那里的 Kero 更新到本机的版本
```

在窗格中，`kero` 总是与窗格所在机器的 kerod 通信，无论 app 在哪里。

`kero ls --all` 同时询问每台主机，把各自的会话列在 `-H` 所用的名称下（本机为 `local`）。连不上的主机会在会话的位置说明原因。加上 `--json` 时，输出 `{host, addr, error, sessions}` 的列表。

## 执行 app 操作

`kero do` 执行远程控制所允许的 app 操作——菜单里的操作大部分都可以，查找、关闭、打开位置这类仅限 app 内部的操作不在其中。`kero actions` 可列出它们。它需要 **远程控制**，该选项在 **设置 › 智能体** 中默认开启。

```sh
kero actions                     # 列出所有操作
kero do pane.split.right
kero do pane.browser url=localhost:3000
kero do sidebar.toggle
```

## 退出码

| 退出码 | 含义                           |
| ------ | ------------------------------ |
| `0`    | 成功                           |
| `1`    | 失败                           |
| `2`    | 用法错误                       |
| `3`    | 目标不存在，或有歧义           |
| `4`    | 无法连接 kerod                 |

等待程序的命令，即 `kero wait --exit` 和 `--wait`，改为以该程序的退出码退出；当窗格的 shell 以错误退出时，`kero wait` 也是如此。等待超时则以 `1` 退出。

给 `ls`、`status`、`projects`、`new`、`split`、`wait`、`events`、`history`、`resume`、`hosts` 和 `clients` 加上 `--json`，可得到便于程序处理的输出。
