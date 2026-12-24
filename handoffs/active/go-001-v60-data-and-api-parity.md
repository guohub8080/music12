---
id: go-001-v60-data-and-api-parity
status: DRAFT
owner: worker-go001
base_commit: 5f0ac34
depends_on:
  - ts-001-v51-api-and-vectors
platforms_required:
  - any
writable_paths:
  - go/**
readonly_specs:
  - AGENTS.md
  - spec/README.md
  - spec/01-core-concepts.md
  - spec/04-chord.md
  - spec/06-find.md
  - spec/09-engineering.md
  - spec/10-industrial-gaps.md
  - test/vectors/golden-vectors.json
  - test/vectors/api-v60-vectors.json
---

## 1. ORDER（仅 Planner / 人类可写，Worker 只读）

### 波次与并发说明

- **所属波次**：**Stage 3（Golang 后置同步单，当前 `status: DRAFT`，严格依赖 Stage 2 `ts-001` 完工结单后解锁）**。
- **并行约束**：与同阶段 `rust-001-ergonomics-error-prelude-serde`（写锁 `rust/**`）写锁 100% 不相交。

### 目标

在 Stage 2 TypeScript 权威实现与两套黄金向量（`golden-vectors.json` + `api-v60-vectors.json`）全部就绪后，同步 `v6.0` Go 烘焙数据表，并将 `v6.0` 全部新 API 1:1 移植至 `go/`（保持零第三方依赖），跑通全量黄金向量零偏差对拍。

### 施工规格与任务清单

- [ ] **1. 同步 `v6.0` Go 烘焙数据与模块版本（`go/**`）**：
  - 从 TS 已编译产物刷新 `go/data/gen_*.go`（注意若生成器顺带触碰了 `rust/src/data/`，提交前 `git checkout -- rust/` 确保不越界写锁）；
  - 对齐 `go/` 内受 12 个内部公式 ID 与 `scoreDisplay` 规范化影响的内部数据引用。
- [ ] **2. 1:1 移植 18 骨架 `Chord` 模型与 `v6.0` 新 API（`spec/09 §6.3`）**：
  - 在 `go/chord` 落地 18 `SkeletonId` / 6 `TriadSkeletonId`、`chord.New(root, skeleton)`（隐藏 97 预置词表）、`Set` / `Ext` / `ToSkeleton` / `ToTriadSkeleton` / `FromSymbol`、`ParseChordSymbol`、`ParsedChordToChord`；
  - 在 `go/find` 移植 `FormatChordSymbol`、`SimplifyChord`、`FormatChordDegree`、`ScoreChroma`、`FindChordWeighted`。
- [ ] **3. 全量黄金向量对拍测试（`go/**`）**：
  - 加载 `test/vectors/golden-vectors.json` 与 `test/vectors/api-v60-vectors.json` 验证 Go 实现与 TS 权威实现 100% 一致。

### 明确不做（Non-goals）

- **不改** `typescript/**`、`ts-dev/**`、`rust/**`、`spec/**`、`test/**`。

### 验收门禁

- `exdevai verify go` → rc=0
- `exdevai check` → rc=0
- `exdevai scope handoffs/active/go-001-v60-data-and-api-parity.md` → rc=0

### 决策边界

- 行为分歧严格以 **TS 实测与黄金向量** 为最高裁决；若发现黄金向量问题需改 TS/test，禁止越界，置 `status: BLOCKED` 等上游修复。
- 严禁修改 `AGENTS.md` 或执行 `git push`；临时文件一律放 `dev_temp/`。

## 2. RECEIPT（仅 Worker 填报）

- **交付提交**：`<sha>`
- **跨平台验收矩阵**：

| 平台 | 运行环境 | 验收 commit | 门禁结果 | 结论 |
|---|---|---|---|---|
| any |  |  |  | PENDING |

- **写锁自检**：`exdevai scope` → `rc=?`
- **待裁决 / 阻塞项**：
- **建议上游同步的规则或 Spec 变更**：
