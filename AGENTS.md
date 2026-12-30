# AGENTS.md — music12 v6.0.0 AI Guide

> 本文件专为 AI（Claude / GPT / Cursor 等）与仓库贡献者编写，提供 music12 `v6.0.0`（TypeScript / Rust / Go 三语言同构实现）的设计理念、镜像三层架构、完整 API 速查与工程开发规范。

## 核心理念：pianoKeyId 是一等公民

music12 以**钢琴键（`pianoKeyId`，`0–11` 整数）**为基础抽象，而非音名（C/D/E）。原因：音名有记谱歧义（C♯ 还是 D♭？），但 `pianoKeyId` 是客观唯一的——`pianoKeyId = 1` 永远是同一个琴键，不管你记作 C♯ 还是 D♭。

所有乐理概念都建立在 `pianoKeyId` 之上：
- **音符**：`step`（音名）+ `alter`（升降号 `-2..+2`）→ `pianoKeyId`（`0–11`）
- **绝对音高**：正向 `pitchValue = 逻辑八度 × 12 + 原始半音数`（**C5 = 60**，非单射——等音拼写同高）；反向 `pitchValue → (实际八度, pianoKeyId)`（`floor(pitchValue / 12)` 与非负正模 `((pitchValue % 12) + 12) % 12`，双射）。原始半音数域 `[-2, 13]`：`C♭ = -1`、`B♯ = 12` 是减二度/增七度语义拼写。`Note.octave` 是**逻辑八度**（归属不带升降的字母 CDEFGAB），跨 C 界拼写时**实际八度**与之差 1；**禁止**拿 `(逻辑八度, pianoKeyId)` 组合求 `pitchValue`（同逻辑八度同键下 `C♭4 = 47`、`B4 = 59` 不定，详见 `spec/01 §3`）
- **和弦**：镜像三层递进（第一层 `18 SkeletonId` + `decorations` / 幕后 97 公式词典 → 第二层客观琴键 `Chord` → 第三层五线谱拼写 `ChordSpelling` + 四阶段符号解析与输出投影）
- **调式**：镜像三层递进（第一层 `45 ScaleMode` 唯一半音模板 + `63 ScaleProfile` 文化角色档案 → 第二层客观琴键 `Scale` → 第三层五线谱拼写 `ScaleSpelling`）
- **等音 / 等和弦**：`pianoKeyId` 相同 = 同一个键或同一组键，只是不同记谱或不同功能读法

## pianoKeyId 与位置符号（SYMBOLS）对照表

```
ID:     0   1       2   3       4   5   6       7   8       9   10      11
音:     C   C♯/D♭   D   D♯/E♭   E   F   F♯/G♭   G   G♯/A♭   A   A♯/B♭   B
符号:   C   P       D   Q       E   F   X       G   Y       A   Z       B
键:     白  黑      白  黑      白  白  黑      白  黑      白  黑      白
```

> 单字母位置符号 `C P D Q E F X G Y A Z B` 用于哈希键、位置助记与 `findNotesInChords` / `findNotesInScales` 输入；黑键符号 `P/Q/X/Y/Z` **禁止**当作五线谱音名使用。

## 导入方式（12 个 npm 子路径导出）

```ts
// 推荐：子路径导入（treeshaking 最彻底）
import { Note } from "music12/note"
import { Chord, parseChordSymbol, spellingToNotes } from "music12/chord"
import { Scale } from "music12/scale"
import { getScaleProfiles } from "music12/scale-mode"
import { findChord, findNotesInChords, findNotesInScales, formatChordSymbol } from "music12/find"
import { getNote, getChord, getScale, getInterval } from "music12/factory"

// 也可以：主入口具名导入
import { Note, Chord, Scale, findChord, formatChordSymbol } from "music12"
```

`package.json` 全部 **12 个可用子路径**：`note` `interval` `scale` `scale-mode` `chord` `chord-formula` `find` `key-signature` `circle-of-fifths` `radix` `pianokey` `factory`。

---

## 和弦镜像三层架构（18 原子骨架 → Chord → ChordSpelling）

### 第一层：18 原子功能骨架（`T_SkeletonId`）与幕后 97 公式双射

- **新建入口唯一抽象**：`new Chord(rootPianoKeyId, skeletonId)` 与 `getChord(step, alter, skeletonId)` **严格只接收 18 个 `T_SkeletonId`**（对新建入口彻底隐藏内部 97 预置词表，传入非骨架 ID 编译期与运行期均报错）：
  - **三音/挂留根基（6，`T_TriadSkeletonId`）**：`maj3` `min3` `dim3` `aug3` `sus2` `sus4`
  - **六度四音骨架（2）**：`maj6` `min6`
  - **七度四音骨架（6）**：`maj7` `dom7` `min7` `halfdim7` `dim7` `minmaj7`
  - **挂留七度骨架（4）**：`dom7sus2` `dom7sus4` `maj7sus2` `maj7sus4`
