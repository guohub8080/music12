# 09 · 工程规范

> 本章摘录 AGENTS.md 的 normative 部分；操作细节以 AGENTS.md 为准。

## 1. 目录结构

```
typescript/    TS 库本体（发布 npm 的就是它）
go/            Go 移植（module github.com/guohub8080/music12/go/v6；零第三方依赖）
rust/          Rust 移植（Cargo crate music12；默认零第三方依赖）
static-data/   编译产物 JSON（只读这份，永不手改；gitignore，构建时生成）
ts-dev/        TS 开发工具：数据生成器脚本 + raw-static/ 数据源头（手改、带注释）
test/          单元测试（test/unit）+ 黄金向量（test/vectors）
documents/     人类可读的分章文档
spec/          行为规范（本目录）
handoffs/      exdevai 工单流转区（active / archive）
```

- 顶层目录**必须**装实际内容；只有一个模块时**禁止**再套空架子（xxx/typescript/）。

## 2. 短路径别名（四处同步）

tsconfig.json paths、vite.lib.config.ts、vitest.config.ts、vite.config.ts 四处 alias
**必须**保持一致。现有：@note @interval @scale @chord @chord-formula @scale-mode
@circle-of-fifths @find @pianokey @key-signature @common/* @factory @static-data/*
@music12/*。新增目录时四处一起加。

npm 子路径导出（package.json exports）与之对齐：note interval scale chord
chord-formula find radix circle-of-fifths factory pianokey scale-mode key-signature。

## 3. 依赖与代码纪律

1. 工具库**只用 es-toolkit**（运行时依赖另含 chinese-numbering）；**禁止** lodash
   （代码与注释都不出现该词）。
2. predicate / compat 划分：isXxx 谓词从 es-toolkit/predicate 导（isString isNumber
   isBoolean isFunction isNil isNotNil isUndefined 等）；仅 predicate 没有的才用
   es-toolkit/compat（isArray isObject defaultTo values keys toPairs range uniq clamp
   sum isEmpty 等）。一个文件两类都用时分两行。
3. **类型判断绝对禁止 typeof**——一律 predicate 的 isXxx。
4. **空值比较禁止 === undefined / !== undefined / === null / !== null**——一律
   isNil / isNotNil（类型守卫；**禁止** !isNil(x)，用 isNotNil(x)；可直传 filter(isNotNil)）。
5. **空值默认禁止 ?? 和 ||**——用 compat 的 defaultTo(x, 默认值)。
6. **主动赋空值用 void 0**——禁止直接写 undefined（类型标注里的 | undefined 不受限）。
7. 新代码一律子路径导入 es-toolkit；触碰旧文件时顺手迁移根导入。
8. **TypeScript 类型命名铁律（必须，用户裁决 2026-12-24）**：
   - 所有导出的对象结构/接口类型**必须**命名为 `I_PascalCase`（满足 `^I_[A-Z][A-Za-z0-9]*$`，如 `I_NoteDegree`、`I_ScaleIntervalPanel`、`I_ModeMetaObj`、`I_FifthCircle`）；
   - 所有导出的联合/字面量/元组/标量别名类型**必须**命名为 `T_PascalCase`（满足 `^T_[A-Z][A-Za-z0-9]*$`，如 `T_ChordTag`、`T_ScaleMode`、`T_ChordFormulaId`、`T_SkeletonId`、`T_ChordIntervalNum`）；
   - 缩写词统一按 `PascalCase` 书写（写 `Id` **禁止**写全大写 `ID`）；**禁止**无下划线前缀（如 `INoteDegree`）、小写 `t_` 前缀（如 `t_scaleMode`）或无前缀裸类型名（如 `ChordTag`）。

## 4. 验证（结构/数据改动后必跑）

```
exdevai verify ts     # TS typecheck + 单元测试全量
exdevai verify rust   # cargo fmt + clippy -D warnings + cargo test
exdevai verify go     # go vet + go test
exdevai check         # 治理与内置硬约束
```

任何一个红了就**禁止**提交。改动涉及数据或目录时，额外确认生成器重跑零差异
（幂等，见 spec/08 §1）。改动数据消费逻辑后，跑 ts-dev/verify/verifyScales.ts 兜底。

## 5. 分支、提交与推送纪律

1. 日常演进在 `dev`（或 `refactor/vX.Y`）分支推进；三端施工顺序遵循 **先定 `spec/` → 再落地 TypeScript 与数据烘焙 → 最后同步 Rust 与 Golang**；提交遵循 Conventional Commits（中文，正文写清动机与验证结果）。
2. 发布：切 main → git merge --squash 压缩成一个提交（正文按「特性/修复/文档/结构/验证」
   分组）→ 打注解 tag vX.Y.Z（与 npm 版本一致）→ 开发分支保留存档。
3. **默认每次对话/任务完成后 commit 当前未提交的所有改动**：显式 `git add` 写锁内文件，
   提交信息遵循 Conventional Commits（中文，正文写清动机与验证结果）。
4. **完成后绝对禁止执行 git push 或任何推送远程的命令**——只允许在用户明确说
   「push」时执行；任何情况下不得自动推送、不得顺带推送、不得推完 main 顺手推别的分支。

---

## 6. Rust 与 Go 移植工程契约（v6.0 定稿，用户裁决 2026-12-24）

> 状态：**定稿**；TypeScript 先行落地并产出黄金向量后，Rust 与 Go 移植单**必须**严格遵循本节契约。

### 6.1 零第三方依赖原则与可选 Feature 边界（用户裁决 2026-12-24）

1. **默认零依赖铁律（必须）**：`rust/Cargo.toml` 在默认配置（`default = []`）下**禁止**引入任何第三方依赖
   （`cargo tree --manifest-path rust/Cargo.toml` 仅含 `music12` 自身）；`go/go.mod` 同样**禁止**任何第三方模块依赖。
2. **Rust 纯可选 `serde` Feature（必须）**：`rust/Cargo.toml` 提供纯可选序列化支持：
   ```toml
   [features]
   default = []
   serde = ["dep:serde"]

   [dependencies]
   serde = { version = "1", features = ["derive"], optional = true }
   ```
   仅在消费端显式开启 `features = ["serde"]`（如 Tauri 2 IPC 命令）时才参与编译。

### 6.2 Rust Crate 公共接口契约（`rust/src/`）

1. **根模块与 `prelude`（`rust/src/lib.rs`）**：
   - **必须**保留全部既有 `pub mod *` 声明以保证子模块路径结构清晰；
   - 新增 `pub mod prelude` 并在根部 `pub use` 高频类型与函数：
      - 核心实体：`Note`, `Interval`, `IntervalType`, `Chord`, `ChordSpelling`, `ChordDegreeNote`, `SkeletonId`, `TriadSkeletonId`, `Scale`, `ScaleSpelling`, `ScaleDegreeNote`, `CircleOfFifths`
      - 查找与低音：`find_chord`, `find_by_hash`, `find_by_scale_hash`, `find_notes_in_chords`, `find_notes_in_scales`, `get_bass_piano_key_id`,
        `is_inversion`, `slash_display`, `FindConfig`, `FallbackMode`, `ChordReading`, `FindResult`,
        `ScaleScope`, `ScaleHashOptions`, `ScaleHashReading`, `SetEntity`, `PcsetResult`
      - 错误与工厂：`Music12Error`, `ChordError`, `IntervalError`, `InvalidNote`,
        `factory::{get_note, get_interval, get_chord, get_scale}`
      - v6.0 新 API：`parse_chord_symbol`, `parsed_chord_to_chord`, `ParsedChordSymbol`, `ParsedChordKind`,
        `spelling_to_notes`, `format_chord_symbol`, `simplify_chord`, `format_chord_degree`,
        `score_chroma`, `find_chord_weighted`, `ChromaScoreConfig`, `ChromaChordCandidate`, `WeightedMidiNote`。
   - **18 骨架强类型构造与三层 `Chord → ChordSpelling` 契约（必须，对齐 `spec/04 §1–§5`）**：
     - 第一层 `ChordFormulaData` 注入 `base_key_mask: u16`（及双射骨架元数据），**删除 `gen_nearest_chords.rs`**（`find_notes_in_chords` 与 `find_pcset` 直接从静态 `data::CHORD_FORMULAS` 位旋转 12 根音内存构建轻量索引）；
     - 公开 `#[derive(Debug, Clone, Copy, PartialEq, Eq, Hash)] pub enum SkeletonId`（18 项：`Maj3, Min3, Dim3, Aug3, Sus2, Sus4, Maj6, Min6, Maj7, Dom7, Min7, HalfDim7, Dim7, MinMaj7, Dom7Sus2, Dom7Sus4, Maj7Sus2, Maj7Sus4`）与 `TriadSkeletonId`（6 项）；
     - 第二层 `Chord::new(root_piano_key_id: u8, skeleton: SkeletonId) -> Result<Self, Music12Error>` 与 `factory::get_chord(step, alter, skeleton: SkeletonId)` **只接收 18 项 `SkeletonId`**，将内部 97 预置词表对新建入口隐藏；提供 `Chord::from_symbol(symbol: &str) -> Result<Self, Music12Error>`、`.set(...)`、`.ext(9|11|13)`、`.to_skeleton()`、`.to_triad_skeleton()`、`key_mask()`、`degree_to_piano_key_id()`，并移除旧第二层等音盲拼方法（`get_notes_list` / `get_root_notes` / `simple_description`）；
     - 第三层 `ChordSpelling`：提供 `get_spellings(&self) -> Vec<ChordSpelling>`、`get_preferred_spelling(&self, prefer: Option<&str>) -> ChordSpelling`（默认 `"flat"`）、`get_spelling(&self, step: &str, alter: Option<i8>) -> Result<ChordSpelling, Music12Error>`（键位不符或任一度触发 `|alter| >= 3` 时返回 `Err(Music12Error::Chord(...))` 并附同键合法等音建议）及 `spelling_to_notes(spelling: &ChordSpelling, root_octave: i8) -> Result<Vec<Note>, Music12Error>`。
2. **统一错误类型 `Music12Error`（`rust/src/error.rs`）**：
   - **必须**定义 `#[derive(Debug, Clone, PartialEq, Eq)] #[non_exhaustive] pub enum Music12Error`，
     实现 `std::fmt::Display` 与 `std::error::Error`：
     - `InvalidNote`
     - `Chord(ChordError)`
     - `Interval(IntervalError)`
     - `ChordParse { position: usize, reason: String }`
     - `InvalidInput(String)`
     - `NotFound(String)`
     - `TheoreticalKey(String)`
   - 为既有 `ChordError`、`IntervalError`、`InvalidNote` 实现 `From<...> for Music12Error`；
   - 将 `find.rs`、`scale.rs`、`keysig.rs`、`fifth.rs` 等公开函数返回值从 `Result<_, String>` 收敛为
     `Result<_, Music12Error>`，同时保持 `Display` 文本与 TS 既有断言消息语义一致。
3. **公共类型 Derive 清单**：
   - `rust/src/data/types.rs`（手写类型定义）中全部结构体与枚举**必须**派生 `Debug, Clone, Copy, PartialEq`；
   - 运行时公开类型（`ChordSpelling`, `ChordDegreeNote`, `ScaleSpelling`, `ScaleDegreeNote`,
     `FindConfig`, `FallbackMode`, `ChordReading`, `FindResult`, `ScaleHashOptions`,
     `ScaleHashReading`, `SetEntity`, `PcsetResult`, `KeyTonic`, `KeyPoint`, `OriginChordInfo`,
     `TransformResult`, `IntervalEntry`, `EqualOptions` 等）**必须**派生 `Debug, Clone, PartialEq`；
   - 开启 `feature = "serde"` 时：所有拥有所有权的公开类型派生 `Serialize, Deserialize`；
     含 `&'static` 引用的借用视图类型（`HashEntry`, `ChordReading`, `ScaleHashEntry`, `ScaleHashReading` 等）
     派生 `Serialize`。
4. **去字符串化枚举 `FallbackMode` 与原位/低音真值契约（对齐 `spec/06 §1–§2`，用户裁决 2026-12-30）**：
   - `FindConfig.fallback` 从 `String` 改为 `#[derive(Debug, Clone, Copy, PartialEq, Eq, Default)] pub enum FallbackMode { #[default] None, Pcset }`；
   - `FindConfig` 字段为 `{ is_strict: bool, root_piano_key_id: Option<u8>, only_root_position: bool, fallback: FallbackMode }`，并提供链式构造器（`FindConfig::new().strict(bool).root(u8).only_root_position(bool).fallback(FallbackMode)`）；
   - `HashEntry` 根音字段统一为 `root_piano_key_id: u8`、`root_piano_key_symbol: &'static str`；`find_chord` 返回的 `ChordReading` 携带客观真值 `bass_piano_key_id: u8`、`is_root_position: bool`（`root_piano_key_id == bass_piano_key_id`）、`is_inversion: bool`（`!is_root_position`）；
   - `format_chord_symbol`、`simplify_chord`、`format_chord_degree` 支持接收 `Chord`、`FormatChordInput`（或由 `&ChordReading` / `&NotesInChordResult` / `&ChromaChordCandidate` / `&ParsedChordSymbol` `From`/`Into` 零胶水转换）；
   - 对齐 `spec/05 §1–§8` 与 `spec/06 §5–§6`：
     - 音阶全面落地三层架构，**删除 `gen_scale_instances.rs`（870 KB）**，仅保留第一层 45 个唯一 `ScaleModeData`（含 7 槽 `degree_semitones`、`base_key_mask: u16`）+ 63 张 `ScaleProfile`（`pub enum ScaleDegreeRole { Tonic, Characteristic, Leading, Pillar, Normal, Passing }`、`tendency_to: Option<u8>`、`label: Option<&'static str>`）与精简版 `gen_scale_hash.rs`；
     - 第二层 `Scale::new(root, mode_or_profile_id)` 纯模 12 加法合成（移除第二层错位升降号统计），提供第三层下探 `get_spellings()`、`get_preferred_spelling(prefer)`、`get_spelling(step, alter)` → `Result<ScaleSpelling, Music12Error>`（任一度 `|alter| >= 3` 返回 `Music12Error::TheoreticalKey` 并附同键合法等音建议）；
     - 音阶查找统一支持 7 档 `pub enum ScaleScope { Major, Minor, MajorMinor, Diatonic, Western, Pentatonic, All }`（支持单值或 `&[ScaleScope]` 组合，`find_notes_in_scales` 默认 `MajorMinor` 并基于轻量位掩码连续池实现）；退役旧碎片函数 `find_note_degree_in_all_scales` / `find_note_degree_in_scale` / `are_notes_in_scale`，`find_scale_by_degree_positions` 返回结构体根音字段统一为 `root_piano_key_id: u8`。
5. **零 `.unwrap()` 纪律**：
   - `rust/src/**` 非测试代码**禁止**出现 `.unwrap()`（对齐 `exdevai` `rust-no-unwrap` 规则），清零现有 7 处非测试 `.unwrap()`。
6. **热路径性能要求**：
   - `score_chroma(chroma: &[f32; 12], cfg: &ChromaScoreConfig)` 与 `bass_chroma: Option<&[f32; 12]>`
     直接接收定长数组引用，在栈上完成归一化与模板遍历，直接读取静态 `data::CHORD_FORMULAS`，
     **禁止**在单帧循环中构造 `Chord` 实例或临时 `HashMap`。

### 6.3 Go 移植命名契约

- 维持 `go/go.mod` 零第三方依赖，模块路径随 major 版本升级为 `github.com/guohub8080/music12/go/v6`；
- `go/chord` 同步升级为三层镜像架构，**删除 `go/data/gen_nearest_chords.go`**（第一层 `ChordFormulaData` 注入 `BaseKeyMask uint16`，`go/find` 的 `FindNotesInChords` 与 `findPcset` 直接从 `data.ChordFormulas` 位旋转 12 根音构建轻量内存池）：第一层公开 18 个 `SkeletonId` 与 6 个 `TriadSkeletonId` 类型常量；第二层 `chord.New(root int, skeleton SkeletonId) (*Chord, error)`（对新建入口隐藏 97 预置词表，移除旧第二层等音盲拼 `GetNotesList` / `GetRootNotes` / `SimpleDescription`，新增 `KeyMask` / `DegreeToPianoKeyId`）、`FromSymbol(symbol string) (*Chord, error)`、`Set`、`Ext`、`ToSkeleton`、`ToTriadSkeleton`、`ParseChordSymbol(symbol string) (ParsedChordSymbol, error)`、`ParsedChordToChord(parsed ParsedChordSymbol) (*Chord, error)`；第三层新增 `GetSpellings() []ChordSpelling`、`GetPreferredSpelling(prefer string) ChordSpelling`、`GetSpelling(step string, alter *int) (ChordSpelling, error)`（`|alter| >= 3` 返回 `error` 并附同键合法等音建议）及 `SpellingToNotes(spelling ChordSpelling, rootOctave int) ([]*note.Note, error)`；
- `go/scalemode` 与 `go/scale` 同步升级为三层架构，**删除 `go/data/gen_scale_instances.go`（785 KB）**：第一层 45 唯一 `ScaleModeId` + 63 `ScaleProfile`（公开 `ScaleDegreeRole` 常量 `RoleTonic / RoleCharacteristic / RoleLeading / RolePillar / RoleNormal / RolePassing`、`ResolveScaleModeId`、`GetScaleProfiles`、`GetScaleProfileById`）；第二层 `scale.New(root int, modeOrProfileId string)` 纯琴键合成；第三层 `GetSpellings() []ScaleSpelling`、`GetPreferredSpelling(prefer string) ScaleSpelling`、`GetSpelling(step string, alter *int) (ScaleSpelling, error)`；
- `go/find` 根音字段统一为 `RootPianoKeyId` / `RootPianoKeySymbol`，`FindConfig` 升级为 `{ IsStrict bool; RootPianoKeyId *int; OnlyRootPosition bool; Fallback string }`，`ChordFindResult` 携带 `BassPianoKeyId int`、`IsRootPosition bool`、`IsInversion bool`；新增/升级对偶包含关系反查 `FindNotesInChords` 与 `FindNotesInScales`（支持 7 档 `ScaleScope` 常量 `ScopeMajor / ScopeMinor / ScopeMajorMinor / ScopeDiatonic / ScopeWestern / ScopePentatonic / ScopeAll` 及切片并集，默认 `ScopeMajorMinor`，采用轻量位掩码池；退役旧 `FindNoteDegreeInAllScales` / `FindNoteDegreeInScale` / `AreNotesInScale`，同步 `FindScaleByDegreePositions` 返回字段 `RootPianoKeyId`）；并新增 `FormatChordSymbol`、`SimplifyChord`、`FormatChordDegree`、`ScoreChroma`、`FindChordWeighted`。

### 6.4 跨语言黄金测试向量 Schema（`test/vectors/api-v60-vectors.json`）

沿用现有 `test/vectors/golden-vectors.json` 顶层数组结构，单条记录**必须**遵循以下 Schema：

```json
{
  "id": "parseChordSymbol-001",
  "module": "Chord | Scale | Find",
  "fn": "chordSkeleton | chordSpelling | parseChordSymbol | scaleProfile | scaleSpelling | findChord | findNotesInChords | findNotesInScales | formatChordSymbol | simplifyChord | formatChordDegree | scoreChroma | findChordWeighted",
  "input": {},
  "output": {},
  "expectError": false,
  "errorContains": "",
  "tolerance": 1e-6
}
```

- `expectError: true` 时，`output` 省略，三语言**必须**返回错误/抛异常；
- `scoreChroma` / `findChordWeighted` 用例携带 `tolerance: 1e-6`，三语言对拍时候选顺序（`rootPianoKeyId`, `formulaId`）**必须** 100% 精确一致，浮点字段绝对误差**必须** `<= tolerance`；
- TypeScript 实施单须同步刷新 `test/vectors/golden-vectors.json`（匹配 `v6.0` 18 骨架模型、和弦与音阶镜像三层架构、`rootPianoKeyId` 统一命名与规范化后的 97 内部词典 ID / `scoreDisplay`）并生成 `test/vectors/api-v60-vectors.json`（总计 ≥ 120 条跨模块黄金向量，覆盖骨架构建、叠置、双层剥离、`chordSpelling` 第三层七进制拼写与跨八度 `octaveOffset` / 变音统计 / `≥3` 重升降超界抛错、`scaleProfile` 中西音级 `role`/`passing`/`tendencyTo`、`scaleSpelling` 第三层升降统计与 `≥3` 重升降超界抛错、`findChord` 原位/转位/负音高、`findNotesInChords` / `findNotesInScales` 7 档 `scope` 与单音去自身根音、`parse → simplify → format` 直通流水线与 Chroma 打分），供 Rust 与 Go 测试直接消费。
