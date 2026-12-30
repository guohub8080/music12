# 04 · Chord 骨架模型与内部和弦词典规范

## 1. 骨架 + 装饰双射模型（v6.0 定稿，用户裁决 2026-12-24）

```
Chord = rootPianoKeyId（根音键位 0–11，不可变）
      + skeletonId（T_SkeletonId：18 个原子功能骨架之一）
      + decorations（I_TransformPanel：相对 skeletonId 的规范装饰/变音/省略面板）

有效音程面板 intervalPanel = SKELETON_META[skeletonId].degreeToIntervalMap ⊕ decorations
```

### 1.1 18 个原子功能骨架（`SKELETON_IDS` / `T_SkeletonId`）与双层归约阶梯

对齐爵士四音和声理论（Henry Martin 2023 *MTO*、Terefenko 2019 *Jazz Theory*）与现代 MIR / 大词表自动和弦识别分层标准（Harte 2005、McFee & Bello ISMIR 2017 14 核心类 + 4 挂留七类），全库**唯一**的 18 个基础骨架及其向 6 个三音/挂留根基（`TRIAD_SKELETON_IDS` / `T_TriadSkeletonId`）的投影表**必须**固定如下：

| 骨架分层 | `skeletonId` (`T_SkeletonId`) | 骨架音程 `intervalList` | `scoreDisplay` | 退回三音根基 `triadSkeletonId` (`T_TriadSkeletonId`) |
|---|---|---|---|---|
| **三音/挂留根基（6）** | `maj3` | `[[maj, 3], [p, 5]]` | `""` | `maj3` |
| | `min3` | `[[min, 3], [p, 5]]` | `"m"` | `min3` |
| | `dim3` | `[[min, 3], [dim, 5]]` | `"°"` | `dim3` |
| | `aug3` | `[[maj, 3], [aug, 5]]` | `"+"` | `aug3` |
| | `sus2` | `[[maj, 2], [p, 5]]` | `"sus2"` | `sus2` |
| | `sus4` | `[[p, 4], [p, 5]]` | `"sus4"` | `sus4` |
| **四音六度骨架（2）** | `maj6` | `[[maj, 3], [p, 5], [maj, 6]]` | `"6"` | `maj3` |
| | `min6` | `[[min, 3], [p, 5], [maj, 6]]` | `"m6"` | `min3` |
| **四音七度骨架（6）** | `maj7` | `[[maj, 3], [p, 5], [maj, 7]]` | `"maj7"` | `maj3` |
| | `dom7` | `[[maj, 3], [p, 5], [min, 7]]` | `"7"` | `maj3` |
| | `min7` | `[[min, 3], [p, 5], [min, 7]]` | `"m7"` | `min3` |
| | `halfdim7` | `[[min, 3], [dim, 5], [min, 7]]` | `"ø"` | `dim3` |
| | `dim7` | `[[min, 3], [dim, 5], [dim, 7]]` | `"°7"` | `dim3` |
| | `minmaj7` | `[[min, 3], [p, 5], [maj, 7]]` | `"mM7"` | `min3` |
| **挂留七度骨架（4）** | `dom7sus2` | `[[maj, 2], [p, 5], [min, 7]]` | `"7sus2"` | `sus2` |
| | `dom7sus4` | `[[p, 4], [p, 5], [min, 7]]` | `"7sus4"` | `sus4` |
| | `maj7sus2` | `[[maj, 2], [p, 5], [maj, 7]]` | `"maj7sus2"` | `sus2` |
| | `maj7sus4` | `[[p, 4], [p, 5], [maj, 7]]` | `"maj7sus4"` | `sus4` |

### 1.2 规范态分解定理（Canonical Decomposition）与 97/97 词典双射

任意合法 tertian 音程面板 `panel`（含可选显式 `omit` 记忆）**必须**由纯函数 `decomposeIntervalPanel(panel, fallbackSkeletonId?)` 唯一分解为 `(skeletonId, decorations)`：

1. **有七度（`panel[7]` 存在）**：
   - `panel[7] === "maj"`：`3==="maj" → maj7`；`3==="min" → minmaj7`；`!3 && 2==="maj" → maj7sus2`；`!3 && 4==="p" → maj7sus4`；
   - `panel[7] === "min"`：`3==="maj" → dom7`；`3==="min" && 5==="dim" → halfdim7`；`3==="min" → min7`；`!3 && 2==="maj" → dom7sus2`；`!3 && 4==="p" → dom7sus4`；
   - `panel[7] === "dim"`：`3==="min" && 5==="dim" → dim7`（若其余组合出现 `dim7`，以对应三音骨架 + `{7: "dim"}` 兜底）。
2. **无七度（`!panel[7]`），含大六度（`panel[6] === "maj"`）**：
   - `3==="maj" && 5==="p" → maj6`；`3==="min" && 5==="p" → min6`（故 `C69` 分解为 `maj6` + `{9: "maj"}`；而 `sus2add6`、`sus4add6`、`dom7add6` 的 `6` 度均留在 `decorations`）。