- **幕后 97 规范公式词典（`T_ChordFormulaId`）**：全部 97 个 ID 均满足小写 ASCII 语法 `^[a-z][a-z0-9#]*$`，编译期自动注入 12-bit `baseKeyMask`、`tags`（`deriveTags`，含 `maj3add2`/`min3add2` 的 `"add"` 标签）以及 97/97 零碰撞双向映射 `(skeletonId, decorations) ↔ formulaId`。
  - `v6.0.0` 规范化的 12 个核心公式 ID：`maj6`（`"6"`）、`min6`（`"m6"`）、`maj6add9`（`"69"`）、`min6add9`（`"m69"`）、`maj3add2`（`"add2"`）、`min3add2`（`"madd2"`）、`maj3add#11`（`"add#11"`）、`min3add#11`（`"madd#11"`）、`sus2add6`（`"6sus2"`）、`sus4add6`（`"6sus4"`）、`dom7add13`（`"7add13"`）、`maj7#5`（`"maj7#5"`）；
  - 记谱基底同步规范：`maj3b5` 的 `scoreDisplay` 为 `"(b5)"`（杜绝 `B(b5)` 与 `Bb5` 强力和弦碰撞），`maj7` 的 `scoreDisplay` 为 `"maj7"`（`M7`/`Δ7` 交由输出层 `qualityStyle` 投影）。
  - 完整只读图鉴查询：`getChordFormulaByTags([])`（返回全部 97 条）、`getChordFormulaMetaById(id)`、`SKELETON_IDS`、`TRIAD_SKELETON_IDS`、`isSkeletonId`。

### 第二层：客观琴键 `Chord`、叠置变换与两级纯剥离

第二层纯由 `(rootPianoKeyId + semitoneGap) % 12` 实时合成，零烘焙实例表依赖，永不因记谱超界报错。

```ts
import { Chord } from "music12/chord"
import { getChord } from "music12/factory"

// 1. 仅从 18 骨架构建，配合 .ext(9|11|13) 与顺序无关变长 .set(...)
const c13s11 = getChord("C", 0, "dom7").ext(13).set("#11") // matchedFormulaId === "dom13#11", scoreSymbol === "13#11"
const altDom = new Chord(0, "dom7").set("#5", "b9")        // 与 .set("b9", "#5") 规范态恒等；同度冲突如 .set("b9", "#9") 抛 ChordError
const shell  = new Chord(0, "maj7").setOmit(5)             // scoreSymbol === "maj7(omit5)"
const sus4   = new Chord(7, "dom7").setSus(4)              // skeletonId 自动归约为 "dom7sus4"

// 2. 局部卸载与清空装饰
altDom.unset(9)          // 卸载 9 度装饰，回到 dom7#5
altDom.clearDecorations() // 等价 clearTransform()，回到纯 dom7 骨架

// 3. 两级纯剥离（返回新实例，不修改原对象）
c13s11.toSkeleton()      // 第一阶剥离（18 功能骨架层）→ C dom7
c13s11.toTriadSkeleton() // 第二阶剥离（6 三音/挂留根基层）→ C maj3

// 4. 客观琴键属性与自反查（以 rootPianoKeyId 为最低音向上递增合成 MIDI 调用 findChord）
c13s11.pianoKeyIds        // 根音开头的度数序去重键位
c13s11.pianoKeyIdsSorted  // 升序键位
c13s11.keyMask            // 12-bit 位掩码
c13s11.degreeToPianoKeyId // { 1: 0, 3: 4, 5: 7, 7: 10, 9: 2, 11: 6, 13: 9 }
c13s11.find()             // 自身读法保证 isRootPosition === true
```

> `.ext(9 | 11 | 13)` 仅适用于 12 个六度/七度四音骨架（纯三音/挂留骨架调用抛 `ChordError`，无七度加音请用 `.set(9)` / `.set(11)`）。

### 第三层：五线谱拼写 `ChordSpelling` 与四阶段符号解析 `parseChordSymbol`

