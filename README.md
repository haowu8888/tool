# Toolbox 工具箱

Toolbox 是一个 Windows 桌面工具箱，可用全局快捷键或托盘菜单打开截图录屏、剪贴板历史、快捷启动、笔记待办和系统监控等工具。截图和剪贴板里的图片可直接送去编辑。

## 使用截图

以下是实际运行的 Toolbox 各功能页面，按侧栏顺序排列。剪贴板截图中的个人内容已遮挡。

### 看板

![Toolbox 看板：项目、标签、任务状态与卡片](docs/screenshots/board.png)

用项目和标签整理事项，通过看板或列表查看任务状态，并设置优先级、截止日期和子任务。

### 笔记待办

![Toolbox 笔记待办：待办列表、提醒与笔记入口](docs/screenshots/notes-todos.png)

记录待办、设置提醒和重复规则，也可切换到笔记编辑富文本内容。

### 快捷启动

![Toolbox 快捷启动：程序分类、搜索与启动入口](docs/screenshots/launcher.png)

按分类查看常用程序，输入名称或拼音首字母快速搜索，也可用 `Ctrl+Alt+Space` 调出启动面板。

### 断开物理屏

![Toolbox 断开物理屏：虚拟显示器、显示器状态与恢复设置](docs/screenshots/virtual-screen.png)

查看显示器状态和虚拟显示器设置，在兼容驱动下将远程桌面移到虚拟屏，并恢复物理显示器。

### 截图翻译

![Toolbox 截图翻译：截图、OCR、翻译与相关选项](docs/screenshots/screenshot-translation.png)

进行区域截图、标注、贴图、OCR 和截图翻译，也可配置长截图及翻译选项。

### 屏幕录制

![Toolbox 屏幕录制：录制范围、系统声音与麦克风选项](docs/screenshots/screen-recording.png)

选择录制范围和音频来源，录制选区或整屏，并管理录屏保存设置。

### 剪贴板

![Toolbox 剪贴板：内容分类、搜索、置顶与历史设置，个人内容已遮挡](docs/screenshots/clipboard.png)

搜索复制过的文字、图片和文件，通过分类筛选、置顶和快捷面板重新复制或粘贴。

### 图片编辑

![Toolbox 图片编辑：编辑图片、创造拼图与合并文档入口](docs/screenshots/image-editor.png)

导入图片进行裁剪、调色和标注，也可制作拼图，或将多张图片合并为 PDF、PPTX 和长图。

### Flow 流水线

![Toolbox Flow 流水线：流水线状态、近期运行与日志入口](docs/screenshots/flow.png)

连接自己的 Flow 服务后，在桌面查看和运行流水线，展开运行记录、日志和产物链接。连接步骤见 [Flow 使用说明](docs/flow.md)。

### 开发工具

![Toolbox 开发工具：JSON、时间戳、计算器、二维码与其他工具入口](docs/screenshots/developer-tools.png)

提供 JSON 格式化、时间戳转换、计算器、二维码、UUID、HTML 预览以及金价查询等工具。

### 服务监控

![Toolbox 服务监控：网站、端口、主机状态与异常记录](docs/screenshots/service-monitor.png)

定时检查网站、端口和主机，查看服务状态、掉线记录及 Tailscale 设备信息。

### 系统监控

![Toolbox 系统监控：CPU、内存、磁盘、进程与资源使用情况](docs/screenshots/system-monitor.png)

查看 CPU、内存、磁盘、进程和端口占用，并通过监控悬浮窗跟踪资源使用情况。

### 设置

![Toolbox 设置：主题、外观、快捷键与应用选项](docs/screenshots/settings.png)

调整主题、外观、快捷键和应用行为，也可配置 AI 接口、桌宠以及更新选项。

## 下载

在 [Windows 下载页](https://cloudreve.haowu.fun/s/qLux) 获取 x64 安装包 `toolbox-setup-*-amd64.exe`，或下载 `Toolbox-*-portable.zip`，解压后运行 `Toolbox.exe`。应用需要 WebView2 Runtime，可在「设置 → 关于」检查更新。

## 主要功能

| 工具 | 用途 |
| --- | --- |
| [截图与翻译](docs/shot.md) | 区域截图、标注、贴图、长截图、OCR 和截图翻译 |
| [屏幕录制](docs/record.md) | 录制选区或整屏，可选系统声音和麦克风 |
| [图片编辑](docs/imageedit.md) | 裁剪、调色、编辑文字标注、去背景和排版拼图，也可将多张图片合并为 PDF、PPTX 或长图 |
| [剪贴板历史](docs/clips.md) | 搜索文本和图片历史，打开快捷面板粘贴 |
| [快捷启动](docs/launcher.md) | 搜索并打开常用程序，支持拼音首字母搜索 |
| [笔记与待办](docs/notes.md)、[看板](docs/board.md) | 编辑富文本笔记，管理带提醒和重复规则的待办，用看板整理事项 |
| [系统监控](docs/monitor.md)、[服务监控](docs/services.md) | 查看系统资源和端口占用，跟踪服务状态 |
| [开发工具](docs/devtools.md) | 格式化 JSON、转换时间戳、生成或识别二维码、预览 HTML、查看金价和走势 |
| [Flow 流水线](docs/flow.md) | 连接 [Flow](https://github.com/haowu8888/flow) 后查看和运行流水线 |
| [虚拟显示器](docs/virtualscreen.md)、[桌宠](docs/widget.md) | 使用兼容驱动切换虚拟显示器，或用桌面悬浮球打开常用工具 |

AI 写作可在设置中连接 OpenAI 兼容接口。截图翻译可使用内置的在线翻译服务，也可以单独配置 AI 翻译接口。

## 常用快捷键

| 默认按键 | 操作 |
| --- | --- |
| `Ctrl+Alt+Space` | 调出快捷启动 |
| `Ctrl+Alt+N` | 快速记一条待办 |
| `Ctrl+Alt+A` | 截图 |
| `Ctrl+Alt+T` | 截图翻译 |
| `Ctrl+Alt+V` | 打开剪贴板历史 |
| `Ctrl+Alt+R` | 开始或停止录屏 |
| `Ctrl+Alt+M` | 显示或隐藏监控悬浮窗 |

可以在「设置」里更改或禁用快捷键。应用设置、笔记和其他本机数据默认保存在 `%APPDATA%\Toolbox`。

## 从源码运行

在 Windows 上准备 Go 1.27.3 或更高版本、Bun 和 WebView2 Runtime。生成 Windows 安装包还需要 NSIS。

```bash
git clone https://github.com/haowu8888/tool.git
cd tool
bun install
bun run dev
```

## 检查与构建

```bash
bun run typecheck
bun test ./.dev/test/calc.test.ts ./.dev/test/image.test.ts
bun run build -- -platform windows/amd64
```

Windows x64 构建产物在 `build/windows-amd64/`。部分 Windows 集成测试需要交互式桌面会话，运行条件见相应功能文档。

应用用 Go 和 MyGo 提供原生窗口与系统功能，界面使用 TypeScript 和 Vite 构建。应用入口和本地数据说明见 [应用文档](docs/app.md)，各模块的实现索引见 [开发笔记](CLAUDE.md)。
