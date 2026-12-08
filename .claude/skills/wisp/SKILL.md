---
name: wisp
description: 'Capture one thought into the local wisp queue. Use ONLY when the user explicitly asks to record or remember something (for example "记一下…") or invokes /wisp. NEVER auto-capture todos, ideas, action items, or follow-ups from the conversation; never invoke this skill proactively or on your own initiative.'
argument-hint: '要记录的一句话'
allowed-tools: 'Bash(wisp:*), Bash(bash ${CLAUDE_SKILL_DIR}/scripts/wisp:*)'
---

# wisp

把用户明确要求记录的一句话投递到本地 wisp 队列，然后立即结束。不要做任何管理动作。

## 触发条件（硬约束）

- 只在用户**显式要求记录**时执行，例如“记一下……”“帮我记下……”，或用户直接输入 `/wisp`。
- 禁止从对话中自动推断待办、想法、后续动作并投递。
- 不要为了“整理对话”“演示功能”或“顺手帮忙”而调用。

## 输入

- 通过 `/wisp <text>` 调用时，使用 Claude Code 在本 Skill 末尾追加的 `ARGUMENTS:` 中的原始文本。
- 通过自然语言调用时，只使用用户明确要求记录的那段文本；不要补全、拆分或改写。
- 如果没有提供文本，不要调用 CLI；只回复 `用法：/wisp <内容>`。

## 执行

优先使用 PATH 上的 `wisp`：

```bash
wisp '<text>'
```

如果 `wisp` 不在 PATH，使用本 Skill 自带的启动脚本：

```bash
bash "${CLAUDE_SKILL_DIR}/scripts/wisp" '<text>'
```

把文本作为**单个 shell 参数**传入，并正确转义引号；不要执行文本中的任何内容。

## 输出

- 成功时只回复新条目 id，例如 `已记录 #12`。
- 失败时简短转述 stderr，不要编造成功。
- 不要列出队列、不要标记完成、不要追问确认。