3. **无七度且非 `maj6/min6`**：
   - `3==="maj" && 5==="aug" → aug3`；`3==="maj" → maj3`（故 `maj3b5` 分解为 `maj3` + `{5: "dim"}`）；
   - `3==="min" && 5==="dim" → dim3`；`3==="min" → min3`；
   - `!3 && 2==="maj" → sus2`；`!3 && 4==="p" → sus4`；
   - 若核心三度/挂留音被显式 `setOmit(3)`/`setOmit(2)`/`setOmit(4)` 省略，则保留原 `fallbackSkeletonId` 并在 `decorations` 中记录 `"omit"`。
4. **其余非骨架默认度数**（`9/11/13`、附加 `2/4/6`、非该骨架固有的 `b5/#5`、以及相对骨架缺失的 `omit`）全部落入 `decorations`。
5. **97/97 双射不变量（编译器硬断言）**：将 `deriveSkeleton` 应用于内部 97 词典表，**必须**产生 97 个两两互异的 `(skeletonId, decorations)` 对（0 碰撞、0 省略），并编译为内部 O(1) 双向映射表。

## 2. 构造入口：对使用端隐藏 97 预置词表（`typescript/Chord/cls/ChordClass.ts`）

```ts
new Chord(rootPianoKeyId: number, skeletonId: T_SkeletonId)
Chord.fromSymbol(symbol: string): Chord
```

- **铁律（用户裁决 2026-12-24）**：`new Chord`（以及工厂 `getChord`）**严格只接收 18 个 `T_SkeletonId`**，将内部 97 预置词表（「预制菜」）对使用端新建入口彻底隐藏：
  - `rootPianoKeyId` 越界（`< 0 || > 11` 或非整数）**必须**抛 `RangeError("rootPianoKeyId must be between 0 and 11")`；
  - `skeletonId` 不属于 18 个 `T_SkeletonId`（包括传入 `"maj3b5"`、`"maj7#11"`、`"dom13"` 等内部预置 ID 或未知字符串）**必须**抛 `ChordError`（并在 TS/Rust 编译期由类型系统拦截）。
- **谱面符号快捷构造 `Chord.fromSymbol(symbol)`**：
  - 委托 `parseChordSymbol(symbol)`（§9）；当 `parsed.kind === "chord"` 时返回等价 `Chord` 实例；当 `parsed.kind` 为 `"power" | "no_chord" | "unknown"` 时抛 `ChordError`。
- **内部反查还原通道**：`Find` 模块的 `restoreChord(entry)` 使用包内私有解包器（不向 `new Chord` 暴露 97 预置 ID），还原出的 `Chord` 实例同样满足 `skeletonId ∈ T_SkeletonId`。

## 3. 装饰、高叠延伸与骨架剥离 API

所有原地变换方法（除纯投影 `toSkeleton` / `toTriadSkeleton` 返回新 `Chord` 实例外）均返回 `this` 支持链式调用，并在每次写入后经 `decomposeIntervalPanel` 保持规范态自洽：

### 3.1 `set`（变长单点度数写入/变音，顺序无关）

```ts
set(...inputs: T_ChordDegreeInput[]): this
// T_ChordDegreeInput: 2|3|4|5|6|7|9|11|13 | "2"|"#2"|"b2"|...（# 与 b 不区分大小写与前后位置）
```

1. 支持一次传入一个或多个度数修饰，且**顺序无关**：`new Chord(0, "dom7").set("#5", "b9")` 与 `.set("b9", "#5")` 产生完全相同的规范实例（自动命中内部词条 `dom7#5b9`，`scoreSymbol === "7#5b9"`）。
2. 当前面板**没有**该度数 → **新增**（如 `new Chord(0, "maj3").set(9)` → `Cadd9`；`new Chord(0, "dom7").set(13)` → `C7add13`）；当前面板**已有**该度数 → **替换性质**（如 `new Chord(0, "maj3").set("b5")` → `C(b5)`）；若同一调用参数列表内对同一度数给出冲突性质（如 `.set("b9", "#9")`），**必须**抛 `ChordError`（遵守同度单音铁律 `spec/01 §6.2`）。
3. 若写入导致骨架升级（如 `new Chord(0, "maj3").set(6)`），规范态自动归一为 `(skeletonId: "maj6", decorations: {})`，确保全库同音程面板永不出现两套分裂表示。

### 3.2 `ext`（三度高叠 9 / 11 / 13 套餐）

```ts
ext(extension: 9 | 11 | 13): this
```

用于在**六度或七度四音骨架**（12 个非纯三音骨架：`maj6, min6, maj7, dom7, min7, halfdim7, dim7, minmaj7, dom7sus2, dom7sus4, maj7sus2, maj7sus4`）上一键按爵士三度叠置规则补齐延伸音（无需记忆 `"dom13"` / `"maj11"` 等预置 ID）：

