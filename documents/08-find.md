# Find（反向识别 · 对偶反查 · 连续打分 · 记谱格式化）

`Find` 模块负责从「音高输入」推导「和弦与调式身份」，并将和弦身份零胶水直通投影为人类乐谱字符串、简化伴奏和弦或罗马/Nashville 级数。

## 五大能力速览

| 场景 | 推荐函数 | 输入形态 | 特点 |
|---|---|---|---|
| **3–7 音干净 MIDI / 键盘输入** | `findChord` / `findByHash` | `number[]`（MIDI 或 `pianoKeyId`） | 预烘焙五张哈希表 O(1) 直查，覆盖 3,223 键集全量，`findChord` 自动注入客观 `bassPianoKeyId` / `isRootPosition` / `isInversion` 真值 |
| **单/多音对偶包含关系反查** | `findNotesInChords` / `findNotesInScales` | 单音或音数组（`0–11` 或 12 单字母符号） | 12-bit 位掩码高速匹配；单音自动排除自身根音；音阶侧默认 `scope: "majorMinor"` 仅扫 24 条并支持 7 档冷热 `T_ScaleScope` |
| **音频 DSP Chroma / 带噪 MIDI 窗口 / 2 音强力和弦** | `scoreChroma` / `findChordWeighted` | 12 维非负权重或 `{ midi, weight }[]` | 连续能量覆盖度 + 复杂度惩罚 + 低音偏置，抗经过音噪声，原生支持 `C5`（`power5`） |
| **和弦记谱展示、弹唱简化与级数分析** | `formatChordSymbol` / `simplifyChord` / `formatChordDegree` | `T_ChordDisplayTarget` | 全链路零胶水直通（兼容 `Chord` / `I_ChordFindResult` / `I_NotesInChordResult` / `I_ChromaChordCandidate` / `I_ParsedChordSymbol`）、调号感知拼写、Level 0–3 四档简化、Roman / Nashville 级数 |
| **完整键集反查调式与度位约束** | `findByScaleHash` / `findScaleByDegreePositions` | `pianoKeyId[]` 或度位约束列表 | 126 键集精简哈希表（45 唯一结构 + 1:N `profileIds` + 第三层惰性 `spellings`）与 7 档 `T_ScaleScope` 过滤 |

---

## 1. `findChord`：3–7 音离散键集 O(1) 哈希识别

### 基本用法、客观原位真值与过滤选项

```ts
import { findChord, formatChordSymbol } from "music12"

// 1. 原位完全命中：C-E-G-Bb（MIDI 60-64-67-70）
const dom = findChord([60, 64, 67, 70])
// rootPianoKeyId: 0, bassPianoKeyId: 0, isRootPosition: true, isInversion: false

// 2. 第一转位 [64, 67, 72]（E4-G4-C5）：自动标明转位且零胶水直传格式化
const [inv] = findChord([64, 67, 72]).filter(r => r.type === "chord" && r.isExact)
inv.bassPianoKeyId // 4（E）
inv.isRootPosition // false
inv.isInversion    // true
formatChordSymbol(inv) // "C/E"

// 3. 等和弦消歧：[60, 64, 67, 69] 同时是原位 C6 与转位 Am7
findChord([60, 64, 67, 69])                          // 同时返回 maj6@0 (原位) 与 min7@9 (转位)
findChord([60, 64, 67, 69], { onlyRootPosition: true }) // 只留原位 C6
findChord([60, 64, 67, 69], { rootPianoKeyId: 9 })      // 只留根音 A 的 min7

// 4. 负 MIDI 同样按非负正模 ((x % 12) + 12) % 12 安全归约
findChord([-1, 3, 6]) // 原位 B 大三（bassPianoKeyId: 11, isRootPosition: true）
```

> `findChord` 要求输入去重后至少包含 **3 个独立音高类**（少于 3 个抛错）；若需要识别 2 音强力和弦（`C5`）或 8+ 音带噪窗口，请使用下方的 `findChordWeighted`。

### 返回读法结构与惰性实例

