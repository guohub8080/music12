---
id: port-001-rust-go-api-parity
status: DRAFT
owner: worker-port001
base_commit: c0d32e6
depends_on:
  - ts-001-v51-api-and-vectors
  - rust-001-ergonomics-error-prelude-serde
platforms_required:
  - any
writable_paths:
  - rust/**
  - go/**
readonly_specs:
  - AGENTS.md
  - spec/README.md
  - spec/04-chord.md
  - spec/06-find.md
  - spec/09-engineering.md
  - spec/10-industrial-gaps.md
  - test/vectors/api-v51-vectors.json
---

## 1. ORDER（仅 Planner / 人类可写，Worker 只读）

### 波次与并发说明

- **所属波次**：**Wave 3（当前 `status: DRAFT`，待 Wave 2 `ts-001` 与 `rust-001` 双单结单后自动解锁）**。

### 目标

在 `spec-001` 定稿、`ts-001`（TS 权威实现 + 黄金测试向量）与 `rust-001`（Rust 底座升级）全部收口后，将全部 `v5.1` 新 API 1:1 移植至 `rust/` 与 `go/`，消费 `test/vectors/api-v51-vectors.json` 跑通 TS / Rust / Go 三语言零偏差对拍。

### 施工规格与任务清单

- [ ] **1. Rust 端 1:1 移植（`rust/src/**` + `rust/tests/**`）**：移植 `parse_chord_symbol`（含 `Chord::parse`）、`format_chord_symbol`、`simplify_chord`、`format_chord_degree`、`score_chroma(&[f32; 12], ...)` / `find_chord_weighted`；接入 `Music12Error`、`prelude` 与可选 `serde` feature；保证 `score_chroma` 热路径低开销、默认零依赖且零 `.unwrap()`。
- [ ] **2. Go 端 1:1 移植（`go/**`）**：移植 `ParseChordSymbol`、`FormatChordSymbol`、`SimplifyChord`、`FormatChordDegree`、`ScoreChroma`、`FindChordWeighted`，保持零第三方依赖。
- [ ] **3. 三语言黄金向量对拍测试（`rust/tests/**` + `go/**`）**：加载 `test/vectors/api-v51-vectors.json` 验证 Rust 与 Go 全部用例与 TS 权威实现 100% 一致。

### 明确不做（Non-goals）

- **不改** `typescript/**`、`spec/**`、`test/**`、`ts-dev/**`、`static-data/**` 与 `rust/src/data/gen_*.rs` / `go/data/gen_*.go`。

### 验收门禁

- `exdevai verify rust` → rc=0
- `exdevai verify rust -- cargo test --features serde` → rc=0
- `exdevai verify go` → rc=0
- `exdevai check` → rc=0
- `exdevai scope handoffs/active/port-001-rust-go-api-parity.md` → rc=0

### 决策边界

- 行为分歧时严格遵守 `spec/README.md` 裁决层级：**TS 版实测 > spec 文本**；若发现黄金向量或 spec 存在缺陷，禁止越界修改，立即置 `status: BLOCKED` 在下方 `RECEIPT` 写明等裁决。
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
