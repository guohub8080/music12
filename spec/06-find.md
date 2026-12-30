# 06 · 反向查找族规范（Find 模块）

> v4.0 核心架构：**预烘焙哈希直查，运行时零计算**。全部匹配裁决在生成期由
> policy → rules → verdicts 三层保留管线固化进表（spec/08 §4）；运行时只做 O(1) 查表
> 与选项过滤。

## 1. findChord（`typescript/Find/findChord/index.ts`）

### 1.1 签名（v6.0 定稿，用户裁决 2026-12-30）

```ts
export interface I_FindChordConfig {
  /** true = 只返回完全匹配（isExact）；默认 false */
  isStrict?: boolean
  /** 可选：按和弦根音键位（0–11）过滤读法（替代旧版 rootNoteLocation） */
  rootPianoKeyId?: number
  /** true = 仅保留原位读法（isRootPosition === true，即 rootPianoKeyId === bassPianoKeyId）；默认 false */
  onlyRootPosition?: boolean
  /** 无匹配时降级返回集合论身份 */
  fallback?: "pcset"
}

findChord(midiPitchList: number[], config?: I_FindChordConfig): I_FindResult[]
```

- 参数校验：`config?.rootPianoKeyId` 若提供且非 `0..11` 整数，**必须**抛 `RangeError("rootPianoKeyId must be an integer between 0 and 11.")`。

### 1.2 四步管线（必须按序执行）

1. **MIDI → pianoKeyId + 实际最低音**（`midiListToPianoKeys`）：
   - 非数组抛 `"Input must be an array."`
   - 少于 3 个音抛 `"Input must contain at least 3 notes."`
   - 对每个输入值采用**非负正模** `((x % 12) + 12) % 12`（确保跨 `0` 负音高如 `C♭0 = -1` 正确回卷至 `11`，**禁止**使用裸 `x % 12`）；
   - 去重后少于 3 个独立音高类抛 `"Input must contain at least 3 unique notes."`
   - 产出 `sortedPianoKeyIdList`（升序去重）与客观最低音键位 `bassPianoKeyId = ((min(midiPitchList) % 12) + 12) % 12`。
2. **哈希直查**（`findByHash`）：按唯一音高类数量 `K` 路由五张预烘焙哈希表（`K = 3..7`）。
3. **选项过滤 + 低音/转位真值注入**：
   - 若指定 `config?.rootPianoKeyId`，过滤保留 `e.rootPianoKeyId === config.rootPianoKeyId`；
   - 若 `config?.isStrict === true`，过滤保留 `e.isExact === true`；
   - 为每条幸存读法注入客观低音与原位/转位布尔真值：
     - `type: "chord"`
     - `bassPianoKeyId`（`0–11`）
     - `isRootPosition: e.rootPianoKeyId === bassPianoKeyId`
     - `isInversion: e.rootPianoKeyId !== bassPianoKeyId`
   - 若 `config?.onlyRootPosition === true`，过滤保留 `r.isRootPosition === true`。
4. **降级兜底**：当上述过滤后结果为空（例如 `K > 7`，或指定过滤条件后无候选）且 `config?.fallback === "pcset"` 且 `config?.isStrict !== true` 时，返回 `[findPcset(sortedPianoKeyIdList)]`（prime form + 命名 + 最近和弦）；默认不开启时返回空数组 `[]`。

### 1.3 基准行为（v6.0）

| 输入 | 配置 | 输出摘要 |
|---|---|---|
| `[60, 64, 67]` | 默认 | `Cmaj3`（`rootPianoKeyId: 0, bassPianoKeyId: 0, isRootPosition: true, isInversion: false`） |
| `[64, 67, 72]` | 默认 | `Cmaj3`（`rootPianoKeyId: 0, bassPianoKeyId: 4, isRootPosition: false, isInversion: true`） |
| `[60, 64, 67, 69]` | 默认 | `Cmaj6`（`rootPianoKeyId: 0, isRootPosition: true`）与 `Amin7`（`rootPianoKeyId: 9, isRootPosition: false`）双读法并列 |
| `[60, 64, 67, 69]` | `{ onlyRootPosition: true }` | 只留原位读法 `Cmaj6` |
| `[60, 64, 67, 69]` | `{ rootPianoKeyId: 9 }` | 只留 `Amin7`（且如实标记 `bassPianoKeyId: 0, isRootPosition: false, isInversion: true`） |
| `[60, 64, 71]` | 默认 | `B·Phrygian挂留前三音`（set，`rootPianoKeyId: 11, isRootPosition: false`）+ `Cmaj7`（`transform: { omit: 5 }, isRootPosition: true`） |
| `[60, 63, 64]` | 默认 | `C·分叉三和弦`（set，`isChordFormula: false, isRootPosition: true`） |
| `[60, 64]` | 默认 | 抛 `"Input must contain at least 3 notes."` |

### 1.4 两层分工与原位真值裁决（用户裁决 2026-12-30）

`v6.0` 彻底消除旧版 `isRootPosition`「不传根音恒 `false`、传了恒 `true`」的退化语义，严格按输入信息量划分两层职责：

1. **纯音高类集层 `findByHash(pianoKeyIds)`（无八度，`0–11`）**：输入不含音高先后与高低，返回纯身份层 `I_HashResult[]`（保留全部等和弦与 special-set，**不含** `bassPianoKeyId` / `isRootPosition` / `isInversion`）。
2. **带音高 MIDI 层 `findChord(midiPitchList)`（有绝对音高）**：输入本身就确定了客观最低音 `bassPianoKeyId`。库**必须**一方面完整保留全部等和弦与 special-set 读法（**禁止**因低音不是根音就静默丢弃转位读法），另一方面在每条读法上如实给出 `bassPianoKeyId`、`isRootPosition = (rootPianoKeyId === bassPianoKeyId)` 与 `isInversion = !isRootPosition`——这既零猜测，又让消费端一行 `.filter(r => r.isRootPosition)` 或 `{ onlyRootPosition: true }` 即可筛出原位和弦，且任意 `I_ChordFindResult` 可**零转换直通** `formatChordSymbol` / `simplifyChord` / `formatChordDegree`。
3. **低音便利纯函数 `bassUtils`（`getBassPianoKeyId` / `isInversion` / `slashDisplay`）**：保留用于「手里只有纯音高类 `findByHash` 读法 + 外部 `midiPitchList`」或单字母快速调试记谱场景；`getBassPianoKeyId` **必须**同样采用非负正模 `((min(midiPitchList) % 12) + 12) % 12`，`I_BassReadingInput` 字段与 `I_HashEntry` 对齐（`rootPianoKeyId` / `rootPianoKeySymbol`）。

## 2. 哈希表规格（`findByHash`）

### 2.1 表域

五张表按音数 K 路由：`chord-hash-3` … `chord-hash-7`；键集全量
`C(12,3)+C(12,4)+C(12,5)+C(12,6)+C(12,7) = 220+495+792+924+792 = 3223` 键集。
每键集 1–4 条零噪音答案。`K < 3` 或 `K > 7` **必须**返回空数组（不抛错）。

