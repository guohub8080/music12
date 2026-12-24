---
id: rust-001-ergonomics-error-prelude-serde
status: DRAFT
owner: worker-rust001
base_commit: c0d32e6
depends_on:
  - spec-001-v51-api-and-rust-contract
platforms_required:
  - any
writable_paths:
  - rust/**
readonly_specs:
  - AGENTS.md
  - spec/README.md
  - spec/01-core-concepts.md
  - spec/06-find.md
  - spec/09-engineering.md
  - spec/10-industrial-gaps.md
---

## 1. ORDER（仅 Planner / 人类可写，Worker 只读）

### 波次与并发说明

- **所属波次**：**Wave 2（当前 `status: DRAFT`，待 `spec-001-v51-api-and-rust-contract` 定稿结单后自动解锁）**。
- **并行约束**：解锁后与同波次 `ts-001-v51-api-and-vectors`（写锁 `typescript/**`、`test/**`）写锁 100% 不相交，可并行认领。

### 目标

严格按 `spec-001` 定稿的 Rust 工程移植契约（`spec/09-engineering.md`），在**保持默认特性零第三方依赖**（`default = []`）且不破坏现有子模块路径的前提下，落地 `music12` Rust Crate 底座升级：顶层重导出与 `prelude`、统一错误枚举 `Music12Error`、公共类型 `Debug/Clone/PartialEq` 与纯可选 `serde` feature、类型安全 `FallbackMode` 枚举，以及清零非测试源码全部 7 处 `.unwrap()`。

### 施工规格与任务清单

- [ ] **1. 顶层 Re-export 与 `prelude`（`rust/src/lib.rs`）**：按 `spec/09-engineering.md` 清单保留全部现有 `pub mod *` 并补齐 `pub mod prelude` 与 Crate 根导出。
- [ ] **2. 统一错误类型 `Music12Error`（新增 `rust/src/error.rs`）**：按 `spec/09-engineering.md` 定稿变体实现 `Display + std::error::Error` 与 `From` 兼容转换，收敛 `find.rs`/`scale.rs`/`keysig.rs`/`fifth.rs` 的 `Result<_, String>`。
- [ ] **3. 补齐基础 Derive 与纯可选 `serde` Feature（`rust/Cargo.toml` + `rust/src/**`）**：为全部公共结构体/枚举补齐 `Debug, Clone, PartialEq`；严格按 `spec/09-engineering.md` 边界接入 `[features] default = []` / `serde = ["dep:serde"]`（确保默认零第三方依赖）。
- [ ] **4. 类型安全 `FallbackMode` 枚举（`rust/src/find.rs`）**：替换 `FindConfig.fallback: String`，提供链式构造器并同步更新 `rust/tests/`。
- [ ] **5. 清零非测试代码全部 `.unwrap()`（`rust/src/**`）**：消除 `rust/src/find.rs:262`、`rust/src/interval.rs:294,312`、`rust/src/keysig.rs:57,63`、`rust/src/chord.rs:138`、`rust/src/fifth.rs:57` 共 7 处非测试 `.unwrap()`，并补齐专项单测。

### 明确不做（Non-goals）

- **不改** `typescript/**`、`go/**`、`spec/**`、`ts-dev/**`、`static-data/**` 与 `rust/src/data/gen_*.rs`。
- 不提前实现 `parse_chord_symbol` / `format_chord_symbol` / `score_chroma`（待 `ts-001` 产出黄金向量后由 Wave 3 `port-001` 1:1 移植）。

### 验收门禁

- `exdevai verify rust` → rc=0
- `exdevai verify rust -- cargo test --features serde` → rc=0
- `exdevai verify rust -- cargo clippy --all-targets --features serde -- -D warnings` → rc=0
- `exdevai check` → rc=0
- `exdevai scope handoffs/active/rust-001-ergonomics-error-prelude-serde.md` → rc=0

### 决策边界

- 若发现必须修改 `spec/`、`exdevai.toml` 或 `rust/src/data/gen_*.rs`，立即停手置 `status: BLOCKED` 并在下方 `RECEIPT` 写明等裁决。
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
