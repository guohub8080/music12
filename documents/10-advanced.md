# 进阶模块：五度圈 · 调号导航

`CircleOfFifths` 与 `KeySignature` 模块负责五度圈几何代数、调号查询以及关系调/等音调/相邻调导航。（底层 7/12 进制数学工具见 [Radix 文档](./02-radix.md)。）

## 1. 五度圈（`circleOfFifths`）

五度圈把 12 个实用调按纯五度（+7 半音）排成循环，相邻位置只差一个升降号：

```ts
import { circleOfFifths } from "music12"
// 或从子路径导入：import { CircleOfFifths, getFifthCircleByAlter } from "music12/circle-of-fifths"
```

### `CircleOfFifths` 类

`circleID` 表示五度圈座位（`0–11`）：`0` 为 C 大调 / a 小调，顺时针每走一步增加一个升号，逆时针每走一步增加一个降号：

```ts
const c = new circleOfFifths.CircleOfFifths(0)
c.location  // 0
c.majCircle // 该位置的大调元数据
c.minCircle // 该位置的关系小调元数据

const g = c.move(1)  // 顺时针一步 → G 大调 / e 小调（1♯）
const f = c.move(-1) // 逆时针一步 → F 大调 / d 小调（1♭，location = 11）
```

### `getFifthCircleByAlter`：按调号数查圈位

```ts
circleOfFifths.getFifthCircleByAlter(2)  // 2 个升号 → D 大调 / b 小调
circleOfFifths.getFifthCircleByAlter(-3) // 3 个降号 → Eb 大调 / c 小调

// 理论调（|调号| >= 8，如 9 个升号的 D# 大调）没有实用圈位座位，显式抛错并给出等音实用调号建议 (-3)
// circleOfFifths.getFifthCircleByAlter(9) → throws CircleOfFifthsError
```

---

## 2. 调号与五度圈导航（`KeySignature`）

所有调号与调性导航函数均可从主入口 `"music12"` 或子路径 `"music12/key-signature"` 导入：

```ts
import {
  getAlterStepListByNum,
  getEnharmonicKey,
  getKeySignatureDistance,
  getNeighborKeys,
  getRelativeMajor,
  getRelativeMinor,
  getScaleByStaveAlters,
  getStaveAlterByNote,
} from "music12/key-signature"
```

### 调号查询三函数

```ts
// 1. 调号升降数 (-7..+7) → 需要升降的音名字母序列
getAlterStepListByNum(3)  // ["F", "C", "G"]（3 个升号依次升 F、C、G）
getAlterStepListByNum(-2) // ["B", "E"]（2 个降号依次降 B、E）
getAlterStepListByNum(0)  // []

// 2. 调号升降数 (-7..+7) → 对应的大调与关系小调元数据列表
getScaleByStaveAlters(1)  // 返回 1 个升号对应的 G 大调与 e 小调记录
getScaleByStaveAlters(-1) // 返回 1 个降号对应的 F 大调与 d 小调记录

// 3. 主音 (step, alter) → 以该音符为主音的实用大调/小调记录
getStaveAlterByNote("G", 0)  // G 大调 (1♯) 与 g 小调 (2♭)
getStaveAlterByNote("B", -1) // Bb 大调 (2♭) 与 bb 小调 (5♭)
```

### 五度圈调性导航五函数

全部返回统一的 `I_KeyTonic` 结构（`{ step, alter, staveAlters }`）：

```ts
// 1. 关系小调（同调号，下小三度）与关系大调（同调号，上小三度）
getRelativeMinor("C", 0) // { step: "A", alter: 0, staveAlters: 0 }（C 大调 → a 小调）
getRelativeMajor("C", 1) // { step: "E", alter: 0, staveAlters: 4 }（c# 小调 → E 大调，共享 4♯）

// 2. 等音调对（同琴键的另一记谱调，如 C# ↔ Db）
getEnharmonicKey("C", 1) // { step: "D", alter: -1, staveAlters: -5 }（C# 7♯ ↔ Db 5♭）

// 3. 五度圈相邻调（属方向 +1♯ 与下属方向 +1♭）
const neighbors = getNeighborKeys("C", 0)
neighbors.dominant    // { step: "G", alter: 0, staveAlters: 1 }
neighbors.subdominant // { step: "F", alter: 0, staveAlters: -1 }

// 4. 两调之间的五度圈步数距离（默认沿升号顺时针方向 0..11，isAscending: false 沿降号方向）
getKeySignatureDistance({
  from: { step: "C", alter: 0 },
  to: { step: "A", alter: 0 },
}) // 3（C → G → D → A）

getKeySignatureDistance({
  from: { step: "C", alter: 0 },
  to: { step: "E", alter: -1 },
  isAscending: false,
}) // 3（C → F → Bb → Eb，降号方向 3 步）
```
