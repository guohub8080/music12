# 09 · 工程规范

> 本章摘录 AGENTS.md 的 normative 部分；操作细节以 AGENTS.md 为准。

## 1. 目录结构

```
typescript/    TS 库本体（发布 npm 的就是它）
go/            Go 移植（module github.com/guohub8080/music12/go/v5；零第三方依赖）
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

1. 开发在 refactor/vX.Y 分支；提交遵循 Conventional Commits（中文，正文写清动机与验证结果）。
2. 发布：切 main → git merge --squash 压缩成一个提交（正文按「特性/修复/文档/结构/验证」
   分组）→ 打注解 tag vX.Y.Z（与 npm 版本一致）→ 开发分支不删，改名存档。
3. **默认每次对话/任务完成后 commit 当前未提交的所有改动**：显式 `git add` 写锁内文件，
   提交信息遵循 Conventional Commits（中文，正文写清动机与验证结果）。
4. **完成后绝对禁止执行 git push 或任何推送远程的命令**——只允许在用户明确说
   「push」时执行；任何情况下不得自动推送、不得顺带推送、不得推完 main 顺手推别的分支。

---

## 6. Rust 与 Go 移植工程契约（v5.1 规范草案）

> 状态：**规范草案（spec-001）**，含 `[待用户裁决 D7]`；Wave 2 (`rust-001`) 与 Wave 3 (`port-001`)
> **必须**严格遵循本节契约，不得偏离。

### 6.1 零第三方依赖原则与可选 Feature 边界

1. **默认零依赖铁律（必须）**：`rust/Cargo.toml` 在默认配置（`default = []`）下**禁止**引入任何第三方依赖
   （`cargo tree --manifest-path rust/Cargo.toml` 仅含 `music12` 自身）；`go/go.mod` 同样**禁止**任何第三方模块依赖。
2. **Rust 纯可选 `serde` Feature（`[待用户裁决 D7]`）**：
   - **选项 A（推荐）**：允许在 `rust/Cargo.toml` 增加纯可选 feature：
     ```toml
     [features]
     default = []
     serde = ["dep:serde"]

     [dependencies]
     serde = { version = "1", features = ["derive"], optional = true }
     ```
     仅在消费端显式开启 `features = ["serde"]`（如 Tauri 2 IPC 命令）时才参与编译，默认构筑 100% 零依赖；
   - **选项 B（绝对零依赖，含 optional）**：`rust/Cargo.toml` 彻底不声明 `serde`，由上层 App 自行编写 DTO 转换。

### 6.2 Rust Crate 公共接口契约（`rust/src/`）

1. **根模块与 `prelude`（`rust/src/lib.rs`）**：
   - **必须**保留全部既有 `pub mod *` 声明以保证子模块路径兼容；
   - 新增 `pub mod prelude` 并在根部 `pub use` 高频类型与函数：
     - 核心实体：`Note`, `Interval`, `IntervalType`, `Chord`, `Scale`, `CircleOfFifths`
     - 查找与低音：`find_chord`, `find_by_hash`, `find_by_scale_hash`, `get_bass_piano_key_id`,
       `is_inversion`, `slash_display`, `FindConfig`, `FallbackMode`, `ChordReading`, `FindResult`,
       `ScaleHashOptions`, `ScaleHashReading`, `SetEntity`, `PcsetResult`
     - 错误与工厂：`Music12Error`, `ChordError`, `IntervalError`, `InvalidNote`,
       `factory::{get_note, get_interval, get_chord, get_scale}`
     - Wave 3 补齐：`parse_chord_symbol`, `ParsedChordSymbol`, `ParsedChordKind`,
       `format_chord_symbol`, `simplify_chord`, `format_chord_degree`,
       `score_chroma`, `find_chord_weighted`, `ChromaScoreConfig`, `ChromaChordCandidate`, `WeightedMidiNote`。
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
   - `rust/src/data/types.rs`（非生成文件，手写类型定义）中全部结构体与枚举（`NoteData`, `IntervalData`,
     `IntervalRef`, `ScoreDisplay`, `ChordFormulaData`, `ScaleModeData`, `SpecialSetData`,
     `ScaleDegreeSpelling`, `ScaleSpellingRow`, `ScaleInstance`, `FifthData`, `HashEntry`,
     `MaskedChordEntries`, `SpellingNote`, `Spelling`, `ScaleHashEntry`, `MaskedScaleEntries`,
     `PcsetNameEntry`, `NearestChordData`）**必须**派生 `Debug, Clone, Copy, PartialEq`；
   - 运行时公开类型（`FindConfig`, `FallbackMode`, `ChordReading`, `FindResult`, `ScaleHashOptions`,
     `ScaleHashReading`, `SetEntity`, `PcsetResult`, `KeyTonic`, `KeyPoint`, `OriginChordInfo`,
     `TransformResult`, `IntervalEntry`, `EqualOptions` 等）**必须**派生 `Debug, Clone, PartialEq`；
   - 若 D7 采纳可选 `serde` feature：所有拥有所有权的公开类型派生 `Serialize, Deserialize`；
     含 `&'static` 引用的借用视图类型（`HashEntry`, `ChordReading`, `ScaleHashEntry`, `ScaleHashReading` 等）
     派生 `Serialize`。
