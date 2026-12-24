# Interval（音程）

音程描述两个音之间的距离。这是乐理里最基础的关系——旋律是音程的横向排列，和声是音程的纵向叠加。理解音程，才能理解和弦为什么这样构成、调式为什么呈现特定形状。

在 music12 里，一个音程同时维护两面：**度数 `num`**（三度、五度——7 进制乐理语义）和**半音数 `semitoneGap`**（4 个半音、7 个半音——12 进制物理事实）。两面合在一起，才能区分大三度（4 半音）与小三度（3 半音）。详见 [Radix 文档](./02-radix.md)。

## 音程的性质类型

| 类型 | 代码 | 含义 | 半音关系 |
|---|---|---|---|
| 纯 | `p` | 纯一度 / 纯四 / 纯五 / 纯八 | 基准（1/4/5/8 度及复合度数） |
| 大 | `maj` | 大二 / 大三 / 大六 / 大七 | 基准（2/3/6/7 度及复合度数） |
| 小 | `min` | 小二 / 小三 / 小六 / 小七 | 比大音程少 1 个半音 |
| 增 | `aug` | 比纯/大音程多 1 个半音 | 升链上一级（另有倍增 `aug+`） |
| 减 | `dim` | 比纯/小音程少 1 个半音 | 降链下一级（另有倍减 `dim-`） |

记忆口诀：**1/4/5/8 度走「纯」链（`dim → p → aug`）**，**2/3/6/7 度走「大小」链（`dim → min → maj → aug`）**。

```ts
import { Interval } from "music12"

const major3rd = new Interval("maj", 3)      // 大三度
const minor3rd = new Interval("min", 3)      // 小三度
const perfect5th = new Interval("p", 5)      // 纯五度
const augmented4th = new Interval("aug", 4)  // 增四度（三全音）
const diminished5th = new Interval("dim", 5) // 减五度（三全音）
```

## 音程的核心属性

```ts
const maj3 = new Interval("maj", 3)
maj3.type              // "maj" —— 音程性质
maj3.num               // 3 —— 度数（7 进制）
maj3.semitoneGap       // 4 —— 半音数（12 进制）
maj3.cnPrefix          // "大"
maj3.simpleDescription // "大三度"
maj3.isNatural         // true
```

常用单八度音程半音速查表：

| 度数 | 减 (`dim`) | 小 (`min`) | 大/纯 (`maj`/`p`) | 增 (`aug`) |
|---|---|---|---|---|
| 二度 | 0 | 1 | **2** | 3 |
| 三度 | 2 | 3 | **4** | 5 |
| 四度 | 4 | — | **5** | 6 |
| 五度 | 6 | — | **7** | 8 |
| 六度 | 7 | 8 | **9** | 10 |
| 七度 | 9 | 10 | **11** | 12 |

## 等价音程（等音程）

半音数完全相同但记谱度数不同的音程称为等音程。最典型的是**三全音**（6 个半音），既是增四度也是减五度：

```ts
const aug4 = new Interval("aug", 4)
const dim5 = new Interval("dim", 5)
aug4.semitoneGap === dim5.semitoneGap // true，都是 6

aug4.getEqualInterval({ isSelfTypeExcluded: true }).map(i => `${i.type}${i.num}`)
// 包含 "dim5"
```

## 工具函数

### 1. `getIntervalByComparingNotes`：比较两个音符之间的音程

```ts
import { Note, getIntervalByComparingNotes } from "music12"

const c4 = new Note("C", 0, 4)
const g4 = new Note("G", 0, 4)
const itv = getIntervalByComparingNotes(c4, g4)
itv.type              // "p"
itv.num               // 5
itv.simpleDescription // "纯五度"

const e4 = new Note("E", 0, 4)
getIntervalByComparingNotes(c4, e4).simpleDescription // "大三度"
```

### 2. `getIntervalBySemitoneGap`：半音数反查自然音程

自然音程指自然大调音阶内任意两音之间可形成的音程（大、小、纯，外加 `F–B` 形成的增四度与减五度三全音）：

```ts
import { getIntervalBySemitoneGap } from "music12"

getIntervalBySemitoneGap(7).map(i => `${i.type}${i.num}`)  // ["p5"]
getIntervalBySemitoneGap(6).map(i => `${i.type}${i.num}`)  // ["aug4", "dim5"]
getIntervalBySemitoneGap(19).map(i => `${i.type}${i.num}`) // ["p12"]（跨八度自动展开）
```

### 3. `isPureInterval`：判断纯音程度数

1/4/5/8 度（及其跨八度复合度数 11/12/15 等）属于纯音程序列：

```ts
import { isPureInterval } from "music12"

isPureInterval(1)  // true
isPureInterval(3)  // false（三度走大小链）
isPureInterval(4)  // true
isPureInterval(5)  // true
isPureInterval(11) // true（纯十一度 = 纯四 + 八度）
```

### 4. `intervalSlide_145` / `intervalSlide_2367`：音程性质滑动

```ts
import { intervalSlide_145, intervalSlide_2367 } from "music12"

// 纯音程链：dim- ↔ dim ↔ p ↔ aug ↔ aug+
intervalSlide_145("p", 1)     // "aug"
intervalSlide_145("p", -1)    // "dim"

// 大小音程链：dim- ↔ dim ↔ min ↔ maj ↔ aug ↔ aug+
intervalSlide_2367("maj", -1) // "min"
intervalSlide_2367("maj", 1)  // "aug"
intervalSlide_2367("min", 1)  // "maj"
```

### 5. `getIntervalDegreeByStep`：音名字母度数距离

不考虑升降号，只看起始音名向上数到目标音名跨越的度数：

```ts
import { getIntervalDegreeByStep } from "music12"

getIntervalDegreeByStep("C", "G") // 5
getIntervalDegreeByStep("C", "E") // 3
getIntervalDegreeByStep("F", "B") // 4
```
