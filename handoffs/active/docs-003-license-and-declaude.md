---
id: docs-003-license-and-declaude
status: READY_FOR_REVIEW
owner: antigravity
base_commit: "3384207"
platforms_required:
  - any
writable_paths:
  - LICENSE
  - LICENSE-AGPL-3.0
  - LICENSE-MITNC-1.0
  - README.md
  - AGENTS.md
  - CHANGELOG.md
  - skills/**
  - package.json
  - rust/Cargo.toml
readonly_specs:
  - spec/README.md
---

## 1. ORDER（仅 Planner / 人类可写，Worker 只读）

### 目标

1. 将项目许可证切换为 `AGPL-3.0-only AND LicenseRef-MITNC-1.0` 双协议交集约束（落位官方标准模板 `LICENSE-AGPL-3.0` + `LICENSE-MITNC-1.0` 与根 `LICENSE` 双重约束总则：闭源禁商用/商用与网络服务必须穿透同协议开源 + 禁止 Anthropic/Claude 使用），同步 `package.json`、`rust/Cargo.toml`、`README.md` 与 `CHANGELOG.md`。
2. 清理 `README.md`、`AGENTS.md`、`skills/music12/README.md` 中所有具体 AI 工具品牌名（Claude / Antigravity / Cursor / Codex / GPT），统一改为通用 `AI Agent` / `~/.agents/skills/` 表述，并同步 `README.md` 单测计数至 `574`。

### 明确不做（Non-goals）

- 不修改任何业务源码与 `spec/`，不执行 `git push`。

### 验收门禁

- `exdevai verify ts` → rc=0
- `exdevai verify rust` → rc=0
- `exdevai verify docs` → rc=0
- `exdevai check` → rc=0
- `exdevai scope handoffs/active/docs-003-license-and-declaude.md` → rc=0

### 决策边界

- 若发现需改白名单外文件，立即停手置 `status: BLOCKED` 并在下方 `RECEIPT` 写明等裁决。

## 2. RECEIPT（仅 Worker 填报）

- **交付提交**：`dd87ba5`
- **跨平台验收矩阵**：

| 平台 | 运行环境 | 验收 commit | 门禁结果 | 结论 |
|---|---|---|---|---|
| any | linux/amd64 (Node v22, Rust 1.85+) | `dd87ba5` | `exdevai verify ts` rc=0 (23 files / 574 tests PASS); `exdevai verify rust` rc=0 (67/67 PASS); `exdevai verify docs` rc=0; `exdevai check` 6/6 PASS; `exdevai scope` rc=0 | PASS |

- **写锁自检**：`exdevai scope` → `rc=0`（9/9 已暂存路径均落在写锁内）
- **待裁决 / 阻塞项**：无
- **建议上游同步的规则或 Spec 变更**：无
