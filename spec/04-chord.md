# 04 · Chord 与和弦公式规范

## 1. 模型

```
Chord = rootPianoKeyId（根音键位 0–11）
      + initChordFormulaMeta（公式定义：度数→音程映射，与根音无关）
      + transformPanel（用户变换：set/setSus/setOmit）

最终音程面板 intervalPanel = initChordFormulaMeta.degreeToIntervalMap + transformPanel
```

- 公式元数据与变换面板为私有状态（#字段）；变换方法返回 this 支持**链式**调用。
- 变换不修改公式本体；clearTransform() 可整体复位。

## 2. 构造（typescript/Chord/cls/ChordClass.ts）

```ts
new Chord(rootPianoKeyId: number, chordFormulaId: string)
```

- rootPianoKeyId 越界**必须**抛 RangeError("rootPianoKeyId must be between 0 and 11")。
- chordFormulaId **必须**存在于 97 公式表；未知 id 由 cls_initChord 抛错。

## 3. 变换 API

### 3.1 set（统一度数面板写入）

```ts
set(input: 2|3|4|5|6|7|9|11|13 | degree字符串): this
// 字符串形态："2" "#2" "b2"（# 与 b 不区分大小写和位置，"2B"/"B2" 同 "b2"）
```

**必须**遵守的语义：

1. 公式**没有**该度数 → **新增**（add）：maj3.set(9) 得 add9，自动参与记谱。
2. 公式**已有**该度数 → **替换**性质：maj3.set("b3") 得 min3。
3. **同度双音并存禁止**（如 ♭3·♮3 同时存在）——tertian 定义每度一音；该音响属
   special-sets 体系（spec/01 §6.3），运行时以哈希表 set 条目表达。

### 3.2 其余变换

| 方法 | 行为 |
|---|---|
| setSus(susNum: 2或4，默认 2) | 挂留 |
| setOmit(omitInterval) | 省略指定度数 |
| clearTransform() | 清空全部变换（返回 void） |

## 4. 计算属性

| 属性 | 行为 |
|---|---|
| chordFormulaId / baseSymbol / cnName / baseIntervalList | 公式层只读信息（不受变换影响） |
| transformPanel | 当前变换面板 |
| isTransformed | 面板有任一非空项即 true |
| intervalPanel | 应用变换后的 度数→音程类型 映射 |
| intervalList | [type, degree] 对列表，按度数升序（2–13） |
| pianoKeyIds | 度数顺序（非音高排序），根音开头，**去重**：(root + semitones) % 12 |
| pianoKeyIdsSorted | 音高升序 |
| notesNum | pianoKeyIds.length |
| scoreSymbol | 变换后记谱符号。实测：new Chord(0,"dom7").set("#5").set("b9").scoreSymbol === "7(add9;#5)"，pianoKeyIds === [0,4,8,10,1] |
| getRootNotes(octave = 4) | 根音全部拼写 Note |
| getNotesList(octave = 4) | 各音 Note（pianoKeyId 去重后逐个） |
| simpleDescription | 音名逗号连接 |
| find(config?) | 以当前 pianoKeyIds 反查（{isStrict?}；详见 spec/06） |

## 5. 和弦公式数据（typescript/ChordFormula/）

### 5.1 数量与结构

- **必须**维持 **97** 个公式（static-data/chord-formulas.json；v4.0 基线 88 + P2 批次 9）。
- I_ChordFormulaMeta 字段：chordFormulaId / cnName / scoreDisplay / intervalList /
  degreeToIntervalMap / notesNum / semitonesList / name / description / tags。
- tags 由 deriveTags(intervalList) 从 intervalList 推导（五维：家族/性质/变音/扩展/结构），
  **禁止**手写进数据源（生成器注入）。

### 5.2 查询函数

| 函数 | 行为 |
|---|---|
| getChordFormulaByTags(tags: string[]) | 标签查询；空数组返回全部 97 个 |
| getChordFormulaMetaById(id) | 按 id 取元数据 |
| deriveTags(intervalList) | 导出推导逻辑（亦为公共 API） |

