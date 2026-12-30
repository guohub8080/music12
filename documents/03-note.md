# Note（音符）

music12 里最基础的单位。一个音符由三样东西确定：**音名**（C/D/E/F/G/A/B）、**升降号**（还原/升/降/重升/重降）、**八度**。但真正的核心是 `pianoKeyId`——这个音在钢琴上的位置（0-11），它才是没有歧义的客观存在。

## 创建一个音符

```ts
import { Note } from "music12"

const c4 = new Note("C", 0, 4)    // 中央 C
const fSharp = new Note("F", 1, 4) // F#4（第二个参数 1 = 升半音）
const bFlat = new Note("B", -1, 3) // Bb3（-1 = 降半音）
```

三个参数分别是音名字母（大小写都行）、升降号（`0` 还原、`1` 升、`-1` 降、`2` 重升、`-2` 重降）、八度数（中央 C 是第 4 八度）。

## 音符的属性

创建好之后，一个 Note 对象知道关于自己的很多事情。最常用的几个：

```ts
const c4 = new Note("C", 0, 4)

c4.pianoKeyId   // 0 —— 钢琴键位置（0-11），这是核心
c4.pitchValue   // 48 —— 本库 MIDI 编号（octave × 12 + semitone，C5=60，与标准 MIDI 的 C4=60 相差一个八度）
c4.step         // "C" —— 音名字母
c4.alter        // 0 —— 升降号
c4.octave       // 4 —— 八度
c4.simpleDescription  // "C4" —— 人能读的描述
c4.isBlack      // false —— 是不是黑键
```

**关于 pianoKeyId**：它是 0-11 的音高类，不带八度信息——C4、C5、C3 的 pianoKeyId 都是 0。等音的 pianoKeyId 也相同（C# 和 Db 都是 1）。这让等音异名的问题在 pianoKeyId 层面直接消失：

```ts
const cSharp = new Note("C", 1, 4)
const dFlat  = new Note("D", -1, 4)
cSharp.pianoKeyId === dFlat.pianoKeyId  // true，同一个键
```

### pitchValue 的两层八度语义

`pitchValue` 是绝对音高（本库 MIDI 编号，C4=48、C5=60）。它藏着两个容易踩坑的精细裁决：

**正向（拼写 → 音高）**：`pitchValue = octave × 12 + semitoneWithinOctave`，其中 `semitoneWithinOctave` 是**原始值**（域 -2 到 13，不做 0-11 回卷）。C♭4 是 47（4×12−1），B♯3 是 48（3×12+12）——所以这个映射**非单射**：C♭4 与 B3 同为 47，B♯3 与 C4 同为 48，等音拼写刻意碰撞。

**反向（音高 → 键位）**：`pitchValue` 与 **(实际八度, pianoKeyId)** 严格双射——`实际八度 = Math.floor(pitchValue / 12)`，`pianoKeyId = ((pitchValue % 12) + 12) % 12`（统一采用非负正模，确保跨零界负音高如 `C♭0 = -1` 精确回卷至实际八度 `-1`、键位 `11`）。唯一能还原 `pitchValue` 的就是这一对；**不要**用 `(octave, pianoKeyId)` 组合——逻辑八度 `4` + 键 `11` 既可能是 `C♭4`（`47`）也可能是 `B4`（`59`），这个组合连函数都不是。

**逻辑八度 vs 实际八度**：`Note.octave` 是逻辑八度（字母所在的八度）；实际八度是发声所在的八度（`Math.floor(pv / 12)`）。跨 C 界的拼写（`B♯`、`C♭`）二者相差 1——`B♯3` 逻辑八度是 `3`，实际落在 `4`。日常拼写不跨界时二者相等；跨界时记住口诀：**正向用逻辑，反向用实际**。

<details>
<summary>完整属性列表</summary>

| 属性 | 类型 | 说明 | 示例（C4） |
|---|---|---|---|
| `step` | `T_NoteStep` | 音名字母（`"C".."B"`） | `"C"` |
| `alter` | `T_AlterValue` | 升降号（`-2..+2`） | `0` |
| `octave` | `number` | 逻辑八度 | `4` |
| `pianoKeyId` | `number` | 钢琴键位置（`0–11`），等音相同 | `0` |
| `pitchValue` | `number` | 绝对音高（本库 MIDI 编号，`C4=48`、`C5=60`）| `48` |
| `simpleDescription` | `string` | 简洁音名+八度描述 | `"C4"` |
| `artName` | `string` | 艺术音名（含升降符号）| `"C"` |
| `mathName` | `string` | 数学音名（如 `F+1` 表示 F♯）| `"C"` |
| `fifthValue` | `number` | 五度圈代数坐标值 | `0` |
| `isNormal` | `boolean` | 是否为 17 个常规标准拼写（7 自然白键 + 10 单升降黑键，不含重升降及 `B♯/C♭/E♯/F♭`）| `true` |
| `isBlack` | `boolean` | 是否黑键 | `false` |
| `stepId` | `number` | 音名序号（`C=0, D=1, ... B=6`）| `0` |
| `semitoneWithinOctave` | `number` | 相对本八度 C 的原始半音偏移（域 `[-2, 13]`） | `0` |
| `pianoKey` | `PianoKey` | 对应的钢琴键实例 | `{ pianoKeyId: 0, octave: 4 }` |