### 2.2 键构造（必须与烘焙侧一致）

```ts
hashKey(ids) = unique(ids) → 数值升序 → map(SYMBOLS) → 字母序排序 → join("")
```

例：`[0, 4, 7]` → symbols `C, E, G` → `"CEG"`；输入顺序无关（内部去重排序）。

### 2.3 条目结构（`I_HashEntry`，v6.0 根音字段统一，用户裁决 2026-12-30）

全库所有根音字段统一命名为 `rootPianoKeyId` / `rootPianoKeySymbol`（退役旧 `pianoKeyIdRoot` / `pianoKeySymbolRoot`）：

| 字段 | 语义 |
|---|---|
| `rootPianoKeyId` | 根音键位 `0–11` |
| `rootPianoKeySymbol` | 根音单字母符号（`C/P/D/Q/E/F/X/G/Y/A/Z/B`） |
| `formulaId` | 内部 97 和弦公式 id 或 set id（`spset-` 前缀） |
| `scoreDisplay` | chord 条目为公式记谱字符串；set 条目为 `{度数: 变化量或数组}` |
| `transform` | 原子化变换分组对象（见 §2.5）；完全命中为 `{}` |
| `cost` | 加权代价（越低越合理） |
| `tier` | `1` 完全命中 … `6` 极端（见 §4） |
| `isChordFormula` | `true`=chord 公式条目 / `false`=special-set 条目（显式布尔，两态都有） |
| `cnName` | 仅 set 条目：中文名 |

### 2.4 结果包装（`I_HashResult` / `I_ChordFindResult`）

- `chordName`：chord 条目 = `rootPianoKeySymbol + formulaId`（如 `"Cmaj3"`）；set 条目 = `rootPianoKeySymbol + "·" + cnName`（如 `"C·分叉三和弦"`）。
- `isExact`：`cost === 0` 且 `transform` 为空对象。
- **惰性 getter**：`chord`（`Chord | null`；set 条目为 `null`）与 `setEntity`（`I_SetEntity | null`；chord 条目为 `null`）——首次访问才构造并缓存，不用实例的消费端零开销。**必须**保持惰性（`findByHash` 是纯查表）。
- `I_ChordFindResult = I_HashResult & { type: "chord"; bassPianoKeyId: number; isRootPosition: boolean; isInversion: boolean }`；
  `I_FindResult = I_ChordFindResult | I_PcsetResult`（判别联合，`type` 字段分流）。

### 2.5 transform schema（`I_HashTransform`）

```ts
type I_HashTransform = Partial<Record<"add" | "omit" | "sharp" | "flat", number | number[]>>
// omit 省略度数 → setOmit(N)；sharp 升半音 → set("#N")；flat 降半音 → set("bN")；add 新增自然度数 → set(N)
```

- `renderTransform(transform)`：显示层记号，`omit5 / ♭2 / ♯7 / add2` 空格连接（数据层不带括号）。
- `restoreChord(entry)`：接收含 `{ rootPianoKeyId, formulaId, transform, isChordFormula? }` 的条目 → `Chord` 实例（构造 + 应用变换，与烘焙分解方案 round-trip 等价）；set 条目返回 `null`。
- `restoreSet(entry)`：接收含 `{ rootPianoKeyId, ... }` 的 set 条目 → `I_SetEntity`。

## 3. special-set 条目

- 同度双音键集（如 [60,63,64] 分叉三和弦 ♭3·♮3）**必须**以 set 条目表达
  （isChordFormula: false），是**一等公民读法而非降级**。
- special-sets 数据源共 **117** 形（v4.0 基线 114 + P2 增六 3 形，全带 forte 编号，ts-dev/raw-static/special-sets.json5）。
- set 条目无 Chord 实例身份（restoreChord 返回 null），消费端用 setEntity getter。

## 4. tier 与 cost（生成期固化，运行时只读）

### 4.1 tier 语义（六级）

| tier | 含义 | 判据（生成期） |
|---|---|---|
| 1 | 完全命中 | cost=0 且零变换 |
| 2 | 预期省略 | cost=0 纯 omit5/omit11 |
| 3 | 自然扩展 | cost≤1（add9/11/13 或属七合法变化） |
| 4 | 组合变换 | cost≤2（多重省略+扩展） |
| 5 | 边缘 | cost≤3（涉及 avoid note） |
| 6 | 极端 | cost>3 |

### 4.2 cost 权重（烘焙裁决，改动需走 bake-rules 重烘焙）

- omit：omit5/omit11 → 0；omit9/omit13 → 0.5；omit3/omit7 → Infinity（guide tones
  不可省）；其他 → 1
- alter：|offset| ≥ 2 → Infinity；属七家族 → 1；非属七 → 3
- add：sus 公式 + add3 → Infinity；|offset| ≥ 2 → Infinity；offset=0 → 0.5；
  属七家族 → 1；其他 → 3
- 命名度数不可省（maj13 omit13 名不副实）；根音必须在输入键集内。

## 5. findByScaleHash（`typescript/Find/notes/findByScaleHash.ts`）

与 chord 侧对偶：完整键集 → 全部客观调式结构读法（45 唯一 `scaleModeId` 体系，每条自带 `profileIds: T_ScaleProfileId[]` 关联全部同构档案卡）。键构造同 §2.2；表为 `scale-hash.json`（126 键集）。

### 5.1 统一音阶冷热分层 `T_ScaleScope` 与 `findByScaleHash` 签名（v6.0 定稿，用户裁决 2026-12-30）

全库音阶查询统一共享 **7 档冷热 `T_ScaleScope` 预设**，且支持传入单个预设或预设数组并集（如 `scope: ["majorMinor", "pentatonic"]`）：

| `T_ScaleScope` | 覆盖唯一结构 ID（`T_ScaleModeId`） | 规模（×12 键） | 定位 |
|---|---|---|---|
| `"major"` | `NATURAL_MAJOR` | 1 × 12 = **12 条** | 单查自然大调（含 `IONIAN` 档案） |
| `"minor"` | `NATURAL_MINOR` | 1 × 12 = **12 条** | 单查自然小调（含 `AEOLIAN` 档案） |
| `"majorMinor"` | `NATURAL_MAJOR`, `NATURAL_MINOR` | 2 × 12 = **24 条** | 自然大小调（**`findNotesInScales` 默认档**） |
| `"diatonic"` | `NATURAL_MAJOR`, `DORIAN`, `PHRYGIAN`, `LYDIAN`, `MIXOLYDIAN`, `NATURAL_MINOR`, `LOCRIAN` | 7 × 12 = **84 条** | 7 个中古（自然）调式 |
| `"western"` | 上述 7 个中古调式 + `HARMONIC_MAJOR`, `HARMONIC_MINOR`, `MELODIC_MINOR_ASCENDING`, `MELODIC_MAJOR_DESCENDING` | 11 × 12 = **132 条** | 西乐完整核心体系（大调三兄弟 + 小调三兄弟 + 中古七调式，11 种音集 100% 互不重复，不含 17 个生僻旋转变体） |
| `"pentatonic"` | `GONG`, `SHANG`, `JUE`, `ZHI`, `YU` | 5 × 12 = **60 条** | 传统中国五声（仅宫商角徵羽，不含雅/清/燕七声） |
| `"all"` | 全部 **45** 个唯一客观音程结构 | 45 × 12 = **540 条** | 全量百科档（每条可通过 `profiles` 展开全部 63 张中西理论档案） |