常用 id：maj3 min3 dim3 aug3 sus2 sus4 maj7 dom7 min7 dim7 halfdim7 minmaj7
dom9 maj9 min9 dom11 maj11 min11 dom13 maj13 min13；
变音族：dom7#5 dom7b5 dom7b9 dom7#9 dom7#11 maj7b5 maj7#5 maj7#11 min7#5 min9b5 等。

### 5.3 v6.0 公式 ID 规范化、展示脱钩与标签修复（用户裁决 2026-12-24，不保留旧 ID 兼容）

依据 `spec/01 §4.2`「代数 ID 与展示字符串严格分离」裁决，`v6.0` 对 97 公式表执行以下一次性规范化（走 `ts-dev/raw-static/` → 全量重烘焙管线）：

#### 1. 8 个非规范 `chordFormulaId` 统一改名（全表 97 个 ID 100% 满足 `^[a-z][a-z0-9#]*$`）

| 原 v5.0 ID | 新 v6.0 规范 ID | `scoreDisplay`（展示层不变） | 规范化依据 |
|---|---|---|---|
| `add2` | **`maj3add2`** | `"add2"` | 补齐 `maj3` 基座前缀，对齐 `maj3add6` / `maj3add9` / `maj3add11` |
| `madd2` | **`min3add2`** | `"madd2"` | 补齐 `min3` 基座前缀，对齐 `min3add6` / `min3add9` / `min3add11` |
| `add#11` | **`maj3add#11`** | `"add#11"` | 补齐 `maj3` 基座前缀 |
| `madd#11` | **`min3add#11`** | `"madd#11"` | 补齐 `min3` 基座前缀 |
| `6sus2` | **`sus2add6`** | `"6sus2"` | 消除数字开头，对齐 `$base: "sus2" + $add[[maj,6]]` 与 `*add6` 命名 |
| `6sus4` | **`sus4add6`** | `"6sus4"` | 消除数字开头，对齐 `$base: "sus4" + $add[[maj,6]]` 与 `*add6` 命名 |
| `7add13` | **`dom7add13`** | `"7add13"` | 消除数字开头并补齐 `dom7` 前缀（对齐 `dom7add6` / `dom9add13`，同时修复 `bake.ts` `isDom7Family` `startsWith("dom")` 判定） |
| `augmaj7` | **`maj7#5`** | `"maj7#5"` | 基座改为 `$base: "maj7", $set: {"5": "aug"}`，对齐 `maj7b5` / `maj9#5` / `maj13#5` / `dom7#5` / `min7#5` / `minmaj7#5` |

> `halfdim7` 作为六大基础七和弦原型之一（且与 `scale-modes.json5` 的 `type: "halfdim7"` 同源）保持 `halfdim7` 不变；外部记法 `Cm7b5` / `Cø` / `Cø7` 在解析层统一收敛至 `halfdim7`。

#### 2. 2 处 `scoreDisplay` 规范化修正

1. **`maj3b5`：`scoreDisplay` 由 `"b5"` 改为 `"(b5)"`**：
   - 根除 `C` + `"b5"` → `"Cb5"`、`B` + `"b5"` → `"Bb5"` 与降号根音强力和弦（$C\flat 5$ / $B\flat 5$）的记谱碰撞，确保 `format → parse` 往返无歧义（输出 `C(b5)`、`B(b5)`）。
2. **`maj7`：`scoreDisplay` 由 `"M7"` 改为 `"maj7"`**：
   - 与同家族 `maj9`、`maj11`、`maj13`、`maj7b5`、`maj7#5`、`maj7#11`、`maj7sus2`、`maj7sus4` 统一为小写 `maj` 基准记谱；需要大写 `CM7/CM9` 或三角 `CΔ7/CΔ9` 时，统一由输出层 `formatChordSymbol` 的 `qualityStyle` 投影，不再在同一家族内部混排大小写。

