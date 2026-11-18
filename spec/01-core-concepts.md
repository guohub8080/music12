# 01 · 核心概念规范

## 1. pianoKeyId 是一等公民

### 1.1 定义

**必须**：pianoKeyId 是 0–11 的整数，表示一个八度内的钢琴键位（音高类 pitch class）。

```
ID:  0   1        2   3        4   5   6        7   8        9   10       11
音:  C   C♯/D♭    D   D♯/E♭    E   F   F♯/G♭    G   G♯/A♭    A   A♯/B♭    B
键:  白  黑       白  黑       白  白  黑       白  黑       白  黑       白
```

### 1.2 唯一性原则

- pianoKeyId **必须**是客观唯一的：`pianoKeyId = 1` 永远指同一个琴键，无论记作 C♯ 还是 D♭。
- 音名（step）**禁止**单独作为身份标识——音名有记谱歧义。
- 库内一切乐理概念（音符、和弦、调式、查找）**必须**建立在 pianoKeyId 之上：
  - 音符：step + alter → pianoKeyId
  - 和弦：rootPianoKeyId + chordFormulaId → pianoKeyIds
  - 调式：rootPianoKeyId + scaleModeId → pianoKeyIds
- pianoKeyId **不携带八度信息**：C3/C4/C5 的 pianoKeyId 均为 0。绝对音高用
  `pitchValue`（见 §3）。

## 2. 位置符号体系（SYMBOLS）

**必须**：钢琴键位用 12 个单字母符号表示；白键沿用音名 CDEFGAB，黑键用 PQXYZ（不与音名冲突）：

```
pianoKeyId: 0  1  2  3  4  5  6  7  8  9  10  11
symbol:     C  P  D  Q  E  F  X  G  Y  A  Z   B
```

- 该体系用于：哈希表键构造（spec/06 §2.2）、哈希条目 `pianoKeySymbolRoot`、
  `PianoKey.fromSymbol`。
- 黑键符号（P/Q/X/Y/Z）**禁止**当作音名使用；它们是纯位置助记，不带乐理含义。

## 3. 绝对音高约定

### 3.1 组成与分解：正向 (逻辑八度, 原始半音)，反向 (实际八度, pianoKeyId)
（用户裁决；方向表述勘误）

**正向（拼写 → 音高）必须**：`pitchValue = Note.octave × 12 + semitoneWithinOctave`
（原始半音数，**不取模**），因此 **C5 = 60**。输入对是 **(逻辑八度, 原始半音)**。
该映射良定义（每个拼写恰一个 pitchValue），但**非单射**——等音拼写刻意碰撞：
C♭4 (4, −1) 与 B3 (3, 11) 同为 47；B♯3 (3, 12) 与 C4 (4, 0) 同为 48。

**反向（音高 → 键位）**：pitchValue 与 **(实际八度, pianoKeyId)** 构成双射：

- `实际八度 = floor(pitchValue / 12)`；`pianoKeyId = ((pitchValue % 12) + 12) % 12`
- 反向亦然：`pitchValue = 实际八度 × 12 + pianoKeyId`——**唯一组成 pitchValue
  的是 (实际八度, pianoKeyId) 这一对**。

**禁止**用 (逻辑八度, pianoKeyId) 组合求 pitchValue：该组合连函数都不是——
同为 (逻辑八度 4, pianoKeyId 11)，C♭4 是 47、B4 是 59，无法确定。

| 音 | pitchValue |
|---|---|
| C4 | 48 |
| C5 | 60 |
| A4 | 57 |

### 3.2 原始半音数的域是 [-2, 13]，不是 [0, 11]

`semitoneWithinOctave` 是「字母基座 + alter」的**原始值**，**禁止**做 0–11 回卷
（pianoKeyId 才是回卷后的键位）：

| 拼写 | 原始半音 | pianoKeyId（回卷后） | 语义 |
|---|---|---|---|
| C♭♭ | -2 | 10 | 重降 C |
| C♭ | -1 | 11 | 减二度读法（与 B 同键）；对 C 本位即减一度下半音 |
| B | 11 | 11 | 自然七级 |
| B♯ | 12 | 0 | 增七度读法（与 C 同键） |
| B♯♯ | 13 | 1 | 重增七度 |

半音数出现 **-1 或超过 11**，正是因为这些音从语义上是**减二度/增七度**的拼写。
|alter| ≥ 3 不存在（§5），故原始半音数域恰为 [-2, 13]。

### 3.3 逻辑八度 vs 实际八度（跨 C 界拼写必须区分）

- **逻辑八度** = `Note.octave`：归属**不带任何升降的字母**（C D E F G A B）所在的八度。
- **实际八度** = `floor(pitchValue / 12)`：发声所在八度。
- 拼写不跨 C 界时二者相等；**跨 C 界时相差 1**——这就是需要区分的地方：