4. **去字符串化枚举 `FallbackMode`**：
   - `FindConfig.fallback` 从 `String` 改为 `#[derive(Debug, Clone, Copy, PartialEq, Eq, Default)] pub enum FallbackMode { #[default] None, Pcset }`；
   - `FindConfig` 提供链式构造器（`FindConfig::new().strict(bool).root(i32).fallback(FallbackMode)`）。
5. **零 `.unwrap()` 纪律**：
   - `rust/src/**` 非测试代码**禁止**出现 `.unwrap()`（对齐 `exdevai` `rust-no-unwrap` 规则）；
   - `rust-001` 必须清零现有 7 处非测试 `.unwrap()`：`rust/src/find.rs:262`、`rust/src/interval.rs:294,312`、
     `rust/src/keysig.rs:57,63`、`rust/src/chord.rs:138`、`rust/src/fifth.rs:57`。
6. **热路径性能要求（Wave 3）**：
   - `score_chroma(chroma: &[f32; 12], cfg: &ChromaScoreConfig)` 与 `bass_chroma: Option<&[f32; 12]>`
     直接接收定长数组引用，在栈上完成归一化与模板遍历，直接读取静态 `data::CHORD_FORMULAS`，
     **禁止**在单帧循环中构造 `Chord` 实例或临时 `HashMap`。

### 6.3 Go 移植命名契约（Wave 3）

- 维持 `go/go.mod` 零第三方依赖；
- `go/chord` 新增：`ParseChordSymbol(symbol string) (ParsedChordSymbol, error)`、
  `ParsedChordToChord(parsed ParsedChordSymbol) (*Chord, error)`、
  `FormatChordSymbol(input FormatChordInput, opts *FormatChordOptions) (string, error)`、
  `SimplifyChord(input FormatChordInput, level int) (SimplifiedChord, error)`、
  `FormatChordDegree(input FormatChordInput, key KeyContext, opts *FormatDegreeOptions) (string, error)`；
- `go/find` 新增：`ScoreChroma(chroma [12]float64, cfg *ChromaScoreConfig) ([]ChromaChordCandidate, error)`、
  `FindChordWeighted(notes []WeightedMidiNote, cfg *ChromaScoreConfig) ([]ChromaChordCandidate, error)`。

### 6.4 跨语言黄金测试向量 Schema（`test/vectors/api-v51-vectors.json`）

沿用现有 `test/vectors/golden-vectors.json` 顶层数组结构，单条记录**必须**遵循以下 Schema：

```json
{
  "id": "parseChordSymbol-001",
  "module": "Chord | Find",
  "fn": "parseChordSymbol | formatChordSymbol | simplifyChord | formatChordDegree | scoreChroma | findChordWeighted",
  "input": {},
  "output": {},
  "expectError": false,
  "errorContains": "",
  "tolerance": 1e-6
}
```

- `expectError: true` 时，`output` 省略，三语言**必须**返回错误/抛异常（`errorContains` 仅作语义参考，不强制逐字耦合，除非 spec 显式规定）；
- `scoreChroma` / `findChordWeighted` 用例携带 `tolerance: 1e-6`，三语言对拍时候选顺序（`rootPianoKeyId`, `formulaId`）**必须** 100% 精确一致，浮点字段（`score`, `matchedEnergy`, `extraEnergy`, `coverage`）绝对误差**必须** `<= tolerance`；
- Wave 2 (`ts-001`) 产出的 `test/vectors/api-v51-vectors.json` **应**至少覆盖：
  - `parseChordSymbol` ≥ 40 例（MIREX/Harte、流行/爵士、`music12` 公式名如 `Cmaj3#5`、`6/9`、括号动词继承、`C5`、`N.C.`、非法输入错误用例）；
  - `formatChordSymbol` ≥ 24 例（大/小调号、升/降/mixed/pianoKeySymbol、转位、ASCII vs score、special-set）；
  - `simplifyChord` ≥ 16 例（Level 0–3 典型矩阵）；
  - `formatChordDegree` ≥ 16 例（大/小调、顺阶/离调/三全音、Roman vs Nashville、转位）；
  - `scoreChroma` / `findChordWeighted` ≥ 24 例（纯三和弦、七和弦、2 音强力和弦、8+ 音带噪声、低音通道转位消歧、全零向量、非法输入错误用例）。

