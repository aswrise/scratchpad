# Vellum

极简、原生 GPU 渲染的悬浮 Markdown 草稿纸，自带本地 Git 自动版本控制、CLI 与 stdio MCP Server。

基于纯 Go 桌面框架 [MyGo](https://github.com/egoist/mygo) 构建，无 Electron / 无 WebView，常驻空闲 `0.0% CPU`、零子进程。

## 一键安装（无需安装 Go）

前往 [**GitHub Releases**](https://github.com/aswrise/scratchpad/releases/latest) 下载对应安装包：

* **macOS（Apple Silicon & Intel 通用）**：下载 `Vellum-*-macos-universal.dmg`，双击后将 **Vellum.app** 拖入 **Applications**，随后可用 `⌘ + Space` 搜索 **Vellum** 启动。
  > 未签名个人应用首次打开如遇 macOS 拦截，请右键 `Vellum.app` → **打开**，或在终端执行一次：`xattr -cr /Applications/Vellum.app`
* **Windows（64 位）**：下载 `Vellum-*-windows-amd64-setup.exe` 双击一键安装（自动配置桌面/开始菜单快捷方式、可选将 `vellum` 加入 `PATH`），或下载免安装绿色版 `*-portable.zip`。

## 特性

* **液态玻璃悬浮窗**：macOS 原生 Liquid Glass / Windows 11 Acrylic 毛玻璃、跨全屏置顶、菜单栏托盘常驻、`⌘W` 隐藏不退出。
* **所见即所得 Markdown 编辑**：支持 `# ` 标题、`⌘1/2/3` 再次按下切回正文、`- [ ] ` 珊瑚红复选框、圆点/有序列表（行内粘贴保留段落格式）、粗体/斜体/下划线/删除线、行内代码、代码块、引用、链接、`⌘V` 粘贴图片，以及无损保留文档空行。
* **Notion 风格划词浮动菜单**：选中文字自动弹出，支持切换块类型、10 色文本颜色与 10 色背景高亮（标准 `<span style="...">` 无损持久化到 `.md`）、清除格式、添加链接。
* **斜杠命令 `/` 与浮动格式栏 `T`**：输入 `/` 弹出分组快捷命令，右下角 `T` 展开浮动工具栏与全局字号调节（`⌘=` / `⌘-` / `⌘⇧0`）。
* **悬浮笔记列表（`⌘K`）**：实时搜索、新建、置顶、点击标题失焦即改名、二次确认删除（删除前自动 Git 备份，随时 `restore` 恢复）。
* **本地 `.md` + 自动 Git 快照**：所有笔记明文存放在 `~/.scratchpad/`（可用 `SCRATCHPAD_DIR` 或 `--dir` 覆盖），编辑防抖落盘并自动提交本地 Git 历史。
* **人机协同（CLI + MCP）**：终端 CLI 与内置 MCP Server 通过跨进程文件锁安全读写同一份 `.md`，悬浮窗通过 `fsnotify` 毫秒级热更新。

## 快捷键

| 功能 | macOS | Windows / Linux |
| --- | --- | --- |
| 全局呼出 / 隐藏 | `⌥ + N` | `Alt + N` |
| 隐藏窗口（驻留托盘） | `⌘ + W` | `Ctrl + W` |
| 打开笔记列表 | `⌘ + K` / `⌘ + O` | `Ctrl + K` / `Ctrl + O` |
| 新建笔记 | `⌘ + N` | `Ctrl + N` |
| 勾选 / 划掉当前行待办 | `⌘ + ↵` | `Ctrl + Enter` |
| 切换标题 / 再次按下恢复正文 | `⌘ + 1/2/3`（`⌘ + 0` 重置正文） | `Ctrl + 1/2/3`（`Ctrl + 0`） |
| 放大 / 缩小 / 重置全局字号 | `⌘ + =` / `⌘ + -` / `⌘ + ⇧ + 0` | `Ctrl + =` / `Ctrl + -` / `Ctrl + Shift + 0` |
| 切换置顶 | `⌘ + P` | `Ctrl + P` |
| 粘贴剪贴板图片 | `⌘ + V` | `Ctrl + V` |
| 斜杠快捷命令 | `/` | `/` |

## CLI 与 MCP

```bash
vellum notes                      # 列出所有笔记
vellum new work                   # 新建笔记
vellum rename work project        # 重命名笔记
vellum add -n work "写接口文档"    # 新增待办
vellum done -n work 1             # 勾选并划掉第 1 条待办
vellum delete work                # 删除（自动 Git 备份）
vellum restore work               # 从 Git 历史恢复已删笔记
vellum history 10                 # 查看本地 Git 快照历史
vellum mcp                        # 启动 stdio MCP Server
```

MCP 客户端配置示例（Claude Desktop / Cursor / Codex / Antigravity）：

```json
{
  "mcpServers": {
    "vellum": {
      "command": "vellum",
      "args": ["mcp"]
    }
  }
}
```

## 从源码构建（开发者）

依赖 Go 1.24+（纯 Go，无需 Xcode / CGO）：

```bash
# macOS 本地安装到 /Applications/Vellum.app
./scripts/install-app.sh

# 打包 macOS Universal2 .dmg（输出到 dist/）
VERSION=v0.2.0 ./scripts/build-macos-dmg.sh

# 交叉编译 Windows 二进制（输出到 dist/）
./scripts/build-windows.sh
```
