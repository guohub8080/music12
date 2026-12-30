# 快速上手

music12 是一个纯计算、零副作用的乐理引擎，提供音符（Note）、音程（Interval）、和弦（Chord）、调式（Scale）、调号与五度圈（KeySignature / CircleOfFifths）以及反向识别与连续打分（Find）等完整能力。无论你在做音乐教育 App、扒谱与抓和弦工具、DAW 插件还是 AI 音乐编配，music12 都能提供确定性的底层乐理事实计算。

## 安装

```bash
pnpm add music12
# or
npm install music12
# or
yarn add music12
```

## 导入方式

music12 支持子路径导入与主入口具名导入。**推荐优先使用子路径导入**，以便打包器按模块做最彻底的 tree-shaking：

```ts
// 推荐：子路径导入
import { Note } from "music12/note"
import { Interval } from "music12/interval"
import { Chord, parseChordSymbol } from "music12/chord"
import { Scale } from "music12/scale"
import { findChord, formatChordSymbol, findChordWeighted } from "music12/find"
import { Base12Radix } from "music12/radix"
import { getNote, getChord, getScale } from "music12/factory"

// 也可以：从主入口具名导入
import { Note, Chord, findChord, formatChordSymbol } from "music12"
```

可用子路径：`note`、`interval`、`scale`、`scale-mode`、`chord`、`chord-formula`、`find`、`key-signature`、`circle-of-fifths`、`radix`、`pianokey`、`factory`。

## 核心概念：`pianoKeyId`

music12 以钢琴键（`pianoKeyId`，`0–11` 整数）为一等公民，对应十二平均律的 12 个音高类：

| `pianoKeyId` | 0 | 1 | 2 | 3 | 4 | 5 | 6 | 7 | 8 | 9 | 10 | 11 |
|---|---|---|---|---|---|---|---|---|---|---|---|---|
| 音名 | C | C♯/D♭ | D | D♯/E♭ | E | F | F♯/G♭ | G | G♯/A♭ | A | A♯/B♭ | B |

`pianoKeyId` 不带八度信息，也不携带等音拼写包袱：`C4`、`C5` 的 `pianoKeyId` 都是 `0`；`C#4` 与 `Db4` 的 `pianoKeyId` 都是 `1`。音名拼写（该写 `F♯` 还是 `G♭`）统一留到记谱展示层按调号上下文消解：

```ts
import { Note } from "music12"

const cSharp = new Note("C", 1, 4) // C#4
const dFlat  = new Note("D", -1, 4) // Db4
console.log(cSharp.pianoKeyId === dFlat.pianoKeyId) // true，都是 1
```

## 等和弦（Enharmonic Chords）

不同的和弦可以拥有**完全相同的音高集合**。最经典的例子是 `C6` 与 `Am7`：

```
C6  (maj6@0) = C - E - G - A → pianoKeyIdsSorted = [0, 4, 7, 9]
Am7 (min7@9) = A - C - E - G → pianoKeyIdsSorted = [0, 4, 7, 9]
```

在反向识别时，`findChord` 会同时保留这两种合法解释，并自动标注客观的 `bassPianoKeyId`、`isRootPosition` 与 `isInversion` 真值；你也可以通过 `rootPianoKeyId`、`onlyRootPosition` 或 `scoreChroma` 的 `bassChroma` 低音通道消歧。

## 第一个例子

### 1. 创建音符、调式与和弦（18 原子骨架 + 符号解析）

新建和弦只需面向 **18 个原子功能骨架**（如 `maj3`、`min3`、`maj6`、`maj7`、`dom7`、`min7`、`halfdim7`、`sus4` 等），配合 `.ext()` / `.set()` 自由叠置与变音，或直接用 `Chord.fromSymbol` 解析和弦字符串：

```ts
import { Chord, getNote, getChord, getScale } from "music12"

const note = getNote("F", 1, 4)                  // F#4（1 = 升半音）
console.log(note.pianoKeyId)                     // 6

// 方式 A：从 18 原子骨架出发，链式叠置 13 度并加 #11
const c13 = getChord("C", 0, "dom7").ext(13).set("#11")
console.log(c13.matchedFormulaId)                // "dom13#11"
console.log(c13.scoreSymbol)                     // "13#11"

// 方式 B：直接解析乐谱和弦字符串
const lydian = Chord.fromSymbol("Cmaj7#11")
console.log(lydian.toSkeleton().scoreSymbol)     // "maj7"（一键剥离装饰退回骨架）

// 创建调式（45 唯一结构 × 63 文化角色档案，支持传 "NATURAL_MAJOR" / "IONIAN" / "QING_YUE_GONG" 等）
const cMajor = getScale("C", 0, "NATURAL_MAJOR")
console.log(cMajor.pianoKeyIds)                  // [0, 2, 4, 5, 7, 9, 11]
```

### 2. 反向查找与连续打分

```ts
import { findChord, findChordWeighted, formatChordSymbol } from "music12"

// 离散 3–7 音键集：O(1) 哈希表直查，自动携带 bassPianoKeyId / isRootPosition / isInversion
const exact = findChord([60, 64, 67, 70], { onlyRootPosition: true }) // C-E-G-Bb 原位
console.log(exact[0].formulaId)                                       // "dom7"

// 指定根音或只留原位，区分等和弦（maj6 vs min7）
const onlyC6 = findChord([60, 64, 67, 69], { rootPianoKeyId: 0 })
const rootOnly = findChord([60, 64, 67, 69], { onlyRootPosition: true })
console.log(onlyC6[0].formulaId, rootOnly[0].formulaId) // "maj6" "maj6"

// 转位结果零胶水直传 formatChordSymbol
const inv = findChord([64, 67, 72]).find(r => r.type === "chord" && r.isExact)!
console.log(formatChordSymbol(inv))              // "C/E"

// 带权 MIDI 窗口（支持 2 音 C5 强力和弦与带经过音噪声的多音窗口）
const power = findChordWeighted([{ midi: 60 }, { midi: 67 }])
console.log(formatChordSymbol(power[0]))         // "C5"
```

### 3. 调式与顺阶和弦

```ts
import { Scale } from "music12"

const cMajor = new Scale(0, "NATURAL_MAJOR")
for (let degree = 1; degree <= 7; degree++) {
  console.log(degree, cMajor.getScaleDegreeChord7(degree)[0].formulaId)
}
// 1 maj7, 2 min7, 3 min7, 4 maj7, 5 dom7, 6 min7, 7 halfdim7
```

## 下一步

| 想了解 | 阅读 |
|---|---|
| 7/12 双进制的设计根基 | [Radix](./02-radix.md) |
| 音符、等音、`pitchValue` 八度规则 | [Note](./03-note.md) |
| 音程、度数、半音间距 | [Interval](./04-interval.md) |
| 18 骨架和弦构造、第三层拼写与符号解析 | [Chord](./05-chord.md) |
| 97 条标准和弦图鉴与多维标签系统 | [ChordFormula](./06-chord-formula.md) |
| 45 唯一调式结构、63 档案卡、第三层拼写与顺阶和弦 | [Scale](./07-scale.md) |
| 反向识别、对偶包含反查、Chroma 打分、格式化与简化 | [Find](./08-find.md) |
| 工厂函数 | [Factory](./09-factory.md) |
| 五度圈与调号导航 | [进阶模块](./10-advanced.md) |