#### 3. `deriveTags` 结构标签补齐

- `deriveStructureTags(degrees)` **必须**将「含三度（`degrees.has(3)`，排除 `sus2/sus4`）且含 2 度或 4 度附加音（`degrees.has(2) || degrees.has(4)`）」纳入 `"add"` 标签判定，使 `maj3add2` 与 `min3add2` 正确携带 `"add"` 标签（与 `maj3add9` / `min3add9` 一致）。

## 6. 基座 DSL（数据源层，ts-dev/raw-static/chord-formulas.json5）

### 6.1 三键语义

```json5
"dom7":  { "$base": "maj3", "$add": [["min", 7]] }      // 继承 + 追加
"dom7#5":{ "$base": "dom7",  "$set": { "5": "aug" } }    // 继承 + 替换度数性质
"maj3":  { "intervalList": [["maj",3],["p",5]] }          // 完整定义（仅 6 个根）
```

完整定义根仅 6 个：maj3/min3/dim3/aug3/sus2/sus4。展开算法：递归 expand($base) →
应用 $set → 追加 $add → 按度数升序。

### 6.2 无环保证（必须）

基座引用满足**性质秩严格偏序**：p=0, maj=0 < min=1 < aug=2, dim=2 < aug+=3, dim-=3。
引用图**必须**为 DAG；出现环即编译失败。

### 6.3 基座选择规则

1. $set 仅限同名前缀（dom7#5 基于 dom7）；跨 id **禁止**用 set。
2. 跨 id 只许 $add 堆叠（dom7 = maj3 + min7）。
3. 操作数最少者优先；平手同名前缀优先；再平手按键序。

### 6.4 派生字段回填（编译器职责）

chordFormulaId（键回填）、semitonesList（按 spec/03 §4.1 复合公式）、
notesNum = intervalList.length + 1、degreeToIntervalMap、tags（deriveTags）、
scoreDisplay（手编原样保留）。

## 7. 工厂（`typescript/factory/getChord.ts`）

```ts
getChord(step: string, alter: number, chordFormulaId: string): Chord
```

- 音名快捷创建：内部换算 pianoKeyId 后 `new Chord(rootPianoKeyId, chordFormulaId)`。
  step 自动 `trim().toUpperCase()`（实测 `"c"` 与 `" c "` 均可）。
- 实测（v6.0）：`getChord("C", 0, "maj7")` → scoreSymbol `"maj7"`、
  pianoKeyIds `[0,4,7,11]`；`getChord("F", 1, "min7")` → `"m7"`（F♯m7）。
- 校验（均抛 FactoryError）：
  - 非法 step → `"Invalid step."`；|alter| > 2 → `"Invalid alter."`
  - 未知公式 → `"Chord formula metadata not found: \"{id}\""`（附原 id）

## 8. 不变量

1. pianoKeyIds[0] **必须**是根音键位。
2. 同一公式同一根音的 pianoKeyIds **必须**与烘焙实例表一致（哈希表 round-trip 校验）。
3. 变换后 scoreSymbol **必须**能反映全部变换（省略/升降/新增）。
4. 公式 id 全库（数据源、实例表、哈希表、代码引用）**必须**一致且满足 `spec/01 §4.2` 语法铁律；新增/改名走
   数据源重编译（spec/08），**禁止**手改 static-data。

---

## 9. 和弦符号解析规范（`parseChordSymbol`，v6.0 定稿，用户裁决 2026-12-24）

> 定位：纯函数输入解析层（N:1 收敛）——把外部文本记谱（AI 识别输出、乐谱标记、`music12` 自身公式名）
> 解析为结构化音程面板 + 根音/低音 `pianoKeyId` + 规范 `formulaId`，**禁止**修改 `pianoKeyId` 身份模型或
> 强行把非 3–7 音对象（强力和弦 `C5`、无和弦 `N.C.`）塞入 97 公式表。

