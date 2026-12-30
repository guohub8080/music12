---
id: spec-005-v60-scale-three-layer-architecture
status: READY_FOR_REVIEW
owner: planner-spec005
base_commit: "3149066"
platforms_required:
  - any
writable_paths:
  - spec/**
readonly_specs:
  - AGENTS.md
  - spec/README.md
  - spec/01-core-concepts.md
  - spec/05-scale.md
  - spec/06-find.md
  - spec/08-data-pipeline.md
  - spec/09-engineering.md
---

## 1. ORDER（仅 Planner / 人类可写，Worker 只读）

### 目标

根据 2026-12-30 用户裁决，将音阶体系正式定稿为 `ScaleMode`（第一层：45 唯一音程↔半音模板 + 旁路 63 角色档案）→ `Scale`（第二层：纯 `pianoKeyId` 模 12 加法合成，永远存在、零大表）→ `ScaleSpelling`（第三层：按根音音名与七进制字母铁律按需推导五线谱音名与变音统计，`≥3` 重升降超界显式不存在）三层递进架构，彻底废除三端合计 ~3.8 MB 的 `scale-instances` 冗余生成表（本单仅改 `spec/**`，不动代码）。

### 施工规格与任务清单

- [x] **1. 定稿 `ScaleMode → Scale → ScaleSpelling` 三层递进规范并净化各层职责（`spec/01 §4.3` + `spec/05`）**：
  - **第一层 `ScaleMode`**：去除旧 `List` + `Map` 双份冗余，统一为 1～7 度对齐的 7 槽 `degreeIntervals`、`degreeSemitones`、`semitones`、`baseKeyMask`（12-bit `u16`）、`degreeAlterations`、`tonicQuality` 与 `profileIds`；
  - **第二层 `Scale`**：`new Scale(rootPianoKeyId, modeOrProfileId)` 直接由 `(root + semi) % 12` 与 `rotate(baseKeyMask, root)` 实时合成（永不因记谱超界报错）；移除旧 `Scale` 上错位的五线谱升降号统计（`naturalNotesNum` / `alteredNotesNum` / `sharpOrFlatNotesNum` / `doubleSharpOrFlatNotesNum` / `isTonicReplaced`）与散装 `getAlterSum` / `getAlterTimesSum` / `getEqualRootNote`，全部归位至第三层；
  - **第三层 `ScaleSpelling`**：在 `Scale` 上提供 `getSpellings()`、`getPreferredSpelling(prefer?)`、`getSpelling(step, alter?)`；按七进制字母推进 + 目标 `pianoKeyId` 确定性推导各度音名与变音值（实测与旧烘焙表 8,811/8,811 零误差等价），集中承载 `naturalNotesNum`、`alteredNotesNum`、`singleAlteredNum`、`doubleAlteredNum`、`alterSum`、`alterDirectionSum`、`absAlterSum`、`keySignature`、`accidentals`、`isTheoretical` 与 `enharmonicRoot`；任一度 `|alter| >= 3` 时在第三层判定不存在（`getSpellings` 自动剔除，`getSpelling` 显式抛 `ScaleError` 并附同键合法等音建议）。
- [x] **2. 彻底废除三端 `scale-instances` 冗余大表并同步数据管线与跨语言契约（`spec/06` + `spec/08` + `spec/09` + `spec/README`）**：
  - `spec/08` 正式退役 `static-data/scale-instances.json`、`scale-instances-major-minor.json`、`ts-dev/generateScaleInstances.ts` 以及 Rust `gen_scale_instances.rs`、Go `gen_scale_instances.go`；`scale-hash.json` 精简为纯身份条目（拼写层统一复用第三层 `ScaleSpelling`）；
  - `spec/09 §6` 同步 Rust / Go 三层 `ScaleMode` / `Scale` / `ScaleSpelling` 契约及 `api-v60-vectors.json` 新增 `scaleSpelling` 黄金测试向量类别；`spec/README` 登记第 9 条裁决。

### 明确不做（Non-goals）

- **本单绝不修改任何实现代码、测试代码或教程文档**（不改 `typescript/**`、`ts-dev/**`、`test/**`、`documents/**`、`rust/**`、`go/**`、`AGENTS.md`）。

### 验收门禁

- `exdevai verify docs` → rc=0
- `exdevai check` → rc=0
- `exdevai scope handoffs/active/spec-005-v60-scale-three-layer-architecture.md` → rc=0

### 决策边界

- 仅修改 `spec/**`；定稿交由用户检阅确认后，再启动代码实施单。

## 2. RECEIPT（仅 Worker 填报）

- **交付提交**：`a143a95`
- **跨平台验收矩阵**：

| 平台 | 运行环境 | 验收 commit | 门禁结果 | 结论 |
|---|---|---|---|---|
| any | linux/amd64 | a143a95 | `exdevai verify docs` rc=0, `exdevai check` 6/6, `exdevai scope` rc=0 | PASS |

- **写锁自检**：`exdevai scope` → `rc=0`（6 个 `spec/**` 变更文件均在写锁内）
- **待裁决 / 阻塞项**：无（等待用户检阅确认后启动代码实施单）
- **建议上游同步的规则或 Spec 变更**：本单本身即为 `v6.0` 音阶三层递进架构与实例巨表废除规范单。