每条和弦读法（`I_ChordFindResult`）包含：
- `rootPianoKeyId`（根音 `0–11`）、`rootPianoKeySymbol`（单字母符号）、`bassPianoKeyId`（客观最低音）、`isRootPosition`、`isInversion`；
- `formulaId`（97 规范公式 ID 或 `spset-*`）、`isChordFormula`（`true`=和弦 / `false`=special-set）、`isExact`、`transform`、`cost`、`tier`；
- 惰性 getter `reading.chord`（首次访问才按 18 骨架模型还原 `Chord` 实例并缓存）与 `reading.setEntity`。

### 低音与转位纯函数工具（`bassUtils`）

```ts
import { findChord, getBassPianoKeyId, isInversion, slashDisplay } from "music12"

const midi = [64, 67, 72]
const reading = findChord(midi).find(r => r.type === "chord" && r.isExact)!

getBassPianoKeyId(midi)     // 4（最低音 E）
isInversion(reading, midi)  // true
slashDisplay(reading, midi) // "C/E"
```

---

## 2. 对偶包含关系反查：`findNotesInChords` & `findNotesInScales`

两个 API 保持严格镜像对称：均接受单音或音数组（`0–11` 整数或 12 个单字母符号 `C P D Q E F X G Y A Z B`，大小写不敏感，拒绝带升降号歧义拼写如 `"C#"` / `"Bb"`），单音输入默认自动排除以该音自身为根/主音的平凡结果（多音默认保留）。

```ts
import { findNotesInChords, findNotesInScales, formatChordSymbol } from "music12"

// A. 反查「单音/多音落在哪些和弦里，分别充当几度」
findNotesInChords("C") // 默认 scope="skeletons"（18 骨架 + power5），自动排除 C 根和弦
findNotesInChords(["C", "E"], { scope: "all" }) // 多音保留 C 根，结果可零胶水直传 formatChordSymbol
findNotesInChords("C", { includeOwnRoot: true, formulaIds: ["maj3", "power5"] })

// B. 反查「单音/多音落在哪些调式里，分别充当第几级」
// 默认 scope="majorMinor" 仅扫 24 条自然大小调，单音 "C" 精确返回 12 条（排除 C 大/C 小）
findNotesInScales("C")
// 支持 7 档冷热 scope（major | minor | majorMinor | diatonic | western | pentatonic | all）或数组并集
findNotesInScales(["C", "E"], { scope: ["majorMinor", "pentatonic"] })
// 支持传 63 档案 ID 精确过滤并切换激活档案名与惰性 scale 实例
findNotesInScales(["C", "D"], { scaleModeIds: ["YA_YUE_YU"], limit: 5 })
```

---

## 3. `scoreChroma` 与 `findChordWeighted`：连续权重打分引擎

支持 5 档词表预设（`preset`）：`"triad"`（三和弦）｜`"pop14"`（流行 14 类）｜`"skeleton18"`（18 功能骨架）｜`"standard51"`（默认，51 个高频实用和弦）｜`"all97"`（全量 97 词典），默认 `includePowerChord: true` 纳入 2 音强力和弦 `power5`。

```ts
import { findChordWeighted, scoreChroma, formatChordSymbol } from "music12"

// 1. 识别 2 音强力和弦 C5（MIDI 60 + 67）
const power = findChordWeighted([{ midi: 60 }, { midi: 67 }])
formatChordSymbol(power[0]) // "C5"

// 2. 抗经过音干扰：8 音带噪窗口稳定锁定 C 大三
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
noisy[0].formulaId // "maj3"

// 3. 12 维 Chroma + 低音通道区分 C6 vs Am7
const chroma = [1, 0, 0, 0, 1, 0, 0, 1, 0, 1, 0, 0]
const cBass  = [1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0]
scoreChroma(chroma, { bassChroma: cBass, preset: "skeleton18", topK: 3 })[0].formulaId // "maj6"
```

---

## 4. 输出层格式化、四档简化与级数记谱（全链路零胶水直通）