```ts
export type T_ScaleScope =
  | "major"
  | "minor"
  | "majorMinor"
  | "diatonic"
  | "western"
  | "pentatonic"
  | "all"

findByScaleHash(ids: number[], options?: {
  /** 可选冷热范围预设（单值或数组并集；findByScaleHash 是 O(1) 精确键集直查，默认 "all"） */
  scope?: T_ScaleScope | readonly T_ScaleScope[]
  /** 可选精确限定调式/档案 ID 列表（兼容 45 T_ScaleModeId 与 63 T_ScaleProfileId，提供时优先于 scope） */
  scaleModeIds?: readonly string[]
  /** 排除某音为根音的读法 */
  excludeAsRoot?: number
}): I_ScaleHashResult[]
```

### 5.2 条目结构（`I_ScaleHashEntry`）与拼写复用

- `scale-hash.json` 只落盘纯第二层身份索引（126 键集）：`{ rootPianoKeyId, rootPianoKeySymbol, scaleModeId }`（体积从旧 567 KB 缩减至 ~15 KB）；
- 运行时 `findByScaleHash` 通过第一层 `ScaleMode` 模板与第二层 `Scale` O(1) 组装 `cnName`、`tonicQuality`、`forte`、`tags`、`profileIds`（如 `["NATURAL_MAJOR", "IONIAN", "QING_YUE_GONG", "YA_YUE_ZHI"]`，**不展开为重复读法**）、`pianoKeyIds`、`pianoKeyIdToDegree`、`degreeAlterations`；
- **`spellings: readonly I_ScaleSpelling[]`（惰性 getter）**：直接委托第三层 `scale.getSpellings()`（与 `spec/05 §4.2` 共用同一个 `I_ScaleSpelling` 结构，零重复存储）。

### 5.3 结果包装

`scaleName` = 符号·中文名（如 `"P·自然大调"`）；`profiles` = `getScaleProfiles(scaleModeId)`；惰性 `scale` 与 `spellings` getter（首次访问才构造并缓存）。

实测：`findByScaleHash([0,1,3,5,6,8,10])` 首读法 `"P·自然大调"`（C♯/D♭ 大调键集），
第三层 `spellings` 自动按最简优先给出 `D♭(5♭, alterSum=-5)` 与 `C♯(7♯, alterSum=+7)` 双变体。

### 5.4 输入输出铁律

**输入永远走 pianoKeyId；拼写与文化档案只是输出层信息**——消费端从 `spellings` 与 `profiles` 按上下文自选，
库**禁止**做输入消歧（用户裁决）。

## 6. 音集包含关系对偶反查族（`typescript/Find/notes/`，v6.0 定稿，用户裁决 2026-12-30）

> **核心理念**：在 `pianoKeyId` 一等公民体系下，「查 1 个音」与「查多个音」在数学上完全同构——给定非空客观键集 $S = \{k_1, \dots, k_m\}$（$1 \le m \le 12$），通过 12-bit 位掩码一条位与指令 `(targetMask & inputMask) === inputMask` 找出**同时包含 $S$ 中全部键位**的和弦实例或调式实例，并逐音返回其在该和弦 / 调式中的度数角色与距根音半音距离。和弦与音阶拆分为两个独立对偶纯函数按需调用，且返回对象均采用**轻量元数据 + 惰性实例 getter**，禁止在扫描循环中提前实例化 `Chord` / `Scale`。

### 6.1 统一输入契约与「单音去废话」根音排除规则

```ts
export type T_PianoKeySymbol = "C" | "P" | "D" | "Q" | "E" | "F" | "X" | "G" | "Y" | "A" | "Z" | "B"
/** 接受 0–11 整数 pianoKeyId，或 12 个单字母位置符号（大小写不敏感，如 "c" → "C"） */
export type T_PianoKeyInput = number | string
```

1. **输入归一化（`normalizePianoKeyInputs`）**：
   - `notes` 参数统一签名：`T_PianoKeyInput | readonly T_PianoKeyInput[]`（单音直传如 `0` / `"C"`，或多音数组如 `[0, 4]` / `["C", "E"]`）；
   - **严格校验**：
     - 空数组抛 `RangeError("notes must contain at least 1 piano key.")`；
     - 每个元素**必须**是 `0..11` 整数或 12 单字母位置符号 `C/P/D/Q/E/F/X/G/Y/A/Z/B`（忽略大小写）；任何越界整数或带五线谱升降号的歧义音名（如 `"C#"`、`"Bb"`、`"B#"`、`12`、`-1`）**必须**抛 `RangeError`（五线谱等音拼写如 `B♯`、`D♭♭` 在进入本层前统一坍缩为客观键位 `0` / `"C"`）；
   - 按**首次出现顺序**去重得到 `normalizedIds: number[]`（唯一键数 `K = normalizedIds.length`，`1 <= K <= 12`）与 `inputMask = keyMaskFromIds(normalizedIds)`。
2. **根音排除集合 `excludedRootSet`（两函数完全一致）**：
   - **单音自动去废话**：当去重后唯一键数 **`K === 1`** 且 `options?.includeOwnRoot !== true` 时，**必须**自动将 `normalizedIds[0]` 加入 `excludedRootSet`（排除「C 在以 C 为根音的和弦/音阶里是根音」这类零信息量结果）；
   - **多音默认不排除**：当 **`K >= 2`** 时代表「多音同时满足」（例如 `["C", "E"]` 能有效筛出 `Cmaj3` / `C 自然大调` 并排除 `Cmin3` / `C 自然小调`），默认不把输入音加入排除集；
   - **显式排除叠加**：若提供 `options?.excludeRoots?: readonly T_PianoKeyInput[]`，按同一规则校验归一化后全部并入 `excludedRootSet`（单音与多音均生效）。

### 6.2 `findNotesInChords`（反查音集落在哪些和弦及充当几度音）