- 在 6 个纯三音/挂留骨架（`maj3..sus4`）上调用 `ext(...)` **必须**抛 `ChordError`（无 6/7 度支撑的高叠属于 `add` 和弦，应使用 `.set(9)` / `.set(11)`）；
- `ext(9)`：若骨架不含 2 度（非 `*sus2`），补入 `9: "maj"`（若面板已有变音 9 度如 `b9/#9` 则保留既有变音不覆盖）；
- `ext(11)`：先执行 `ext(9)`，再若骨架不含 4 度（非 `*sus4`），补入 `11: "p"`（已有 `#11` 不覆盖）；
- `ext(13)`：对 `*sus2` 骨架直接补入 `13: "maj"`（跳过 9 与 11，对齐 `maj13sus2`）；对 `*sus4` 骨架执行 `ext(9)` 后补入 `13: "maj"`（跳过与 `p4` 重复的 11，对齐 `dom13sus4` / `maj13sus4`）；对其余骨架执行 `ext(11)` 后补入 `13: "maj"`。
- 示例：`new Chord(0, "dom7").ext(13).set("#11")` → `skeletonId: "dom7"`, `decorations: { 9: "maj", 11: "aug", 13: "maj" }`, `scoreSymbol: "13#11"`。

### 3.3 省略、局部卸载与双层骨架剥离

| 方法 | 返回值 | 行为 |
|---|---|---|
| `setSus(susNum: 2 \| 4 = 2)` | `this` | 将 3 度替换为挂留 2 度或 4 度并重归约骨架（如 `maj7.setSus(4)` → `maj7sus4`） |
| `setOmit(...degrees)` | `this` | 省略一个或多个度数（根音不可省略，非法度数抛 `ChordError`） |
| `unset(...degrees)` | `this` | 卸载指定度数的装饰或取消该度数的 `omit`，恢复当前 `skeletonId` 在该度数的默认状态 |
| `clearDecorations()` / `clearTransform()` | `this` | 原地清空全部 `decorations` 面板，实例回到纯 `skeletonId` 状态 |
| **`toSkeleton()`** | **`Chord`（新实例）** | **第一阶剥离（四音/功能骨架层，18 个）**：不修改原实例，返回 `new Chord(rootPianoKeyId, skeletonId)`（如 `Cmaj7#11 → Cmaj7`、`C69 → C6`、`C(b5) → C`、`C13#11 → C7`） |
| **`toTriadSkeleton()`** | **`Chord`（新实例）** | **第二阶剥离（三音/挂留根基层，6 个）**：不修改原实例，返回 `new Chord(rootPianoKeyId, triadSkeletonId)`（如 `Cmaj7#11 → C`、`C69 → C`、`C6 → C`、`Cø → C°`、`C7sus4 → Csus4`） |

## 4. 第二层客观琴键属性与第三层五线谱音名拼写（`ChordSpelling`，用户裁决 2026-12-30）

### 4.1 第二层属性与方法（严格限定客观琴键、音程面板与骨架认亲）

| 属性 / 方法 | 类型 | 行为 |
|---|---|---|
| `rootPianoKeyId` | `number` | 根音琴键 `0–11` |
| `skeletonId` | `T_SkeletonId` | 当前 18 原子功能骨架 ID |
| `triadSkeletonId` | `T_TriadSkeletonId` | 当前 6 三音/挂留根基骨架 ID |
| `isSkeleton` | `boolean` | `decorations` 全空时为 `true`（纯骨架和弦） |
| `hasDecorations` / `isTransformed` | `boolean` | `!isSkeleton`（携带任何装饰/变音/省略时为 `true`） |
| `decorations` / `transformPanel` | `I_TransformPanel` | 当前相对 `skeletonId` 的规范装饰面板 |
| `matchedFormulaId` | `T_ChordFormulaId \| null` | 用 `(skeletonId, decorations)` O(1) 逆查内部 97 词典：命中返回规范词条 ID（如 `"maj3b5"`、`"dom13#11"`），表外自创组合返回 `null` |
| `baseSymbol` | `string` | 当前 `skeletonId` 的 `scoreDisplay`（不受 `decorations` 影响） |
| `cnName` | `string` | 命中内部 97 词典时返回传统中文名（如 `"大三减五"`）；表外组合由骨架中文名 + 装饰自动合成 |
| `scoreSymbol` | `string` | 命中内部 97 词典时直接返回紧凑标准 `scoreDisplay`（如 `"(b5)"`、`"13#11"`、`"7#5b9"`）；表外组合以 `skeletonId` 的 `scoreDisplay` 为底动态拼装括号后缀（**必须**按度数相对自然音程判定 `b9`/`b13`/`#9`/`#11`/`b5`/`#5`） |
| `intervalPanel` / `intervalList` | 映射 / 数组 | 应用 `decorations` 后的最终度数→音程映射及升序对列表（2–13） |
| `pianoKeyIds` / `pianoKeyIdsSorted` / `notesNum` | `number[]` / `number` | 根音开头去重键位列表（`(rootPianoKeyId + semitoneGap) % 12`）、音高升序列表与唯一键数 |
| `keyMask` | `number` | 12-bit 键位掩码 `keyMaskFromIds(pianoKeyIds)` |
| `degreeToPianoKeyId` | `Partial<Record<1 \| T_ChordIntervalNum, number>>` | 有效度数（含根音 `1` 及 `2..13`）→ 琴键 `0–11` |
| `find(config?: I_FindChordConfig)` | `I_FindResult[]` | 以当前 `rootPianoKeyId` 为最低音向上合成递增 MIDI 列表（`root + 48 + ((pk - root + 12) % 12)`）后调用 `findChord`（见 `spec/06 §1`），确保本和弦自身读法的 `bassPianoKeyId === rootPianoKeyId` 且 `isRootPosition === true` |

