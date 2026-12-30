# Chord（和弦）

music12 采用**「18 原子骨架 + 装饰面板 + 内部 97 词典自动认亲」**的三层分离架构：

1. **新建与操作层（18 原子功能骨架 `T_SkeletonId`）**：新建和弦时只面向 **18 个不可再拆的原子功能骨架**（6 个三音/挂留根基 + 2 个六度四音 + 6 个七度四音 + 4 个挂留七度四音），在骨架之上自由挂载变音、加音、省略音或高叠三度（`9/11/13`），彻底告别死记硬背几十个预制公式 ID。
2. **内部词典认亲层（97 规范词典 `T_ChordFormulaId`）**：无论你通过何种顺序组合修饰，实例都会在内部以 O(1) 逆向匹配 97 条标准和弦词典——命中时自动赋予传统中文名（如 `"大三减五"`）与紧凑乐谱后缀（如 `"(b5)"`、`"maj7#11"`）；表外自创组合也完全合法，自动动态拼装括号记谱。
3. **乐谱字符串解析与展示层**：支持直接从乐谱字符串创建（`Chord.fromSymbol("Cmaj7#11")`、`parseChordSymbol`），也支持按调号上下文输出任意记谱风格（见 [Find · 输出层格式化](./08-find.md)）。

## 18 个原子功能骨架（`SKELETON_IDS`）

`new Chord(rootPianoKeyId, skeletonId)` 与工厂函数 `getChord(step, alter, skeletonId)` **只接收以下 18 个骨架 ID**（传入非骨架预置名如 `"maj3b5"`、`"dom13"` 会在编译期与运行期同时拦截）：

| 骨架分类 | 骨架 ID | 结构音程（相对根音） | 记谱基底 (`baseSymbol`) | 退回根基 (`triadSkeletonId`) |
|---|---|---|---|---|
| **三和弦根基 (4)** | `maj3` / `min3` / `dim3` / `aug3` | 大三 / 小三 / 减三 / 增三 | `""` / `"m"` / `"°"` / `"+"` | 自身 |
| **挂留根基 (2)** | `sus2` / `sus4` | 大二+纯五 / 纯四+纯五 | `"sus2"` / `"sus4"` | 自身 |
| **六度四音骨架 (2)** | `maj6` / `min6` | 大三+大六 / 小三+大六 | `"6"` / `"m6"` | `maj3` / `min3` |
| **七度四音骨架 (6)** | `maj7` / `dom7` / `min7` / `halfdim7` / `dim7` / `minmaj7` | 大七 / 属七 / 小七 / 半减七 / 减七 / 小大七 | `"maj7"` / `"7"` / `"m7"` / `"ø"` / `"°7"` / `"mM7"` | `maj3` / `maj3` / `min3` / `dim3` / `dim3` / `min3` |
| **挂留七骨架 (4)** | `dom7sus2` / `dom7sus4` / `maj7sus2` / `maj7sus4` | 挂二/挂四 + 小七/大七 | `"7sus2"` / `"7sus4"` / `"maj7sus2"` / `"maj7sus4"` | `sus2` / `sus4` / `sus2` / `sus4` |

## 创建和弦的三种方式

### 1. 骨架 + 装饰/叠置（代码构建首选）

```ts
import { Chord, getChord } from "music12"

// 纯骨架和弦
const cMajor = new Chord(0, "maj3")              // C 大三
const g7 = getChord("G", 0, "dom7")              // G7
const bm7b5 = getChord("B", 0, "halfdim7")       // Bø（半减七本身就是 18 骨架之一）

// 骨架 + 变音/加音：自动认亲内部词典
const cb5 = new Chord(0, "maj3").set("b5")       // C(b5)，matchedFormulaId === "maj3b5"
const fSharpMin9 = getChord("F", 1, "min7").ext(9) // F#m9，matchedFormulaId === "min9"
const c13Sharp11 = getChord("C", 0, "dom7").ext(13).set("#11") // C13#11，matchedFormulaId === "dom13#11"
```

### 2. 直接从乐谱符号构造（`Chord.fromSymbol`）

如果你手里已经有标准和弦记谱字符串（如来自曲谱、用户输入或 AI 识别结果），直接用 `Chord.fromSymbol`：

```ts
import { Chord } from "music12"

const lydian = Chord.fromSymbol("Cmaj7#11")
lydian.skeletonId       // "maj7"
lydian.decorations      // { ..., 11: "aug" }
lydian.matchedFormulaId // "maj7#11"
lydian.pianoKeyIds      // [0, 4, 7, 11, 6]

// 无论通过骨架拼装还是符号解析，最终内部规范态 100% 恒等
const same = getChord("C", 0, "maj7").set("#11")
console.log(lydian.pianoKeyIdsSorted) // [0, 4, 6, 7, 11]，与 same 完全一致
```

### 3. 四阶段和弦符号解析器（`parseChordSymbol`）

