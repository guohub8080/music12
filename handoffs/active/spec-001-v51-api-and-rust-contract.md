---
id: spec-001-v51-api-and-rust-contract
status: READY_FOR_REVIEW
owner: planner-spec001
base_commit: c0a3310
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
- **门控关系**：本单经人类确认后通过 `exdevai handoff close spec-001-v51-api-and-rust-contract --unlock-dependents --refresh-dependents` 解锁 Stage 2 TypeScript 实施单（`ts-001`），待 TypeScript 全部走通后再解锁 Stage 3 Rust 与 Go 实施单。
- **架构铁律**：
  1. 严格遵守 `spec/01 §4.1–§4.2` 双层/三层分离架构——音高域 `pianoKeyId` 与音名拼写分离；和弦域**使用端 18 骨架构造（`T_SkeletonId`）**、**内部 97 预置反查/命名词典（`T_ChordFormulaId`，对新建入口彻底隐藏）**与**展示字符串（`scoreDisplay` / `formatChordSymbol`）**严格分离。

### 目标

在 `spec/` 中完整钉死 `music12 v6.0` 的 **18 骨架 + 装饰面板双射模型**（含 `maj6`/`min6` 四音骨架与双层剥离 `toSkeleton()` / `toTriadSkeleton()`，对新建入口隐藏 97 预置词表）、内部 97 词典 12 个 ID 规范化（原 8 个 + 六和弦家族 4 个）+ `maj3b5` 括号防碰撞 + `deriveTags` 修复、`parseChordSymbol` / `Chord.fromSymbol`、`formatChordSymbol` / `simplifyChord` / `formatChordDegree`、`scoreChroma` / `findChordWeighted`、Rust/Go 工程移植契约与黄金向量 Schema，不碰一行实现代码。

### 施工规格与任务清单

- [x] **1. 18 骨架 + 装饰双射模型与隐藏 97 预置词表（`spec/01 §4.2` + `spec/04 §1–§8`）**：
  - 钉死 18 个原子功能骨架 `T_SkeletonId`（含 `maj6`/`min6`，对齐 Martin 2023 MTO 与 ISMIR 14 核心类 + 4 挂留七类）与 6 个根基三音骨架 `T_TriadSkeletonId`；
  - 钉死 `new Chord(root, skeletonId)` 与 `getChord(step, alter, skeletonId)` **只收 18 个 `T_SkeletonId`**（隐藏 97 预置词表）、`.set(...inputs)` / `.ext(9|11|13)` / `.setOmit(...)` / `.unset(...)` / `.clearDecorations()` / `.toSkeleton()` / `.toTriadSkeleton()`、`Chord.fromSymbol(symbol)`，以及内部 97 词典 12 个 ID 规范化与 O(1) 逆向命名认亲规则。
- [x] **2. 和弦符号解析规范对齐骨架模型（`spec/04 §9`）**：
  - `parseChordSymbol` 四阶段管线直接收敛至 `(skeletonId, decorations, formulaId)`（表内命中回填 `formulaId`，表外组合 `formulaId: null` 仍保持精确 `(skeletonId, decorations)`）。
- [x] **3. 输出层格式化、简化档与级数记谱规范（`spec/06 §9` + `spec/10`）**：
  - 钉死 `formatChordSymbol`、`simplifyChord`（0–3 档，Level 2 对齐 18 功能骨架 `skeletonId`、Level 3 对齐 6 根基骨架 `triadSkeletonId`）与 `formatChordDegree`。
- [x] **4. 连续权重 / Chroma 模板打分规范（`spec/06 §10`）**：
  - 钉死 `scoreChroma` 与 `findChordWeighted` 的输入校验、数学打分公式、并列决胜序与五档精确预设（新增 `"skeleton18"`，默认 `"standard51"`）。
- [x] **5. Rust / Go 工程移植契约与三语言黄金向量 Schema（`spec/09 §6` + `spec/README.md`）**：
  - 钉死 Rust `SkeletonId`（18 项枚举）/ `TriadSkeletonId`（6 项枚举）、`prelude`、`Music12Error`、`FallbackMode`、`serde` feature、零 `.unwrap()`，Go `chord.New(root, skeleton)` 契约，以及 `test/vectors/api-v60-vectors.json` Schema。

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

- **交付提交**：`9112329`
- **跨平台验收矩阵**：

| 平台 | 运行环境 | 验收 commit | 门禁结果 | 结论 |
|---|---|---|---|---|
| any | `linux/amd64` | `9112329` | `exdevai verify docs` / `exdevai check` / `exdevai scope` → `rc=0` | PASS |

- **写锁自检**：`exdevai scope` → `rc=0`（全部变更位于 `spec/**` + 本工单）
- **待裁决 / 阻塞项**：无（用户已于 2026-12-24 确认方案 A 18 骨架及选项 1 新建端隐藏 97 预置词表；确认后执行 `exdevai handoff close spec-001-v51-api-and-rust-contract --unlock-dependents --refresh-dependents` 进入 Stage 2 TypeScript 施工）。
- **建议上游同步的规则或 Spec 变更**：
  - Stage 2（`ts-001`）完工后同步修正根 `AGENTS.md` 第 148/150 行旧公式示例（`min7b5` / `Cmaj3add6` / P2 旧名）。
