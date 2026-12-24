---
id: docs-001-v60-documents
status: READY_FOR_REVIEW
owner: worker-docs001
base_commit: c806787
platforms_required:
  - any
writable_paths:
  - documents/**
  - README.md
readonly_specs:
  - AGENTS.md
  - spec/README.md
  - spec/01-core-concepts.md
  - spec/04-chord.md
  - spec/06-find.md
  - spec/07-key-signature.md
  - spec/09-engineering.md
---

## 1. ORDER（仅 Planner / 人类可写，Worker 只读）

### 目标

将 `documents/` 全套教程文档升级至 `music12 v6.0`（18 骨架构造 + 97 词典逆向认亲 + `parseChordSymbol` / `Chord.fromSymbol` + `formatChordSymbol` / `simplifyChord` / `formatChordDegree` + `scoreChroma` / `findChordWeighted` + 真实属性签名核验），彻底删除过时的 `documents/11-chord-algorithm-v4.md` 及各章中的 v3/v4 历史升级痕迹，并同步更新 `README.md` 文档目录与 TypeScript 示例。

### 施工规格与任务清单

- [x] **1. 移除过时 v4 升级文档与全篇 v3/v4 迁移注记**：删除 `documents/11-chord-algorithm-v4.md` 并同步清理 `README.md` 索引。
- [x] **2. 重写和弦、公式图鉴与查找/输出/Chroma 核心章节（`05-chord.md` / `06-chord-formula.md` / `08-find.md`）**：完整对齐 `v6.0` 18 骨架模型、两级纯剥离、和弦字符串解析、调号感知记谱格式化、四档简化、级数记谱与连续 Chroma 打分。
- [x] **3. 更新其余章节（`01` / `02` / `03` / `04` / `07` / `09` / `10`）并实测全部 TS 代码片段**：修正历史错误属性名与入参（`Interval.type`/`num`、`getNoteByIntervalString` 简谱记号、`getChord`/`getNote` 单音名字母、`KeySignature` 模块与五度圈导航函数），用 `tsx` 实跑验证代码示例零报错。

### 明确不做（Non-goals）

- 不改 `spec/**`、`typescript/**`、`rust/**`、`go/**`、`AGENTS.md`。

### 验收门禁

- `exdevai verify docs` → rc=0
- `exdevai check` → rc=0
- `exdevai scope handoffs/active/docs-001-v60-documents.md` → rc=0

### 决策边界

- 若发现 `spec/` 内部矛盾或需改白名单外文件，立即停手置 `status: BLOCKED` 并在下方 `RECEIPT` 写明等裁决。

## 2. RECEIPT（仅 Worker 填报）

- **交付提交**：`3fc5dab`
- **跨平台验收矩阵**：

| 平台 | 运行环境 | 验收 commit | 门禁结果 | 结论 |
|---|---|---|---|---|
| any | `linux/amd64` | `3fc5dab` | `exdevai verify docs` / `exdevai check` / `exdevai scope` / `tsx` 实跑全篇 84 段代码示例 → `rc=0` | PASS |

- **写锁自检**：`exdevai scope handoffs/active/docs-001-v60-documents.md` → `rc=0`（12 个变更文件全部位于 `writable_paths` 内）
- **待裁决 / 阻塞项**：无。
- **建议上游同步的规则或 Spec 变更**：无。