### 9.1 为什么采用「四阶段组合式解析」而非扁平字典

调研主流开源实现（`no-chris/chord-symbol`、`tonaljs/tonal`、`mir-evaluation/mir_eval`、
`music21/scorekit`、`MuseScore`、`rust-music-theory`、`twitchax/kord`）的共同结论：

- 仅靠扁平字典查表（旧版 `tonal` 路线）无法覆盖任意组合修饰（例如 `Cmaj3#5`、`C7(b9,#11,omit5)`）；
- 引入外部语法生成器（如 `kord` 的 `pest` PEG）违背 `music12` 零第三方依赖契约；
- **必须**采用**零依赖手写四阶段组合式管线**：结构切分 → 基座识别 + 修饰词流词法 →
  度数面板（`degree → intervalType`）合成与一致性校验 → 规范公式归约（与 `music12`
  既有 `Chord = baseFormula + transformPanel` 同构）。

### 9.2 签名与输出结构

```ts
export type T_ParsedChordKind = "chord" | "power" | "no_chord" | "unknown"

export interface I_ParsedChordSymbol {
  /** 输入原文（trim 后） */
  raw: string
  /** 语义分类：标准和弦 | 2 音强力和弦(C5) | 无和弦(N/N.C.) | 未知哨兵(X) */
  kind: T_ParsedChordKind
  /** 根音（no_chord / unknown 时为 null） */
  rootStep: string | null
  rootAlter: number | null
  rootPianoKeyId: number | null
  /** 低音/转位（无斜杠低音或与根音未指定时为 null） */
  bassStep: string | null
  bassAlter: number | null
  bassPianoKeyId: number | null
  /** 归约后的规范和弦公式 id（如 "aug3"、"dom7"；power/no_chord/unknown 为 null） */
  formulaId: string | null
  /** 相对 formulaId 的最小变换原子（omit / sharp / flat / add）；完全命中为 {} */
  transforms: I_HashTransform
  /** 合成后的最终度数→音程面板（度数 2–13；power 为 { 5: "p" }；no_chord/unknown 为 {}） */
  intervalPanel: I_ChordIntervalPanel
  /** 展开后的钢琴键列表（根音开头去重；若存在且不在和弦内的低音不强制并入，见 §9.4） */
  pianoKeyIds: number[]
  /** 诊断信息：解析方言 */
  dialect: "harte" | "pop" | "sentinel"
}

parseChordSymbol(symbol: string): I_ParsedChordSymbol
parsedChordToChord(parsed: I_ParsedChordSymbol): Chord | null
```

### 9.3 四阶段解析管线（必须按序执行）

#### Stage 0 · 预处理与哨兵分流

1. 输入**必须**为字符串，先 `trim()`；空串**必须**抛 `ChordError("Empty chord symbol.")`。
2. **无和弦哨兵**：`N`、`NC`、`N.C.`、`N.C`（忽略大小写）→ 返回 `kind: "no_chord"`,
   `dialect: "sentinel"`, `pianoKeyIds: []`。
3. **未知哨兵（用户裁决 2026-12-24）**：Harte / Capo 词表中的单字符 `X`（忽略大小写）→
   返回 `kind: "unknown"`, `dialect: "sentinel"`, `pianoKeyIds: []`（供消费端区分「AI 模型拒识 `X`」与「合法无和弦 `N.C.`」）。
4. **方言分流**：解析完根音后，若紧邻下一字符为 `:`（如 `F#:min7/C#`、`G:maj(6)/5`、`A:(3,5)`），
   进入 **Harte / MIREX 方言**；否则进入 **流行 / 爵士 + `music12` 公式 ID 方言**。

#### Stage 1 · 根音与斜杠低音切分

