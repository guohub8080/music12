---
id: spec-001-v51-api-and-rust-contract
status: READY_FOR_REVIEW
owner: planner-spec001
base_commit: 5b8f958
platforms_required:
  - any
writable_paths:
  - spec/**
readonly_specs:
  - AGENTS.md
  - spec/README.md
  - spec/01-core-concepts.md
  - spec/04-chord.md
  - spec/06-find.md
  - spec/07-key-signature.md
  - spec/09-engineering.md
  - spec/10-industrial-gaps.md
  - spec/11-theory-reference.md
---

## 1. ORDER（仅 Planner / 人类可写，Worker 只读）

### 波次与并发说明

- **所属波次**：**Stage 1（Spec-First 先定规范，分支 `dev`，目标版本 `v6.0.0`）**。
- **门控关系**：本单经人类确认后通过 `exdevai handoff close spec-001-v51-api-and-rust-contract --unlock-dependents` 解锁 Stage 2 TypeScript 实施单（`ts-001`），待 TypeScript 全部走通后再解锁 Stage 3 Rust 与 Go 实施单。
- **架构铁律**：严格遵守 `spec/01 §4.1–§4.2` 的**双层分离架构**——音高域 `pianoKeyId` 与音名拼写分离，和弦域代数 ID（`chordFormulaId`）与展示字符串（`scoreDisplay` / `formatChordSymbol`）分离。

### 目标

在 `spec/` 中完整钉死 `music12 v6.0` 和弦代数 ID 规范化（8 个非规范 ID 改名 + `maj3b5` 括号防碰撞 + `deriveTags` 修复）、`parseChordSymbol` 四阶段组合式解析、`formatChordSymbol` / `simplifyChord` / `formatChordDegree` 输出层、`scoreChroma` / `findChordWeighted` 连续权重打分、Rust/Go 工程移植契约与黄金向量 Schema，不碰一行实现代码。

### 施工规格与任务清单

- [x] **1. 和弦双层分离与和弦符号解析规范（`spec/01 §4.2` + `spec/04 §5.3` + `spec/04 §9`）**：
  - 钉死 `chordFormulaId` 语法铁律（`^[a-z][a-z0-9#]*$`，禁数字开头，必带家族基座）、8 个非规范 ID 改名映射、`maj3b5 → "(b5)"`、`maj7 → "maj7"` 与 `deriveTags` `add` 修复；
  - 精确定义 `parseChordSymbol` 四阶段管线（Harte / 流行爵士 / `music12` 公式名、`X` 未知哨兵、模糊 `alt` 显式报错、精确命中规范公式折叠）。
- [x] **2. 输出层格式化、简化档与级数记谱规范（`spec/06 §9` + `spec/10`）**：
  - 钉死 `formatChordSymbol`（含 `prefer` 默认 `"mixed"`、`qualityStyle: "standard" | "short" | "jazz"`、`style: "score" | "ascii"`）、`simplifyChord`（0–3 档）与 `formatChordDegree`（Roman / Nashville，三全音按性质分流）。
- [x] **3. 连续权重 / Chroma 模板打分规范（`spec/06 §10`）**：
  - 钉死 `scoreChroma` 与 `findChordWeighted` 的输入校验、数学打分公式、并列决胜序与四档精确预设（默认 `"standard51"`）。
- [x] **4. Rust / Go 工程移植契约与三语言黄金向量 Schema（`spec/09 §6` + `spec/README.md`）**：
  - 钉死 Rust `prelude`、`Music12Error`、`FallbackMode`、`Debug/Clone/PartialEq`、默认零依赖 + 纯可选 `serde` feature、零 `.unwrap()`、栈上 `[f32; 12]` 热路径，以及 `test/vectors/api-v60-vectors.json` Schema。
- [x] **5. 落盘用户裁决标注**：
  - 按 `spec/README.md` 维护规则 4，将 2026-12-24 用户裁决（走路径 B `v6.0` 不保留旧 ID 兼容 + D1–D7）写入对应分册。

### 明确不做（Non-goals）

- **不改任何代码与数据文件**：禁止触碰 `typescript/**`、`rust/**`、`go/**`、`test/**`、`ts-dev/**`、`static-data/**`、`package.json`、`Cargo.toml`。

### 验收门禁

- `exdevai verify docs` → rc=0
- `exdevai check` → rc=0
- `exdevai scope handoffs/active/spec-001-v51-api-and-rust-contract.md` → rc=0

### 决策边界

- 若需要修改 `spec/` 之外的任何文件（包括 `AGENTS.md`），立即停手置 `status: BLOCKED` 并在下方 `RECEIPT` 写明等裁决。
- 严禁执行 `git push`；临时草稿一律放 `dev_temp/`。

## 2. RECEIPT（仅 Worker 填报）

- **交付提交**：`c95d03e`
- **跨平台验收矩阵**：

| 平台 | 运行环境 | 验收 commit | 门禁结果 | 结论 |
|---|---|---|---|---|
| any | `linux/amd64` | `c95d03e` | `exdevai verify docs` / `exdevai check` / `exdevai scope` → `rc=0` | PASS |

- **写锁自检**：`exdevai scope` → `rc=0`（全部变更位于 `spec/**` + 本工单）
- **待裁决 / 阻塞项**：无（用户已于 2026-12-24 裁决采用路径 B `v6.0` ID/展示双层分离及 D1–D7 推荐方案；确认后即可 `exdevai handoff close spec-001-v51-api-and-rust-contract --unlock-dependents` 进入 Stage 2 TypeScript 施工）。
- **建议上游同步的规则或 Spec 变更**：
  - Stage 2（`ts-001`）完工后同步修正根 `AGENTS.md` 第 148/150 行旧公式示例（`min7b5` / P2 旧名）。