```ts
import { Chord, parseChordSymbol, parsedChordToChord, spellingToNotes } from "music12/chord"

// 1. 第三层严格五线谱七进制拼写（零实例表，天然支持 97 表外任意组合）
const fm = new Chord(5, "min3")
const pref = fm.getPreferredSpelling() // F(0), A♭(-1), C(0)，含整数跨 C 界进位 octaveOffset: [0, 0, 1]
const notes = spellingToNotes(pref, 4) // [F4, A♭4, C5]（精确逻辑八度 Note[]）

// getSpellings() 枚举当前键位下 17 个 isNormal 标准根音，剔除 |alter| >= 3 方案并按谱面最简排序
// getSpelling(step, alter?) 接受全部 35 个 |rootAlter| <= 2 根音；任一度 |alter| >= 3（如 F♭dim7）抛 ChordError 并附等音建议
const gbDim7 = new Chord(6, "dim7").getSpelling("G", -1) // isTheoretical: true, enharmonicRoot: ["F", 1]

// 2. 四阶段组合式符号解析器（Harte 25 shorthand + 度数低音 / Pop & Jazz Unicode / 97 规范 ID / 哨兵）
const parsed = parseChordSymbol("F#:min7/C#") // dialect: "harte", rootPianoKeyId: 6, bassPianoKeyId: 1, skeletonId: "min7"
const chord  = Chord.fromSymbol("Cmaj7#11")   // kind === "chord" 快捷转 Chord；等价 parsedChordToChord(parseChordSymbol(...))
parseChordSymbol("Bb5")                       // kind: "power"（2 音强力和弦，rootPianoKeyId: 10）
parseChordSymbol("N.C.")                      // kind: "no_chord", dialect: "sentinel"
parseChordSymbol("X")                         // kind: "unknown",  dialect: "sentinel"
// 模糊缩写 "C7alt" 显式抛 ChordError，禁止静默猜测音集
```

---

## 音阶镜像三层架构（45 ScaleMode + 63 ScaleProfile → Scale → ScaleSpelling）

### 第一层：45 个唯一 `ScaleMode` + 63 张 1:N `ScaleProfile` 文化角色档案

- **45 个唯一客观结构（`T_ScaleModeId`）**：严守「1 种客观 `intervalList` = 1 个唯一 `scaleModeId`」，7 槽统一对齐（`degreeIntervals` / `degreeSemitones` / `degreeAlterations`，槽 0 恒为主音，五声/六声缺度为 `null`），附 `semitones`、`notesNum`、`baseKeyMask`、`tonicQuality`（`"major" | "minor" | "halfdim7" | "dim7"`）、`forte`（`PROMETHEUS` 为 `"6-34A"`）、`tags` 与 `profileIds`：
  - 自然七调式（7）：`NATURAL_MAJOR` `DORIAN` `PHRYGIAN` `LYDIAN` `MIXOLYDIAN` `NATURAL_MINOR` `LOCRIAN`
  - 和声小调族（7，含 `ULTRA_LOCRIAN`）、和声大调族（7）
  - 旋律小调上行族（6，含爵士关键 `ALTERED`）+ 旋律大调下行（1：`MELODIC_MAJOR_DESCENDING`，与旋律小调 V 级 `MIXOLYDIAN_FLAT6` 共享结构）
  - 双重和声族（6）、其他西乐常用（3：`NEAPOLITAN_MAJOR` `NEAPOLITAN_MINOR` `HUNGARIAN_MAJOR`）
  - 对称六声（3：`WHOLE_TONE` `PROMETHEUS` `AUGMENTED`；八音 octatonic 破坏「度数 ↔ 音 1:1」七进制鸽笼铁律，永久属 special-sets 通道）
  - 中国传统五声（5：`GONG` `SHANG` `JUE` `ZHI` `YU`）
- **63 张 1:N 文化与音级角色档案（`I_ScaleProfile`）**：45 个主档案 + 18 个跨体系同形档案（`IONIAN`、`AEOLIAN`、`MIXOLYDIAN_FLAT6` 及中国雅乐/清乐/燕乐 15 七声调式）。每个有效音级标注 **6 类纯客观定性角色 `T_ScaleDegreeRole`**：
  - `"tonic"`（主音）｜`"characteristic"`（调式特征音，如 Dorian ♮6 / Lydian ♯4）｜`"leading"`（11 半音功能导音）｜`"pillar"`（稳定骨干音，西乐 3/5 度与中国五正音）｜`"normal"`（常规调内音）｜`"passing"`（中国七声二变偏音：清角/变徵/变宫/闰），并附可选阶名 `label` 与 1 半音吸附解决目标 `tendencyTo`。
- 查询函数：`resolveScaleModeId`、`getScaleProfiles`、`getScaleProfileById`、`getAllScaleProfileList`、`getScaleModeMetaById`、`getScaleModeByTags`。

### 第二层：客观琴键 `Scale` 与顺阶和弦

第二层纯由 `(rootPianoKeyId + semi) % 12` 与 `rotate(baseKeyMask, root)` 实时无表合成，**绝不掺入五线谱升降号计数**。