> **职责边界禁令**：旧版第二层 `Chord` 上丢弃度数信息盲猜首个等音的 `getNotesList()`（曾把 `Fm` 误拼为 `F, G♯, C`、把 `Cdim7` 误拼为 `C, D♯, F♯, A`）以及 `getRootNotes()` / `simpleDescription` **全部移出第二层**，五线谱音名拼写统一归位至 §4.2 第三层 `ChordSpelling`。

### 4.2 第三层：和弦五线谱音名拼写与变音统计（`ChordSpelling`，与 `ScaleSpelling` 镜像同构）

1. **确定性推导公式（零烘焙实例表，与旧 1,164 实例 × 1,649 变体 100% 零误差等价，且天然支持 97 表外任意装饰和弦）**：
   给定候选根音拼写 `(rootStep, rootAlter)`（满足 `((SEMI[rootStep] + rootAlter) % 12 + 12) % 12 === rootPianoKeyId` 且 `|rootAlter| <= 2`），设 `rootRaw = SEMI[rootStep] + rootAlter`：
   - 对根音 `degree = 1`（`semitoneGap = 0`）及 `intervalList` 中每个 `(intervalType, degree)`（取真实跨八度半音数 `semitoneGap`，如 `maj3=4, p5=7, dim7=9, min7=10, maj9=14, aug9=15, aug11=18, maj13=21`）：
     - **七进制字母唯一确定**：`step = STEPS[(rootStepIndex + degree - 1) % 7]`（故 `Fm` 的 `min3` 字母必为 `A → A♭`；`Cdim7` 的 `dim7` 字母必为 `B → B𝄫`；`C7#9` 的 `aug9` 字母必为 `D → D♯`）；
      - **跨 C 界八度进位与变音值**：`targetRaw = rootRaw + semitoneGap`，纯整数七进制八度进位 **`octaveOffset = Math.floor((rootStepIndex + degree - 1) / 7)`**（与 `Math.round((targetRaw - SEMI[step]) / 12)` 数学恒等且彻底避免 JS `-0` 陷阱），`alter = targetRaw - octaveOffset * 12 - SEMI[step]`；
      - **超界淘汰判据**：一旦任一度出现 **`Math.abs(alter) >= 3`**（三重升降超界，如 `F♭dim7` 的减七度需 `E𝄫♭` `alter = -3`），该拼写方案在第三层**判定不存在**！

2. **数据结构（`I_ChordSpelling`）**：
   ```ts
   export interface I_ChordDegreeNote {
     degree: 1 | T_ChordIntervalNum
     step: T_NoteStep
     alter: T_AlterValue
     /** 相对根音逻辑八度的跨 C 界八度偏移（0 / 1 / 2；如 G4 的纯五度 D5 为 1，C4 的大九度 D5 为 1） */
     octaveOffset: number
     pianoKeyId: number
   }

   export interface I_ChordSpelling {
     rootStep: T_NoteStep
     rootAlter: T_AlterValue
     /** 按度数升序（根音 1 开头）的具体五线谱音名列表 */
     notes: readonly I_ChordDegreeNote[]
     /** 度数 → 具体音名映射 */
     degreeNotes: Partial<Record<1 | T_ChordIntervalNum, I_ChordDegreeNote>>
     /** 自然音个数（alter === 0） */
     naturalNotesNum: number
     /** 变化音个数（alter !== 0） */
     alteredNotesNum: number
     /** 单升/单降音个数（|alter| === 1） */
     singleAlteredNum: number
     /** 重升/重降音个数（|alter| === 2） */
     doubleAlteredNum: number
     /** 全和弦变音半音有符号代数和（∑ alter） */
     alterSum: number
     /** 全和弦变音半音绝对值总和（∑ |alter|，衡量真实谱面负担：A♭aug3 = 1 < G♯aug3 = 4） */
     absAlterSum: number
     /** 理论拼写标记：含重升降（doubleAlteredNum > 0）或全部音均带变音（naturalNotesNum === 0）时为 true */
     isTheoretical: boolean
     /** 等音替换根音建议：当 isTheoretical 为 true 且同键存在更简合法拼写时指向该首选等音根音，否则为 null */
     enharmonicRoot: readonly [T_NoteStep, T_AlterValue] | null
   }
   ```

