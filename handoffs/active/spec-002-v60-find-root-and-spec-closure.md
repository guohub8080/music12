---
id: spec-002-v60-find-root-and-spec-closure
status: READY_FOR_REVIEW
owner: planner-spec002
base_commit: f752234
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
  - spec/10-industrial-gaps.md
---

## 1. ORDER（仅 Planner / 人类可写，Worker 只读）

### 目标

根据 2026-12-30 用户裁决，在动任何代码之前一次性收口 `music12 v6.0` 剩余全部 `spec/` 规范细节：消除 `findChord` 的 `isRootPosition` 退化语义（直接给出客观真值 `bassPianoKeyId`、`isRootPosition`、`isInversion` 及 `onlyRootPosition` / `rootPianoKeyId` 过滤）、全库根音字段名统一为 `rootPianoKeyId` / `rootPianoKeySymbol`、打通 `findChord` 与 `parseChordSymbol` 结果零转换直通 `formatChordSymbol` / `simplifyChord` / `formatChordDegree`、补齐负 MIDI 正模约定，并同步校准 `spec/05`、`spec/08`、`spec/09`、`spec/10`、`spec/README` 的旧版计数与跨语言契约。

### 施工规格与任务清单

- [x] **1. `findChord` 原位/低音真值化、负数正模与全库根音命名统一（`spec/06 §1–§2` + `spec/01` + `spec/04` + `spec/05`）**：
  - 将 `I_HashEntry` / `I_ChordInstanceMeta` / `I_ScaleInstance` / `I_BassReadingInput` 中的历史异名 `pianoKeyIdRoot`、`pianoKeySymbolRoot` 统一正名为 `rootPianoKeyId`、`rootPianoKeySymbol`；
  - `midiListToPianoKeys` 与 `getBassPianoKeyId` 统一采用正模 `((x % 12) + 12) % 12`，产出 `bassPianoKeyId`；
  - `findChord(midiPitchList, config?)` 退役旧 `rootNoteLocation`，升级为 `I_FindChordConfig { isStrict?, rootPianoKeyId?, onlyRootPosition?, fallback? }`，并在每条 `I_ChordFindResult` 上直接输出 `bassPianoKeyId`、`isRootPosition: rootPianoKeyId === bassPianoKeyId`、`isInversion: rootPianoKeyId !== bassPianoKeyId`（同时保留全部等和弦与 special-set 读法，零猜测）；
  - 明确 `Chord.find` 与 `Scale.getScaleDegreeChord3/7` 从目标根音起向上合成单调递增 MIDI，保证原位语义自洽。
- [x] **2. 打通 `findChord` / `scoreChroma` / `parseChordSymbol` → 输出层零胶水流水线（`spec/06 §9`）**：
  - `I_FormatChordInput.skeletonId` 放宽为 `T_SkeletonId | null`，使 `I_ChordFindResult`、`I_ChromaChordCandidate`、`I_SimplifiedChord` 天然成为 `I_FormatChordInput` 的结构子类型；
  - `formatChordSymbol`、`simplifyChord`、`formatChordDegree` 签名扩展支持直接传入 `I_ParsedChordSymbol`（`no_chord → "N.C."`、`unknown → "X"`、`simplifyChord` 对无根哨兵显式抛 `ChordError`）。
- [x] **3. 校准老分册过期数字与 Rust/Go 移植契约（`spec/05` + `spec/08` + `spec/09` + `spec/10` + `spec/README`）**：
  - `spec/05` 调式数 `60 → 63`（756 实例）；`spec/08` 数据管线 `8` 个 json5 源、`97 × 12 = 1164` 实例、`117` special-sets、`16862` 音阶对拍及 `gen-vectors.ts`；
  - `spec/09 §6` 同步 Rust `FindConfig` / `ChordReading`、Go `/v6` `FindConfig` / `ChordFindResult` 与 `api-v60-vectors.json` 新增 `findChord` 黄金向量类别；`spec/10` 与 `spec/README` 登记 2026-12-30 收口裁决。

### 明确不做（Non-goals）

- **本单绝不修改任何实现代码、测试代码或教程文档**（不改 `typescript/**`、`ts-dev/**`、`test/**`、`documents/**`、`rust/**`、`go/**`、`AGENTS.md`）。

### 验收门禁

- `exdevai verify docs` → rc=0
- `exdevai check` → rc=0
- `exdevai scope handoffs/active/spec-002-v60-find-root-and-spec-closure.md` → rc=0

### 决策边界

- 仅修改 `spec/**`；定稿交由用户检阅确认后，再另开实施单落地代码。

## 2. RECEIPT（仅 Worker 填报）

- **交付提交**：`cf4ecf3`
- **跨平台验收矩阵**：

| 平台 | 运行环境 | 验收 commit | 门禁结果 | 结论 |
|---|---|---|---|---|
| any | linux/amd64 | cf4ecf3 | `exdevai verify docs` rc=0, `exdevai check` 6/6, `exdevai scope` rc=0 | PASS |

- **写锁自检**：`exdevai scope` → `rc=0`（8 个 `spec/**` 变更文件均在写锁内）
- **待裁决 / 阻塞项**：无（等待用户检阅确认后启动 TypeScript / 数据烘焙 / 文档同步及 Rust·Go 实施单）
- **建议上游同步的规则或 Spec 变更**：本单本身即为 `v6.0` Spec 全量收口单。