```ts
export type T_ChordNotesScope = "skeletons" | "all"

export interface I_FindNotesInChordsOptions {
  /**
   * 候选和弦池范围：
   * - "skeletons"（默认）：18 原子功能骨架 + "power5"（19 × 12 = 228 个核心基础和弦，清爽无高叠噪音）
   * - "all"：内部 97 全量和弦公式（97 × 12 = 1164 个和弦实例）
   */
  scope?: T_ChordNotesScope
  /** 可选：精确限定参与匹配的 chordFormulaId 列表（提供时优先于 scope；含未知公式 ID 抛 RangeError） */
  formulaIds?: readonly string[]
  /** 可选：显式排除的和弦根音数组（支持 pianoKeyId 或 pianoKeySymbol） */
  excludeRoots?: readonly T_PianoKeyInput[]
  /** 单音输入（K === 1）时是否保留以该音自身为根音的和弦（默认 false） */
  includeOwnRoot?: boolean
}

export interface I_NoteInChordMatch {
  pianoKeyId: number
  pianoKeySymbol: T_PianoKeySymbol
  /** 距该和弦根音的正模半音距离：((pianoKeyId - rootPianoKeyId) + 12) % 12（0–11） */
  semitones: number
  /** 该音在和弦公式中的音程性质（"p" | "maj" | "min" | "aug" | "dim" 等） */
  intervalType: T_IntervalType
  /** 该音在和弦公式中的度数（1/2/3/4/5/6/7/9/11/13，如 Am 中 C 为 3、E 为 5） */
  intervalNum: number
}

export interface I_NotesInChordResult {
  rootPianoKeyId: number
  rootPianoKeySymbol: T_PianoKeySymbol
  formulaId: string
  skeletonId: T_SkeletonId | null
  triadSkeletonId: T_TriadSkeletonId | null
  /** rootPianoKeySymbol + formulaId（如 "Amin3"） */
  chordName: string
  /** 该和弦完整音集（度数序） */
  pianoKeyIds: number[]
  /** 按去重后的输入顺序排列，逐音给出在该和弦中的音程角色与半音距离 */
  matchedNotes: I_NoteInChordMatch[]
  /** 惰性构造并缓存的 Chord 实例（power5 返回 null 或对应实例；不访问则零实例化开销） */
  readonly chord: Chord | null
}

findNotesInChords(
  notes: T_PianoKeyInput | readonly T_PianoKeyInput[],
  options?: I_FindNotesInChordsOptions,
): I_NotesInChordResult[]
```

- **零实例巨表依赖（必须）**：旧 `chord-instances.json`（1.3 MB）已随和弦三层架构（`spec/04 §4–§5`）彻底废除；`findNotesInChords` 与 `findPcset` 在模块初始化期直接从第一层 `chord-formulas.json`（97 公式的 `baseKeyMask` 与 `degreeToIntervalMap`）位旋转 12 根音预构建轻量内存位掩码索引池。
- **直通输出层**：`I_NotesInChordResult` 具备 `rootPianoKeyId`、`skeletonId`、`formulaId`，天然是 `I_FormatChordInput` 的结构子类型，任意命中项可直接传入 `formatChordSymbol` / `simplifyChord` / `formatChordDegree`。
- **基准示例**：
  - `findNotesInChords("C")`：自动排除全部 `rootPianoKeyId === 0` 的 C 根音和弦；命中 `Amin3`（`matchedNotes: [{ pianoKeyId: 0, pianoKeySymbol: "C", semitones: 3, intervalType: "min", intervalNum: 3 }]`）、`Fmaj3`（`semitones: 7, p5`）、`Dmin7`（`semitones: 10, min7`）等；
  - `findNotesInChords(["C", "E"])`：默认不排除 C 根音；同时命中 `Cmaj3`（`p1` +0, `maj3` +4）、`Amin3`（`min3` +3, `p5` +7）、`Fmaj7`（`p5` +7, `maj7` +11）等；若传 `{ excludeRoots: ["C"] }` 则排除 `Cmaj3`/`Cmaj7` 等 C 根音结果。

### 6.3 `findNotesInScales`（反查音集落在哪些调式及充当第几级，支持 7 档冷热 `scope` 与轻量位掩码池）

```ts
export interface I_FindNotesInScalesOptions {
  /**
   * 候选调式池冷热范围（默认 "majorMinor" 仅扫 24 条自然大小调，极速零长尾噪音）：
   * 支持传单值（如 "diatonic" | "western" | "pentatonic" | "all"）或数组自由组合（如 ["majorMinor", "pentatonic"]）
   */
  scope?: T_ScaleScope | readonly T_ScaleScope[]
  /** 可选：精确限定调式或档案 ID 列表（兼容 45 T_ScaleModeId 与 63 T_ScaleProfileId；提供时优先于 scope；含未知 ID 抛 RangeError） */
  scaleModeIds?: readonly string[]
  /** 可选：显式排除的调式主音（根音）数组（支持 pianoKeyId 或 pianoKeySymbol） */
  excludeRoots?: readonly T_PianoKeyInput[]
  /** 单音输入（K === 1）时是否保留以该音自身为主音的调式（默认 false） */
  includeOwnRoot?: boolean
  /** 可选：最大返回条数上限（因候选池已按高频前置排序，达到上限可立即 break 短路退出） */
  limit?: number
}

export interface I_NoteInScaleMatch {
  pianoKeyId: number
  pianoKeySymbol: T_PianoKeySymbol
  /** 距该调式主音（根音）的正模半音距离：((pianoKeyId - rootPianoKeyId) + 12) % 12（0–11） */
  semitones: number
  /** 在该调式中的级数（1..7） */
  degree: number
  /** 该音级相对自然大调同度的半音变音偏移（0=自然, 1=♯, -1=♭, 2=𝄪, -2=𝄫） */
  alter: number
}

export interface I_NotesInScaleResult {
  rootPianoKeyId: number
  rootPianoKeySymbol: T_PianoKeySymbol
  /** 45 个唯一客观音程结构 ID 之一 */
  scaleModeId: T_ScaleModeId
  /** 当前激活档案 ID（默认为主档案，若 scaleModeIds 显式指定了某 profileId 如 "YA_YUE_YU" 则切为该档案） */
  activeProfileId: T_ScaleProfileId
  cnName: string
  /** rootPianoKeySymbol + "·" + cnName（如 "A·自然小调" / "D·雅乐羽调式"） */
  scaleName: string
  /** 该唯一结构名下挂载的全部同构档案 ID 与档案卡列表 */
  profileIds: readonly T_ScaleProfileId[]
  profiles: readonly I_ScaleProfile[]
  /** 该调式完整音集（度数序） */
  pianoKeyIds: number[]
  /** 按去重后的输入顺序排列，逐音给出在该调式中的级数、变音与半音距离 */
  matchedNotes: I_NoteInScaleMatch[]
  /** 惰性构造并缓存的 Scale 实例（按 activeProfileId 构造，不访问则零实例化与零拼写表开销） */
  readonly scale: Scale
}

findNotesInScales(
  notes: T_PianoKeyInput | readonly T_PianoKeyInput[],
  options?: I_FindNotesInScalesOptions,
): I_NotesInScaleResult[]
```

