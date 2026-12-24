# Find（反向识别 · 连续打分 · 记谱格式化）

`Find` 模块负责从「音高输入」推导「和弦与调式身份」，并将和弦身份投影为人类乐谱字符串、简化伴奏和弦或罗马/Nashville 级数。

## 四大能力速览

| 场景 | 推荐函数 | 输入形态 | 特点 |
|---|---|---|---|
| **3–7 音干净 MIDI / 键盘输入** | `findChord` / `findByHash` | `number[]`（MIDI 或 `pianoKeyId`） | 预烘焙五张哈希表 O(1) 直查，覆盖 3,223 个键集全量（含省略音、等和弦、special-set） |
| **音频 DSP Chroma / 带噪 MIDI 窗口 / 2 音强力和弦** | `scoreChroma` / `findChordWeighted` | 12 维非负权重或 `{ midi, weight }[]` | 连续能量覆盖度 + 复杂度惩罚 + 低音偏置，抗经过音噪声，原生支持 `C5`（`power5`） |
| **和弦记谱展示、弹唱简化与级数分析** | `formatChordSymbol` / `simplifyChord` / `formatChordDegree` | `Chord` 或读法结构 | 调号感知拼写（`F` 大调出 `B♭`、`G` 大调出 `F♯`）、Level 0–3 四档简化、Roman / Nashville 级数 |
| **音阶与调式反查** | `findByScaleHash` / `findNotesInScales` / `findScaleByDegreePositions` | `pianoKeyId[]`（0–11） | O(1) 音阶哈希识别、调内成员检测、指定度数反查调式 |

---

## 1. `findChord`：3–7 音离散键集 O(1) 哈希识别

### 基本用法与匹配模式

```ts
import { findChord } from "music12"

// 1. 完全命中：C-E-G-Bb（MIDI 60-64-67-70）
const dom = findChord([60, 64, 67, 70])
console.log(dom[0].formulaId) // "dom7"
console.log(dom[0].isExact)   // true（cost=0 且无变换）

// 2. 合法省略音识别：C-E-B（省略了纯五度 G 的 Cmaj7）
const omit5 = findChord([60, 64, 71])
// 首条和弦读法：formulaId="maj7", transform={ omit: 5 }, isExact=false

// 3. 严格模式：只保留零变换完全命中
findChord([60, 64, 67], { isStrict: true })

// 4. 等和弦消歧：[60, 64, 67, 69] 同时是 C6 (maj6@0) 与 Am7 (min7@9)
findChord([60, 64, 67, 69])                         // 同时返回 maj6@0 与 min7@9
findChord([60, 64, 67, 69], { rootNoteLocation: 0 }) // 指定根音 C → 只返回 maj6
findChord([60, 64, 67, 69], { rootNoteLocation: 9 }) // 指定根音 A → 只返回 min7
```

> `findChord` 要求输入去重后至少包含 **3 个独立音高类**（少于 3 个抛错）；若需要识别 2 音强力和弦（`C5`）或 8+ 音带噪窗口，请使用下方的 `findChordWeighted`。

### 返回读法结构与惰性 `Chord` 实例

每条和弦读法（`I_ChordFindResult`）包含：
- `pianoKeyIdRoot`（根音 `0–11`）、`formulaId`（97 规范公式 ID 或 `spset-*`）、`isChordFormula`（`true`=和弦 / `false`=special-set）；
- `isExact`、`transform`（`{ omit?, add?, sharp?, flat? }`）、`cost`、`tier`；
- 惰性 getter `reading.chord`（首次访问时按 18 骨架模型还原 `Chord` 实例并缓存，纯查表零额外开销）与 `reading.setEntity`。

### 低音与转位工具（`bassUtils`）