</details>

## 在音符上叠加音程

想知道 C 上方大三度是什么音？用 `getNoteByInterval`：

```ts
import { Note, Interval } from "music12"

const c4 = new Note("C", 0, 4)
const e4 = c4.getNoteByInterval(new Interval("maj", 3))
console.log(e4.simpleDescription) // "E4"

const g4 = c4.getNoteByInterval(new Interval("p", 5)) // 纯五度
console.log(g4.simpleDescription) // "G4"
```

不想每次手动 `new Interval` 时，可以用简谱风格标记 `getNoteByIntervalString`（数字 `1–7` 表度数，`#`/`+` 升半音，`b`/`-` 降半音，`h`/`*` 高八度，`l`/`.` 低八度）：

```ts
c4.getNoteByIntervalString("5").simpleDescription   // "G4"（上方纯五度）
c4.getNoteByIntervalString("b3").simpleDescription  // "Eb4"（上方小三度）
c4.getNoteByIntervalString("#4").simpleDescription  // "F#4"（上方增四度）
c4.getNoteByIntervalString("h2").simpleDescription  // "D5"（高八度的大二度）
```

## 找等音

想知道 C 还能怎么记？`getSamePitchNotes` 返回所有等音：

```ts
const c4 = new Note("C", 0, 4)
c4.getSamePitchNotes().map(n => n.simpleDescription)
// ["C4", "B#3"] —— C4 和 B#3 的实际音高相同

const fSharp = new Note("F", 1, 4)
fSharp.getSamePitchNotes().map(n => n.simpleDescription)
// ["F#4", "Gb4"]
```

反过来，如果你手里只有 pianoKeyId，想拿回音符，用 `getNoteByPianoKeyId`。默认给你最简洁的记法（白键 1 个、黑键升/降各 1 个），需要全部等音就开 `isComplexIncluded`：

```ts
import { getNoteByPianoKeyId } from "music12"

getNoteByPianoKeyId(0)                              // [C4]（白键，最简）
getNoteByPianoKeyId(1)                              // [C♯4, D♭4]（黑键，升/降都简洁）
getNoteByPianoKeyId(0, { isComplexIncluded: true }) // [C4, B♯4, ...]（全部等音）
```

## 半音移动

不想操心音程类型，只想「往上挪 N 个半音」？用 `semitoneMove`：

```ts
const c4 = new Note("C", 0, 4)
const f4 = c4.semitoneMove(5)   // 上移 5 个半音 → F
const ab3 = c4.semitoneMove(-4) // 下移 4 个半音 → Ab
```

## 泛音列

`getHarmonicSeries` 给你这个音的自然泛音序列——物理上真实的共鸣音：

```ts
const c4 = new Note("C", 0, 4)
c4.getHarmonicSeries().map(n => n.step).slice(0, 5)
// ["C", "G", "C", "E", "G"] —— 基频 C，然后五度 G、八度 C、三度 E...
```

## ii-V-I 进行

爵士里最常用的和弦进行。告诉 `get251as` 当前音当几级（1=主、2=下属、5=属），它给你 251 的根音：

```ts
const c4 = new Note("C", 0, 4)

c4.get251as(1).map(n => n.step) // ["D", "G", "C"] —— C 当主音，II-V-I 是 D-G-C
c4.get251as(5).map(n => n.step) // ["G", "C", "F"] —— C 当属音
```

只接受 1、2、5，传别的会抛错。

## 工具函数

**随机音符**——生成测试数据或随机旋律时有用：

```ts
getWhiteRandomNote()    // 随机自然白键（7 个：C D E F G A B）
getBlackRandomNote()    // 随机常规黑键（10 个单升降：C#/Db D#/Eb F#/Gb G#/Ab A#/Bb）
getNormalRandomNote()   // 随机常规音符（17 个 isNormal 标准拼写：7 白 + 10 黑）
getCasualRandomNote()   // 完全随机（覆盖全部 35 种 |alter| <= 2 拼写）
```

**半音距离**——算两个 pianoKeyId 之间向上走几个半音：

```ts
getUpwardPianoKeyGap(0, 7) // 7（C 到 G 向上 7 个半音 = 纯五度）
```

## 实战小技巧

**用简谱度数标记快速构建音阶**：

```ts
const c4 = new Note("C", 0, 4)
const cMajor = ["1", "2", "3", "4", "5", "6", "7"]
  .map(str => c4.getNoteByIntervalString(str).simpleDescription)
// ["C4", "D4", "E4", "F4", "G4", "A4", "B4"]
```

**找三全音**（爵士三全音替代的基础）：

```ts
const c4 = new Note("C", 0, 4)
const tritone = c4.semitoneMove(6) // F#4，C 的三全音
```