当输入中可能包含 **斜杠转位低音（`G7/B`）**、**2 音强力和弦（`C5` / `Bb5`）**、**无和弦哨兵（`N.C.`）**、**AI 拒识哨兵（`X`）** 或 **Harte 学术标注（`F#:min7/C#`）** 时，使用纯函数 `parseChordSymbol`：

```ts
import { parseChordSymbol, parsedChordToChord } from "music12"

// 1. 流行/爵士斜杠和弦（自动保护 6/9 与 m/maj7 内部斜杠）
const p1 = parseChordSymbol("C6/9/G")
p1.kind             // "chord"
p1.skeletonId       // "maj6"
p1.formulaId        // "maj6add9"
p1.bassPianoKeyId   // 7（低音 G）
const chord = parsedChordToChord(p1) // 还原出 Chord 实例

// 2. Harte / MIREX 学术数据集方言
const p2 = parseChordSymbol("F#:min7/C#")
p2.dialect          // "harte"
p2.rootPianoKeyId   // 6
p2.bassPianoKeyId   // 1
p2.formulaId        // "min7"

// 3. 根音贪心消歧：Bb5 是 B♭ 强力和弦；B(b5) 是 B 大三减五
parseChordSymbol("Bb5").kind        // "power"（root=10, pianoKeyIds=[10, 5]）
parseChordSymbol("B(b5)").formulaId // "maj3b5"（root=11, skeletonId="maj3"）

// 4. 无和弦与未知哨兵
parseChordSymbol("N.C.").kind       // "no_chord"
parseChordSymbol("X").kind          // "unknown"
```

> 模糊缩写 `alt`（如 `"C7alt"`）会显式抛 `ChordError`——因不同教材对 `alt` 的音集定义不一，请显式写成 `"C7(#5,b9,#9)"` 等确定性变音。

## 和弦的属性

```ts
const c = getChord("C", 0, "maj7").set("#11")

c.rootPianoKeyId    // 0（根音 C）
c.skeletonId        // "maj7" —— 当前所属的 18 原子功能骨架
c.triadSkeletonId   // "maj3" —— 所属的 6 三音/挂留根基骨架
c.isSkeleton        // false —— 携带了 #11 装饰，非纯骨架
c.hasDecorations    // true
c.matchedFormulaId  // "maj7#11" —— O(1) 命中内部 97 词典（表外组合为 null）
c.baseSymbol        // "maj7" —— 骨架本身的基础后缀
c.scoreSymbol       // "maj7#11" —— 最终记谱后缀（不含根音）
c.cnName            // "大七增十一"
c.intervalList      // [["maj", 3], ["p", 5], ["maj", 7], ["aug", 11]]
c.pianoKeyIds       // [0, 4, 7, 11, 6]（根音开头，按度数序去重）
c.pianoKeyIdsSorted // [0, 4, 6, 7, 11]（升序）
c.notesNum          // 5
```

## 装饰、高叠与两级纯剥离

### `.set(...inputs)`：变长单点度数写入（顺序无关）

支持一次传入多个度数修饰，传数字取该度数的自然基准音程（`{2:maj, 3:maj, 4:p, 5:p, 6:maj, 7:maj, 9:maj, 11:p, 13:maj}`），传 `"#N"` / `"bN"`（或 `"N#"` / `"Nb"`）做升降变音：

```ts
// 顺序无关：以下两种写法产生完全相同的 maj9#11
const a = new Chord(0, "maj7").set("#11", 9)
const b = new Chord(0, "maj7").set(9, "#11")

// 在三和弦上加 6 度会自动归约为四音六和弦骨架 maj6
const c69 = new Chord(0, "maj3").set(6, 9)
c69.skeletonId       // "maj6"
c69.matchedFormulaId // "maj6add9"
c69.scoreSymbol      // "69"

// 表外自创组合同样合法，动态生成准确括号记谱
const custom = new Chord(0, "min7").set(9, "b13")
custom.matchedFormulaId // null（不在 97 预置词典内）
custom.scoreSymbol      // "m7(add9;b13)"
```

> 单次 `.set("b9", "#9")` 若对同一度数传入冲突变音会立即抛 `ChordError`；若需分步覆盖已有度数，请分两次调用 `.set("b9").set("#9")`。

### `.ext(9 | 11 | 13)`：三度高叠套餐

仅适用于 **12 个六度/七度四音骨架**（三和弦加九音如 `Cadd9` 无七度，请用 `new Chord(0, "maj3").set(9)` 表达单点加音）：

- `.ext(9)`：补齐自然 `9` 度（`*sus2` 骨架自动跳过 `9`）；
- `.ext(11)`：补齐自然 `9 + 11` 度（`*sus4` 自动跳过 `11`，`*sus2` 跳过 `9, 11`）；
- `.ext(13)`：补齐自然 `9 + 11 + 13` 度（同样自动避让挂留度，不会覆盖已手工设置的变音如 `b9` / `#11`）。

```ts
getChord("C", 0, "dom7").ext(9).matchedFormulaId      // "dom9"
getChord("C", 0, "dom7").ext(13).matchedFormulaId     // "dom13"
getChord("C", 0, "dom7sus4").ext(13).matchedFormulaId // "dom13sus4"（自动跳过 11 度）
getChord("C", 0, "maj7sus2").ext(13).matchedFormulaId // "maj13sus2"（自动跳过 9、11 度）
```