1. **根音（Root）**：
   - 首字母**必须**为大写 `A–G`（默认大小写敏感，防止普通英文单词如 `"add"` 误判为根音 `A`）；
   - 紧跟可选升降记号，允许 ASCII（`#`, `b`, `##`, `bb`, `x`）与 Unicode（`♯`, `♭`, `𝄪`, `𝄫`），
     累计 `|alter| > 2` **必须**抛 `ChordError`（遵守 `spec/01 §5`）；
   - 根音贪心消费：`Bb5` 解析为 `B♭` 强力和弦、`Bb7` 解析为 `B♭` 属七和弦；
     若表达 B 音加降五度，记法为 `B(b5)`、`Bmaj3b5` 或 `B-5`。
2. **斜杠保护与低音（Slash Bass）**：
   - 切分低音斜杠 `/` 之前，**必须**保护内部固定含斜杠记法：`6/9`（含 `m6/9`、`maj6/9`、`min6/9`）
     与 `m/maj` / `m/ma`（小大七传统写法），防止误切；
   - 除受保护记法外，若仍存在多于一个 `/`（如 `C/E/G`），**必须**抛 `ChordError`；
   - 低音部分非空，支持两类形态：
     - **音名低音**（流行/爵士及 ChordFormer 输出如 `C/E`、`F#:min7/C#`）：按根音同规则解析为
       `(bassStep, bassAlter, bassPianoKeyId)`；
     - **Harte 度数低音**（仅 Harte 方言，如 `G:maj/5`、`A:min/b3`、`C:7/b7`）：匹配
       `^(b{0,2}|#{0,2}|♭{0,2}|♯{0,2})(1[0-3]|[1-9])$`，换算为相对根音半音偏移 `semitone` 并计算
       `bassPianoKeyId = (rootPianoKeyId + semitone) % 12`（此时 `bassStep / bassAlter` 为 `null`）。
   - 若 `/` 后为空或既非合法音名也非（Harte 下）合法度数，**必须**抛 `ChordError`。

#### Stage 2 · 描述符词法与度数面板合成

##### 2A. Harte / MIREX 方言（`root : shorthand? (degList)? (/bass)?`）

- 完整支持 Harte (2005/2010) 与 `mir_eval` 全部 25 个 shorthand：
  `maj` `min` `dim` `aug` `sus2` `sus4` `1` `5` `maj6` `min6` `7` `maj7` `min7`
  `dim7` `hdim7` `minmaj7` `aug7` `9` `maj9` `min9` `11` `maj11` `min11` `13` `maj13` `min13`
  （另接受 `minmaj9`/`minmaj11`/`minmaj13`、`sus`≡`sus4`、`halfdim7`≡`hdim7` 及空 shorthand 配括号如 `A:(3,5)`）。
- 括号内逗号分隔度数列表 `(...)`：
  - `*<deg>` 表示省略该度数（映射为 `omit`）；
  - `<alter?><deg>` 表示新增或覆盖该度数（如 `b9`、`#5`、`6`、`11`；度数 `1` 允许作为显式根音确认，不增删面板）；
  - `5`（强力和弦 `1+5`）输出 `kind: "power"`, `intervalPanel: { 5: "p" }`；单音 `1`（无其他度数）抛 `ChordError`（单音不属于和弦或强力和弦）。

##### 2B. 流行 / 爵士 + `music12` 公式 ID 方言

1. **Unicode 符号规范化**（**保留大写 `M` 与小写 `m` 区分**，禁止盲目 `toLowerCase()`）：
   - `♯` → `#`，`♭` → `b`，`Δ`/`∆`/`^` → `maj`（独立 `CΔ` 无后续数字时等价 `Cmaj7`），
     `ø`/`Ø` → `halfdim7`，`°`/`º` → `dim`（`°7` → `dim7`），`−`/`–` → `-`；
   - 括号配对校验：未闭合 `(` / `)` 或空括号 `()` **必须**抛 `ChordError`；
   - 括号内支持 `,`、`;`（原生兼容 `music12` 自身 `Chord.scoreSymbol` 输出如 `7(add9;#5)`、`maj7(add9,11;#5;omit3)`）
     与空白分隔，并支持动词继承：`(add9,11)` → `add9` + `add11`，`(omit3,5)` → `omit3` + `omit5`，`(no3,5)` → `omit3` + `omit5`。