- **性能与体积硬约束（必须）**：
  1. **零实例巨表依赖**：旧 `scale-instances.json` 已随三层架构（`spec/05 §1`）彻底废除；`findNotesInScales` 与 `findScaleByDegreePositions` 在模块初始化期直接从第一层 `scale-modes.json`（45 结构）预构建 540 条紧凑第二层位掩码索引（每项仅含 `u16 keyMask = rotate(baseKeyMask, root)` + 12 槽定长度数/变音映射）；
  2. **高频前置连续切片排序**：540 条索引按固定热度梯队排列：`[0..24: majorMinor] → [24..84: diatonic 其余 5 调] → [84..132: western 其余 4 调] → [132..192: pentatonic 5 调] → [192..540: 长尾独立结构]`——不仅单档 `scope` 可直接零拷贝走前缀切片，即使开启 `scope: "all"` 返回结果顶部也永远优先呈现自然大小调与常用调式！
- **基准示例**：
  - `findNotesInScales("C")`（默认 `scope: "majorMinor"`）：仅扫描 24 条自然大小调并自动排除 `C` 根音，极速返回 **12 条**纯净大小调结果（如 `A·自然小调` 中 `C` 为 `degree: 3, alter: -1, semitones: 3`；`G·自然大调` 中 `C` 为 `degree: 4, alter: 0, semitones: 5`）；
  - `findNotesInScales("C", { scope: "diatonic" })`：命中 `B·PHRYGIAN`（`degree: 2, alter: -1, semitones: 1`）、`D·DORIAN`（`degree: 7, alter: -1, semitones: 10`，其 `profiles` 同时带出 `DORIAN` / `YA_YUE_YU` / `QING_YUE_SHANG` / `YAN_YUE_ZHI` 四张档案卡，绝不重复吐出 4 条记录！）；
  - `findNotesInScales(["C", "E"], { scope: ["majorMinor", "pentatonic"] })`：同时在自然大小调与中国传统五声（84 条）中搜索包含 `{C, E}` 的调式。

### 6.4 退役旧碎片接口与 `findScaleByDegreePositions` 升级

- **`v6.0` 正式退役移除**：旧版单音/零散碎片函数 `findNoteDegreeInAllScales`、`findNoteDegreeInScale`、`areNotesInScale`（以及旧类型 `I_NotesInScale`、`I_NoteDegree`、`I_NoteDegreeInScale`）全部退役，由统一的 `findNotesInChords` + `findNotesInScales` 完整替代。
- **保留并升级 `findScaleByDegreePositions(constraints: I_DegreePositionConstraint[], options?: { scope?: T_ScaleScope | readonly T_ScaleScope[]; scaleModeIds?: readonly string[] }): I_ScaleData[]`**：同样复用上述 540 条轻量索引池（支持 `scope` 过滤，默认 `"all"`），返回项 `I_ScaleData` 历史异名 `rootNotePianoKey` 统一正名为 `rootPianoKeyId`（字段：`{ rootPianoKeyId, scaleModeId, profileIds, pianoKeyIds, pianoKeyIdsSorted }`）。

## 7. keyMask 位掩码工具（typescript/common/keyMask/）

12 位键位掩码：keyMaskFromIds / idsFromKeyMask / rotate / isSubsetOf / popcount /
canonicalForm / maskDistance / invertMask / primeFormMask / transposeFamily。
pcset 降级路径、移调家族判断与 `findNotesInChords` / `findNotesInScales` 包含关系过滤**必须**基于该工具，**禁止**重复造轮子。

## 8. 不变量

1. 查询函数除声明的输入校验外**禁止**运行时乐理猜测——一切裁决来自烘焙哈希表与第一层静态模板派生的确定性位掩码索引。
2. 结果顺序 = 烘焙表 / 静态模板衍生索引内确定性顺序，运行时**禁止**非确定性重排。
3. 等和弦并列读法（Cmaj6/Amin7）、对称家族（dim7 四重名）**必须**全部保留。
4. transform 与 chord 实例**必须** round-trip 一致（restoreChord(entry).pianoKeyIds
   与该条目键集一致——生成期 verify-hash 全量校验）。

---

## 9. 输出层格式化、简化档与级数记谱（v6.0 定稿，用户裁决 2026-12-24，承接 spec/10 P4）

> 定位：纯函数输出层（1:N 风格投影），严格落实 `spec/01 §4.2`「18 骨架构造、内部 97 词典与展示字符串分离」，
> **禁止**改动 `pianoKeyId` 身份层或破坏既有 `getBassPianoKeyId` / `isInversion` / `slashDisplay` 契约。

### 9.1 `formatChordSymbol`（调号与拼写偏好驱动的标准记谱）

解决现有 `chordName` 输出 formulaId（`"Cmaj3"`）与 `slashDisplay` 对黑键输出单字母符号
（`"Z7/X"`）在乐谱/App 展示层的可读性问题，并统一大七家族记谱风格。

```ts
export type T_AccidentalPreference = "sharp" | "flat" | "mixed" | "pianoKeySymbol"
export type T_ChordSymbolStyle = "score" | "ascii"
export type T_ChordQualityStyle = "standard" | "short" | "jazz"

export interface I_KeyContext {
  /** 主音键位 0–11，或与 tonicStep+tonicAlter 对应 */
  tonicPianoKeyId: number
  /** 调式家族（决定调号方向与大小调级数表） */
  mode: "major" | "minor"
  /** 可选调号值（-7..+7）；缺省时由 (tonicPianoKeyId, mode) 查实用调号推导 */
  staveAlters?: number
}

export interface I_FormatChordInput {
  rootPianoKeyId: number
  /** 支持直接传 18 骨架 id（配 decorations / transform），power5/special-set 时可为 null */
  skeletonId?: T_SkeletonId | null
  decorations?: I_TransformPanel
  formulaId?: string | null
  /** false = special-set 条目 */
  isChordFormula?: boolean
  cnName?: string
  transform?: I_HashTransform
  /** 显式低音键位 0–11（优先于 midiPitchList） */
  bassPianoKeyId?: number | null
  /** 可选 MIDI 列表，当 bassPianoKeyId 未提供时用 getBassPianoKeyId 计算 */
  midiPitchList?: number[]
}

export type T_ChordDisplayTarget = Chord | I_FormatChordInput | I_ParsedChordSymbol

export interface I_FormatChordOptions {
  /** 黑键拼写偏好（当 keyContext 未提供或未命中调内拼写时使用，默认 "mixed"） */
  prefer?: T_AccidentalPreference
  /** 调性上下文：优先使用该调实用调号方向与调内拼写 */
  keyContext?: I_KeyContext
  /** "score" 使用 ♯/♭/°/ø；"ascii" 使用 #/b/dim/m7b5（默认 "score"） */
  style?: T_ChordSymbolStyle
  /** 大七家族质量风格："standard"→maj7/maj9（默认），"short"→M7/M9，"jazz"→Δ7/Δ9 */
  qualityStyle?: T_ChordQualityStyle
  /** 是否输出 transform 括号后缀（默认 true） */
  includeTransform?: boolean
  /** 当 bassPianoKeyId !== rootPianoKeyId 时是否拼 /低音（默认 true） */
  includeBass?: boolean
}

formatChordSymbol(input: T_ChordDisplayTarget, options?: I_FormatChordOptions): string
```

