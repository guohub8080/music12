# 03 · Interval 规范

## 1. 类型域（`typescript/common/static/INTERVAL_TYPES.ts`）

```ts
T_IntervalType = "p" | "maj" | "min" | "aug" | "dim" | "aug+" | "dim-"
```

- **1/4/5 度组**（纯音程族）：`dim- < dim < p < aug < aug+`
- **2/3/6/7 度组**（大小音程族）：`dim- < dim < min < maj < aug < aug+`
- 中文前缀 `T_IntervalCnPrefix`：纯/大/小/增/减/倍增/倍减。

## 2. Interval 类（`typescript/Interval/cls/IntervalClass.ts`）

### 2.1 构造

```ts
new Interval(intervalType: T_IntervalType = "p", intervalNum: number = 1)
```

`intervalNum` 支持 ≥8 的复合音程（如 9、13）；内部按 `numWithinOctave` + 逻辑八度拆分。

### 2.2 字段

| 字段 | 语义 |
|---|---|
| `type` | 音程类型（七值之一） |
| `num` | 原始度数（可 >7） |
| `numWithinOctave` | 八度内度数 1–7 |
| `semitoneGap` | 总半音距（含八度部分） |
| `semitoneGapWithinOctave` | 八度内半音距 |
| `semitoneClockPosition` | 半音钟面位置（0–11） |
| `logicOctaveGap` | 逻辑八度数（度数溢出） |
| `factOctaveGap` | 实际八度数（含类型修正） |
| `isNatural` | 是否自然音程 |
| `cnPrefix` | 中文前缀 |

> **进制（radix）语义(7 用户术语对齐）**：音程是**一对耦合的进制**——
> 度数运行在**七进制**上（`IntervalRadix` 内部承载 `Base7Radix`，实测
> `cls_initInterval.ts:17-20` 即用它派生 `numWithinOctave` 与八度进位，
> `digitPair = [八度进位, 度数]`，复音程如 9 度 = [1, 2]）；半音运行在
> **十二进制**上（`SemitoneRadix` 承载 `Base12Radix`，`semitoneClockPosition`
> 即十二进制数位）。`type` 是两进制的**相位差**：字母进位走满 5 格时半进制
> 自然停在 7（p5），多一格 aug5、少一格 dim5。同族：`StepRadix`（音名字母
> 七进制）、`ScaleRadix`（音阶级数七进制），基类 `typescript/common/radix/`。

### 2.3 成员

- `simpleDescription`（get）：如 `"大三度"`（chinese-numbering 简体数字）。
- `getEqualInterval(options?)`：返回同半音数的等音程列表；选项
  `isSelfTypeExcluded` / `isAugDimExcluded` / `isDoubleAugDimExcluded`（默认全 false）。

## 3. 模块级函数（`typescript/Interval/methods/`）

| 函数 | 行为 |
|---|---|
| `getIntervalByComparingNotes(a, b)` | 两音比较求音程 |
| `getIntervalBySemitoneGap(gap)` | 半音数反查音程（等音程取约定读法） |
| `getIntervalDegreeByStep(step)` | 音名 → 白键度数 |
| `isPureInterval(interval)` | 是否纯音程（1/4/5 度族） |
| `intervalSlide_145(type)` / `intervalSlide_2367(type)` | 类型在各自族的相邻档位滑动 |

## 4. 工厂（`typescript/factory/getInterval.ts`）

```ts
getInterval(type: string, num: number): Interval
```

- `type` 即 §1 类型域七值（`p / maj / min / aug / dim / aug+ / dim-`，
  实测倍增倍减字符串**必须**带 `+`/`-` 后缀：`aug+5` 半音 9、`dim-5` 半音 5）。
- `num` 为原始度数（可 >7）：(type="maj", num=9) → `num=9, numWithinOctave=2,
  logicOctaveGap=1, semitoneGap=14`（七进制进位，见 §2.2 进制语义）。
- 校验（均抛 FactoryError）：
  - `num ≤ 0` → `"Interval number cannot be zero or negative."`
  - (type, num) 组合在自然音程表无对应（含非法 type 字符串）→
    `"Interval type does not match interval number (e.g. maj1)."`
    （一度只有 `p`/aug/dim 系，故 `maj1` 非法——报错文案即以此为例）

## 5. 不变量

1. 复合音程半音公式（烘焙与运行时共用）：
   `gap(type, N) = INTERVALS[type, ((N-1) % 7) + 1].semitoneGap + 12 × floor((N-1)/7)`。
   例：maj9 = maj2(2) + 12 = 14；aug11 = aug4(6) + 12 = 18。
2. 等音程（如 aug4 与 dim5）**必须**同时可查——它们 semitoneGap 相同而 type 不同。
3. 类型与度数组**必须**匹配：1/4/5 度**禁止**配 maj/min；2/3/6/7 度**禁止**配 p。
