# wisp

一条命令卸下念头，继续手头的事。

[English](README.en.md) | 简体中文

wisp 是本地优先、与具体 Agent 工具解耦的「念头卸载」CLI：只做投递和划掉，不做管理。

它没有优先级、标签、截止日期、搜索、统计、同步，也没有 TUI / 桌面管理界面，不接 LLM。

## 用法

```sh
wisp "检查 auth.ts 的日志级别"   # 投递一条念头，输出新条目 id
wisp                             # 按创建时间倒序列出未完成项
wisp done 1                      # 划掉 #1

wisp --today                     # 只列出今天创建的未完成项
wisp --older 3d                  # 只列出超过 3 天的未完成项
wisp rm 1                        # 彻底删除 #1，无确认
wisp prune --done 30d            # 删除完成超过 30 天的条目
wisp prune --open 90d            # 删除创建超过 90 天的未完成条目
```


## Agent CLI 入口

仓库自带项目级 Skill：`.claude/skills/wisp/`。在仓库中启动新的 Claude Code 会话后：

- `/wisp "检查 auth.ts 的日志级别"`：显式投递；
- 或在对话中明确说“记一下……”；
- 也可以在输入框用 `! wisp "..."` 直接执行（需要 `wisp` 在 PATH）。

Skill 的 `description` 写死了语义约束：仅在用户显式要求记录时执行，禁止自动捕获对话中的待办、想法或后续动作。

## 全局热键（可选）

```sh
make hotkey      # 构建到 bin/wisp-hotkey（Windows 为 .exe）
./bin/wisp-hotkey
```

默认热键：**Ctrl+Alt+W**（macOS 为 **Ctrl+Option+W**）。按下后弹出单行输入框，回车写入同一个数据库；取消不写入。守护进程只负责输入，不提供常驻列表、管理界面或通知。它同样支持 `WISP_DB_PATH`，按 Ctrl+C 停止。

平台要求：

- **Windows**：无需额外依赖，使用系统 PowerShell 的输入框。
- **macOS**：需要 CGO 编译；首次运行需在「系统设置 → 隐私与安全性 → 辅助功能 / 输入监控」中给启动它的终端 App 授权，否则热键注册会失败。弹窗使用系统 `osascript`。
- **Linux**：需要 X11（或 XWayland）和 CGO，编译时安装 `libx11-dev`；运行时弹窗需要 `zenity`、`yad` 或 `kdialog` 之一。原生 Wayland 会话不支持全局热键。
- 如果 Ctrl+Alt+W 已被其他程序占用，守护进程会打印注册失败原因；可修改 `cmd/wisp-hotkey/hotkey_*.go` 中的组合后重新编译。


### 一键安装 wisp + Skill

macOS / Linux：

```sh
curl -fsSL https://github.com/nacy-cell/wisp/releases/latest/download/install.sh | WISP_SKILL=1 sh
```

Windows：

```powershell
$env:WISP_SKILL="1"; irm https://github.com/nacy-cell/wisp/releases/latest/download/install.ps1 | iex
```