```ts
import { Scale } from "music12/scale"
import { getScale } from "music12/factory"

// 构造入口兼容 45 结构 ID、63 档案 ID 及上下行便利别名（MELODIC_MINOR / MELODIC_MINOR_DESCENDING / MELODIC_MAJOR_ASCENDING）
const cMajor = new Scale(0, "NATURAL_MAJOR")
const dYayue = getScale("D", 0, "YA_YUE_YU") // scaleModeId === "DORIAN", profileId === "YA_YUE_YU"

cMajor.pianoKeyIds              // [0, 2, 4, 5, 7, 9, 11]
cMajor.keyMask                  // 12-bit 位掩码
cMajor.degreeToPianoKeyId       // { 1: 0, 2: 2, ..., 7: 11 }（缺度为 null）
cMajor.hasPianoKeyId(4)         // true
cMajor.getDegreeByPianoKeyId(4) // 3（调外返回 null）
cMajor.getDegreeAndAlter(4)     // { degree: 3, alter: 0 }
cMajor.getPianoKeyIdByDegree(5) // 7（缺度抛 ScaleError）
cMajor.getNoteByIntervalNum(9)  // { pianoKeyId: 2, octave: 1 }（五声缺度返回 null）

// 顺阶和弦：从该级 rootKey 起向上单调递增合成 MIDI 调用 findChord，原位读法排首
cMajor.getScaleDegreeChord7(5)  // 首读法 Gdom7（isRootPosition: true）
cMajor.chord7OfDegreesList      // ["Cmaj7", "Dmin7", "Emin7", "Fmaj7", "Gdom7", "Amin7", "Bhalfdim7"]
```

### 第三层：五线谱拼写与调号统计 `ScaleSpelling`

```ts
const k1 = new Scale(1, "NATURAL_MAJOR")

// getSpellings() 枚举 21 个 |rootAlter| <= 1 根音，剔除 |alter| >= 3 方案；
// 以 isNormal 标准根音作为第 0 排序键（防 B♯/C♭/E♯/F♭ 篡夺白键首选），再按 doubleAlteredNum → absAlterSum → alteredNotesNum → alterSum < 0 排序
const all  = k1.getSpellings()          // [D♭ 大调 (5♭), C♯ 大调 (7♯)]
const pref = k1.getPreferredSpelling()  // D♭ 大调（平手如 F♯ 6♯ vs G♭ 6♭ 按 prefer: "flat" | "sharp" 决胜，默认 "flat"）
pref.keySignature                       // -5（附 accidentals、alterSum、alterDirectionSum、absAlterSum、isTheoretical、enharmonicRoot）

// getSpelling(step, alter?) 接受全部 35 个 |rootAlter| <= 2 根音；
// 任一度 |alter| >= 3（如 A♯ WHOLE_TONE、G𝄪 LYDIAN）显式抛 ScaleError 并附同键合法等音建议
const cSharp = k1.getSpelling("C", 1)   // alterSum: 7, isTheoretical: true, enharmonicRoot: ["D", -1]
```

---

## 查找、对偶反查、输出直通与 Chroma 打分引擎（`music12/find`）

### 1. 离散 3–7 音哈希识别：`findChord` / `findByHash` / `bassUtils`

```ts
import { findChord, findByHash, getBassPianoKeyId, isInversion, slashDisplay } from "music12/find"

// 输入 MIDI 音高（统一非负正模 ((x % 12) + 12) % 12，支持跨 0 负 MIDI），O(1) 直查 3–7 音 3,223 键集五张哈希表
findChord([60, 64, 67, 70]) // → [{ formulaId: "dom7", rootPianoKeyId: 0, bassPianoKeyId: 0, isRootPosition: true, isInversion: false, ... }]

// 等和弦并列与过滤配置：{ isStrict?, rootPianoKeyId?, onlyRootPosition?, fallback? }
findChord([60, 64, 67, 69])                          // Cmaj6 (原位) + Amin7 (转位) 并列
findChord([60, 64, 67, 69], { rootPianoKeyId: 9 })   // 指定根音 A → 只留 Amin7（isRootPosition: false, isInversion: true）
findChord([60, 64, 67, 69], { onlyRootPosition: true }) // 只留原位读法 → Cmaj6
findChord([60, 64, 67], { isStrict: true })          // 严格完全匹配（isExact）
findChord([60, 63, 64])                              // 同度双音 → special-set 一等读法（117 形，isChordFormula: false, setEntity getter）

// 纯音高类 O(1) 直查（无八度与低音字段）与低音辅助纯函数
findByHash([0, 4, 7])
getBassPianoKeyId([64, 67, 72])                      // 4（E）
```

