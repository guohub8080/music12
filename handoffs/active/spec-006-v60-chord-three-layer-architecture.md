---
id: spec-006-v60-chord-three-layer-architecture
status: READY_FOR_REVIEW
owner: planner-spec006
base_commit: 837a0fc
platforms_required:
  - any
writable_paths:
  - spec/**
readonly_specs:
  - AGENTS.md
  - spec/README.md
  - spec/01-core-concepts.md
  - spec/04-chord.md
  - spec/05-scale.md
  - spec/06-find.md
  - spec/08-data-pipeline.md
  - spec/09-engineering.md
---

## 1. ORDER（仅 Planner / 人类可写，Worker 只读）

### 目标

根据 2026-12-30 用户裁决，将和弦体系同步升级为与音阶 100% 镜像对称的三层递进架构：第一层（无根音程面板↔半音模板：`18 Skeleton + decorations` / 97 `ChordFormula` + `baseKeyMask`）→ 第二层（纯 `pianoKeyId` 模 12 加法合成的 `Chord`，移除旧 `getNotesList` 等音盲拼缺陷）→ 第三层（按七进制字母推进与跨八度 `semitoneGap` 按需推导的 `ChordSpelling`：`getSpellings` / `getPreferredSpelling` / `getSpelling`，`≥3` 重升降显式不存在），并彻底废除 `chord-instances.json`（1.3 MB）及 Rust/Go `gen_nearest_chords.*`（本单仅改 `spec/**`，不动代码）。

### 施工规格与任务清单

- [x] **1. 定稿和弦三层镜像架构并根治旧 `getNotesList` 等音错拼（`spec/01 §4.2` + `spec/04` + `spec/05 §4.3` 审计对齐）**：
  - **第一层**：`I_ChordFormulaMeta` 补入 `baseKeyMask`（以 `0` 为根的 12-bit 位掩码）；
  - **第二层 `Chord`**：补充 `keyMask` 与 `degreeToPianoKeyId`，移除旧第二层上丢弃度数盲猜音名的 `getRootNotes` / `getNotesList` / `simpleDescription`；
  - **第三层 `ChordSpelling`**：新增与 `Scale` 同名同构的 `getSpellings()`（枚举 17 个 `isNormal` 标准根音，而 `Scale.getSpellings()` 枚举 21 个 `|rootAlter| <= 1` 根音并以 `isNormal` 标准根音作为第 0 排序键）、`getPreferredSpelling(prefer?)`、`getSpelling(step, alter?)`（接受全部 35 个 `|rootAlter| <= 2` 根音）及 `I_ChordSpelling`（采用纯整数 `octaveOffset = Math.floor((rootStepIndex + degree - 1) / 7)` 消除 JS `-0`），实测与旧烘焙表 1,164 实例 × 1,649 变体 100% 零误差等价，且天然支持 97 表外任意装饰和弦；任一度 `|alter| >= 3` 时在第三层判定不存在（`getSpellings` 剔除，`getSpelling` 抛 `ChordError` 并附等音建议）。
- [x] **2. 彻底废除三端 `chord-instances` / `gen_nearest_chords` 冗余大表并同步管线与跨语言契约（`spec/06` + `spec/08` + `spec/09` + `spec/README`）**：
  - `spec/08`（及 `spec/06`）正式废除 `static-data/chord-instances.json`、`ts-dev/generateChordInstances.ts`、Rust `gen_nearest_chords.rs` 与 Go `gen_nearest_chords.go`（`findNotesInChords` 与 `findPcset` 直接从 97 条 `chord-formulas` 位旋转 12 次内存构建轻量索引；同步校准 `scale-hash.json` 为 126 键集）；
  - `spec/09 §6` 同步 Rust / Go `ChordSpelling` 三层方法与 `api-v60-vectors.json` 新增 `chordSpelling` 黄金测试向量类别；`spec/README` 登记第 10 条裁决。

### 明确不做（Non-goals）

- **本单绝不修改任何实现代码、测试代码或教程文档**（不改 `typescript/**`、`ts-dev/**`、`test/**`、`documents/**`、`rust/**`、`go/**`、`AGENTS.md`）。

### 验收门禁

- `exdevai verify docs` → rc=0
- `exdevai check` → rc=0
- `exdevai scope handoffs/active/spec-006-v60-chord-three-layer-architecture.md` → rc=0

### 决策边界

- 仅修改 `spec/**`；定稿交由用户检阅确认后，再启动代码实施单。

## 2. RECEIPT（仅 Worker 填报）

- **交付提交**：`cdf4894`
- **跨平台验收矩阵**：

| 平台 | 运行环境 | 验收 commit | 门禁结果 | 结论 |
|---|---|---|---|---|
| any | linux/amd64 | cdf4894 | `exdevai verify docs` rc=0, `exdevai check` 6/6, `exdevai scope` rc=0 | PASS |

- **写锁自检**：`exdevai scope handoffs/active/spec-006-v60-chord-three-layer-architecture.md` → `rc=0`（7 个 `spec/**` 变更文件均在写锁内）
- **待裁决 / 阻塞项**：无（已结合 Wave-1 `dev_temp/authoritative-theory-audit.md` 审计结论完成零偏差对齐）
- **建议上游同步的规则或 Spec 变更**：本单本身即为 `v6.0` 和弦三层镜像架构、`chord-instances` 巨表废除与乐理审计对齐规范单。