### `.setSus(2 | 4)` / `.setOmit(...degrees)` / `.unset(...degrees)` / `.clearDecorations()`

```ts
// 挂留切换（移除 3 度，切换为 2 度或 4 度骨架）
new Chord(0, "dom7").setSus(4).skeletonId // "dom7sus4"

// 省略一个或多个度数（如爵士/吉他常用的省五度 shell voicing）
const shell = new Chord(0, "maj7").setOmit(5)
shell.pianoKeyIds // [0, 4, 11]
shell.scoreSymbol // "maj7(omit5)"

// 卸载指定度数的装饰或取消该度数的 omit，恢复骨架默认状态
const c = new Chord(0, "min7").set(9, "b13")
c.unset(13)
c.matchedFormulaId // "min9"

// 原地清空全部装饰，回到当前纯骨架
c.clearDecorations()
c.isSkeleton // true（回到纯 min7）
```

### `.toSkeleton()` 与 `.toTriadSkeleton()`：两级纯剥离（返回新实例）

在和声分析、自动伴奏降级与新手谱简化中，经常需要把复杂和弦一键剥离回基础和弦（原实例保持不变）：

```ts
const rich = Chord.fromSymbol("Cmaj13#11")

// 第一阶剥离：保留四音功能骨架（大七/属七/小七/大六/小六/半减七等）
const tetrad = rich.toSkeleton()
tetrad.skeletonId  // "maj7"
tetrad.scoreSymbol // "maj7"

// 第二阶剥离：退回最底层的 6 个三音/挂留根基（maj3/min3/dim3/aug3/sus2/sus4）
const triad = rich.toTriadSkeleton()
triad.skeletonId   // "maj3"
triad.scoreSymbol  // ""（即 C 大三和弦）

// 半减七 Cø 的两级阶梯：Cø (halfdim7) → C° (dim3)
Chord.fromSymbol("Cm7b5").toTriadSkeleton().skeletonId // "dim3"
```

## 第三层：五线谱音名拼写（`ChordSpelling`）与自反查

第二层 `Chord` 只承载客观琴键集合（`pianoKeyIds` / `keyMask` / `degreeToPianoKeyId`），绝不硬塞音名。需要严格五线谱三度叠置拼写（如 `Fm = F-A♭-C` 而非 `F-G♯-C`、`Cdim7 = C-E♭-G♭-B𝄫` 而非 `A`）时，显式下探第三层：

```ts
import { Chord, spellingToNotes } from "music12"

const fm = new Chord(5, "min3")
fm.keyMask                 // 0x121（12-bit 位掩码）
fm.degreeToPianoKeyId      // { 1: 5, 3: 8, 5: 0 }

// 1. 首选最简拼写（按重升降最少 → 总变音绝对值最小 → 平手优先降号或按 prefer 决胜）
const sp = fm.getPreferredSpelling()
// notes: F(0), A♭(-1), C(0)，且附精确跨 C 界八度进位 octaveOffset: [0, 0, 1]

// 2. 实例化为精确八度的 Note[]
const notes = spellingToNotes(sp, 4) // [F4 (53), A♭4 (56), C5 (60)]

// 3. 枚举 17 个标准常规根音拼写，或指定 35 个 |rootAlter|<=2 根音显式拼写
const gFlatDim7 = new Chord(6, "dim7").getSpelling("G", -1)
gFlatDim7.isTheoretical    // true（含 3 个重降音）
gFlatDim7.enharmonicRoot   // ["F", 1]（建议更简的 F♯dim7）

// 4. 反查当前和弦音集在烘焙哈希表中的全部读法（自动以 rootPianoKeyId 为最低音合成 MIDI）
const cmaj7 = new Chord(0, "maj7")
const readings = cmaj7.find()
readings[0].formulaId      // "maj7"
readings[0].isExact        // true
readings[0].isRootPosition // true
```

## 工具函数：`getChordTransformByPianoKeyIds`

已知参考和弦的根音与各度数音符面板（`notesPanel`），对比一组实际弹奏的 `pianoKeyId`，推导省略了哪些度数、新增了哪些音程：

```ts
import { Note, getChordTransformByPianoKeyIds } from "music12"

// 参考 C7 的音符面板（1=C, 3=E, 5=G, 7=Bb），实际只弹了 [0, 4, 10]（缺五度 G=7）
const diff = getChordTransformByPianoKeyIds(
  {
    rootNotePianoKeyId: 0,
    notesPanel: {
      1: new Note("C", 0, 4),
      2: void 0,
      3: new Note("E", 0, 4),
      4: void 0,
      5: new Note("G", 0, 4),
      6: void 0,
      7: new Note("B", -1, 4),
      9: void 0,
      11: void 0,
      13: void 0,
    },
  },
  [0, 4, 10],
)
console.log(diff.omit) // [5]
```