> 少于 3 个独立音高类抛错；`> 7` 音返回 `[]`（可传 `{ fallback: "pcset" }` 降级集合论身份，内存从 97 公式 `baseKeyMask` 位旋转构建最近和弦）；结果带惰性 `chord` / `setEntity` getter。

### 2. 对偶包含关系反查：`findNotesInChords` & 7 档 `T_ScaleScope` `findNotesInScales`

两个 API 严格镜像对称，输入支持单音或数组（`0–11` 整数或 12 单字母符号 `C P D Q E F X G Y A Z B`，拒绝 `"C#"`/`"Bb"` 歧义音名）：
- **1 音 vs 多音根音排除对偶规则**：
  - **单音输入（去重后 `K === 1`）**：默认自动排除以该音自身为根/主音的零信息量结果（传 `{ includeOwnRoot: true }` 可保留）；
  - **多音输入（`K >= 2`）**：默认**不排除**输入音作为根/主音（因为多音联合本身就能有效区分性质）；
  - **`excludeRoots`**：在单音与多音下均叠加排除。

```ts
import { findNotesInChords, findNotesInScales, findByScaleHash, findScaleByDegreePositions } from "music12/find"

// A. 和弦侧：默认 scope: "skeletons"（18 骨架 + power5 = 228 项），支持 scope: "all"（97×12）与 formulaIds
findNotesInChords("C")                              // 自动排除 C 根和弦；命中 Amin3 (min3, +3)、Fmaj3 (p5, +7) 等
findNotesInChords(["C", "E"], { scope: "all" })     // 保留 C 根和弦，每项带 matchedNotes 与惰性 chord getter

// B. 音阶侧：7 档冷热 T_ScaleScope（major | minor | majorMinor | diatonic | western | pentatonic | all，支持数组并集）
// 默认 scope: "majorMinor"（仅扫 24 条自然大小调，热度前置 540 条紧凑位掩码池，支持 limit 短路退出）
findNotesInScales("C")                                                  // 精确返回 12 条自然大小调（排除 C 大/C 小）
findNotesInScales(["C", "E"], { scope: ["majorMinor", "pentatonic"] })  // 多档并集
findNotesInScales(["C", "D"], { scaleModeIds: ["YA_YUE_YU"], limit: 5 }) // 精确限定结构或 63 档案 ID

// C. 完整键集 O(1) 哈希反查（126 键集 / 540 唯一读法，惰性 scale / spellings getter）与度位约束反查
findByScaleHash([0, 1, 3, 5, 6, 8, 10]) // P·自然大调（带全部 profileIds 与第三层惰性 spellings）
findScaleByDegreePositions([{ pianoKeyId: 0, as: 1 }, { pianoKeyId: 4, as: 3 }], { scope: "diatonic" }) // 返回 rootPianoKeyId
```

### 3. 输出层零胶水直通：`T_ChordDisplayTarget`

`formatChordSymbol`、`simplifyChord`、`formatChordDegree` 均接收统一的 `T_ChordDisplayTarget`——`Chord`、`I_FormatChordInput`（`I_ChordFindResult` / `I_HashResult` / `I_NotesInChordResult` / `I_ChromaChordCandidate` / `I_SimplifiedChord` 天然子类型）及 `I_ParsedChordSymbol` **全部零字段转换直传**：

```ts
import { formatChordSymbol, simplifyChord, formatChordDegree } from "music12/find"

// 1. 调号与拼写风格格式化（prefer: mixed|sharp|flat|pianoKeySymbol，style: score|ascii，qualityStyle: standard|short|jazz）
formatChordSymbol(new Chord(3, "maj7"), { qualityStyle: "jazz" })                 // "E♭Δ7"
formatChordSymbol(findChord([64, 67, 72])[0] as any)                              // "C/E"（保留客观转位低音）
formatChordSymbol(parseChordSymbol("N.C."))                                       // "N.C."（"X" → "X"）

// 2. 四档简化投影（0 原谱 / 1 实用弹唱 / 2 18 功能骨架 / 3 6 三音根基；无根哨兵抛 ChordError）
formatChordSymbol(simplifyChord(parseChordSymbol("Cmaj13#11/E"), 2))             // "Cmaj7"
formatChordSymbol(simplifyChord(parseChordSymbol("Cmaj13#11/E"), 3))             // "C"

// 3. 级数记谱（Roman / Nashville，delta = 6 三全音按性质自动分流：min/dim/halfdim → ♯iv，其余 → ♭V）
const cMajor = { tonicPianoKeyId: 0, mode: "major" as const }
formatChordDegree(new Chord(2, "min7"), cMajor)                         // "ii7"
formatChordDegree(new Chord(2, "min7"), cMajor, { system: "nashville" }) // "2m7"
formatChordDegree(new Chord(6, "halfdim7"), cMajor)                     // "♯ivø"
formatChordDegree(new Chord(6, "dom7"), cMajor)                         // "♭V7"
```

