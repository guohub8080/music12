---
id: rust-001-ergonomics-error-prelude-serde
status: DRAFT
owner: worker-rust001
base_commit: 5f0ac34
depends_on:
  - ts-001-v51-api-and-vectors
platforms_required:
  - any
writable_paths:
  - rust/**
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

- **所属波次**：**Stage 3（Rust 后置同步单，当前 `status: DRAFT`，严格依赖 Stage 2 `ts-001` 完工结单后解锁）**。
- **并行约束**：与同阶段 `go-001-v60-data-and-api-parity`（写锁 `go/**`）写锁 100% 不相交，可先后或并行认领。

### 目标

在 Stage 2 TypeScript 权威实现与两套黄金向量（`golden-vectors.json` + `api-v60-vectors.json`）全部就绪后，一次性完成 `music12 v6.0.0` Rust Crate 升级：同步 `v6.0` 烘焙数据表、落地 `spec/09 §6` 工程底座（`prelude`、统一 `Music12Error`、`FallbackMode`、`Debug/Clone/PartialEq`、默认零依赖 + 纯可选 `serde` feature、零 `.unwrap()`），并 1:1 移植全部 `v6.0` 新 API，跑通全量黄金向量零偏差对拍。

### 施工规格与任务清单

- [ ] **1. 同步 `v6.0` Rust 烘焙数据与版本号（`rust/Cargo.toml` + `rust/src/data/`）**：
  - 将 `rust/Cargo.toml` 版本更新为 `6.0.0`；
  - 从 TS 已编译产物刷新 `rust/src/data/gen_*.rs`（注意若生成器顺带触碰了 `go/data/`，提交前 `git checkout -- go/` 确保不越界写锁），并为 `rust/src/data/types.rs` 补齐 `Debug, Clone, Copy, PartialEq`（及 `cfg_attr(feature = "serde", derive(Serialize))`）。
- [ ] **2. Rust 工程人体工学底座升级（`spec/09 §6.1–§6.2`）**：
  - 根模块保留 `pub mod *` 并补齐 `pub mod prelude` 与顶层 `pub use`；
  - 新增 `rust/src/error.rs` 统一 `Music12Error`（实现 `Display + std::error::Error` 与 `From`），收敛 `Result<_, String>`；
  - `FindConfig.fallback` 升级为 `FallbackMode` 枚举并提供链式构造器；
  - 接入 `[features] default = []`、`serde = ["dep:serde"]`（验证默认零外部依赖）；
  - 清零 `rust/src/` 全部非测试 `.unwrap()`。
- [ ] **3. 1:1 移植 18 骨架 `Chord` 模型、`v6.0` 新 API 与黄金向量对拍（`rust/src/**` + `rust/tests/**`）**：
  - 落地 `SkeletonId`（18 项枚举）与 `TriadSkeletonId`（6 项枚举），`Chord::new(root, skeleton: SkeletonId)`（隐藏 97 预置词表）、`.set(...)`、`.ext(9|11|13)`、`.to_skeleton()`、`.to_triad_skeleton()`、`Chord::from_symbol`；
  - 移植 `parse_chord_symbol`、`parsed_chord_to_chord`、`format_chord_symbol`、`simplify_chord`、`format_chord_degree`、`score_chroma(&[f32; 12], ...)`（栈上零多余堆分配）与 `find_chord_weighted`；
  - 加载 `test/vectors/golden-vectors.json` 与 `test/vectors/api-v60-vectors.json` 全量对拍 100% 通过。

### 明确不做（Non-goals）

- **不改** `typescript/**`、`ts-dev/**`、`go/**`、`spec/**`、`test/**`。

### 验收门禁

- `exdevai verify rust` → rc=0
- `exdevai verify rust -- cargo test --features serde` → rc=0
- `exdevai verify rust -- cargo clippy --all-targets --features serde -- -D warnings` → rc=0
- `exdevai check` → rc=0
- `exdevai scope handoffs/active/rust-001-ergonomics-error-prelude-serde.md` → rc=0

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