```ts
import { findChord, getBassPianoKeyId, isInversion, slashDisplay } from "music12"

const midi = [64, 67, 72] // E4-G4-C5（C 大三第一转位）
const reading = findChord(midi).find((r) => r.type === "chord" && r.isExact)!

getBassPianoKeyId(midi)        // 4（最低音 E）
isInversion(reading, midi)     // true（低音 4 !== 根音 0）
slashDisplay(reading, midi)    // "C/E"（单字母体系快捷展示；标准乐谱升降号请用 formatChordSymbol）
```

---

## 2. `scoreChroma` 与 `findChordWeighted`：连续权重打分引擎

面向音频扒谱前端输出的 **12 维 Chroma 能量向量**，或多轨 MIDI 纵切时间窗（每个音带时值 × 力度权重）：

```ts
import { findChordWeighted, scoreChroma } from "music12"

// 1. 识别 2 音强力和弦 C5（MIDI 60 + 67）
const power = findChordWeighted([{ midi: 60 }, { midi: 67 }])
power[0].rootPianoKeyId // 0
power[0].formulaId      // "power5"

// 2. 抗经过音干扰：8 个音同时出现，主和弦音权重 1.0，经过音权重 0.05~0.1
const noisy = findChordWeighted([
  { midi: 60, weight: 1.0 },
  { midi: 64, weight: 1.0 },
  { midi: 67, weight: 1.0 },
  { midi: 62, weight: 0.1 },
  { midi: 65, weight: 0.1 },
  { midi: 69, weight: 0.1 },
  { midi: 71, weight: 0.1 },
  { midi: 61, weight: 0.05 },
])
noisy[0].rootPianoKeyId // 0
noisy[0].formulaId      // "maj3"（稳定锁定 C 大三，不被高叠公式吞并）

// 3. 直接对 12 维 Chroma + 低音通道 bassChroma 打分，区分等音集 C6 vs Am7
const chroma = [1, 0, 0, 0, 1, 0, 0, 1, 0, 1, 0, 0] // C-E-G-A
const cBass  = [1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0] // 低音在 C
const candidates = scoreChroma(chroma, {
  bassChroma: cBass,
  preset: "skeleton18", // 可选: "triad" | "pop14" | "skeleton18" | "standard51" (默认) | "all97"
  topK: 3,
})
candidates[0].formulaId      // "maj6"
candidates[0].bassPianoKeyId // 0
```

---

## 3. 输出层格式化、四档简化与级数记谱

### `formatChordSymbol`：调号感知的标准乐谱和弦名

默认黑键采用流行/爵士最常用的混合拼写表（`"mixed"`：`C♯, E♭, F♯, A♭, B♭`）；传入 `keyContext` 时，自动按该调自然音阶与调号方向精确拼写：

```ts
import { Chord, formatChordSymbol } from "music12"

const ebMaj7 = new Chord(3, "maj7")
formatChordSymbol(ebMaj7)                                       // "E♭maj7"
formatChordSymbol(ebMaj7, { prefer: "sharp" })                  // "D♯maj7"
formatChordSymbol(ebMaj7, { qualityStyle: "short" })            // "E♭M7"
formatChordSymbol(ebMaj7, { qualityStyle: "jazz" })             // "E♭Δ7"
formatChordSymbol(ebMaj7, { qualityStyle: "jazz", style: "ascii" }) // "EbM7"

// 调性上下文：键 6 在 G 大调中拼为 F♯ø，ASCII 风格自动展开为 F#m7b5
const gMajor = { tonicPianoKeyId: 7, mode: "major" as const }
formatChordSymbol(new Chord(6, "halfdim7"), { keyContext: gMajor })                 // "F♯ø"
formatChordSymbol(new Chord(6, "halfdim7"), { keyContext: gMajor, style: "ascii" }) // "F#m7b5"

// 支持直接格式化反查/打分结果（含变换括号与斜杠转位低音）
formatChordSymbol({
  rootPianoKeyId: 0,
  formulaId: "maj7",
  transform: { omit: 5 },
  bassPianoKeyId: 4,
}) // "Cmaj7(omit5)/E"
```

### `simplifyChord`：四档渐进式和弦简化（Level 0–3）