| 拼写 | 逻辑八度 | 原始半音 | pitchValue | 实际八度 | 说明 |
|---|---|---|---|---|---|
| C♭4 | 4 | -1 | 47 | 3 | 减一度语义：逻辑在八度 4，实质降入八度 3（与 B3 同音高） |
| C♭♭4 | 4 | -2 | 46 | 3 | 同上，重降 |
| B♯3 | 3 | 12 | 48 | 4 | 增七度语义：逻辑在八度 3，实质升入八度 4（与 C4 同音高） |
| B♯♯3 | 3 | 13 | 49 | 4 | 同上，重升 |

- 等音同高（即 §3.1 正向映射的非单射碰撞）：`C♭4.pitchValue === B3.pitchValue
  === 47`、`B♯3 === C4 === 48`——逻辑八度随拼写走，实际八度随 pitchValue 走，
  **禁止**互相冒充。
- `PianoKey.getNotes()` 按此规则为每个拼写分配逻辑八度，保证返回项 pitchValue
  一致（键 1 → [C♯4, D♭4, B♯♯3]，三者 pitchValue 均 49）。

### 3.4 互操作注意

- 该约定与标准 MIDI（C4=60）**相差一个八度**；消费端做 MIDI 互操作时**必须**自行换算。
- findChord 接收的 MIDI 输入仅取 `% 12`（音高类），不受该约定影响；但
  `lowestPianoKeyId = min(list) % 12` 的「最低音」语义以输入数值大小为准。

## 4. 双层架构：输入走 pianoKeyId，拼写是输出层

**必须**遵守以下数据流方向：

1. **输入层**：一切查询入口接收 pianoKeyId（0–11）或 MIDI 数值（取音高类）。
2. **计算层**：identity/匹配/度数语义全部在 pianoKeyId 域完成（多为 O(1) 哈希直查）。
3. **输出层**：拼写（C♯ 还是 D♭）是输出信息，由消费端按上下文从 `spellings`/
   `getNotes()` 中自选；库**禁止**在输入侧做拼写消歧。

## 5. 变化音（alter）域

- `T_AlterValue = -2 | -1 | 0 | 1 | 2`（♭♭ 到 ♯♯）。
- **禁止**出现 |alter| ≥ 3 的拼写：烘焙期已把 ≥3 重升降的调式拼写变体排除
  （必有等音根音可代，用户裁决）。
- alter = 0 即还原；不存在「临时记号」概念（见 §6.1）。

## 6. 乐理裁决（normative，带裁决日期）

以下裁决为库的宪法级规则，改动**必须**经用户重新裁决：

1. **临时记号不存在**(2）：音符永远是 `(step, alter)`；alter=0 就是还原。
   不存在「调内某音要不要升降」的判定问题；拼写是输出层信息；调号域只管调号本身
   （关系调/等音调/相邻调/调号距离，见 spec/07）。
2. **度数↔音 1:1 铁律**(2）：普通 scale 里一个度数只有一个音——
   五度要么纯五要么增五，**禁止**同一音阶并存纯五与增五。布鲁斯 ♭2+♮2（同度双音）
   这类**不属于** scale 体系（编译器防线断言拒绝数组槽）。
3. **同度双音走 special-sets 通道**：分叉三和弦（♭3·♮3）等以命名 set 身份进哈希表
   （`isChordFormula: false`），**禁止**以 chord 变换形式表达。
4. **理论调上限 ♯♯/♭♭**(1）：任何音需要 ≥3 重升降的调式拼写变体已在烘焙时
   排除；查询命中不到的拼写**必须**显式抛错并附等音建议，**禁止**静默降级。
5. **C++ 双实现暂缓**(2）：存档于 git 历史；恢复即 revert 摘除提交。

## 7. 错误体系

**必须**使用 `typescript/common/processError/errorTypes.ts` 中定义的领域错误类：

`NoteError` `IntervalError` `RadixError` `ChordError` `ScaleError` `ScoreError`
`CircleOfFifthsError` `FactoryError`

- 参数域校验（如 pianoKeyId 越界）**可以**抛原生 `RangeError`/`Error`；
  领域逻辑错误（哨兵值、拼写缺失、工厂失败）**应**抛对应领域类。
- **禁止**吞错或返回哨兵值代替抛错（历史教训：fifth.json 哨兵值被消费端静默消化）。

## 8. 依赖纪律

- 运行时依赖仅 `es-toolkit` 与 `chinese-numbering`；**禁止**引入 lodash
  （代码与注释都不出现该词）。
- es-toolkit 使用细则（predicate/compat 划分、isNil 纪律等）见 spec/09 §3。