### 4. 连续权重 / Chroma 打分引擎：`scoreChroma` & `findChordWeighted`

```ts
import { scoreChroma, findChordWeighted } from "music12/find"

// 5 档词表预设：triad | pop14 | skeleton18 | standard51（默认）| all97；默认 includePowerChord: true
// 5 级确定性并列决胜：score(1e-9) → matchedEnergy(1e-9) → notesNum → rootPianoKeyId → formulaId
const power = findChordWeighted([{ midi: 60 }, { midi: 67 }]) // 2 音强力和弦 → C power5
const hits  = scoreChroma([1, 0, 0, 0, 1, 0, 0, 1, 0, 1, 0, 0], {
  bassChroma: [1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0],
  preset: "skeleton18",
  topK: 3,
}) // 首位 C maj6，可直接传入 formatChordSymbol
```

---

## 常见误区

1. **输入域区分**：`findChord` / `findChordWeighted` 接收 MIDI 数值（正模提取音高类 + 客观最低音）；`findByHash` / `findByScaleHash` / `findNotesInChords` / `findNotesInScales` 接收 `pianoKeyId`（`0–11`，对偶反查另支持 12 单字母位置符号）。
2. **`pianoKeyId` 不带八度**：C3/C4/C5 的 `pianoKeyId` 均为 `0`；绝对音高用 `pitchValue`（**C5 = 60**，与标准 MIDI C4=60 差一个八度）。
3. **等和弦与转位**：C6（`maj6@0`）与 Am7（`min7@9`）同属键集 `[0,4,7,9]`，`findChord([60,64,67,69])` 会并列返回两者并客观标明 `maj6` 原位、`min7` 转位。
4. **新建和弦只用 18 骨架**：不要把 `"dom13"` / `"maj7#11"` 等内部 97 公式 ID 传给 `new Chord` / `getChord`——用 `new Chord(0, "dom7").ext(13)` 或 `Chord.fromSymbol("C13")` / `parseChordSymbol`。
5. **五线谱拼写属第三层**：需要严格音名（如 `Fm → F, A♭, C`、`Cdim7 → C, E♭, G♭, B𝄫`）与调号/变音计数时，显式调用 `chord.getSpellings()` / `scale.getSpellings()`；任一度 `|alter| >= 3` 在第三层判定不存在并抛错附等音建议。
6. **五声/六声缺度**：`getNoteByIntervalNum(4)`、`getDegreeByPianoKeyId(x)` 返回 `null`，而 `getPianoKeyIdByDegree(4)` 抛 `ScaleError`（键向 `null` vs 度向抛错，语义不可混淆）。
7. **临时记号概念不存在**：音符永远是 `(step, alter)`，`alter = 0` 即还原；调号域只管调号与五度圈导航（`music12/key-signature`）。

---

## 多语言实现与工程规范

> 本节面向在 music12 仓库里做开发的 AI/人类，约定三语言目录、数据流、代码纪律、分支与验证门禁。

### 目录结构（按语言归类，禁止无意义嵌套）

```
typescript/    TS 库本体（npm 包 music12@6.0.0；12 子路径导出）
rust/          Rust 移植（crate music12 v6.0.0；默认零第三方依赖 + 可选 serde；prelude + Music12Error）
go/            Go 移植（module github.com/guohub8080/music12/go/v6；16 包纯 std 零依赖 + cmd/music12 CLI 6.0.0）
static-data/   编译产物 JSON（只读，永不手改；gitignore，构建时生成，零实例巨表）
ts-dev/        TS 开发工具：数据编译器/烘焙管线/校验脚本/端口生成器 + raw-static/ 9 张 JSON5 数据源
test/          TS 单元测试（test/unit，23 文件 / 574 用例）+ 跨语言黄金向量（golden-vectors.json 2,040 条 + api-v60-vectors.json 252 条）
documents/     人类可读分章教程（01–10 + README.md 导读）
spec/          严格规范分册（01–11；三语言移植最高裁决基准）
skills/        Agent Skill 渐进式双擎分发层（skills/music12/：SKILL.md + references/{api.d.ts,cli-commands.md} + scripts/{eval.mjs,music12.bundle.mjs,install.sh}）
handoffs/      exdevai 工单流转区（active / archive）
```