与 18 功能骨架和 6 根基骨架双层阶梯严格对齐，不修改原输入对象：

| 档位 | 目标场景 | 低音与外部 `transform` | 投影规则 |
|---|---|---|---|
| **0** | 原谱保留 | 完整保留 | 保持原公式/骨架不变 |
| **1** | 实用弹唱版 | 清除转位与外部变换 | 剥离 `9/11/13` 高叠延伸音，保留五度变音（`b5/#5`）与三和弦加音（`Cmaj13#11 → Cmaj7`，`Cmaj9#5 → Cmaj7#5`，`C69 → C6`，`Cm9b5 → Cø`） |
| **2** | 中级伴奏版（**18 功能骨架层**） | 清除转位与外部变换 | 一键剥离全部装饰，投影至 18 个 `skeletonId`（`Cmaj7#11 → Cmaj7`，`C(b5) → C`，`C6sus4 → Csus4`） |
| **3** | 新手极简版（**6 根基三音层**） | 清除转位与外部变换 | 一键投影至 6 个 `triadSkeletonId`（`C6/Cmaj7/C7 → C`，`Cm6/Cm7 → Cm`，`Cø/C°7 → C°`，`C7sus4 → Csus4`） |

```ts
import { formatChordSymbol, simplifyChord } from "music12"

const raw = { rootPianoKeyId: 0, formulaId: "maj13#11", bassPianoKeyId: 4 }
formatChordSymbol(simplifyChord(raw, 0)) // "Cmaj13#11/E"
formatChordSymbol(simplifyChord(raw, 1)) // "Cmaj7"
formatChordSymbol(simplifyChord(raw, 3)) // "C"
```

### `formatChordDegree`：罗马数字与 Nashville 相对级数

支持大/小调基准级数表、转位级数斜杠（如 `I/3`、`1/3`），并在三全音位（`delta = 6`）按和弦性质智能分流（小/减/半减作重属导和弦记 `♯ivø` / `♯iv°7`，属/大等三全音替代记 `♭V7`）：

```ts
import { Chord, formatChordDegree } from "music12"

const cMajor = { tonicPianoKeyId: 0, mode: "major" as const }

formatChordDegree(new Chord(2, "min7"), cMajor)                         // "ii7"
formatChordDegree(new Chord(2, "min7"), cMajor, { system: "nashville" }) // "2m7"
formatChordDegree(new Chord(6, "halfdim7"), cMajor)                     // "♯ivø"
formatChordDegree(new Chord(6, "dom7"), cMajor)                         // "♭V7"
formatChordDegree({ rootPianoKeyId: 0, formulaId: "maj3", bassPianoKeyId: 4 }, cMajor) // "I/3"
```

---

## 4. 音阶与调式反查

```ts
import {
  areNotesInScale,
  findByHash,
  findByScaleHash,
  findNoteDegreeInAllScales,
  findNoteDegreeInScale,
  findNotesInScales,
  findScaleByDegreePositions,
} from "music12"

// 1. pianoKeyId 直查和弦/音阶哈希表
findByHash([0, 4, 7])                  // [{ formulaId: "maj3", isExact: true, ... }]
findByScaleHash([0, 2, 4, 5, 7, 9, 11]) // C 自然大调 / D 多利亚 / A 自然小调等全部模态读法及拼写

// 2. 包含给定音集的全部调式
findNotesInScales([0, 4, 7], { scaleModeIds: ["NATURAL_MAJOR"] })
areNotesInScale([0, 4, 7], 0, "NATURAL_MAJOR") // true

// 3. 单音在指定调或全量调式中的级数
findNoteDegreeInScale(4, 0, "NATURAL_MAJOR")   // 3（E 在 C 大调是 3 级）
findNoteDegreeInAllScales(4)

// 4. 按度数位置约束反查调式（根音=C 且 3 级=E）
findScaleByDegreePositions([
  { pianoKeyId: 0, as: 1 },
  { pianoKeyId: 4, as: 3 },
])
```