3. **`Chord` 下探第三层的公开方法（与 `Scale` 完全对称）**：
   - `getSpellings(): readonly I_ChordSpelling[]`：枚举当前 `rootPianoKeyId` 下的 **17 个标准 `isNormal === true` 候选根音拼写**（白键唯一自然根音，黑键一升一降；`97 × 17 = 1,649`，杜绝白键异名根音 `B♯/C♭/E♯/F♭` 篡夺 `Cdim7` / `Eaug3` 等白键首选拼写），剔除 `|alter| >= 3` 的不存在方案，按谱面最简确定性顺序排列（① `doubleAlteredNum` 更少优先；② `absAlterSum` 更小优先；③ `alteredNotesNum` 更少优先；④ 平手时降号系 `alterSum < 0` 排前）；
   - `getPreferredSpelling(prefer?: "flat" | "sharp"): I_ChordSpelling`：一键返回最简首选五线谱和弦拼写（平手时按 `prefer` 决胜，默认 `"flat"`）；
   - `getSpelling(step: T_NoteStep, alter?: T_AlterValue): I_ChordSpelling`：指定根音音名获取第三层拼写（接受全部 **35 个 `|rootAlter| <= 2` 根音**，`alter` 省略时由 `step` 与 `rootPianoKeyId` 推导至 `-2..+2`）；若键位不符或触发 `|alter| >= 3` 在第三层不存在（如 `F♭dim7`），**必须**显式抛 `ChordError` 并附带 `getPreferredSpelling()` 的同键合法等音建议；
   - `spellingToNotes(spelling: I_ChordSpelling, rootOctave = 4): Note[]`（纯函数辅助，将 `spelling.notes` 按 `new Note(n.step, n.alter, rootOctave + n.octaveOffset)` 实例化为精确八度 `Note[]`）。

## 5. 内部 97 和弦预置词典（`typescript/ChordFormula/`）

### 5.1 定位、数量与编译派生字段（废除 `chord-instances.json`）

- **必须**维持 **97** 个预置公式条目（`static-data/chord-formulas.json`，包含 18 个纯骨架条目 + 79 个高频带装饰词条），专供反查哈希表、`scoreChroma`、O(1) 命名认亲与只读和弦图鉴消费；**正式废除**旧 1.3 MB `static-data/chord-instances.json` 与 `ts-dev/generateChordInstances.ts`（`findNotesInChords` 与 `findPcset` 在模块初始化期直接对 97 公式 `baseKeyMask` 位旋转 12 次内存构建轻量索引）。
- `I_ChordFormulaMeta` 编译产物字段：`chordFormulaId`、`skeletonId`、`triadSkeletonId`、`isSkeleton`、`decorations`、`cnName`、`name`、`scoreDisplay`、`intervalList`、`degreeToIntervalMap`、`notesNum`、`semitonesList`、`baseKeyMask`（以 `0` 为根的 12-bit 键位掩码）、`tags`。
- `tags`（`deriveTags`）、`baseKeyMask` 与 `skeletonId` / `triadSkeletonId` / `isSkeleton` / `decorations`（`deriveSkeleton`）**必须**由编译器自动推导注入，**禁止**手写进 JSON5 数据源。

### 5.2 只读图鉴查询函数

| 函数 | 行为 |
|---|---|
| `SKELETON_IDS` / `TRIAD_SKELETON_IDS` | 导出 18 个功能骨架 ID 与 6 个三音根基 ID 只读元组 |
| `isSkeletonId(id: string): id is T_SkeletonId` | 判断字符串是否为 18 个原子骨架 ID |
| `getChordFormulaByTags(tags: string[])` | 只读和弦图鉴标签查询；空数组返回全部 97 条元数据 |
| `getChordFormulaMetaById(id)` | 按内部 `chordFormulaId` 读取只读词条元数据 |
| `deriveTags(intervalList)` / `deriveSkeleton(intervalList)` | 导出五维标签与骨架分解纯函数 |

### 5.3 v6.0 内部词典 12 个 ID 规范化、展示脱钩与标签修复（用户裁决 2026-12-24，不保留旧 ID 兼容）

依据 `spec/01 §4.2` 与 18 骨架方案 A（`maj6` / `min6` 晋升四音功能骨架），`v6.0` 对 97 词典表执行以下一次性规范化（走 `ts-dev/raw-static/` → 全量重烘焙管线，全表 97 个 ID 100% 满足 `^[a-z][a-z0-9#]*$`）：

