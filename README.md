# Scratchpad

极简、原生 GPU 渲染的悬浮 Markdown 草稿纸，自带本地 Git 自动版本控制、CLI 与 stdio MCP Server。

基于纯 Go 桌面框架 [MyGo](https://github.com/egoist/mygo) 构建，无 Electron / 无 WebView，常驻空闲约 `0.0% CPU`、`~35 MB` 内存。

## 特性

* **Raycast Notes 风格悬浮窗**：macOS 26 原生 Liquid Glass / Windows 11 Acrylic 毛玻璃、跨全屏置顶、全局快捷键呼出/隐藏。
* **所见即所得 Markdown 编辑**：支持 `# ` 标题、`- [ ] ` 珊瑚红复选框、列表、粗体/斜体/下划线/删除线、行内代码、代码块、引用、链接与本地图片插入。
* **斜杠命令 `/` 与浮动格式栏 `T`**：光标下方弹出分组快捷菜单，右下角 `T` 可展开浮动格式工具栏。
* **悬浮笔记列表（`⌘K` / `Ctrl+K`）**：实时搜索、新建、置顶、删除历史笔记，替代传统文件树。
* **本地 `.md` + 自动 Git 快照**：所有笔记明文存放在 `~/.scratchpad/`（可用 `SCRATCHPAD_DIR` 或 `--dir` 覆盖），编辑自动防抖落盘并自动提交本地 Git 历史。
* **人机协同（CLI + MCP）**：终端 CLI 与内置 MCP Server 通过跨进程文件锁安全读写同一份 `.md`，悬浮窗通过 `fsnotify` 毫秒级热更新。

## 安装与运行

### macOS

依赖：Go 1.24+（纯 Go，无需 Xcode / CGO）。

```bash
git clone https://github.com/aswrise/scratchpad.git
cd scratchpad
./scripts/install-app.sh
```

安装完成后：
* 桌面应用位于 `/Applications/Scratchpad.app`，可直接通过 **Spotlight (`⌘ + Space`) / Raycast** 搜索 `Scratchpad` 启动。
* CLI 软链位于 `~/.local/bin/scratchpad`。

### Windows

支持在 Windows 本机直接编译，或在 macOS / Linux 上直接交叉编译：

```bash
# 在 macOS / Linux 交叉编译 Windows 二进制（输出到 dist/）
./scripts/build-windows.sh
```

或在 Windows PowerShell 中直接编译：

```powershell
# 悬浮桌面端（无控制台黑框）
go build -ldflags="-s -w -H=windowsgui" -o Scratchpad.exe ./cmd/scratchpad

# 终端 CLI / MCP（保留标准输入输出）
go build -ldflags="-s -w" -o scratchpad-cli.exe ./cmd/scratchpad
```

将 `Scratchpad.exe` 放入常用目录或开机启动文件夹即可双击使用；将 `scratchpad-cli.exe` 所在目录加入 `PATH` 即可在终端或 MCP 客户端中调用。

## 快捷键

| 功能 | macOS | Windows / Linux |
| --- | --- | --- |
| 全局呼出 / 隐藏 | `⌥ + N` | `Alt + N` |
| 打开笔记列表 | `⌘ + K` / `⌘ + O` | `Ctrl + K` / `Ctrl + O` |
| 新建笔记 | `⌘ + N` | `Ctrl + N` |
| 勾选 / 划掉当前行待办 | `⌘ + ↵` | `Ctrl + Enter` |
| 切换置顶 | `⌘ + P` | `Ctrl + P` |
| 隐藏窗口 | `⌘ + W` | `Ctrl + W` |
| 还原正文 / H1 / H2 / H3 | `⌘ + 0 / 1 / 2 / 3` | `Ctrl + 0 / 1 / 2 / 3` |
| 斜杠命令菜单 | `/` | `/` |
| 标题行首退回正文 | `Backspace` | `Backspace` |

## CLI 用法

```bash
scratchpad notes                    # 列出所有笔记
scratchpad new work                 # 新建笔记
scratchpad read [note]              # 读取笔记（默认 inbox）
scratchpad append [-n note] <text>  # 追加内容
scratchpad tasks [-n note] [--json] # 列出待办任务
scratchpad add [-n note] <text>     # 新增待办
scratchpad done [-n note] <index>   # 划掉第 index 条待办
scratchpad undone [-n note] <index> # 取消划掉
scratchpad clear-done [-n note]     # 清理已完成待办
scratchpad history [n]              # 查看 Git 历史快照
```

## MCP 接入

内置零依赖 stdio MCP Server，命令为 `scratchpad mcp`（Windows 下使用 `scratchpad-cli.exe mcp`），暴露工具：

`list_notes`、`read_note`、`write_note`、`append_note`、`list_tasks`、`add_task`、`complete_task`、`uncomplete_task`。

MCP 配置示例：

```json
{
  "mcpServers": {
    "scratchpad": {
      "command": "scratchpad",
      "args": ["mcp"]
    }
  }
}
```

## 开发与测试

```bash
go test -race -count=1 ./...
GOOS=windows GOARCH=amd64 go build ./...
```
