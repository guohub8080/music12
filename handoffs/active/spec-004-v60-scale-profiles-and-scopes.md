---
id: spec-004-v60-scale-profiles-and-scopes
status: READY_FOR_REVIEW
owner: planner-spec004
base_commit: 8c05fcb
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
  - spec/10-industrial-gaps.md
---

## 1. ORDER（仅 Planner / 人类可写，Worker 只读）

### 目标

根据 2026-12-30 用户裁决，将 `ScaleMode` 重构为「45 个唯一客观音程结构 ID + 63 张 1:N 调式文化/音级角色档案映射表（`T_ScaleDegreeRole` 含 `"passing"` + `tendencyTo` + `label`）」，为音阶查找体系定稿 7 档冷热 `T_ScaleScope` 分层与轻量位掩码索引（脱钩五线谱拼写巨表），并在 `spec/10` 登记 `v6.1` 单和弦 4 层确定性功能诊断立项备忘（本单仅改 `spec/**`，不动代码）。

### 施工规格与任务清单

- [x] **1. 确立音阶双层模型：45 唯一结构 ID + 63 张 `I_ScaleProfile` 1:N 档案表（`spec/01 §4.3` + `spec/05` + `spec/08`）**：
  - 底层 `scale-modes.json5` 按客观 `intervalList` 去重收敛为 **45** 个唯一 `T_ScaleModeId`（编译期断言 45/45 零同形碰撞），`scale-instances.json` 从 756 条降为 **540** 条并剥离重复嵌套的 `scaleMode` 拷贝；
  - 新增 `scale-profiles.json5`（共 **63** 张档案卡，挂在 45 个 `canonicalModeId` 下），定死 6 个纯客观音级角色枚举 `T_ScaleDegreeRole = "tonic" | "characteristic" | "leading" | "pillar" | "normal" | "passing"`（经过音统一命名为 `"passing"`，零手填魔法小数），配齐 `tendencyTo?: 1..7`（半音吸附倾向）与 `label?: string`（宫/商/角/徵/羽/清角/变徵/变宫/闰）及古典上下行引用，精准区分 `NATURAL_MAJOR`（功能调性）与 `IONIAN`（调式色彩）、`DORIAN` 与 `YA_YUE_YU`/`QING_YUE_SHANG`/`YAN_YUE_ZHI`；
  - 所有接收调式字符串的入口支持 `T_ScaleModeInput = T_ScaleModeId | T_ScaleProfileId`（外加便利别名），由 `resolveScaleModeId` O(1) 归一到 45 结构 ID，`Scale` 实例保留 `scaleModeId`（45 真身）与 `profileId` / `profile` / `profiles`。
- [x] **2. 定稿 7 档 `T_ScaleScope` 冷热分层与查找索引脱钩瘦身（`spec/06 §5–§6`）**：
  - 定义 `T_ScaleScope = "major" | "minor" | "majorMinor" | "diatonic" | "western" | "pentatonic" | "all"`（支持单值或数组并集自由组合）；
  - `findNotesInScales` 默认 `scope: "majorMinor"`（24 条极速高频档），采用按热度前置排序的连续位掩码内存池（彻底脱离 `scale-instances.json` 五线谱拼写大表），支持可选 `limit?: number` 短路退出；`findByScaleHash` 与 `findScaleByDegreePositions` 同步支持 `scope` 过滤。
- [x] **3. 同步 Rust / Go 跨语言契约、黄金向量与 `v6.1` 立项备忘（`spec/09 §6` + `spec/10` + `spec/README`）**：
  - `spec/09 §6` 同步 Rust `DegreeRole::Passing` / `ScaleProfile` / `ScaleScope`、Go 对应类型与 `api-v60-vectors.json` 新增 `scaleProfile` 向量类别；
  - `spec/10` 登记 `v6.1`「单和弦 × 调式 4 层确定性和声功能诊断」立项备忘（明确序列级调性推断归属外部扒谱 App 层）；`spec/README` 登记第 8 条裁决。

### 明确不做（Non-goals）

- **本单绝不修改任何实现代码、测试代码或教程文档**（不改 `typescript/**`、`ts-dev/**`、`test/**`、`documents/**`、`rust/**`、`go/**`、`AGENTS.md`）。

### 验收门禁

- `exdevai verify docs` → rc=0
- `exdevai check` → rc=0
- `exdevai scope handoffs/active/spec-004-v60-scale-profiles-and-scopes.md` → rc=0

### 决策边界

- 仅修改 `spec/**`；定稿交由用户检阅确认后，再统一启动代码实施单。

## 2. RECEIPT（仅 Worker 填报）

- **交付提交**：`3f409a3`
- **跨平台验收矩阵**：

| 平台 | 运行环境 | 验收 commit | 门禁结果 | 结论 |
|---|---|---|---|---|
| any | linux/amd64 | 3f409a3 | `exdevai verify docs` rc=0, `exdevai check` 6/6, `exdevai scope` rc=0 | PASS |

- **写锁自检**：`exdevai scope` → `rc=0`（7 个 `spec/**` 变更文件均在写锁内）
- **待裁决 / 阻塞项**：无（等待用户检阅确认后启动代码实施单）
- **建议上游同步的规则或 Spec 变更**：本单本身即为 `v6.0` 音阶双层架构与冷热分层规范单。
