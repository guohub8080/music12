# Scale（调式 · 三层架构）

music12 采用**「第一层 45 唯一结构 × 63 文化角色档案 → 第二层客观琴键合成 → 第三层五线谱拼写」**的彻底三层解耦架构：

1. **第一层（`ScaleMode` 45 个唯一客观结构 + `ScaleProfile` 63 张 1:N 档案卡）**：严格保证「1 种客观 `intervalList` = 1 个唯一 `scaleModeId`」，零同形重复。同形跨文化调式（如 `NATURAL_MAJOR` / `IONIAN` / `YA_YUE_ZHI` / `QING_YUE_GONG`）通过 1:N 档案卡挂载在同一结构之下，分别记录各自的中文名、文化体系、6 类音级角色（`tonic` / `characteristic` / `leading` / `pillar` / `normal` / `passing`）与 1 半音吸附解决目标（`tendencyTo`）。
2. **第二层（`Scale` 实例）**：纯由第一层 45 条半音模板与 `rootPianoKeyId (0–11)` 实时无表合成，提供 `pianoKeyIds`、`keyMask`、`degreeToPianoKeyId`、`pianoKeyIdToDegree`、`degreeAlterations` 与顺阶和弦查询，零实例巨表开销、永不因记谱超界报错。
3. **第三层（`ScaleSpelling`）**：按需显式调用 `getSpellings()` / `getPreferredSpelling(prefer?)` / `getSpelling(step, alter?)`，按七进制推导具体五线谱音名、变音统计、最佳实用调号与理论调等音建议（任一度需 `|alter| ≥ 3` 时显式抛 `ScaleError`）。

## 创建调式（兼容 45 结构 / 63 档案 / 上下行别名）

```ts
import { Scale, getScale } from "music12"

const cMajor = new Scale(0, "NATURAL_MAJOR")  // 45 唯一结构主档案
const cIonian = new Scale(0, "IONIAN")        // 激活 Ionian 档案，canonical 仍为 NATURAL_MAJOR
const cQingGong = new Scale(0, "QING_YUE_GONG") // 激活中国清乐宫档案，携带宫商角清角徵羽变宫标签
const cMelMin = new Scale(0, "MELODIC_MINOR") // 古典别名 → MELODIC_MINOR_ASCENDING

// 工厂函数（大小写不敏感）
getScale("C", 0, "natural_major")
getScale("G", 1, "DORIAN")
```

## 45 个唯一调式结构与 63 张文化档案

```ts
import {
  SCALE_MODE_GROUPS,
  SCALE_MODE_IDS,
  SCALE_PROFILE_IDS,
  getScaleProfiles,
  getScaleProfileById,
} from "music12"

SCALE_MODE_IDS.length    // 45（零重复唯一结构）
SCALE_PROFILE_IDS.length // 63（全部 1:N 文化与音级角色档案卡）

// 查看与 DORIAN 同形的全部 4 张档案卡
getScaleProfiles("DORIAN").map(p => p.profileId)
// ["DORIAN", "YA_YUE_YU", "QING_YUE_SHANG", "YAN_YUE_ZHI"]

// 查看中国清乐宫 4 级（清角）的音级角色与半音解决目标
getScaleProfileById("QING_YUE_GONG").degrees[4]
// { role: "passing", label: "清角", tendencyTo: 3 }
```

| 家族 (`SCALE_MODE_GROUPS`) | 唯一结构数 | 特色 |
|---|---|---|
| `DIATONIC` | 7 | 自然大/小调 + 教会调式（同形挂接 `IONIAN`/`AEOLIAN` 与中国雅/清/燕 15 调档案） |
| `HARMONIC_MINOR` | 7 | 含 `ULTRA_LOCRIAN`（♭♭7 系） |
| `HARMONIC_MAJOR` | 7 | 大调骨架 + ♭6 全七调式 |
| `MELODIC_MINOR` / `MELODIC_MAJOR` | 6 + 1 | 含爵士关键 `ALTERED`；旋律小调 V 级 `MIXOLYDIAN_FLAT6` 档案挂接至 `MELODIC_MAJOR_DESCENDING` |
| `DOUBLE_HARMONIC` | 6 | 含两个增二度（`DOUBLE_HARMONIC_MAJOR`、`HUNGARIAN_MINOR` 等） |
| `NEAPOLITAN` / `HUNGARIAN` | 3 | 那不勒斯大/小调、匈牙利大调 |
| `SYMMETRIC_HEXATONIC` | 3 | `WHOLE_TONE`、`PROMETHEUS`（Forte `6-34A`）、`AUGMENTED` |
| `CHINESE_PENTATONIC` | 5 | 宫商角徵羽（5 声无半音） |

