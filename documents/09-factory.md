# Factory（工厂函数）

工厂函数让你直接用**音名字母 + 升降号**创建实例，省去手算 `pianoKeyId`（0–11）与手写 `new` 的步骤。例如 `getChord("G", 0, "dom7")` 与 `new Chord(7, "dom7")` 完全等价，但音名字母在业务代码中更直观易读。

## 总览

```ts
import { getNote, getInterval, getChord, getScale } from "music12"
// 或从子路径导入：import { getNote, getChord } from "music12/factory"
```

| 函数 | 等价于 | 用途 |
|---|---|---|
| `getNote(step, alter?, octave?)` | `new Note(step, alter, octave)` | 创建音符 |
| `getInterval(type, num)` | `new Interval(type, num)` | 创建音程 |
| `getChord(step, alter, skeletonId)` | `new Chord(pianoKeyId, skeletonId)` | 按音名与 18 骨架创建和弦 |
| `getScale(step, alter, modeId)` | `new Scale(pianoKeyId, modeId)` | 按音名创建调式 |

> 注意：`step` 只接收单音名字母 `"A"–"G"`（大小写不敏感），升降号统一通过第二个数字参数 `alter`（`-2..+2`）传入，例如降 E 写作 `("E", -1)`、升 F 写作 `("F", 1)`。

## `getNote`

```ts
getNote("C", 0, 4)  // C4（中央 C）
getNote("F", 1, 4)  // F#4（1 = 升半音）
getNote("B", -1, 3) // Bb3（-1 = 降半音）
getNote("C", 2, 4)  // C##4（2 = 重升）
getNote("G", 0)     // G5（省略八度时默认第 5 八度）
```

## `getInterval`

```ts
getInterval("maj", 3) // 大三度
getInterval("p", 5)   // 纯五度
getInterval("min", 7) // 小七度
getInterval("aug", 4) // 增四度（三全音）
```

## `getChord`（严格面向 18 个原子功能骨架）

与 `new Chord(rootPianoKeyId, skeletonId)` 一致，`getChord` 第三个参数只接收 **18 个原子功能骨架**（`T_SkeletonId`），高叠延伸与变音通过链式 `.ext()` / `.set()` 添加（或直接用 `Chord.fromSymbol` 解析和弦字符串）：

```ts
getChord("C", 0, "maj7")                 // Cmaj7
getChord("G", 0, "dom7")                 // G7
getChord("F", 1, "min7").ext(9)          // F#m9（小七骨架 + 9 度叠置）
getChord("B", -1, "dim7")                // Bb°7
getChord("E", -1, "halfdim7")            // Ebø（半减七）
getChord("C", 0, "dom7").ext(13).set("#11") // C13#11
```

## `getScale`

```ts
getScale("C", 0, "NATURAL_MAJOR")  // C 自然大调
getScale("A", 0, "natural_minor")  // A 自然小调（调式名大小写不敏感）
getScale("G", 1, "DORIAN")         // G# 多利亚
getScale("F", 0, "HARMONIC_MINOR") // F 和声小调
```

## 实战组合

```ts
// 1. 从音名 + 升降号快速换算 pianoKeyId
getNote("A", 0, 4).pianoKeyId  // 9
getNote("E", -1, 4).pianoKeyId // 3（Eb）
getNote("B", 1, 3).pianoKeyId  // 0（B# = C）

// 2. 构建 C 大调 ii-V-I 进行
const ii = getChord("D", 0, "min7") // Dm7
const v  = getChord("G", 0, "dom7") // G7
const i  = getChord("C", 0, "maj7") // Cmaj7

// 3. 批量创建同主音不同调式
const cModes = ["NATURAL_MAJOR", "DORIAN", "PHRYGIAN", "LYDIAN"].map((mode) =>
  getScale("C", 0, mode),
)
```

## 错误边界

- 非法音名字母（如 `"H"` 或把升降写进字母 `"Eb"`）或 `|alter| > 2` → 抛 `FactoryError`；
- `getScale` 传入未知调式名 → 抛 `FactoryError`；
- `getChord` 传入非 18 骨架 ID（包括未知字符串或内部隐藏的 79 条预置公式 ID）→ 抛 `ChordError`。