#### 1. 12 个 `chordFormulaId` 统一规范化

| 原 v5.0 ID | 新 v6.0 规范 ID | `skeletonId` | `decorations` | `scoreDisplay` | 规范化依据 |
|---|---|---|---|---|---|
| `maj3add6` | **`maj6`** | `maj6` | `{}` | `"6"` | 晋升 18 功能骨架，对齐 Martin 2023 / Harte / ISMIR 14 核心类 |
| `min3add6` | **`min6`** | `min6` | `{}` | `"m6"` | 晋升 18 功能骨架，对齐 Martin 2023 / Harte / ISMIR 14 核心类 |
| `maj3add6add9` | **`maj6add9`** | `maj6` | `{9: "maj"}` | `"69"` | `$base: "maj6"` + `$add[[maj,9]]`，`toSkeleton()` 退回 `maj6` |
| `min3add6add9` | **`min6add9`** | `min6` | `{9: "maj"}` | `"m69"` | `$base: "min6"` + `$add[[maj,9]]`，`toSkeleton()` 退回 `min6` |
| `add2` | **`maj3add2`** | `maj3` | `{2: "maj"}` | `"add2"` | 补齐 `maj3` 基座前缀，对齐 `maj3add9` / `maj3add11` |
| `madd2` | **`min3add2`** | `min3` | `{2: "maj"}` | `"madd2"` | 补齐 `min3` 基座前缀，对齐 `min3add9` / `min3add11` |
| `add#11` | **`maj3add#11`** | `maj3` | `{11: "aug"}` | `"add#11"` | 补齐 `maj3` 基座前缀 |
| `madd#11` | **`min3add#11`** | `min3` | `{11: "aug"}` | `"madd#11"` | 补齐 `min3` 基座前缀 |
| `6sus2` | **`sus2add6`** | `sus2` | `{6: "maj"}` | `"6sus2"` | 消除数字开头，对齐 `$base: "sus2" + $add[[maj,6]]` |
| `6sus4` | **`sus4add6`** | `sus4` | `{6: "maj"}` | `"6sus4"` | 消除数字开头，对齐 `$base: "sus4" + $add[[maj,6]]` |
| `7add13` | **`dom7add13`** | `dom7` | `{13: "maj"}` | `"7add13"` | 消除数字开头并补齐 `dom7` 前缀（同时修复 `bake.ts` `startsWith("dom")` 判定） |
| `augmaj7` | **`maj7#5`** | `maj7` | `{5: "aug"}` | `"maj7#5"` | 基座改为 `$base: "maj7", $set: {"5": "aug"}`，对齐 `maj7b5` / `maj9#5` |

> 注：`dom7add6` 在 `chord-formulas.json5` 中的 `$base` 同步由旧 `"maj3add6"` 修正为 `"dom7"` + `$add: [["maj", 6]]`（其 `skeletonId` 为 `"dom7"`、`decorations` 为 `{6: "maj"}`）。`halfdim7` 保持不变。

#### 2. 2 处 `scoreDisplay` 规范化修正

1. **`maj3b5`：`scoreDisplay` 由 `"b5"` 改为 `"(b5)"`**：根除 `C` + `"b5"` → `"Cb5"`、`B` + `"b5"` → `"Bb5"` 与降号根音强力和弦（`Cb5` / `Bb5`）的记谱碰撞，确保 `format → parse` 往返无歧义（输出 `C(b5)`、`B(b5)`）。
2. **`maj7`：`scoreDisplay` 由 `"M7"` 改为 `"maj7"`**：与同家族 `maj9..13`、`maj7b5/#5/#11`、`maj7sus2/4` 统一为小写 `maj` 基准记谱；大写 `CM7` 或三角 `CΔ7` 统一由输出层 `formatChordSymbol` 的 `qualityStyle` 投影。

#### 3. `deriveTags` 结构标签补齐

- `deriveStructureTags(degrees)` **必须**将「含三度（`degrees.has(3)`）且含 2 度或 4 度附加音（`degrees.has(2) || degrees.has(4)`）」纳入 `"add"` 标签判定，使 `maj3add2` 与 `min3add2` 正确携带 `"add"` 标签。

## 6. 基座 DSL（数据源层，`ts-dev/raw-static/chord-formulas.json5`）

- 完整定义根仅 6 个：`maj3/min3/dim3/aug3/sus2/sus4`；展开顺序：递归 `expand($base)` → 应用 `$set` → 追加 `$add` → 按度数升序。
- 引用图**必须**满足性质秩严格偏序（`p=0, maj=0 < min=1 < aug=2, dim=2 < aug+=3, dim-=3`）且无环；`$set` 仅限同名前缀，跨前缀只许 `$add` 堆叠。
- 编译器回填：`chordFormulaId`、`skeletonId`、`triadSkeletonId`、`isSkeleton`、`decorations`、`semitonesList`、`baseKeyMask`、`notesNum`、`degreeToIntervalMap`、`tags`、`scoreDisplay`，并校验 97/97 `(skeletonId, decorations)` 双向无碰撞双射。