> **为什么没有八声音阶（octatonic）**：减音阶（8 个音）违反「度数 ↔ 音 1:1」七声体系铁律，八音对称结构永久归入 special-sets 通道。

## 第二层：客观琴键与度数查询

```ts
const cMajor = new Scale(0, "NATURAL_MAJOR")

cMajor.scaleModeId       // "NATURAL_MAJOR"（45 唯一结构 ID）
cMajor.profileId         // "NATURAL_MAJOR"（当前激活档案 ID）
cMajor.modeName          // "自然大调"（当前激活档案名）
cMajor.tonicQuality      // "major"（"major" | "minor" | "halfdim7" | "dim7"）
cMajor.pianoKeyIds       // [0, 2, 4, 5, 7, 9, 11]
cMajor.pianoKeyIdsSorted // [0, 2, 4, 5, 7, 9, 11]
cMajor.keyMask           // 0xAB5（12-bit 位掩码）
cMajor.degreeAlterations // [0, 0, 0, 0, 0, 0, 0]（1–7 度 7 槽对齐，缺度为 null）

cMajor.hasPianoKeyId(0)         // true
cMajor.getDegreeByPianoKeyId(4) // 3（调外返回 null）
cMajor.getDegreeAndAlter(7)     // { degree: 5, alter: 0 }
cMajor.getPianoKeyIdByDegree(5) // 7（缺度或越界抛 ScaleError）
cMajor.getAlterByDegree(3)      // 0
```

## 第三层：五线谱拼写与调号统计（`ScaleSpelling`）

同一组琴键可以有不同五线谱拼写（如键 1 自然大调的 `D♭` 5 降 vs `C♯` 7 升），全部显式通过第三层方法按需推导：

```ts
const k1 = new Scale(1, "NATURAL_MAJOR")

// 1. 枚举全部合法根音拼写（isNormal 优先 → 重升降最少 → 总变音最少 → 降号优先）
const spellings = k1.getSpellings() // [D♭ 大调 (5♭), C♯ 大调 (7♯)]

// 2. 获取最简首选拼写（平手如 F♯ 6♯ vs G♭ 6♭ 可通过 prefer: "sharp" | "flat" 决胜）
const pref = k1.getPreferredSpelling()
pref.rootStep          // "D"
pref.rootAlter         // -1
pref.keySignature      // -5
pref.alterSum          // -5
pref.alterDirectionSum // -5
pref.isTheoretical     // false

// 3. 指定根音拼写（支持全 35 个 |rootAlter| <= 2 根音；任一度超 |alter| >= 3 抛 ScaleError）
const cSharp = k1.getSpelling("C", 1)
cSharp.keySignature   // 7
cSharp.isTheoretical  // true（全部音均带升号）
cSharp.enharmonicRoot // ["D", -1]（建议更简的 D♭）
```

## 顺阶和弦与跨八度取音

`getScaleDegreeChord3(degree)` 与 `getScaleDegreeChord7(degree)` 内部以该级音 `rootKey` 为最低音向上单调递增合成 MIDI 并调用 `findChord`，原位读法（`isRootPosition === true`）天然排首：

```ts
const cMajor = new Scale(0, "NATURAL_MAJOR")

cMajor.chord3OfDegreesList // ["Cmaj3", "Dmin3", "Emin3", "Fmaj3", "Gmaj3", "Amin3", "Bdim3"]
cMajor.chord7OfDegreesList // ["Cmaj7", "Dmin7", "Emin7", "Fmaj7", "Gdom7", "Amin7", "Bhalfdim7"]

for (let i = 1; i <= 7; i++) {
  const chord = cMajor.getScaleDegreeChord7(i)[0]
  console.log(`${i} 级: ${chord.formulaId} @ ${chord.rootPianoKeyId} (原位=${chord.isRootPosition})`)
}

// 跨八度取音（五声缺度安全返回 null）
cMajor.getNoteByIntervalNum(1) // { pianoKeyId: 0, octave: 0 }
cMajor.getNoteByIntervalNum(8) // { pianoKeyId: 0, octave: 1 }
new Scale(0, "GONG").getNoteByIntervalNum(4) // null
```
