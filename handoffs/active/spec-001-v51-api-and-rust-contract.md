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

- **所属波次**：**Wave 1（唯一立即可领，`status: OPEN`；Spec-First 先定规范再写实现）**。
- **门控关系**：本单关闭并经人类审阅确认后，才通过 `exdevai handoff close spec-001-v51-api-and-rust-contract --unlock-dependents` 放行 Wave 2 实现单（`ts-001` 与 `rust-001`）以及后续 Wave 3（`port-001`）。
- **架构铁律**：严格遵守 `spec/01 §4` 与 `spec/10 §4` 的**身份与拼写两层分离**原则——所有新增能力一律定位于纯函数输入解析层、输出格式化层与权重打分层，**禁止**破坏 `pianoKeyId` 身份模型或改动既有 97 公式 / 5 张烘焙哈希表的数据不变量。

### 目标

先在 `spec/` 中钉死 `music12 v5.1` 面向开源扒谱/抓和弦 App（及 TS/Rust/Go 三语言对齐）的全部行为契约、数学公式、错误语义、Rust 工程接口约束与黄金向量 Schema，不碰一行实现代码；将所有存在歧义的设计决策集中显式化，待人类拍板签字后再进入代码实施。

### 施工规格与任务清单

- [x] **1. 和弦符号解析规范（更新 `spec/04-chord.md` / 新增对应专节）**：
  - 精确定义 `parseChordSymbol` 的输入语法矩阵：
    - **MIREX / Harte / ChordFormer 语法**（`C:maj`、`F#:min7/C#`、`Bb:dim7`、`G:sus4(b7)`、`A:min/3`、`N`/`X`）；
    - **流行 / 爵士标准记谱**（`C`、`Cm`、`Cmaj7`、`CΔ7`、`C7`、`Cm7`、`C6`、`Cm6`、`C69`、`Cdim`、`C°7`、`Cm7b5`、`Cø7`、`Caug`、`C+`、`Csus2`、`Csus4`、`C7sus4`、`Bb7b9`、`F#m7b5/C`、`C/E`、`Cmaj7(omit5)`、`Cadd9`、`C5`、`N.C.`）；
  - 明确歧义裁决规则（如 `Cdim`→`dim3` vs `C°7`→`dim7`、Harte 低音为音名 vs 度数数字、大小写与空格规范化、`C5` 强力和弦与 `N.C.` 的结构化表达、非法输入的错误类型与错误码）；
  - 钉死返回数据结构与 `Chord` 实例桥接契约（不把强力和弦/`N.C.` 硬塞进 3–7 音公式表）。
- [x] **2. 输出层格式化、简化档与级数记谱规范（更新 `spec/06-find.md` 与 `spec/10-industrial-gaps.md`）**：
  - **`formatChordSymbol`**：定义传统音名 + 调号拼写上下文（`prefer: "sharp" | "flat" | "pianoKeySymbol"` 或 `keySignature`），明确等音拼写优先级、变换记号渲染顺序、转位斜杠尾巴与既有 `slashDisplay` 的向后兼容边界；
  - **`simplifyChord`（Level 0–3）**：以确定性映射表形式钉死四档输出投影规则（基于既有公式 `tags` 体系，不改身份）；
  - **`formatChordDegree`（Roman / Nashville）**：钉死大/小/调式上下文下的主音相对度数、大小写/变音前缀（`♭II`、`♯IV°`、`V7`、`b7`）、转位低音记法与非顺阶和弦拼写规则。
- [x] **3. 连续权重 / Chroma 模板打分规范（更新 `spec/06-find.md`）**：
  - 钉死 `scoreChroma(chroma[12], config)` 与 `findChordWeighted(notes, config)` 的输入校验（长度必须 12、有限非负数、全零输入行为）、模板构建方式（直接复用既有 97 公式 + 可选 2 音强力和弦 `[0, 7]`）、打分公式（匹配能量、未匹配/多余音惩罚、根音/低音偏置权重）、确定性并列决胜顺序（score → tier → cost → rootPianoKeyId → formulaId）以及 2 音 / 8+ 音纵切窗口行为。
