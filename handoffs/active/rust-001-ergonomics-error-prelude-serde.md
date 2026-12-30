---
id: rust-001-ergonomics-error-prelude-serde
status: READY_FOR_REVIEW
owner: rust-exec
base_commit: "f885a71"
depends_on:
  - ts-002-v60-full-ts-pipeline-and-portdata
platforms_required:
  - any
writable_paths:
  - rust/**
readonly_specs:
  - AGENTS.md
  - spec/README.md
  - spec/01-core-concepts.md
  - spec/04-chord.md
  - spec/05-scale.md
  - spec/06-find.md
  - spec/07-key-signature.md
  - spec/08-data-pipeline.md
  - spec/09-engineering.md
  - spec/10-industrial-gaps.md
  - test/vectors/golden-vectors.json
  - test/vectors/api-v60-vectors.json
  - handoffs/archive/ts-002-v60-full-ts-pipeline-and-portdata.md
---

## 1. ORDER（仅 Planner / 人类可写，Worker 只读）

### 波次与并发说明

- **所属波次**：**Wave 3（Rust `v6.0.0` 全量移植与工程底座升级单，在 Wave 2 `ts-002` 刷新 `rust/src/data/**` 与两套黄金测试向量落盘后认领施工）**。
- **并行约束**：与同波次 `go-001-v60-data-and-api-parity`（写锁 `go/**`）写锁 100% 不相交，可完全并行施工；`rust/src/data/gen_*.rs`（已删 `gen_scale_instances.rs` 与 `gen_nearest_chords.rs`，新增 `gen_scale_profiles.rs`）已由 `ts-002` 生成就绪，**禁止**重跑跨目录 `generatePortData.ts` 以免触碰 `go/data/**`。

### 目标

严格遵循 `spec/04`、`spec/05`、`spec/06` 与 `spec/09 §6.1–§6.2, §6.4` 定稿契约，一次性完成 `music12 v6.0.0` Rust Crate 升级：落地工程底座（`prelude`、统一 `Music12Error`、`FallbackMode`、全公开类型 `Debug/Clone/PartialEq`、默认零依赖 + 纯可选 `serde` feature、非测试代码零 `.unwrap()`），完整移植和弦三层镜像架构（18 `SkeletonId` → `Chord` → `ChordSpelling` + 四阶段 `parse_chord_symbol`）、音阶三层架构（45 `ScaleMode` + 63 `ScaleProfile` → `Scale` → `ScaleSpelling`）、查找原位/低音真值、对偶包含关系反查（`find_notes_in_chords` + 7 档 `ScaleScope` `find_notes_in_scales`）、输出零胶水直通格式化与栈上 `score_chroma` / `find_chord_weighted`，并通过 `golden-vectors.json` 与 `api-v60-vectors.json` 全量 13 类黄金向量零偏差对拍。

### 施工规格与任务清单

- [x] **1. Rust `v6.0.0` 工程人体工学底座、可选 `serde` 与零 `.unwrap()`（`rust/Cargo.toml` + `rust/src/{lib.rs,error.rs,prelude.rs,data/types.rs}`，对齐 `spec/09 §6.1–§6.2`）**：
  - 将 `rust/Cargo.toml` `version` 更新为 `"6.0.0"`，接入纯可选序列化支持：`[features] default = []`, `serde = ["dep:serde"]` 与 `[dependencies] serde = { version = "1", features = ["derive"], optional = true }`（验证默认配置 `cargo tree --manifest-path rust/Cargo.toml` 零第三方依赖）；
  - 为 `rust/src/data/types.rs` 全部结构体与枚举确认/补齐 `#[derive(Debug, Clone, Copy, PartialEq)]` 与 `#[cfg_attr(feature = "serde", derive(serde::Serialize))]`；为所有拥有所有权的运行时公开类型派生 `Debug, Clone, PartialEq` + `#[cfg_attr(feature = "serde", derive(serde::Serialize, serde::Deserialize))]`，为含 `&'static` 引用的借用视图类型（`HashEntry`, `ChordReading`, `ScaleHashEntry`, `ScaleHashReading` 等）派生 `#[cfg_attr(feature = "serde", derive(serde::Serialize))]`；
  - 新建 `rust/src/error.rs`：定义 `#[derive(Debug, Clone, PartialEq, Eq)] #[non_exhaustive] pub enum Music12Error`（`InvalidNote`, `Chord(ChordError)`, `Interval(IntervalError)`, `ChordParse { position: usize, reason: String }`, `InvalidInput(String)`, `NotFound(String)`, `TheoreticalKey(String)`），实现 `Display + std::error::Error` 及 `From<ChordError | IntervalError | InvalidNote>`，将 `find.rs`、`scale.rs`、`keysig.rs`、`fifth.rs` 等公开函数返回值从 `Result<_, String>` 收敛为 `Result<_, Music12Error>`；
  - 在 `rust/src/lib.rs` 保留全部既有 `pub mod *`，新增 `pub mod error; pub mod prelude;` 并按 `spec/09 §6.2.1` 在根部与 `prelude` 中 `pub use` 高频核心实体、查找函数、错误、工厂与 `v6.0` 新 API；
  - 彻底清零 `rust/src/**` 非测试代码中的全部 `.unwrap()`。

- [x] **2. 和弦三层镜像架构（18 `SkeletonId` → `Chord` → `ChordSpelling`）与四阶段符号解析器（`rust/src/{chord.rs,chordformula.rs,derive_tags.rs,factory.rs}`，对齐 `spec/04 §1–§9`）**：
  - 公开 `#[derive(Debug, Clone, Copy, PartialEq, Eq, Hash)] pub enum SkeletonId`（18 项：`Maj3, Min3, Dim3, Aug3, Sus2, Sus4, Maj6, Min6, Maj7, Dom7, Min7, HalfDim7, Dim7, MinMaj7, Dom7Sus2, Dom7Sus4, Maj7Sus2, Maj7Sus4`）与 `TriadSkeletonId`（6 项），同步 `derive_tags.rs`（含 `maj3add2`/`min3add2` 的 `"add"` 标签）与 `decompose_interval_panel` 规范分解；
  - **第二层 `Chord`**：`Chord::new(root_piano_key_id: u8, skeleton: SkeletonId) -> Result<Self, Music12Error>` 与 `factory::get_chord(step, alter, skeleton: SkeletonId)` **严格只接收 18 项 `SkeletonId`**（对新建入口隐藏 97 预置词表）；实现 `.set(...)`（支持单修饰与切片/多修饰顺序无关写入，同度冲突返回 `Err`）、`.ext(9 | 11 | 13)`（纯三音/挂留骨架调用返回 `Err`）、`.set_sus(2 | 4)`、`.set_omit(...)`、`.unset(...)`、`.clear_decorations()`、`.to_skeleton()`、`.to_triad_skeleton()`、`matched_formula_id()`、`score_symbol()`、`cn_name()`、`key_mask()`、`degree_to_piano_key_id()` 以及从 `root_piano_key_id` 起向上单调递增合成 MIDI 的 `.find(...)`；**彻底移除**旧第二层盲拼方法（`get_notes_list` / `get_root_notes` / `simple_description`）；
  - **第三层 `ChordSpelling`**：定义 `ChordDegreeNote`（`degree`, `step`, `alter`, 整数七进制进位 `octave_offset = ((root_step_idx + degree - 1) / 7) as i8`, `piano_key_id: u8`）与 `ChordSpelling`（`root_step`, `root_alter`, `notes`, `degree_notes`, `natural_notes_num`, `altered_notes_num`, `single_altered_num`, `double_altered_num`, `alter_sum`, `abs_alter_sum`, `is_theoretical`, `enharmonic_root`）；在 `Chord` 上实现 `get_spellings(&self) -> Vec<ChordSpelling>`（**枚举 17 个 `is_normal` 标准根音**）、`get_preferred_spelling(&self, prefer: Option<&str>) -> ChordSpelling`（默认 `"flat"`）、`get_spelling(&self, step: &str, alter: Option<i8>) -> Result<ChordSpelling, Music12Error>`（**接受全部 35 个 `|root_alter| <= 2` 根音**，键位不符或任一度触发 `|alter| >= 3` 返回 `Err(Music12Error::Chord(...))` 并附同键合法等音建议）及 `spelling_to_notes(spelling: &ChordSpelling, root_octave: i8) -> Result<Vec<Note>, Music12Error>`；
  - **四阶段组合式解析器**：实现 `parse_chord_symbol(symbol: &str) -> Result<ParsedChordSymbol, Music12Error>`、`parsed_chord_to_chord(&ParsedChordSymbol) -> Result<Option<Chord>, Music12Error>`、`Chord::from_symbol(symbol: &str) -> Result<Chord, Music12Error>`（完整支持 Harte 25 shorthand 与度数低音、Pop/Jazz Unicode 规范化与括号修饰词流、97 规范公式 ID、`power` `C5`、`no_chord` `N.C.`、`unknown` `X`、模糊 `alt` 显式报错）。

- [x] **3. 音阶三层架构（45 `ScaleMode` + 63 `ScaleProfile` → `Scale` → `ScaleSpelling`）（`rust/src/{scalemode.rs,groups.rs,scale.rs,factory.rs}`，对齐 `spec/05 §1–§10`）**：
  - **第一层 `ScaleMode` & `ScaleProfile`**：消费 `data::SCALE_MODES`（45 唯一结构，7 槽 `degree_intervals` / `degree_semitones` / `base_key_mask`）与 `data::SCALE_PROFILES`（63 张档案卡），公开 `pub enum ScaleDegreeRole { Tonic, Characteristic, Leading, Pillar, Normal, Passing }`、`ScaleSystem`、`ScaleProfile`、`ScaleDegreeProfile`、`resolve_scale_mode_id`、`get_scale_profiles`、`get_scale_profile_by_id`、`get_scale_mode_by_tags`、`get_scale_mode_meta_by_id`（兼容 45 结构 ID、63 档案 ID 及 `"MELODIC_MINOR"` / `"MELODIC_MINOR_DESCENDING"` / `"MELODIC_MAJOR_ASCENDING"` 便利别名）；
  - **第二层 `Scale`**：`Scale::new(root_piano_key_id: u8, mode_or_profile_id: &str) -> Result<Self, Music12Error>` 纯模 12 加法与 `rotate(base_key_mask, root)` 实时合成（零 `gen_scale_instances` 依赖）；公开 `root_piano_key_id`、`scale_mode_id`（恒为 45 唯一 ID）、`profile_id`（63 档案 ID）、`mode()`、`profile()`、`profiles()`、`mode_name()`、`tonic_quality()`、`piano_key_ids()`、`piano_key_ids_sorted()`、`key_mask()`、`degree_to_piano_key_id()`、`piano_key_id_to_degree()`、`degree_alterations()`、度数查询、跨八度 `get_note_by_interval_num`、递增 MIDI 顺阶和弦 `get_scale_degree_chord3/7` 及 `chord3_of_degrees_list` / `chord7_of_degrees_list`；移除旧第二层变音统计属性与散装拼写方法；
  - **第三层 `ScaleSpelling`**：定义 `ScaleDegreeNote` 与 `ScaleSpelling`（含 `natural_notes_num`, `altered_notes_num`, `single_altered_num`, `double_altered_num`, `alter_sum`, `alter_direction_sum`, `abs_alter_sum`, `key_signature`, `accidentals`, `is_theoretical`, `enharmonic_root`），在 `Scale` 上实现 `get_spellings(&self) -> Vec<ScaleSpelling>`（**枚举 21 个 `|root_alter| <= 1` 根音并以 `is_normal` 标准根音优先作为第 0 排序键**）、`get_preferred_spelling(&self, prefer: Option<&str>) -> ScaleSpelling`、`get_spelling(&self, step: &str, alter: Option<i8>) -> Result<ScaleSpelling, Music12Error>`（接受全部 35 个 `|root_alter| <= 2` 根音，任一度 `|alter| >= 3` 返回 `Err(Music12Error::TheoreticalKey(...))` 并附同键合法等音建议）。

- [x] **4. 查找原位真值、对偶包含关系反查、输出层零胶水直通与栈上 Chroma 引擎（`rust/src/{find.rs,notes.rs,pcset.rs}`，对齐 `spec/06 §1–§10`）**：
  - **非负正模与 `find_chord` 原位真值**：MIDI 取模与 `get_bass_piano_key_id` 统一采用 `((x % 12) + 12) % 12`；`FindConfig` 升级为 `{ is_strict: bool, root_piano_key_id: Option<u8>, only_root_position: bool, fallback: FallbackMode }` 并提供链式构造器 `FindConfig::new().strict(...).root(...).only_root_position(...).fallback(...)`；`ChordReading` 统一 `root_piano_key_id` / `root_piano_key_symbol` 并携带客观真值 `bass_piano_key_id: u8`、`is_root_position: bool`、`is_inversion: bool`；`pcset.rs` 移除对 `gen_nearest_chords` 的依赖，直接基于 `data::CHORD_FORMULAS` 的 `base_key_mask` 位旋转 12 根音计算最近和弦；
  - **对偶包含反查与 7 档 `ScaleScope`**：实现 `find_notes_in_chords`（默认 `"skeletons"` 18 骨架 + `power5` 共 228 项，支持 `"all"` / `formula_ids`、单音自动去自身根音、`include_own_root`、`exclude_roots`）与支持 7 档 `pub enum ScaleScope { Major, Minor, MajorMinor, Diatonic, Western, Pentatonic, All }`（单值或 `&[ScaleScope]` 并集，默认 `MajorMinor`，热度前置 540 条位掩码池 + `limit` 短路退出）的 `find_notes_in_scales`；升级 `find_by_scale_hash`（消费精简 `SCALE_HASH`，支持 `ScaleScope` 并提供 `Scale::get_spellings()` 拼写）与 `find_scale_by_degree_positions`（`root_piano_key_id: u8` + `ScaleScope`）；**正式移除**旧碎片函数 `find_note_degree_in_all_scales`、`find_note_degree_in_scale`、`are_notes_in_scale`；
  - **输出层与零胶水直通**：实现 `format_chord_symbol`、`simplify_chord`（Level 0–3 对齐 18 `SkeletonId` / 6 `TriadSkeletonId`，无根哨兵返回 `Err`）、`format_chord_degree`（Roman/Nashville，`delta=6` 三全音性质分流），为 `Chord`、`&ChordReading`、`&NotesInChordResult`、`&ChromaChordCandidate`、`&SimplifiedChord`、`&ParsedChordSymbol` 提供 `From`/`Into` `FormatChordInput`（或 `ChordDisplayTarget`）零胶水直通转换；
  - **栈上热路径 Chroma 打分**：实现 `score_chroma(chroma: &[f32; 12], cfg: &ChromaScoreConfig)`（`bass_chroma: Option<&[f32; 12]>`，栈上完成归一化与静态 `data::CHORD_FORMULAS` 遍历，单帧零 `Chord` 构造与零 `HashMap` 分配）与 `find_chord_weighted`（完整对齐 5 档预设默认 `Standard51` 与 5 级确定性并列决胜序）。

- [x] **5. 全量黄金向量对拍与单元/集成测试（`rust/tests/**`）**：
  - 更新 `rust/tests/*.rs` 既有测试适配 `v6.0.0` 新签名；
  - 在 `rust/tests/parity.rs`（及 `v60_vectors.rs`）中全量加载 `../test/vectors/golden-vectors.json` 与 `../test/vectors/api-v60-vectors.json`，逐条验证全部 13 类 `fn`（含 `expectError` 与 `scoreChroma`/`findChordWeighted` `1e-6` 浮点容差及候选顺序 100% 精确一致），并新增 `--features serde` 序列化往返测试。

### 明确不做（Non-goals）

- **不改** `typescript/**`、`ts-dev/**`、`go/**`、`spec/**`、`test/**`、`documents/**`、`AGENTS.md`。

### 验收门禁

- `exdevai verify rust` → rc=0（`cargo fmt --check` + `cargo clippy --all-targets -- -D warnings` + `cargo test` 全绿）
- `exdevai verify rust -- cargo test --features serde` → rc=0
- `exdevai verify rust -- cargo clippy --all-targets --features serde -- -D warnings` → rc=0
- `exdevai verify rust -- cargo tree` → 确认默认配置零第三方依赖
- `exdevai check` → rc=0
- `exdevai scope handoffs/active/rust-001-ergonomics-error-prelude-serde.md` → rc=0

### 决策边界

- 行为分歧严格以 **TS 实测与两套黄金向量** 为最高裁决；若发现黄金向量或 `rust/src/data/gen_*.rs` 数据异常需改上游 TS，禁止越界，立即置 `status: BLOCKED` 并在 `RECEIPT` 写明等上游修复。
- 严禁修改 `AGENTS.md` 或执行 `git push`；临时文件一律放 `dev_temp/`（严禁写 `/tmp`）。

## 2. RECEIPT（仅 Worker 填报）

- **交付提交**：`a2ebdee`
- **跨平台验收矩阵**：

| 平台 | 运行环境 | 验收 commit | 门禁结果 | 结论 |
|---|---|---|---|---|
| any | Linux x86_64, rustc 1.100.0, cargo 1.100.0 | `a2ebdee` | `exdevai verify rust` rc=0 (`cargo fmt --check` + `cargo clippy --all-targets -- -D warnings` + `cargo test` 67/67 PASS)；`exdevai verify rust -- cargo clippy --all-targets --features serde -- -D warnings` rc=0；`exdevai verify rust -- cargo test --features serde` rc=0 (69/69 PASS，含全量 owned 往返 + borrowed 视图序列化)；`exdevai verify rust -- cargo tree` rc=0 (`music12 v6.0.0` 默认零第三方依赖)；`golden-vectors.json` 2,040/2,040 PASS + `api-v60-vectors.json` 252/252 PASS（全部 13 类 `fn` + `1e-6` 容差）；`rg '\.unwrap\(' rust/src/` 0 命中；`exdevai check` 6/6 PASS | PASS |

- **写锁自检**：交付提交 `a2ebdee` 仅改动 37 个路径且 100% 落在 `rust/**` 写锁内（预提交钩子 `暂存区写锁自检通过: 37 个已暂存路径`；并发波次工作区含 `go-exec` 尚未提交的 `go/**` 变更，故整树 `exdevai scope` 待 `go-exec` 提交归位后复跑即可 `rc=0`）。
- **交付摘要**：
  - **工程人体工学底座**：`rust/Cargo.toml` 升至 `6.0.0`，新增 `default = []` / `serde = ["dep:serde"]`；新建 `rust/src/error.rs`（`#[non_exhaustive] pub enum Music12Error`）与 `rust/src/prelude.rs`；全公开类型与 `data/types.rs` 派生 `Debug/Clone/PartialEq` 及可选 `serde`；`rust/src/**` 非测试代码零 `.unwrap()` / 零 `.expect()`。
  - **和弦三层镜像与四阶段解析**：`rust/src/{chordformula.rs,chord.rs,chord_parse.rs,derive_tags.rs,factory.rs}` 落地 18 `SkeletonId` / 6 `TriadSkeletonId`、`Chord::new(root, SkeletonId)` / `factory::get_chord`、`set`/`ext`/`set_sus`/`set_omit`/`unset`/`to_skeleton`/`to_triad_skeleton`、第三层 `ChordSpelling`（17 常规根 + 35 全根 + 整数 `octave_offset` + `|alter|>=3` 抛错附等音建议 + `spelling_to_notes`）、四阶段 `parse_chord_symbol` / `parsed_chord_to_chord` / `Chord::from_symbol`。
  - **音阶三层架构**：`rust/src/{scalemode.rs,groups.rs,scale.rs}` 消费 45 `SCALE_MODES` + 63 `SCALE_PROFILES`，落地 `ScaleDegreeRole`/`ScaleSystem`/别名解析、零巨表实时合成 `Scale::new`（递增 MIDI 顺阶和弦）、第三层 `ScaleSpelling`（21 候选 `is_normal` 首位排序 + 35 全根 + `|alter|>=3` `TheoreticalKey` 附等音建议）。
  - **查找、对偶反查、输出直通与栈上 Chroma**：`rust/src/{find.rs,pcset.rs,notes.rs,chord_format.rs,chroma.rs}` 统一 `rem_euclid(12)` 非负正模、`FindConfig` 链式构造器 + `FallbackMode`、`ChordReading` 客观低音/原位真值、轻量位掩码 `find_pcset`、`find_notes_in_chords` + 7 档 `ScaleScope` `find_notes_in_scales` + 精简 `find_by_scale_hash`、`ChordDisplayTarget` 全链路零胶水直通（`format_chord_symbol` / `simplify_chord` / `format_chord_degree`）与栈上热路径 `score_chroma(&[f32; 12], ...)` / `find_chord_weighted`。
- **待裁决 / 阻塞项**：无。
- **建议上游同步的规则或 Spec 变更**：仓库根 `Cargo.toml` 为 `[workspace] members = ["rust"]`，在 `rust/` 执行 `cargo` 时会自动刷新仓库根 `Cargo.lock`（不在本单 `rust/**` 写锁内，已按写锁边界恢复未提交；`rust/Cargo.lock` 已随 `a2ebdee` 同步至 `6.0.0`），建议在 Wave 4 `release-001` 封板或合入阶段同步更新根 `Cargo.lock`。