> **全链路零胶水直通契约（必须，用户裁决 2026-12-30）**：
> - 因 `I_ChordFindResult`（来自 `findChord`）、`I_HashResult`（来自 `findByHash`）、`I_NotesInChordResult`（来自 `findNotesInChords`）、`I_ChromaChordCandidate`（来自 `scoreChroma` / `findChordWeighted`）与 `I_SimplifiedChord`（来自 `simplifyChord`）均具备统一的 `rootPianoKeyId: number` 与 `skeletonId?: T_SkeletonId | null`，它们**天然是 `I_FormatChordInput` 的结构子类型**，无需任何字段重映射即可直传 `formatChordSymbol` / `simplifyChord` / `formatChordDegree`；
> - 当直接传入 `parseChordSymbol` 产出的 `I_ParsedChordSymbol` 时：
>   - `kind === "no_chord"`：`formatChordSymbol` 与 `formatChordDegree` 直接返回 `"N.C."`；
>   - `kind === "unknown"`：`formatChordSymbol` 与 `formatChordDegree` 直接返回 `"X"`；
>   - `kind === "power"`：按 `{ rootPianoKeyId, formulaId: "power5", bassPianoKeyId }` 处理；
>   - `kind === "chord"`：按 `{ rootPianoKeyId, skeletonId, decorations, formulaId, bassPianoKeyId }` 处理（完整保留表外 `decorations` 与斜杠转位低音）。

#### 音名拼写与性质风格规则（必须确定性）

1. **有 `keyContext` 时**：
   - 先确定实用调号 `staveAlters`（若调用方未显式给出，按实用调号最小升降数选取：例如 `tonicPianoKeyId = 10` 大调 → B♭ 大调 `-2`，`tonicPianoKeyId = 6` 大调 → 6♯/6♭ 依 `prefer` 决胜）；
   - 若目标键位属于该调自然音阶，**必须**采用该调音阶内拼写（如 F 大调中键 `10` → `B♭`，G 大调中键 `6` → `F♯`）；
   - 若为调外黑键，按 `staveAlters > 0` 走升号表、`staveAlters < 0` 走降号表、`staveAlters === 0` 走 `prefer`。
2. **无 `keyContext` 时**（默认 `prefer = "mixed"`，用户裁决 2026-12-24），按 `prefer` 查固定 12 键表：
   - `"mixed"`（默认，流行/爵士高频表）：`C, C♯, D, E♭, E, F, F♯, G, A♭, A, B♭, B`（键 1/6 用升，键 3/8/10 用降）
   - `"sharp"`：`C, C♯, D, D♯, E, F, F♯, G, G♯, A, A♯, B`
   - `"flat"`：`C, D♭, D, E♭, E, F, G♭, G, A♭, A, B♭, B`
   - `"pianoKeySymbol"`：`C, P, D, Q, E, F, X, G, Y, A, Z, B`（与旧 `slashDisplay` 兼容）
3. **性质、风格投影与变换拼接**：
   - 若传入 `Chord` 实例、`I_ParsedChordSymbol (kind === "chord")` 或 `{ skeletonId, decorations }`，先通过内部双射表匹配 `matchedFormulaId`（命中则取其 `scoreDisplay`，未命中则取 `Chord.scoreSymbol` 动态后缀）；若传入 `{ formulaId }` 则取该词条 `scoreDisplay`（`maj3` 为空串，`maj3b5` 为 `"(b5)"`，`maj6` 为 `"6"`，`maj7` 为 `"maj7"`）；
   - 按 `qualityStyle` 统一大七前缀（`maj7*` / `maj9*` / `maj11*` / `maj13*`）：`"standard"` 保持 `maj`、`"short"` 将前导 `maj` 替换为 `M`（如 `CM7`、`CM9`、`CM7#11`）、`"jazz"` 将前导 `maj` 替换为 `Δ`（`style === "ascii"` 时 `"jazz"` 降级为 `"short"` `M`）；
   - `style === "ascii"` 时映射 `°→dim`、`°7→dim7`、`ø→m7b5`、`♯→#`、`♭→b`；
   - `formulaId === "power5"`（或 `kind === "power"`）：输出 `<Root>5`；
   - 附加 `transform` 非空且 `includeTransform === true`：按 `renderTransform` 输出括号后缀（如 `Cmaj7(omit5)`）；
   - `isChordFormula === false`（special-set 条目）：输出 `<Root>·<cnName>`；
   - 转位：`includeBass === true` 且 `bassPianoKeyId !== null && bassPianoKeyId !== rootPianoKeyId` 时，
     按同一拼写规则拼 `/<Bass>`。

### 9.2 `simplifyChord`（和弦简化投影档 Level 0–3，与 18 骨架双层阶梯严格对齐）

纯输出投影函数，不修改原对象身份；直接建立在 `spec/04 §1.1` 的 **18 功能骨架（`skeletonId`）** 与 **6 根基骨架（`triadSkeletonId`）** 阶梯之上：

```ts
export type T_SimplifyLevel = 0 | 1 | 2 | 3

export interface I_SimplifiedChord {
  rootPianoKeyId: number
  skeletonId: T_SkeletonId | null
  formulaId: string
  transform: I_HashTransform
  bassPianoKeyId: number | null
}

simplifyChord(input: T_ChordDisplayTarget, level: T_SimplifyLevel): I_SimplifiedChord
```

| 档位 | 目标受众 | 低音与外部变换 | 公式/骨架投影规则（必须确定性） |
|---|---|---|---|
| **0** | 专业扒谱/原谱 | 原样保留 `bassPianoKeyId` 与 `transform` | 原样保留当前和弦（不剥离任何装饰） |
| **1** | 实用弹唱版 | 清除 `bassPianoKeyId` 与 `transform` | 剥离 `9/11/13` 高叠延伸音，保留五度变音（`b5/#5`）与三和弦/挂留附加音：`dom9/11/13*→dom7*`（含 `dom9sus4/13sus4→dom7sus4`、`dom7add13→dom7`）、`maj9/11/13*→maj7*`（含 `maj9#5/13#5→maj7#5`、`maj9b5/13b5→maj7b5`、`maj9sus4/13sus4→maj7sus4`、`maj13sus2→maj7sus2`）、`min9/11/13*→min7*`（`min9b5/min11b5→halfdim7`）、`minmaj9/11/13→minmaj7`、**`maj6add9→maj6`**、**`min6add9→min6`**；保留三和弦、`maj3b5`、`maj3add*`/`min3add*`、`sus2add6`/`sus4add6`、`dom7add6` 与七和弦五度变音 |
| **2** | 中级伴奏版（**18 功能骨架层**） | 清除 `bassPianoKeyId` 与 `transform` | **直接投影至 `skeletonId`（等价于 `chord.toSkeleton()`，对齐 ISMIR `tetrads`）**：全部 97 词条与表外和弦一键剥离全部 `decorations`，收敛至 18 个原子功能骨架（`Cmaj7#11→Cmaj7`、`C69→C6`、`Cm69→Cm6`、`C(b5)→C`、`C6sus4→Csus4`、`C7#5b9→C7`） |
| **3** | 新手极简版（**6 根基三音层**） | 清除 `bassPianoKeyId` 与 `transform` | **直接投影至 `triadSkeletonId`（等价于 `chord.toTriadSkeleton()`，对齐 ISMIR `triads`）**：全部收敛至 6 大三音/挂留根基（`maj3, min3, dim3, aug3, sus2, sus4`；`C6/Cmaj7/C7→C`、`Cm6/Cm7/CmM7→Cm`、`Cø/C°7→C°`、`C+→C+`、`C7sus4→Csus4`；`power5` 保持 `power5`） |