2. **最长前缀基座识别**（按最长可匹配前缀切分基座，并防止贪心吞并修饰词）：
   - **硬防坑规则**（借鉴 MuseScore 与 `chord-symbol`）：
     - `madd...` **必须**切为 `m` + `add...`，禁止切为 `ma` + `dd...`；
     - `omit...` / `no...` **必须**识别为省略动词，禁止把 `omit` 首字母 `o` 误判为 `dim`；
     - 后接 `#`/`b`/`+`/`-` + 数字的修饰词（如 `Cmaj3#5`、`Cm7b5b9`）在基座切分时可作为边界；
   - **支持的基座集合**（基座负责写入初始 `intervalPanel`）：
     - 全部 **97 个 `v6.0` 规范 `chordFormulaId`** 原名（如 `maj3`, `min3`, `dim3`, `aug3`, `dom7`, `halfdim7`, `minmaj7`, `maj3add6`, `maj3add2`, `sus2add6`, `dom7add13`, `maj7#5` 等）；
     - 全部 **97 个 `scoreDisplay`** 与主流乐谱别名：
       - 三和弦：`""` / `M` / `maj` / `major` → `maj3`；`m` / `-` / `min` / `minor` → `min3`；
         `dim` / `o` / `°` → `dim3`；`aug` / `+` → `aug3`；`sus` / `sus4` → `sus4`；`sus2` → `sus2`；
       - 强力和弦：`5`（无三度、无七度延伸时）→ `kind: "power"`, `intervalPanel: { 5: "p" }`；
       - 六和弦与挂留六：`6` / `maj6` → `maj3add6`；`m6` / `-6` / `min6` → `min3add6`；
         `69` / `6/9` / `maj69` → `maj3add6add9`；`m69` / `m6/9` / `min69` → `min3add6add9`；
         `6sus2` → `sus2add6`；`6sus4` / `6sus` → `sus4add6`；
       - 七/九/十一/十三和弦：`7` / `9` / `11` / `13`（属系，含 `7add13` → `dom7add13`）；
         `M7`/`maj7`/`Ma7`/`Maj7`/`Δ7`/`Δ` 及 `M9`/`maj9`/`M11`/`maj11`/`M13`/`maj13`（大系）；
         `m7`/`-7`/`min7` 及 `m9`/`m11`/`m13`（小系）；
         `mM7`/`m(maj7)`/`minmaj7`/`mΔ7`/`m/maj7` 及 `mM9`/`mM11`/`mM13`（小大系）；
         `dim7`/`°7`/`o7`（减七）；`ø`/`ø7`/`m7b5`/`-7b5`/`min7b5`/`halfdim7`（半减七）；
         `aug7`/`+7`/`7+`（增七，即 `dom7#5`）；`+M7`/`+maj7`/`augmaj7`/`maj7#5`/`M7#5`（增大七）。