移植契约（`spec/README`、`spec/09 §6`）：**纯计算、默认零第三方依赖；基准 = `spec/` + `static-data/`；行为分歧以 TS 实测与两套黄金向量为最高裁决**。

### Rust (`v6.0.0`)、Go (`/go/v6` + CLI `6.0.0`) 与双擎 Skill 关键契约

- **Rust（`rust/`，`music12 = "6.0.0"`）**：
  - 默认零第三方依赖（`default = []`，`cargo tree` 仅含 `music12`），提供纯可选 `serde` feature（`features = ["serde"]`）；
  - `music12::prelude::*` 与根部重导出覆盖全部高频实体、查找、格式化、Chroma 与工厂 API；
  - 统一 `#[non_exhaustive] pub enum Music12Error`（实现 `Display + Error + From<ChordError | IntervalError | InvalidNote>`）；`FindConfig` 提供链式构造器与去字符串化 `FallbackMode` 枚举；
  - `rust/src/**` 非测试代码**零 `.unwrap()`**；`score_chroma(&[f32; 12], ...)` 栈上零分配热路径；
  - 全公开类型派生 `Debug, Clone, PartialEq`（开启 `serde` 时 owned 类型 `Serialize + Deserialize`，借用视图 `Serialize`）。
- **Go（`go/`，`github.com/guohub8080/music12/go/v6`）**：
  - 16 个包纯标准库零第三方依赖：`chord` `chordformula` `cmd/music12` `data` `factory` `fifth` `find` `interval` `keymask` `keysig` `note` `pianokey` `radix` `scale` `scalemode` + 根包；
  - 1:1 对齐三层和弦（`chord.New(root, chord.SkeletonId)`、`FromSymbol`、`ParseChordSymbol`、`GetSpellings`、`SpellingToNotes`）、三层音阶（`scalemode` 45 结构 + 63 档案、`scale.New`、`GetSpellings`）、查找/对偶反查/零胶水 `ChordDisplayTarget`/Chroma；
  - **`go/cmd/music12` CLI `v6.0.0`**：46 个域动词 + 7 个顶层快捷/命令（`find` `find-scale` `formulas` `modes` `fifth` `constants` `version`），全部输出 JSON，单二进制跨六平台分发。
- **Agent Skill（`skills/music12/`）**：
  - 渐进式披露双擎架构：主 `SKILL.md` 管核心路由，详表下沉至 `references/api.d.ts` 与 `references/cli-commands.md`；
  - 纵向代码组合沙盒 `scripts/eval.mjs` 消费由 `ts-dev/buildSkillBundle.ts`（已串联 `build-all.ts` 与 `pnpm build`）打包的单文件零依赖 `scripts/music12.bundle.mjs`，顶层预注入全部 98 个运行时导出，免 `npm install` 跨目录即用。

### 数据流（源头在 `ts-dev/raw-static`，零实例巨表）

```
ts-dev/raw-static/*.json5   ← 手改数据源头（JSON5，共 9 张定义表：bake-rules / chord-formulas /
      │                       fifth / interval / pcset-formulas / pianokey / scale-modes[45] /
      │                       scale-profiles[63] / special-sets[117]）
      │  npx tsx ts-dev/build-all.ts（编译 9 表 → gen-base 1,164 → scale-hash 126 键集 → bake K=3..7 → verify-hash → skill-bundle）
      ▼
static-data/*.json          ← 编译/烘焙产物（gitignore，只读，永不手改；已彻底废除实例巨表）
      ├── typescript/ 各 data.ts 以 @static-data/xxx.json 导入
      ├── ts-dev/buildSkillBundle.ts → skills/music12/scripts/music12.bundle.mjs（单文件免安装 Skill 运行包）
      ├── ts-dev/gen-vectors.ts → test/vectors/{golden-vectors.json (2,040), api-v60-vectors.json (252)}
      └── ts-dev/port/generatePortData.ts → go/data/gen_*.go & rust/src/data/gen_*.rs（含 gen_scale_profiles）
```

- **手改数据只改 `ts-dev/raw-static/*.json5`**，重跑 `npx tsx ts-dev/build-all.ts`（或 `pnpm gen:static-data`）、`gen-vectors.ts` 与 `generatePortData.ts`，产出必须字节级幂等（重跑 `git diff` 为零）。
- 烘焙管线细节必读 [ts-dev/decompose/README.md](./ts-dev/decompose/README.md)。

### 数据表语义陷阱（历史 bug 教训）