- special-set 条目（`isChordFormula === false`）：`level === 0` 原样保留；`level >= 1` 原样返回不强行篡改非和弦身份。
- `I_ParsedChordSymbol` 的无根音哨兵（`kind === "no_chord" | "unknown"`）：因不存在 `0..11` `rootPianoKeyId`，调用 `simplifyChord` **必须**抛 `ChordError("Cannot simplify non-chord sentinel symbol.")`。

### 9.3 `formatChordDegree`（罗马数字 / Nashville 级数格式化）

```ts
export type T_DegreeNotationSystem = "roman" | "nashville"

export interface I_FormatDegreeOptions {
  system?: T_DegreeNotationSystem   // 默认 "roman"
  style?: T_ChordSymbolStyle        // 默认 "score"
  qualityStyle?: T_ChordQualityStyle // 默认 "standard"
  includeBass?: boolean             // 默认 true
}

formatChordDegree(
  input: T_ChordDisplayTarget,
  keyContext: I_KeyContext,
  options?: I_FormatDegreeOptions,
): string
```

1. **半音差 → 调式相对级数表**（`delta = (rootPianoKeyId - keyContext.tonicPianoKeyId + 12) % 12`）：

| `delta` | 大调 (`major`) 基准级数 | 小调 (`minor`) 基准级数 |
|---|---|---|
| 0 | `I` / `1` | `I` / `1` |
| 1 | `♭II` / `b2` | `♭II` / `b2` |
| 2 | `II` / `2` | `II` / `2` |
| 3 | `♭III` / `b3` | `III` / `3` |
| 4 | `III` / `3` | `♯III` / `#3` |
| 5 | `IV` / `4` | `IV` / `4` |
| 6 | 按性质分流：`min/dim/halfdim`→`♯IV`/`#4`；其余→`♭V`/`b5` | 按性质分流：`min/dim/halfdim`→`♯IV`/`#4`；其余→`♭V`/`b5` |
| 7 | `V` / `5` | `V` / `5` |
| 8 | `♭VI` / `b6` | `VI` / `6` |
| 9 | `VI` / `6` | `♯VI` / `#6` |
| 10 | `♭VII` / `b7` | `VII` / `7` |
| 11 | `VII` / `7` | `♯VII` / `#7` |

- **三全音级数裁决（用户裁决 2026-12-24）**：`delta = 6` 按和弦性质自动分流——含 `min` / `dim` / `halfdim` 标签（如 `F♯dim7`、`F♯m7b5` 作重属导和弦）用升四级 `♯iv°` / `♯ivø`；大/属/增/挂留/强力（如 `G♭7` 作三全音替代 `subV7`）用降五级 `♭V7`。
2. **大小写与后缀**：
   - **Roman**：含 `min` / `dim` / `halfdim` 标签时罗马数字小写（`ii`, `vi`, `vii°`, `viiø`）；其余（`maj` / `dom` / `aug` / `sus` / `power5`）大写（`I`, `V7`, `IVmaj7`, `Vsus4`, `I5`）；后缀复用公式记谱并去掉前导重复的小写 `m`（如 `min7` 在 Roman 中写作 `ii7` 而非 `iim7`，`min6` 写作 `ii6`，`minmaj7` 写作 `iimaj7` 或 `iiM7`）；
   - **Nashville**：阿拉伯数字 `1–7` + 变音前缀 + 公式记谱后缀（如 `1`, `2m7`, `57`, `6m`, `b7`）；
   - **转位低音**：`includeBass === true` 且存在转位时，拼 `/<低音相对级数阿拉伯数字>`（如 C 大调 `C/E` → `I/3` 或 `1/3`）。

---

## 10. 连续权重 / Chroma 模板打分（`scoreChroma` / `findChordWeighted`，v6.0 定稿，用户裁决 2026-12-24）

> 定位：面向音频 DSP Chroma 向量与多乐器 MIDI 纵切窗口（含 2 音强力和弦 `C5` 与 8+ 音带噪声/经过音窗口）的
> 纯计算、确定性模板打分引擎，与既有 `findChord`（3–7 离散键集 O(1) 哈希直查）互补共存。

### 10.1 签名与数据结构

```ts
export type T_ChromaPreset = "triad" | "pop14" | "skeleton18" | "standard51" | "all97"

export interface I_ChromaScoreConfig {
  /** 可选低音通道 12 维非负权重（用于区分转位与根音归属） */
  bassChroma?: readonly number[]
  /** 返回前 K 条候选（正整数，默认 5） */
  topK?: number
  /** 词表预设（与 formulaIds 互斥，formulaIds 优先；默认 "standard51"） */
  preset?: T_ChromaPreset
  /** 显式指定候选公式 id 列表（覆盖 preset） */
  formulaIds?: readonly string[]
  /** 按 deriveTags 过滤候选公式（AND 语义，与 preset/formulaIds 取交集） */
  tags?: readonly string[]
  /** 是否纳入 2 音强力和弦 power5 ([0, 7]) 模板（默认 true） */
  includePowerChord?: boolean
  /** 多余音惩罚系数 α（默认 0.50） */
  extraTonePenalty?: number
  /** 缺音惩罚系数 β（默认 0.35） */
  missingTonePenalty?: number
  /** 根音在主 chroma 的加权偏置 γ_root（默认 0.15） */
  rootBias?: number
  /** 低音在 bassChroma 命中根音的加权偏置 γ_bass（默认 0.25） */
  bassWeight?: number
  /** 超过 3 音后的每增一音复杂度先验惩罚 λ_comp（默认 0.04，防大公式吞并三和弦） */
  complexityPenalty?: number
}

export interface I_ChromaChordCandidate {
  rootPianoKeyId: number
  skeletonId: T_SkeletonId | null // power5 时为 null
  formulaId: string               // 97 规范公式 id 或 "power5"
  score: number                   // 综合得分（越大越匹配）
  matchedEnergy: number           // 模板内归一化能量和 ∈ [0, 1]
  extraEnergy: number             // 模板外归一化能量和 ∈ [0, 1]
  coverage: number                // 模板音被激活比例 ∈ [0, 1]
  notesNum: number                // 模板唯一音高类数（power5 为 2）
  bassPianoKeyId: number | null   // 若提供 bassChroma 且非全零，为 argmax(bassChroma)
}

export interface I_WeightedMidiNote {
  midi: number
  /** 权重（如力度×时值），缺省 1.0，必须有限且 > 0 */
  weight?: number
}

scoreChroma(chroma: readonly number[], config?: I_ChromaScoreConfig): I_ChromaChordCandidate[]
findChordWeighted(notes: readonly I_WeightedMidiNote[], config?: I_ChromaScoreConfig): I_ChromaChordCandidate[]
```

