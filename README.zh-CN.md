<div align="center">

# PortDeck

**一款纯粹被动发现、零流量拦截的本地服务、桌面应用、常用网址与局域网多机控制台。**

[English](README.md) | [简体中文](README.zh-CN.md)

[![CI](https://github.com/2315597297/portdeck/actions/workflows/ci.yml/badge.svg)](https://github.com/2315597297/portdeck/actions/workflows/ci.yml)
[![License: MIT](https://img.shields.io/badge/License-MIT-orange.svg)](LICENSE)
[![Go](https://img.shields.io/badge/Go-Pure%20Go%20(CGO__ENABLED%3D0)-00ADD8.svg)](go.mod)

</div>

---

## 界面截图

![PortDeck 黑曜石深色总览](docs/screenshots/overview-dark-en.png)

| Tactile Ceramic Light（陶瓷浅色） | 同应用多端口堆叠列表 |
| :---: | :---: |
| ![PortDeck 陶瓷浅色模式](docs/screenshots/overview-light-en.png) | ![PortDeck 多端口明细列表](docs/screenshots/inspector-roster-en.png) |

| 独占进程树内存与 Git Worktree | 10 秒免 SSH 局域网多机集群 |
| :---: | :---: |
| ![PortDeck 详情抽屉](docs/screenshots/inspector-en.png) | ![PortDeck 多机集群配对](docs/screenshots/cluster-en.png) |

---

## 为什么这样设计？

当你同时在电脑上跑好几个本地前端、后端服务、Git Worktree、数据库、本地模型以及局域网里的第二台机器（比如家里的 Mac mini 或 Linux 主机）时，`localhost` 很快就会变成一团乱麻：记不清 `:5173` 到底对应哪个项目、不知道哪个后台服务悄悄吃掉了好几个 GB 内存、每次都要满终端翻地址。

很多类似工具会选择“接管进程启动”或者在前面架一层 `*.localhost` 反向代理，但 PortDeck 刻意选择了**完全相反**的路线：

1. **纯被动信息收集 + 纯直连跳转（零拦截、绝不接管进程）**
   让端口工具充当进程管家或反向代理，往往会破坏开发服务器的 WebSocket 热更新（HMR）、吞掉报错日志、引入单点故障，还逼着你改变原有的终端启动习惯。
   PortDeck 彻底远离你的业务数据链路：你照常在任何终端里启动或停止服务，PortDeck 只在后台每 2.5 秒读取一次操作系统 TCP 监听表，卡片链接全部直连真实目标地址（`http://127.0.0.1:5173`、显式绑定的局域网 IP，或外部 `https://` 网址）。就算直接关掉 PortDeck，也不会影响任何正在跑的服务。

2. **独占进程树内存 + 多端口公平分摊**
   如果只看监听端口那个 PID 的内存，被 `npm` / `vite` / `uvicorn` 包装启动的子进程内存全都会漏掉；但如果无边界递归统计所有子进程，IDE 或多站点启动器又会把子服务的内存重复算进来，而且同一个进程监听 10 个端口会被算 10 遍。
   PortDeck 在遍历进程树时会**在独立监听端口的子进程边界自动停止**，并在同一进程复用多个端口时按端口比例均摊显示——保证单卡、分组与整机总内存严格对齐，绝不虚标。

3. **单入口极省 Token 的 MCP 工具（约 450 Tokens）**
   如果向 AI 暴露一二十个零散工具，每轮对话都会白白消耗大量上下文 Token，还容易选错工具。PortDeck 把全部能力收敛为一个紧凑的 `portdeck` 工具（`status`、`scan`、`group`、`organize`、`bookmark`、`set_cover`），并通过单元测试严格校验 JSON Schema，避免主流大模型客户端因 Schema 关键字不兼容而报错。

4. **纯 Go 零 CGO 单文件 + 原生系统 API + Windows 友好构建**
   Windows 下直接调用内核 `GetExtendedTcpTable` 读取端口表（耗时 `< 1ms`，无需管理员弹窗，不反复拉起 `netstat`），纯 Go 解析 PE `.exe` 原生应用图标；局域网配对坚持使用系统自带 `curl.exe` 与 `netsh.exe`，拒绝 `powershell -ExecutionPolicy Bypass` 或 `irm | iex` 等极易触发杀毒软件误报的脚本套路。

---

## 核心特色

- **免提权实时端口发现** — Windows 原生内核 TCP 表读取（`iphlpapi.dll`），Linux `ss`/`lsof` + `/proc`，macOS `lsof`/`ps`，每 2.5 秒增量刷新，确定性排序、卡片零跳动。
- **自动项目指纹与 Git Worktree 识别** — 自动沿 `端口 → PID → 工作目录 / 命令行` 追溯 `package.json`、`pyproject.toml`、`go.mod`、`Cargo.toml`、`docker-compose.yml`、`.git/HEAD`（完整支持 Git Worktree），并抓取网页真实 `<title>` 与 `<meta name="description">`。
- **同应用多端口智能堆叠 + 拖拽分组** — 自动将同一桌面软件或同一项目的多个监听端口聚合为一张卡片（点开后在抽屉里以完整竖排列表展开），同时支持自定义**顶层分组（Deck Group）**、拖拽排序与拖拽编组。
- **原生应用图标提取与品牌主色采样** — 自动从 Windows `.exe`、项目目录或 HTTP Favicon 提取高清真实图标，并采样品牌主色渲染卡片头图，也支持上传或引用自定义封面图。
- **网页直达 + 桌面应用一键唤起** — Web 服务直接浏览器打开；原生桌面客户端（即使最小化到托盘）可直接一键切到前台窗口；同时支持像导航页一样收藏任意外部网页地址。
- **10 秒免 SSH 局域网多机集群** — 在顶部点击**集群**生成一次性 6 位配对码，在另一台 Windows / macOS / Linux 电脑浏览器打开 `/join/<配对码>`，复制一条命令即可通过局域网拉取节点程序上线；内置 Windows 防火墙入站拦截检测与一键 UAC 放行。
- **前后端彻底解耦、可热替换 UI 与 YAML 语言包** — 内置**黑曜石深色**与**陶瓷浅色**双主题以及中英文界面，把自定义单文件 `index.html` 放入 `~/.portdeck/ui/` 或翻译 YAML 放入 `~/.portdeck/locales/` 即可免编译热加载。

---

## MCP 工具使用指引（不会代码、只会用 AI 也能轻松上手）

> **完全不需要懂代码或敲命令。** 你可以把 **MCP（Model Context Protocol）** 理解成「AI 助手和本地软件之间的通用 USB 接口」——插上之后，你只需要像平时聊天一样告诉 AI，它就能帮你查看端口、整理分组、改卡片名字、写备注、收藏常用网站和换封面。

### 接上 MCP 后，AI 能帮你做什么？

PortDeck 内置了标准 MCP 接口，只暴露一个轻量工具 `portdeck`（约 450 Tokens）。你可以直接让 AI 帮你完成：

- 查一查当前本机和局域网电脑上都跑了哪些服务、谁最占内存
- 立即重新扫描一遍端口
- 新建项目分组，并把指定端口的卡片归类进去
- 批量给卡片起清晰易懂的名字、补充用途备注、隐藏不关心的后台端口
- 把常用的在线网站或本地后台地址收藏到面板里
- 用本地图片或网络图片给卡片/分组换封面

PortDeck 的 MCP 说明还会引导 AI **自动对齐你当前的对话语言**：用中文聊天时，它会自动写出自然顺手的中文标题、分组名和备注，而不会留一堆冷冰冰的英文代码名让你事后手动改。

### 直接复制就能用的对话示例

| 你想做的事情 | 直接这样跟 AI 说 |
| --- | --- |
| 看看现在谁最吃内存 | *「帮我查一下 PortDeck 里现在有哪些本地服务在跑，哪些内存占用最高？」* |
| 建个分组把项目归类 | *「在 PortDeck 里建一个『前端开发』分组，把 5173 和 3000 端口归进去并起好名字。」* |
| 收藏常用后台网址 | *「把 `https://dash.cloudflare.com` 收藏到 PortDeck 的『运维工具』分组，备注写『域名与 DNS 管理』。」* |
| 给某个端口加备注 | *「把 PortDeck 里的 8080 端口改名叫『支付回调测试』，备注加上『本地联调接口』。」* |
| 给项目换张封面图 | *「帮我把 `D:/covers/demo.png` 设为 PortDeck 里『管理后台』卡片的封面。」* |

### 插件支持说明

> **目前官方插件集成仅支持反重力（Antigravity），后续会再考虑适配其他编辑器与 AI 客户端。**
>
> 如果你使用的是其他支持标准 MCP 协议的客户端，依然可以通过下方标准 MCP 配置手动接入。

#### 方式一：反重力（Antigravity）官方插件安装

仓库内置了可直接安装的反重力插件包：[`plugins/antigravity/`](plugins/antigravity/README.md)。

**零代码最简装法（推荐给不熟悉命令行的用户）：**
- 发布版本打 Tag 后可直接到 **GitHub Releases** 下载对应系统的预编译程序；**或者**直接下载/解压本仓库文件夹，用 **反重力（Antigravity）** 打开这个目录，然后直接对 AI 说：
  > *「帮我编译当前系统的 PortDeck 可执行文件，把 `plugins/antigravity` 插件安装到我的反重力插件目录，并把它的 `mcp_config.json` 指向刚编译好的程序路径。」*
- 重载反重力后，直接聊天即可使用。

**手动安装步骤：**
1. **准备 `portdeck` 程序** — 从 GitHub Releases 下载预编译程序，或按下方[从源码构建](#方式二从源码构建)步骤编译出 `portdeck.exe`（macOS / Linux 为 `portdeck`），放到系统 `PATH` 目录（例如 `$GOPATH/bin` 或 `/usr/local/bin`）；如果不放 `PATH`，直接把 `plugins/antigravity/mcp_config.json` 里的 `"command"` 改成可执行文件的完整路径即可。
2. **复制插件文件夹** — 将仓库中的 `plugins/antigravity/` 整个文件夹复制为反重力插件目录 `portdeck`：
   - **Windows：** `%USERPROFILE%\.gemini\config\plugins\portdeck`
   - **macOS / Linux：** `~/.gemini/config/plugins/portdeck`
3. **重载反重力，直接聊天使用** — AI 调用时 `portdeck mcp-stdio` 会按需自动在后台启动本地 PortDeck 控制台，无需提前手动开启。你也可以随时打开控制台，点击顶部的 **MCP → 立即测试 MCP** 一键确认接口已就绪。

#### 方式二：其他标准 MCP 客户端（手动 JSON 配置）

- **STDIO 桥接模式（推荐，按需自动启动本机 Hub）：**

```json
{
  "mcpServers": {
    "portdeck": {
      "command": "portdeck",
      "args": ["mcp-stdio"]
    }
  }
}
```

- **Streamable HTTP 模式（适合 PortDeck 已常驻运行时）：**

```json
{
  "mcpServers": {
    "portdeck": {
      "url": "http://127.0.0.1:19800/mcp"
    }
  }
}
```

#### MCP 动作一览（供进阶参考）

| Action | 作用 | 主要参数 |
| --- | --- | --- |
| `status` | 查看在线节点、分组、活跃服务、内存与直连地址 | — |
| `scan` | 立即触发一次端口扫描 | — |
| `group` | 创建顶层分组（可选同时把多张卡片归入该分组） | `group`, `color?`, `items?` |
| `organize` | 批量重命名、归组、多端口堆叠、写备注、隐藏或改封面 | `items: [{ target, name?, collection?, group?, note?, cover_url?, hidden? }]` |
| `bookmark` | 收藏任意外部网址或本地端口快捷入口 | `name`, `url` 或 `port`, `group?`, `default_path?`, `note?`, `cover?` |
| `set_cover` | 从本地图片路径或图片 URL 导入并设置卡片/分组封面 | `name` 或 `group`, `cover` |

---

## 环境依赖

### 运行已编译成品（零外部运行时依赖）

编译后的 `portdeck` 是**单一独立可执行文件**（`CGO_ENABLED=0`），前端界面已直接内嵌在二进制内部，运行时无需安装 Node.js、数据库或任何运行时库：

| 平台 | 系统要求 |
| --- | --- |
| **Windows 10 / 11** | 无额外依赖（直接调用系统 Win32 API；局域网配对与防火墙检测使用系统自带 `curl.exe` / `netsh.exe`） |
| **macOS** | 系统自带 `lsof`、`ps`、`sysctl`、`open` |
| **Linux** | 系统常规工具 `ss`（`iproute2`）或 `lsof`，以及 `ps` 与 `/proc` |

### 从源码编译依赖

| 依赖 | 版本要求 | 说明 |
| --- | --- | --- |
| **Go** | `1.26+`（与 `go.mod` 一致） | 编译纯 Go 后端与单文件 CLI |
| **Node.js & npm** | Node `20+` / npm `10+` | 构建 React 19 + Tailwind CSS v4 + Motion 前端至 `internal/server/uidist` |

Go 第三方依赖极简，仅包含两项：
- `github.com/gorilla/websocket` — 局域网 Hub 与 Agent 之间的 WebSocket 通信
- `golang.org/x/sys` — Windows 原生内核/注册表/进程信息查询

---

## 安装与快速开始

### 方式一：下载预编译程序（最快，无需安装 Go / Node.js）

每当仓库发布 `v*` 版本标签时，GitHub Actions 会自动在 **GitHub Releases** 生成五大平台的单文件二进制（`portdeck-windows-amd64.exe`、`portdeck-darwin-arm64`、`portdeck-darwin-amd64`、`portdeck-linux-amd64`、`portdeck-linux-arm64`）与 `checksums.txt` 校验文件。下载对应系统文件即可直接运行。

### 方式二：从源码构建

```bash
# 1. 克隆仓库
git clone https://github.com/2315597297/portdeck.git
cd portdeck

# 2. 构建前端并输出到 Go 内嵌资源目录
cd ui
npm install
npm run build:embed
cd ..

# 3. 编译单文件二进制（零 CGO）
# Windows（未签名二进制请勿添加 -ldflags="-s -w"，以免触发部分杀软误报）
CGO_ENABLED=0 go build -trimpath -o portdeck.exe ./cmd/portdeck

# macOS / Linux（也可以直接运行 make build）
CGO_ENABLED=0 go build -trimpath -o portdeck ./cmd/portdeck
```

### 启动控制台

```bash
# 默认在 19800 端口启动（支持本机与局域网集群接入）
./portdeck

# 如不需要局域网多机配对（或处于公共 Wi-Fi 环境），建议仅绑定本机回环地址：
./portdeck serve --host 127.0.0.1 --port 19800
```

浏览器打开 **`http://localhost:19800`** 即可使用。所有运行数据（`state.json`、提取的图标、封面、自定义 UI、扩展语言包）统一存放在 `~/.portdeck/` 目录下。

### 命令行速查

```text
portdeck [serve] [--port 19800] [--host 0.0.0.0]         启动主控端面板与被动扫描器
portdeck agent --hub <url> [--token <code>] [--name ...] 将本机作为节点接入局域网主控端
portdeck ls [--all]                                      列出当前活跃服务与进程树内存
portdeck bookmark --name <n> (--url <u> | --port <p>)    收藏外部网址或本地端口卡片
portdeck stop <name-or-id>                               结束指定的本机发现服务进程树
portdeck mcp-stdio                                       以 stdio 模式桥接 MCP 客户端至 Hub /mcp
portdeck version                                         查看当前版本号
```

### 局域网接入第二台电脑（多机集群）

1. 打开主控端（`http://localhost:19800`），点击顶部**集群**按钮。
2. *（Windows 主控端）* 如果检测到 Windows 防火墙拦截了 19800 入站端口，直接点击弹窗内的**一键放行端口**完成授权。
3. *（跨平台分发可选）* 若目标电脑的系统/架构与主控端不同，提前交叉编译对应平台二进制放到 `~/.portdeck/bin/` 即可供局域网一键拉取：
   ```bash
   CGO_ENABLED=0 GOOS=darwin  GOARCH=arm64 go build -trimpath -o ~/.portdeck/bin/portdeck-darwin-arm64 ./cmd/portdeck
   CGO_ENABLED=0 GOOS=linux   GOARCH=amd64 go build -trimpath -o ~/.portdeck/bin/portdeck-linux-amd64  ./cmd/portdeck
   CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath -o ~/.portdeck/bin/portdeck-windows-amd64.exe ./cmd/portdeck
   ```
4. 在另一台电脑浏览器打开生成的 `http://<主控机局域网IP>:19800/join/<配对码>`，复制对应命令运行（Windows 也可直接下载 `.cmd` 脚本双击运行）。

---

## 自定义 UI 与多语言扩展（免编译热加载）

- **热切换自定义前端**：将独立单文件 `index.html`（可选附带 `theme.json`）放入 `~/.portdeck/ui/<主题名>/`，引入 `/sdk/portdeck-sdk.js` 即可在右上角调色盘菜单一键切换。详见 [`docs/CUSTOM_UI_GUIDE.md`](docs/CUSTOM_UI_GUIDE.md) 与 [`ui-contract.json`](ui-contract.json)。
- **零编译新增语言**：复制 [`ui/src/locales/en.yaml`](ui/src/locales/en.yaml) 或 [`ui/src/locales/zh-CN.yaml`](ui/src/locales/zh-CN.yaml)，翻译后放入 `~/.portdeck/locales/ja.yaml`（或任意语言代码），PortDeck 启动或刷新后会自动识别并出现在顶部语言切换菜单中。

---

## 目录结构导览

```text
portdeck/
├── cmd/portdeck/               # 命令行入口、Hub/Agent 启动器与 mcp-stdio 自动拉起桥接
├── internal/
│   ├── model/                  # 核心领域模型（Service、Node、DeckGroup、Snapshot、OrganizeAction）
│   ├── scanner/                # 原生 TCP 端口扫描、独占进程树内存、项目指纹识别、同应用分组与命名规则
│   ├── icons/                  # 纯 Go Windows PE .rsrc 图标提取、ICO/DIB 解码与品牌主色采样
│   ├── store/                  # ~/.portdeck/state.json 原子持久化、外挂 UI 与语言包扫描
│   ├── server/                 # Hub 控制面（server.go、snapshot.go、handlers.go、organize.go、sse.go、unify.go）
│   ├── cluster/                # 局域网 WebSocket 集群、/join 引导页、二进制分发与 Windows 防火墙检测
│   └── mcp/                    # 单入口低 Token JSON-RPC 2.0 MCP 服务与严格 Schema 校验单测
├── ui/                         # React 19 + TypeScript + Tailwind CSS v4 + Motion 前端工程（编入 Go 二进制）
│   ├── public/sdk/             # 面向自定义外挂 UI 的零依赖前端 SDK
│   └── src/
│       ├── components/         # DeckBoard (deck/)、ServiceCard (card/)、InspectorDrawer (inspector/)、Header 与弹窗
│       └── locales/            # 内置 YAML 语言包（en.yaml、zh-CN.yaml）
├── plugins/antigravity/        # 反重力（Antigravity）官方插件包（含 MCP 配置、规则与 SKILL.md）
├── docs/                       # 自定义 UI 指南与截图展示目录
├── Makefile                    # 常用构建、测试、格式化与跨平台编译命令
├── CHANGELOG.md                # 版本更新日志
└── ui-contract.json            # 机器可读的 REST / SSE / Snapshot 契约文件
```

---

## 数据存储与彻底卸载

PortDeck 的所有本地数据都集中存放在单一目录（macOS / Linux 为 `~/.portdeck/`，Windows 为 `%USERPROFILE%\.portdeck\`），不会向系统注册表或散落目录写入垃圾文件：

| 路径 | 存储内容 |
| --- | --- |
| `~/.portdeck/state.json` | 收藏的网址、自定义分组、卡片重命名与备注、拖拽排序、已配对局域网节点 |
| `~/.portdeck/icons/` | 从可执行文件、项目目录与网页 Favicon 提取缓存的图标 |
| `~/.portdeck/covers/` | 上传或导入的自定义卡片封面图 |
| `~/.portdeck/ui/` | 可选的自定义热替换前端主题 |
| `~/.portdeck/locales/` | 可选的自定义 YAML 多语言包 |
| `~/.portdeck/bin/` | 可选的跨平台预编译节点二进制（用于局域网分发） |

如需**重置**或**彻底卸载**：
1. 结束正在运行的 `portdeck` 进程。
2. 删除 `portdeck` / `portdeck.exe` 可执行文件（如安装了反重力插件，同时删除 `~/.gemini/config/plugins/portdeck`）。
3. 如希望清空所有书签、分组与缓存资源，直接删除 `~/.portdeck/` 目录即可。

---

## 常见问题与排障（FAQ）

- **19800 端口被占用了怎么办？**
  使用 `portdeck serve --port 19900` 即可改用其他端口；如果配合 `mcp-stdio` 或其他子命令使用，请同时传入 `--hub http://127.0.0.1:19900` 或设置环境变量 `PORTDECK_HUB=http://127.0.0.1:19900`。
- **运行 PortDeck 需要管理员权限或 `sudo` 吗？**
  不需要。端口发现、内存统计、图标提取和直连跳转均在普通用户权限下完成。仅当你需要在 Windows 上开启局域网集群配对、且主动点击弹窗里的**一键放行端口**时，才会通过系统 UAC 申请添加入站防火墙规则。
- **Windows 首次运行提示 SmartScreen「已保护你的电脑」？**
  未购买商业代码签名证书的开源可执行文件在 Windows 上首次运行可能会触发 SmartScreen 提示。你可以核对 `checksums.txt` 中的 SHA-256 校验值（或自行从源码编译），点击**更多信息 → 仍要运行**即可。
- **局域网里另一台电脑打不开 `/join/<配对码>`？**
  请确认主控端未使用 `--host 127.0.0.1` 启动（默认监听 `0.0.0.0`），两台设备在同一局域网段，且主控机防火墙允许入站访问 PortDeck 端口（Windows 可直接在顶部**集群**弹窗中一键放行）。

---

## 安全提示

PortDeck 面向个人开发机与可信局域网环境。在公共网络或不受信任的网络下使用时，请通过 `--host 127.0.0.1` 启动，仅监听本机回环地址。更多 CORS 策略、本机权限限制及漏洞反馈方式请见 [`SECURITY.md`](SECURITY.md)。

## 参与贡献与开源协议

欢迎提交 Issue 与 Pull Request，贡献前请先阅读 [`CONTRIBUTING.md`](CONTRIBUTING.md)。

本项目基于 [MIT License](LICENSE) 开源。