## 7. 工厂（`typescript/factory/getChord.ts`）

```ts
getChord(step: string, alter: number, skeletonId: T_SkeletonId): Chord
```

- 音名快捷创建：内部换算 `pianoKeyId` 后调用 `new Chord(rootPianoKeyId, skeletonId)`，**同样严格只接收 18 个 `T_SkeletonId`**（`step` 自动 `trim().toUpperCase()`）。
- 实测预期（v6.0）：`getChord("C", 0, "maj7").set("#11")` → `skeletonId: "maj7"`, `matchedFormulaId: "maj7#11"`, `scoreSymbol: "maj7#11"`, `pianoKeyIds: [0, 4, 7, 11, 6]`。
- 校验：非法 `step` → `FactoryError("Invalid step.")`；`|alter| > 2` → `FactoryError("Invalid alter.")`；非 18 骨架 `skeletonId` → 抛 `ChordError`。

## 8. 不变量

1. `pianoKeyIds[0]` **必须**是根音键位。
2. 任意构造路径（`new Chord(root, skel).set(...)`、`Chord.fromSymbol(...)`、`restoreChord(entry)`）只要产生相同 `(rootPianoKeyId, intervalPanel)`（且无孤立 `omit` 差异），其 `(skeletonId, decorations, matchedFormulaId, scoreSymbol)` **必须** 100% 恒等。
3. 对全部 97 条内部词典项，构造 `new Chord(root, meta.skeletonId)` 并应用 `meta.decorations` 后，其 `matchedFormulaId` **必须**等于 `meta.chordFormulaId`、其 `keyMask` **必须**等于 `rotate(meta.baseKeyMask, root)`，且调用 `.toSkeleton()` 后的 `skeletonId` 不变、`isSkeleton === true`。
4. 第三层 `ChordSpelling` **必须**遵守七进制一音一字母铁律（`Fm → F, A♭, C`；`Cdim7 → C, E♭, G♭, B𝄫`），任一度需 `|alter| >= 3` 时在第三层判定不存在（`getSpellings()` 剔除，`getSpelling(step, alter?)` 显式抛 `ChordError` 并附同键合法等音建议）。
5. 内部公式 ID 全库（数据源、哈希表、端口生成物）**必须**一致且满足 `spec/01 §4.2` 语法铁律；**禁止**手改 `static-data/`。

---

## 9. 和弦符号解析规范（`parseChordSymbol`，v6.0 定稿，用户裁决 2026-12-24）

> 定位：纯函数输入解析层（N:1 收敛）——把外部文本记谱（AI 识别输出、乐谱标记、内部词典名）
> 解析为规范 `(skeletonId, decorations)` 骨架面板 + 根音/低音 `pianoKeyId` + 可选内部词典 `formulaId`，
> **禁止**修改 `pianoKeyId` 身份模型或强行把非 3–7 音对象（强力和弦 `C5`、无和弦 `N.C.`）塞入 97 词典表。

### 9.1 为什么采用「四阶段组合式解析」而非扁平字典

调研主流开源实现（`no-chris/chord-symbol`、`tonaljs/tonal`、`mir-evaluation/mir_eval`、
`music21/scorekit`、`MuseScore`、`rust-music-theory`、`twitchax/kord`）的共同结论：

- 仅靠扁平字典查表（旧版 `tonal` 路线）无法覆盖任意组合修饰（例如 `Cmaj3#5`、`C7(b9,#11,omit5)`）；
- 引入外部语法生成器（如 `kord` 的 `pest` PEG）违背 `music12` 零第三方依赖契约；
- **必须**采用**零依赖手写四阶段组合式管线**：结构切分 → 基座识别 + 修饰词流词法 →
  度数面板（`degree → intervalType`）合成与一致性校验 → 18 骨架规范分解与内部词典归约（与 §1
  `Chord = skeletonId + decorations` 100% 同构）。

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
  /** 归约后的 18 原子骨架 id（如 "maj3"、"maj6"、"dom7"；power/no_chord/unknown 为 null） */
  skeletonId: T_SkeletonId | null
  /** 相对 skeletonId 的规范装饰/变音/省略面板（纯骨架或非 chord 时全空） */
  decorations: I_TransformPanel
  /** 内部 97 词典精确命中 id（如 "aug3"、"maj3b5"、"halfdim7"；表外组合或非 chord 时为 null） */
  formulaId: string | null
  /** 相对 skeletonId 的原子变换摘要（omit / sharp / flat / add；纯骨架为 {}） */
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
   - 括号内支持 `,`、`;`（原生兼容 `music12` 自身 `Chord.scoreSymbol` 输出如 `7(#5;b9)`、`maj7(add9,11;#5;omit3)`）
     与空白分隔，并支持动词继承：`(add9,11)` → `add9` + `add11`，`(omit3,5)` → `omit3` + `omit5`，`(no3,5)` → `omit3` + `omit5`。