- **哨兵值不等于合法值**：`fifth.json` 中理论调（`|调号| >= 8`）的 `circleID = -1` 是「无座位」标记，非合法圈位；`getFifthCircleByAlter` 遇到哨兵值显式抛 `CircleOfFifthsError` 并附 `alter - 12 × sign(alter)` 等音实用调号建议。
- **数据与消费端两层责任**：改动数据或消费逻辑后，跑 `npx tsx ts-dev/verify/verifyChordFormulas.ts`、`verifyScaleModes.ts`、`verifyScales.ts` 与 `proveNoDataLoss.ts` 兜底。

### 短路径别名（四处配置必须同步）

`tsconfig.json`、`vite.lib.config.ts`、`vitest.config.ts`、`vite.config.ts`（及 `ts-dev/buildSkillBundle.ts`）alias 必须一致：`@note` `@interval` `@scale` `@chord` `@chord-formula` `@scale-mode` `@circle-of-fifths` `@find` `@pianokey` `@key-signature` `@common/*` `@factory` `@static-data/*` `@music12/*`。

### TypeScript 代码与类型命名纪律

1. **导出类型命名铁律（`spec/09 §3.8`）**：
   - 对象结构 / 接口统一命名为 `I_PascalCase`（如 `I_ChordSpelling`、`I_ScaleProfile`、`I_FindChordConfig`）；
   - 联合 / 字面量 / 标量别名统一命名为 `T_PascalCase`（如 `T_SkeletonId`、`T_ScaleScope`、`T_ChordDisplayTarget`）；
   - 缩写词统一写 `Id`（禁止 `ID`），禁止裸类型名或无下划线前缀。
2. **工具库限定 `es-toolkit`（运行依赖另含 `chinese-numbering`）**：
   - `isXxx` 谓词统一从 `es-toolkit/predicate` 导入（`isString` `isNumber` `isBoolean` `isFunction` `isNil` `isNotNil` `isUndefined` `isPlainObject` `isEqual` 等）；
   - 仅 `predicate` 没有的函数才从 `es-toolkit/compat` 导入（`isArray` `isObject` `defaultTo` `values` `keys` `toPairs` `range` `uniq` `clamp` `sum` `isEmpty` 等），同一文件两类分两行导入。
3. **内置硬约束（`exdevai check` 强制扫描 `typescript/**`）**：
   - **禁止 `typeof`**：一律使用 `es-toolkit/predicate` 的 `isXxx`；
   - **禁止 `=== undefined` / `!== undefined` / `=== null` / `!== null`**：一律使用 `isNil(x)` / `isNotNil(x)`（禁止 `!isNil(x)`，直接用 `isNotNil(x)`，可传 `filter(isNotNil)`）；
   - **禁止 `??` 与 `||` 做空值兜底**：一律使用 `defaultTo(x, fallback)`；
   - **主动赋空值用 `void 0`**，禁止直接赋值 `undefined`（类型标注中的 `| undefined` 不受限）。

```ts
// ✅ 正确写法
import { isNil, isNotNil } from "es-toolkit/predicate"
import { defaultTo } from "es-toolkit/compat"

if (isNil(x)) { return }
if (isNotNil(x)) { /* 收窄为非空类型 */ }
const valid = list.filter(isNotNil)
const octave = defaultTo(config.octave, 4)
this._cache = void 0
```

### 分支、提交、推送与全栈验证门禁

- 日常演进在 `dev` 分支按 **Spec → TypeScript & 数据管线 → Rust & Go → Release 收口** 推进，工单与写锁由 `exdevai handoff` 管理，提交遵循 [Conventional Commits](https://www.conventionalcommits.org/)（中文，写清动机与验证结果）。
- **严禁执行 `git push`、`git tag` 或 `npm publish`**（仅限人类显式指令执行）；临时脚本一律放 `dev_temp/`（严禁写 `/tmp`）。
- 提交前必跑全栈门禁（任一红灯禁止提交）：

```bash
exdevai verify ts --full                                  # pnpm typecheck + vitest 全量（23 文件 / 574 测试）
pnpm build                                                # 构建 ESM / CJS / .d.ts + 同步刷新 Skill 运行包
exdevai verify rust --full                                # cargo fmt --check + clippy -D warnings + cargo test
exdevai verify rust -- cargo test --features serde        # 可选 serde 序列化往返全量验证
exdevai verify go --full                                  # go vet ./... + go test -count=1 ./...（16 包 + 2,292 黄金向量）
exdevai verify docs                                       # 文档与规则检查
exdevai check                                             # 治理与内置硬约束（6/6 PASS）
```

## 完整文档

- 人类可读分章教程：[documents/README.md](./documents/README.md)（`01–10`）
- 三语言移植行为规范：[spec/01–11](./spec/README.md)
- AI Agent 渐进式双擎 Skill 与 Go CLI：[skills/music12/SKILL.md](./skills/music12/SKILL.md)
