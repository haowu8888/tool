# Toolbox 工具箱

Toolbox 是一个 Windows 桌面工具箱，可用全局快捷键或托盘菜单打开截图录屏、剪贴板历史、快捷启动、笔记待办和系统监控等工具。截图和剪贴板里的图片可直接送去编辑。

## 使用截图

### JSON 格式化与查看

![Toolbox 开发工具：JSON 输入、格式化结果与树形查看](docs/screenshots/json-tools.png)

从左侧打开「开发工具 → JSON」，输入内容后点「格式化」。右侧可以切换树形或文本结果，也能压缩、排序键和复制结果；同一页还提供时间戳、计算器、二维码等工具。

### 图片编辑入口

![Toolbox 图片编辑：导入图片、编辑、拼图和合并文档入口](docs/screenshots/image-editor.png)

打开「图片编辑」导入图片，或从截图、剪贴板历史将图片送入编辑器。可继续裁剪、调色和标注，也可通过拼图与合并功能整理多张图片。

### 在桌面查看 Flow 流水线

![Toolbox Flow 页面：流水线状态、运行记录与日志入口](docs/screenshots/flow.png)

在「Flow 流水线」连接自己的服务后，可直接查看和运行流水线、展开运行记录及日志。截图来自实际运行的 Toolbox；连接配置见 [Flow 使用说明](docs/flow.md)。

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
