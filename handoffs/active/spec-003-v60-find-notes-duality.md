---
id: spec-003-v60-find-notes-duality
status: READY_FOR_REVIEW
owner: planner-spec003
base_commit: df9d8ec
platforms_required:
  - any
writable_paths:
  - spec/**
readonly_specs:
  - AGENTS.md
  - spec/README.md
  - spec/01-core-concepts.md
  - spec/06-find.md
  - spec/09-engineering.md
---

## 1. ORDER（仅 Planner / 人类可写，Worker 只读）

### 目标

根据 2026-12-30 用户裁决，将「查单音」与「查多音」统一为以 `pianoKeyId` / `pianoKeySymbol` 为第一公民的对偶包含关系反查规范（`findNotesInChords` + `findNotesInScales`），退役旧版碎片函数，并同步 Rust / Go 跨语言契约与黄金向量规范（本单仅修改 `spec/**`，不动任何代码）。

### 施工规格与任务清单

- [x] **1. 定稿 `findNotesInChords` 与 `findNotesInScales` 对偶包含关系反查规范（`spec/06 §6` + `§9.1`）**：
  - 输入统一支持单音或数组 `T_PianoKeyInput | readonly T_PianoKeyInput[]`（接受 `0..11` `pianoKeyId` 或 12 单字母位置符号 `C/P/D/Q/E/F/X/G/Y/A/Z/B`，大小写不敏感；拒绝五线谱升降号拼写与空输入，抛 `RangeError`）；
  - 根音去废话规则：去重后单音（`K === 1`）默认自动排除以该音自身为根音的结果（可通过 `includeOwnRoot?: boolean` 覆盖），多音（`K >= 2`）默认不排除，并统一提供 `excludeRoots?: readonly T_PianoKeyInput[]` 叠加排除；
  - `findNotesInChords(notes, options?)`：基于 12-bit `keyMask` 位与过滤，默认 `scope: "skeletons"`（18 功能骨架 + `power5`，可切 `"all"` 搜全量 97 公式或传 `formulaIds`），逐音返回 `{ pianoKeyId, pianoKeySymbol, semitones, intervalType, intervalNum }` + 惰性 `chord` getter，且命中项天然作为 `I_FormatChordInput` 子类型零胶水直通输出层；
  - `findNotesInScales(notes, options?)`：基于 12-bit `keyMask` 位与过滤，支持 `scaleModeIds` 与 `excludeRoots`，逐音返回 `{ pianoKeyId, pianoKeySymbol, semitones, degree, alter }` + 惰性 `scale` getter；
  - 正式退役旧碎片函数 `findNoteDegreeInAllScales`、`findNoteDegreeInScale`、`areNotesInScale`，并将 `findScaleByDegreePositions` 返回字段中的历史异名 `rootNotePianoKey` 统一正名为 `rootPianoKeyId`。
- [x] **2. 同步 Rust / Go 移植契约、黄金向量类别与裁决日志（`spec/09 §6.2–§6.4` + `spec/README`）**：
  - 在 `spec/09 §6.2–§6.4` 补齐 Rust / Go 两侧 `find_notes_in_chords` / `find_notes_in_scales`（`FindNotesInChords` / `FindNotesInScales`）命名契约、旧碎片函数退役与 `api-v60-vectors.json` 新增 `findNotesInChords` / `findNotesInScales` 向量类别；
  - 在 `spec/README.md` 登记第 7 条 2026-12-30 用户裁决记录。

### 明确不做（Non-goals）

- **本单绝不修改任何实现代码、测试代码或教程文档**（不改 `typescript/**`、`ts-dev/**`、`test/**`、`documents/**`、`rust/**`、`go/**`、`AGENTS.md`）。

### 验收门禁

- `exdevai verify docs` → rc=0
- `exdevai check` → rc=0
- `exdevai scope handoffs/active/spec-003-v60-find-notes-duality.md` → rc=0

### 决策边界

- 仅修改 `spec/**`；定稿交由用户检阅确认后，再进入代码实施单。

## 2. RECEIPT（仅 Worker 填报）

- **交付提交**：`b691a4a`
- **跨平台验收矩阵**：

| 平台 | 运行环境 | 验收 commit | 门禁结果 | 结论 |
|---|---|---|---|---|
| any | linux/amd64 | b691a4a | `exdevai verify docs` rc=0, `exdevai check` 6/6, `exdevai scope` rc=0 | PASS |

- **写锁自检**：`exdevai scope` → `rc=0`（3 个 `spec/**` 变更文件均在写锁内）
- **待裁决 / 阻塞项**：无（等待用户检阅确认后统一推进代码实施）
- **建议上游同步的规则或 Spec 变更**：本单本身即为 `v6.0` 对偶包含关系反查规范单。