- [x] **4. Rust / Go 工程移植契约与三语言黄金向量 Schema（更新 `spec/09-engineering.md` 与 `spec/README.md`）**：
  - 明确 Rust Crate 的公共表面契约：根部 `pub use` + `prelude` 列表、统一 `Music12Error` 枚举变体与既有错误类型兼容策略、类型安全 `FallbackMode`、公共类型 `Debug/Clone/PartialEq` 派生清单、**默认零依赖（`default = []`）+ 纯可选 `serde` feature** 的移植边界裁决、以及非测试代码零 `.unwrap()` 硬约束；
  - 明确 Go 端对应导出命名与零依赖约定；
  - 钉死跨语言黄金测试向量 `test/vectors/api-v51-vectors.json` 的 JSON Schema（字段、浮点容差、错误用例结构），供 Wave 2（`ts-001`）生成、Wave 3（`port-001`）消费。
- [x] **5. 汇总待拍板决策清单**：
  - 按 `spec/README.md` 维护规则 4，把需要用户最终裁决的乐理/API 边界问题（标注「待用户裁决」占位）集中列在 `RECEIPT` 中，供人类一次性审阅签字。

### 明确不做（Non-goals）

- **不改任何代码与数据文件**：禁止触碰 `typescript/**`、`rust/**`、`go/**`、`test/**`、`ts-dev/**`、`static-data/**`、`package.json`、`Cargo.toml`。
- 不在未获用户裁决前自行把未定案规则标成「用户裁决 YYYY-MM-DD」。

### 验收门禁

- `exdevai verify docs` → rc=0
- `exdevai check` → rc=0
- `exdevai scope handoffs/active/spec-001-v51-api-and-rust-contract.md` → rc=0

### 决策边界

- 若需要修改 `spec/` 之外的任何文件（包括 `AGENTS.md`），立即停手置 `status: BLOCKED` 并在下方 `RECEIPT` 写明等裁决。
- 严禁执行 `git push`；临时草稿一律放 `dev_temp/`。

## 2. RECEIPT（仅 Worker 填报）

- **交付提交**：`5edc82e`
- **跨平台验收矩阵**：

| 平台 | 运行环境 | 验收 commit | 门禁结果 | 结论 |
|---|---|---|---|---|
| any | `linux/amd64` | `5edc82e` | `exdevai verify docs` / `exdevai check` / `exdevai scope` → `rc=0` | PASS |

- **写锁自检**：`exdevai scope` → `rc=0`（全部变更位于 `spec/**` + 本工单）
- **待裁决 / 阻塞项（D1–D7，待人类拍板后写回裁决日期并 `handoff close` 解锁 Wave 2）**：
  - **D1 (`spec/04 §9.3`) `X` 未知哨兵**：选项 A（推荐）返回 `kind: "unknown"` 区分模型拒识与 `N.C.`；选项 B 抛 `ChordError`。
  - **D2 (`spec/04 §9.3`) `Cmaj3#5` 等可精确匹配公式的归约**：选项 A（推荐）规范折叠为 `formulaId: "aug3", transforms: {}`（`C+`≡`Caug`≡`Cmaj3#5`）；选项 B 保留字面基座 `formulaId: "maj3", transforms: { sharp: [5] }` + `canonicalFormulaId: "aug3"`。
  - **D3 (`spec/04 §9.3`) `7alt` 语义**：是否映射到单一代表公式（如 `dom7#5#9`），还是拒绝并要求显式变音（避免猜测）。
  - **D4 (`spec/06 §9.1`) 无 `keyContext` 时默认黑键拼写偏好**：选项 A（推荐）`"mixed"`（`C♯/E♭/F♯/A♭/B♭`）；选项 B `"flat"`。
  - **D5 (`spec/06 §9.3`) 三全音级数 (`delta=6`) 拼写**：选项 A（推荐）按性质分流（减/半减/小→`♯iv`，大/属→`♭V`）；选项 B 固定（大调 `♯IV` / 小调 `♭V`）。
  - **D6 (`spec/06 §10.3`) `scoreChroma` 默认词表预设**：选项 A（推荐）`"standard51"`；选项 B `"pop14"`；选项 C `"all97"`。
  - **D7 (`spec/09 §6.1`) Rust 纯可选 `serde` feature**：选项 A（推荐）允许 `optional = true`、`default = []`（默认零依赖）；选项 B 彻底不声明 `serde`。
- **建议上游同步的规则或 Spec 变更**：
  - 本次已顺手在 `spec/04-chord.md`、`spec/06-find.md` 与 `spec/README.md` 修正 v5.0.0 P2 合入后遗留的两处计数偏差（88→97 公式、114→117 special-sets）。