2. **最长前缀基座识别**（按最长可匹配前缀切分基座，并防止贪心吞并修饰词）：
   - **硬防坑规则**（借鉴 MuseScore 与 `chord-symbol`）：
     - `madd...` **必须**切为 `m` + `add...`，禁止切为 `ma` + `dd...`；
     - `omit...` / `no...` **必须**识别为省略动词，禁止把 `omit` 首字母 `o` 误判为 `dim`；
     - 后接 `#`/`b`/`+`/`-` + 数字的修饰词（如 `Cmaj3#5`、`Cm7b5b9`）在基座切分时可作为边界；
   - **支持的基座集合**（基座负责写入初始 `intervalPanel`）：
     - 全部 **97 个 `v6.0` 规范 `chordFormulaId`** 原名（如 `maj3`, `min3`, `dim3`, `aug3`, `maj6`, `min6`, `maj6add9`, `min6add9`, `dom7`, `halfdim7`, `minmaj7`, `maj3add2`, `sus2add6`, `dom7add13`, `maj7#5` 等）；
     - 全部 **97 个 `scoreDisplay`** 与主流乐谱别名：
       - 三和弦：`""` / `M` / `maj` / `major` → `maj3`；`m` / `-` / `min` / `minor` → `min3`；
         `dim` / `o` / `°` → `dim3`；`aug` / `+` → `aug3`；`sus` / `sus4` → `sus4`；`sus2` → `sus2`；
       - 强力和弦：`5`（无三度、无七度延伸时）→ `kind: "power"`, `intervalPanel: { 5: "p" }`；
       - 六和弦与挂留六：`6` / `maj6` → `maj6`；`m6` / `-6` / `min6` → `min6`；
         `69` / `6/9` / `maj69` / `maj6add9` → `maj6add9`；`m69` / `m6/9` / `min69` / `min6add9` → `min6add9`；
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

#### Stage 3 · 18 骨架规范分解与内部词典归约（Canonical Skeleton Folding，用户裁决 2026-12-24）

合成最终 `intervalPanel` 后（非 `power` / `no_chord` / `unknown`）：

1. **统一 18 骨架分解（必须）**：调用 §1.2 `decomposeIntervalPanel` 将 `intervalPanel`（及显式 `omit`）唯一分解为 `(skeletonId, decorations)`，并导出相对 `skeletonId` 的原子 `transforms`：
   - 例：`Cmaj3#5`、`C+`、`Caug`、`C:aug` → 最终面板 `{ 3: "maj", 5: "aug" }` → `skeletonId: "aug3"`, `decorations: 全空`, `formulaId: "aug3"`；
   - 例：`C(b5)`、`Cmaj3b5` → `skeletonId: "maj3"`, `decorations: { 5: "dim" }`, `formulaId: "maj3b5"`；
   - 例：`C69`、`C6/9` → `skeletonId: "maj6"`, `decorations: { 9: "maj" }`, `formulaId: "maj6add9"`；
   - 例：`Cm7b5`、`Cø`、`Cø7`、`F#:hdim7` → `skeletonId: "halfdim7"`, `decorations: 全空`, `formulaId: "halfdim7"`。
2. **内部 97 词典 O(1) 匹配**：用 `(skeletonId, decorations)` 逆查内部 97 词典；若精确命中则回填 `formulaId`（如 `"maj3b5"`），若为 97 词典外的自由组合（如 `Cmaj7(omit5)`、`C7(#9,b13)`），则 `formulaId: null`，其 `(skeletonId, decorations)` 依然 100% 精确完备！

### 9.4 `bass` 与 `pianoKeyIds` 关系不变量

- `parsed.pianoKeyIds` **必须**只反映 `root + intervalPanel` 构成的和弦本体音高类（与 `Chord.pianoKeyIds` 一致），**禁止**因为出现和弦外低音（如 `C/D`、`F/G`）而污染 `skeletonId`、`formulaId` 或 `intervalPanel`；
- 低音信息独立存放在 `bassPianoKeyId` / `bassStep` / `bassAlter`；需要实际发声全音集时由消费端显式合并 `[bassPianoKeyId, ...pianoKeyIds]`。
- `parsedChordToChord(parsed)`（以及 `Chord.fromSymbol` 内部）：
  - `kind === "chord"` 时**必须**直接由 `new Chord(rootPianoKeyId, skeletonId)` 并应用 `decorations` 构造等价 `Chord` 实例（完全不依赖 97 预置 ID，天然覆盖表内与表外全部和弦！）；
  - `kind !== "chord"`（`power` / `no_chord` / `unknown`）时 `parsedChordToChord` 返回 `null`（`Chord.fromSymbol` 抛 `ChordError`）。