3. **修饰词流循环解析**（依次消费基座后全部剩余字符，直到空串）：
   - **添加**：`add(b|#)?(2|4|6|9|11|13)` → 写入对应度数；若该度数已由基座声明且与目标性质冲突（如 `Cm(add3)`），抛 `ChordError`；
   - **省略**：`(omit|no)(3|5|7|9|11|13)` → 从面板移除该度数；`omit1` **必须**抛 `ChordError`（根音不可省）；若省略后只剩 `{ 5: "p" }`（如 `C(omit3)` / `C(no3)`），归约为 `kind: "power"`；
   - **挂留**：`sus2` / `sus4` / `sus`（默认 `sus4`）→ 移除 3 度并写入 `2: "maj"` 或 `4: "p"`；
   - **变音 / 延伸叠加**：`(#|+|b|-)(5|9|11|13)`、`maj7`/`M7`/`Δ7`、`6`、`9`、`11`、`13`：
     - 若基座已有该度数（如 **`Cmaj3#5`** 中基座 `maj3` 含 `{3: maj, 5: p}`，后接 `#5`），则**替换该度数性质**（`5: p → 5: aug`）；
     - 若基座无该度数（如 `C7b9`），则**写入该度数**（`9: min`）；
     - 同一修饰词流内部对同一度数重复施加冲突变音（如 `C7(b5,#5)` 或 `C7(b9,#9)`——同度双音违反 `spec/01 §6.2` 铁律）**必须**抛 `ChordError`；
   - **模糊 `alt` 禁令（用户裁决 2026-12-24）**：遇到未指明具体变音度数的 `alt` / `7alt` **必须**显式抛 `ChordError("Ambiguous altered chord 'alt': specify explicit alterations such as 7#5#9 or 7b5b9.")`，**禁止**静默猜测音高集；
   - **残余字符禁令**：词法循环结束后若仍有未消费字符（如 `Cmaj3xyz`），**必须**抛 `ChordError` 并指出未识别片段与偏移位置。

#### Stage 3 · 规范公式归约（Canonical Formula Folding，用户裁决 2026-12-24）

合成最终 `intervalPanel` 后（非 `power` / `no_chord` / `unknown`）：

1. **精确命中折叠（必须）**：若最终 `intervalPanel` 与 97 公式表中某一条公式的 `degreeToIntervalMap` **完全一致**，**必须**将 `formulaId` 归约为该规范公式 ID，且 `transforms` 置为 `{}`：
   - 例：`Cmaj3#5`、`C+`、`Caug`、`C:aug` → 最终面板均为 `{ 3: "maj", 5: "aug" }` → 全部收敛为 `formulaId: "aug3"`, `transforms: {}`；
   - 例：`C(b5)`、`Cmaj3b5` → `formulaId: "maj3b5"`, `transforms: {}`；
   - 例：`Cm7b5`、`Cø`、`Cø7`、`F#:hdim7` → `formulaId: "halfdim7"`, `transforms: {}`；
   - （同面板异记法仅在 `maj3add2`/`maj3add9`、`dom7add6`/`dom7add13` 等度数本身不同 `{2 vs 9}`、`{6 vs 13}` 时天然区分，因为它们的 `intervalPanel` 度数键不同，不发生冲突！）
2. **非精确命中最小变换差（必须）**：若最终 `intervalPanel` 不在 97 公式精确集合内（如 `Cmaj7(omit5)`、`C7(#9,b13)`），则保留最接近的合法基座 `formulaId` 并计算最小 `transforms`（`omit` / `sharp` / `flat` / `add`），保证回放 `new Chord(rootPianoKeyId, formulaId)` + `transforms` 后的 `intervalPanel` 100% 还原。

### 9.4 `bass` 与 `pianoKeyIds` 关系不变量

- `parsed.pianoKeyIds` **必须**只反映 `root + intervalPanel` 构成的和弦本体音高类（与 `Chord.pianoKeyIds` 一致），**禁止**因为出现和弦外低音（如 `C/D`、`F/G`）而污染 `formulaId` 或 `intervalPanel`；
- 低音信息独立存放在 `bassPianoKeyId` / `bassStep` / `bassAlter`；需要实际发声全音集时由消费端显式合并 `[bassPianoKeyId, ...pianoKeyIds]`。
- `parsedChordToChord(parsed)`：
  - `kind === "chord"` 时**必须**返回等价 `Chord` 实例（`new Chord(rootPianoKeyId, formulaId)` 并按 `omit → sharp → flat → add` 回放 `transforms`，其 `pianoKeyIds` 与 `parsed.pianoKeyIds` 一致）；
  - `kind !== "chord"`（`power` / `no_chord` / `unknown`）时返回 `null`。

