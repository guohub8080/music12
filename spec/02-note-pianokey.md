# 02 · Note / PianoKey 规范

## 1. Note 类（`typescript/Note/cls/NoteClass.ts`）

### 1.1 构造

```ts
new Note(step: T_NoteStep = "C", alter: T_AlterValue = 0, octave: number = 4)
```

- `step` ∈ {C,D,E,F,G,A,B}；`alter` ∈ [-2,2]；`octave` 默认 4。
- 构造**必须**通过 `cls_initNoteClass` 初始化全部派生字段（artName/mathName/fifthValue/
  isNormal/isBlack/pianoKeyId/semitoneWithinOctave/stepId）。

### 1.2 实例字段（全部 public）

| 字段 | 类型 | 语义 |
|---|---|---|
| `octave` | number | **逻辑八度**：归属不带升降字母的八度；跨 C 界拼写时与实际八度差 ±1（spec/01 §3.3） |
| `step` | T_NoteStep | 音名字母 |
| `alter` | T_AlterValue | 变化音 -2..2 |
| `artName` | string | 艺术名（"C♯"、"E♭"、"F♯♯"） |
| `mathName` | string | 数学名（"C+1"、"E-1"） |
| `fifthValue` | number | 五度圈值 |
| `isNormal` | boolean | 是否常用音（|alter| ≤ 1） |
| `isBlack` | boolean | 是否黑键 |
| `pianoKeyId` | number | 键位 0–11 |
| `semitoneWithinOctave` | number | 原始半音数（字母基座+alter，**域 [-2,13] 不回卷**；pianoKeyId 为其回卷值，spec/01 §3.2） |
| `stepId` | number | 音级索引 C=0 … B=6 |

### 1.3 计算属性与方法

| 成员 | 签名 | 行为 |
|---|---|---|
| `pitchValue` | get → number | `octave × 12 + semitoneWithinOctave`（原始半音不回卷：C♭4=47、B♯3=48；逻辑/实际八度见 spec/01 §3.3） |
| `simpleDescription` | get → string | `${artName}${octave}`，如 "C♯4" |
| `pianoKey` | get → PianoKey | `PianoKey.fromPitchInt(this.pitchValue)` |
| `getNoteByInterval` | (interval, {isAscending=true}) → Note | 按音程实例求目标音 |
| `getNoteByIntervalString` | (s, {isAscending=true}) → Note | 简谱标记："5"、"b7"、"#4"、"h2"（高八度）、"l3"（低八度） |
| `getSamePitchNotes` | ({isSelfIncluded=true, alterAbsLte=1}) → Note[] | 等音异名 |
| `semitoneMove` | (moveStep) → Note | 半音移动；优先自然音、上行选升号下行选降号 |
| `getHarmonicSeries` | () → Note[] | 泛音列前 15 个 |
| `get251as` | (noteAs: 1\|2\|5) → Note[] | 以当前音为 I/ii/V 的 ii-V-I 进行 |

## 2. PianoKey 类（`typescript/PianoKey/cls/PianoKeyClass.ts`）

### 2.1 构造与静态工厂

```ts
new PianoKey(pianoKeyId: number, octave = 4)   // 越界抛 "pianoKeyId must be between 0 and 11."
PianoKey.fromNote(step, alter, octave = 4)     // 无效组合抛 "Invalid note: {step} with alter {alter}"
PianoKey.fromSymbol([octave, symbol])          // 非法符号抛 "Invalid symbol: ..."（C/P/D/Q/E/F/X/G/Y/A/Z/B）
PianoKey.fromPitchInt(pitchInt)                // pianoKeyId = ((pitch % 12) + 12) % 12
```

### 2.2 成员

| 成员 | 行为 |
|---|---|
| `isBlack`（get） | 按 NOTE_META 查询，缺失时 false |
| `symbol`（get） | `SYMBOLS[pianoKeyId]`（spec/01 §2） |
| `pitchValue`（get） | `octave × 12 + pianoKeyId` |
| `getNotes(config?)` | **默认 `isNormal=false`、不设 alter 上限**：返回该键全部拼写（含重升降，八度按半音偏移修正，如键 1 → [C♯4, D♭4, B♯♯3]）；`isNormal:true` 时只留常用拼法；`alterAbsLte` ∈{0,1,2} 另行过滤，越界抛 `alterAbsLte must be 0, 1, or 2.` |
| `add(num)` | 半音移动，返回新实例；负数安全取模 |

> 注意：源码 JSDoc 曾声称 getNotes 默认 isNormal=true 与实际不符（实际 false）；该注释已于 修正（见 spec/README 文档偏差记录 #2）。

## 3. 模块级函数（`typescript/Note/methods/`）

| 函数 | 行为 |
|---|---|
| `getNoteByPianoKeyId(id, {octave})` | 该键位全部拼写的 Note 数组（黑键两个常用名） |
| `getBlackRandomNote` / `getWhiteRandomNote` / `getNormalRandomNote` / `getCasualRandomNote` | 随机音（黑键/白键/常用/全量域） |
| `normalizeOctave(octave)` | 八度归一 |
| `getUpwardPianoKeyGap(from, to)` | 上行键位距离 |

## 4. 工厂（`typescript/factory/getNote.ts`）

```ts
getNote(step: string, alter: number, octave = 5): Note
```

- step 自动 `trim().toUpperCase()`；非法 step 抛 `FactoryError("Invalid step.")`；
  |alter| > 2 抛 `FactoryError("Invalid alter.")`。
- **默认八度 5**——与 Note 构造默认 4 不同，消费端**必须**显式传八度避免歧义。

## 5. 不变量

1. 同一 (step, alter) **必须**映射到唯一 pianoKeyId（NOTE_META 为唯一事实源）。
2. `Note.pianoKey.getNotes()` **必须**包含与原 Note 等音的拼写。
3. alter 域外值（|alter|>2）**禁止**进入构造路径（工厂层拦截或 NOTE_META 查询失败）。