`formatChordSymbol`、`simplifyChord` 与 `formatChordDegree` 均接收统一的 `T_ChordDisplayTarget`，直接兼容 `Chord`、`I_ChordFindResult`、`I_HashResult`、`I_NotesInChordResult`、`I_ChromaChordCandidate`、`I_SimplifiedChord` 与 `I_ParsedChordSymbol`（含 `"N.C."` 与 `"X"` 哨兵）。

```ts
import {
  Chord,
  parseChordSymbol,
  formatChordSymbol,
  simplifyChord,
  formatChordDegree,
} from "music12"

const ebMaj7 = new Chord(3, "maj7")
formatChordSymbol(ebMaj7)                                           // "E♭maj7"（qualityStyle: "standard"）
formatChordSymbol(ebMaj7, { qualityStyle: "short" })                // "E♭M7"
formatChordSymbol(ebMaj7, { prefer: "sharp" })                      // "D♯maj7"
formatChordSymbol(ebMaj7, { qualityStyle: "jazz" })                 // "E♭Δ7"
formatChordSymbol(ebMaj7, { qualityStyle: "jazz", style: "ascii" }) // "EbM7"
formatChordSymbol(parseChordSymbol("G7/B"))                         // "G7/B"
formatChordSymbol(parseChordSymbol("N.C."))                         // "N.C."

// 调性上下文：键 6 在 G 大调中拼为 F♯ø，ASCII 展开为 F#m7b5
const gMajor = { tonicPianoKeyId: 7, mode: "major" as const }
formatChordSymbol(new Chord(6, "halfdim7"), { keyContext: gMajor }) // "F♯ø"

// 四档简化（Level 0 原谱 / Level 1 实用弹唱 / Level 2 18 功能骨架 / Level 3 6 三音根基）
const raw = { rootPianoKeyId: 0, formulaId: "maj13#11", bassPianoKeyId: 4 }
formatChordSymbol(simplifyChord(raw, 0)) // "Cmaj13#11/E"
formatChordSymbol(simplifyChord(raw, 1)) // "Cmaj7"（剥离高叠变音与非核心转位）
formatChordSymbol(simplifyChord(raw, 2)) // "Cmaj7"（对齐 18 原子功能骨架）
formatChordSymbol(simplifyChord(raw, 3)) // "C"（对齐 6 三音/挂留根基）

// Roman / Nashville 相对级数
const cMajor = { tonicPianoKeyId: 0, mode: "major" as const }
formatChordDegree(new Chord(2, "min7"), cMajor)                         // "ii7"
formatChordDegree(new Chord(2, "min7"), cMajor, { system: "nashville" }) // "2m7"
formatChordDegree(new Chord(6, "halfdim7"), cMajor)                     // "♯ivø"
formatChordDegree(new Chord(6, "dom7"), cMajor)                         // "♭V7"
```

---

## 5. 完整键集反查调式与度数约束反查

```ts
import { findByHash, findByScaleHash, findScaleByDegreePositions } from "music12"

// 1. pianoKeyId 直查和弦/音阶哈希表（scale-hash 精确覆盖 126 键集 / 540 唯一读法）
findByHash([0, 4, 7])
const scaleHits = findByScaleHash([0, 2, 4, 5, 7, 9, 11]) // 7 条唯一结构读法，挂载全部 1:N profileIds
scaleHits[0].profileIds // ["NATURAL_MAJOR", "IONIAN", "YA_YUE_ZHI", "QING_YUE_GONG"]
scaleHits[0].spellings  // 第三层惰性拼写（委托 scale.getSpellings()）

// 2. 支持 7 档 scope 与档案 ID 过滤
findByScaleHash([0, 2, 4, 5, 7, 9, 11], { scope: "majorMinor" })
findByScaleHash([0, 2, 4, 5, 7, 9, 11], { scaleModeIds: ["IONIAN"] })

// 3. 按度数位置约束反查调式（统一返回正名 rootPianoKeyId 与 profileIds）
findScaleByDegreePositions(
  [
    { pianoKeyId: 0, as: 1 },
    { pianoKeyId: 4, as: 3 },
  ],
  { scope: "diatonic" },
)
```