### 10.2 输入校验（必须严格执行）

1. `chroma.length !== 12` → 抛 `ChordError("chroma must have length 12.")`。
2. `chroma` 含非有限数（`NaN`、`±Infinity`）或负数（`< 0`）→ 抛 `ChordError("chroma values must be finite and non-negative.")`。
3. `bassChroma` 若提供，适用与 `chroma` 相同的长度与有限非负校验。
4. `topK` 若提供且非正整数（`< 1` 或非整数）→ 抛 `RangeError("topK must be a positive integer.")`。
5. 任意惩罚/偏置系数含非有限数或负数 → 抛 `RangeError`。
6. `formulaIds` 中包含既非 97 规范公式也非 `"power5"` 的未知 id → 抛 `ChordError`。
7. **全零向量**：`sum(chroma) === 0` 时返回空数组 `[]`（不抛错、不产生 `NaN`）。

### 10.3 打分公式与确定性排序（三语言必须完全一致）

设归一化主向量 $c_i = \text{chroma}[i] / \sum_{j=0}^{11} \text{chroma}[j]$；若提供了非全零 `bassChroma`，
设 $b_i = \text{bassChroma}[i] / \sum_{j=0}^{11} \text{bassChroma}[j]$，且
`bassPianoKeyId = argmax_i b_i`（平手取较小 `pianoKeyId`）；否则 $b_i = 0$、`bassPianoKeyId = null`。

对每个候选 $(r, f)$（$r \in \{0..11\}$，$T = \text{unique}\{(r + s) \bmod 12 \mid s \in \{0\} \cup \text{semitonesList}(f)\}$，$|T| = n$）：

1. 模板内能量：$\text{matchedEnergy} = \sum_{k \in T} c_k$
2. 模板外能量：$\text{extraEnergy} = 1 - \text{matchedEnergy}$
3. 模板覆盖率：令均匀理想单音阈值为 $\tau = \frac{1}{4n}$，$\text{coverage} = \frac{1}{n} \sum_{k \in T} \min\!\left(1,\; \frac{c_k}{\tau}\right)$
   （使用连续截断线性覆盖而非硬阈值，避免浮点抖动引起的跨语言跳变）
4. 缺音率：$\text{missRatio} = 1 - \text{coverage}$
5. 复杂度超额：$\text{extraTones} = \max(0, n - 3)$
6. 综合得分：
   $$\text{score}(r, f) = \text{matchedEnergy} - \alpha \cdot \text{extraEnergy} - \beta \cdot \text{missRatio} + \gamma_{\text{root}} \cdot c_r + \gamma_{\text{bass}} \cdot b_r - \lambda_{\text{comp}} \cdot \text{extraTones}$$

#### 确定性并列决胜顺序（必须）

对全部候选排序后取前 `topK` 条，比较键依次为：
1. `score` 降序（`|a.score - b.score| <= 1e-9` 视为平手）；
2. `matchedEnergy` 降序（差值 `<= 1e-9` 视为平手）；
3. `notesNum` 升序（奥卡姆剃刀：更简洁和弦优先，如 `C` 优于 `Cmaj7` 当无 B 音时）；
4. `rootPianoKeyId` 升序（`0..11`）；
5. `formulaId` ASCII 字典序升序。

#### 候选词表预设（默认 `"standard51"`，用户裁决 2026-12-24）

所有预设均以 `v6.0` 规范公式 ID 精确枚举（三语言禁止自行增删；`includePowerChord: true` 时额外并入 `power5`）：
- `triad`（6 根基骨架）：`maj3, min3, dim3, aug3, sus2, sus4`
- `pop14`（14 公式，对齐 Capo 14 性质）：`triad` + `maj7, dom7, min7, dim7, halfdim7, maj6, min6, maj3add9`
- `skeleton18`（18 原子功能骨架，对齐 ISMIR 14 核心类 + 4 挂留七类）：`triad` + `maj6, min6, maj7, dom7, min7, halfdim7, dim7, minmaj7, dom7sus2, dom7sus4, maj7sus2, maj7sus4`
- `standard51`（默认，51 公式，覆盖流行/摇滚/爵士高频全集）：`pop14` +
  `minmaj7, maj7#5, maj3b5, maj3add11, min3add9, min3add11, maj6add9, min6add9, maj3add2, min3add2, maj3add#11, min3add#11` +
  `sus2add6, sus4add6, dom7sus2, dom7sus4, maj7sus2, maj7sus4, dom9sus4, dom13sus4` +
  `maj9, dom9, min9, maj11, dom11, min11, maj13, dom13, min13` +
  `dom7#5, dom7b5, dom7b9, dom7#9, dom7#11, dom7b13, maj7#11, min7b9`
- `all97`：全部 97 公式

### 10.4 `findChordWeighted` 折叠规则

1. `notes` 为空数组 → 返回 `[]`；任一条目 `midi` 非有限整数或 `weight` 非有限正数 → 抛 `ChordError` / `RangeError`。
2. 构造 `chroma[12]`：对每条 `{ midi, weight = 1 }`，令 `pk = ((midi % 12) + 12) % 12`，累加 `chroma[pk] += weight`。
3. 构造 `bassChroma[12]`（当调用方未在 `config.bassChroma` 显式覆盖时）：
   找出最小音高 `minMidi = min(notes.midi)`，将所有 `midi <= minMidi + 2` 的低音区音符按 `weight` 累加到 `bassChroma[pk]`（最常见情形即最低单音独占 `bassChroma`）。
4. 委托 `scoreChroma(chroma, { ...config, bassChroma })` 返回结果。
5. 边界验证用例：
   - 2 音 `[60, 67]`（`includePowerChord: true`）→ 首位命中 `C power5`（`rootPianoKeyId = 0`, `formulaId = "power5"`）；
   - 8 音 `[60(1.0), 64(1.0), 67(1.0), 62(0.1), 65(0.1), 69(0.1), 71(0.1), 61(0.05)]` → 首位稳定命中 `C maj3`，不受轻权重经过音干扰。

