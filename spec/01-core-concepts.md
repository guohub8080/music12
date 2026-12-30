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
  - 和弦：rootPianoKeyId + skeletonId（18 原子骨架）+ decorations → pianoKeyIds
  - 调式：rootPianoKeyId + scaleModeId → pianoKeyIds
- pianoKeyId **不携带八度信息**：C3/C4/C5 的 pianoKeyId 均为 0。绝对音高用
  `pitchValue`（见 §3）。

## 2. 位置符号体系（SYMBOLS）

**必须**：钢琴键位用 12 个单字母符号表示；白键沿用音名 CDEFGAB，黑键用 PQXYZ（不与音名冲突）：

```
pianoKeyId: 0  1  2  3  4  5  6  7  8  9  10  11
symbol:     C  P  D  Q  E  F  X  G  Y  A  Z   B
```

- 该体系用于：哈希表键构造（spec/06 §2.2）、哈希条目 `rootPianoKeySymbol`、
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
- `findChord` 接收的 MIDI 输入统一采用非负正模 `((x % 12) + 12) % 12` 提取音高类，不受八度基准差异影响；
  实际最低音 `bassPianoKeyId = ((min(list) % 12) + 12) % 12` 以输入数值大小为准（见 `spec/06 §1.2`）。

## 4. 双层架构：身份（ID）与展示（拼写/记谱）严格分离

### 4.1 音高双层：输入走 `pianoKeyId`，音名拼写是输出层

**必须**遵守以下数据流方向：

1. **输入层**：一切底层查询入口接收 `pianoKeyId`（0–11）或 MIDI 数值（取音高类）。
2. **计算层**：identity/匹配/度数语义全部在 `pianoKeyId` 域完成（多为 O(1) 哈希直查）。
3. **输出层**：拼写（C♯ 还是 D♭）是输出信息，由消费端按上下文从 `spellings`/
   `getNotes()`/`formatChordSymbol()` 中自选；库**禁止**在底层身份域掺入拼写歧义。

### 4.2 和弦三层分离：18 原子骨架构造、内部 97 预置词典与展示/解析严格分离（用户裁决 2026-12-24）

与 `pianoKeyId` ↔ 音名拼写同构，和弦在 `v6.0` 起**必须**严格区分三层职责，彻底解除「97 个预置和弦」对使用端新建和弦的束缚：

1. **使用端代数构造层（18 个 `T_SkeletonId` + `decorations`，对新建入口隐藏 97 预置词表）**：
   - 面向业务调用者手搭和弦的唯一代数入口：`new Chord(rootPianoKeyId, skeletonId)` 与 `getChord(step, alter, skeletonId)` **严格只接收 18 个原子功能骨架 ID（`T_SkeletonId`）**（6 个三音/挂留 + 2 个四音六度 `maj6`/`min6` + 6 个四音七度 + 4 个挂留七度）；
   - 一切变音、附加音、三度高叠延伸（9/11/13）与省略均作为可变装饰面板（`.set(...)` / `.ext(9|11|13)` / `.setOmit(...)`）叠加在骨架之上，随时可通过 `.toSkeleton()`（退回 18 功能骨架）或 `.toTriadSkeleton()`（退回 6 三音/挂留根基）无损剥离，且天然支持 97 预置表之外的任意合法装饰组合。
2. **内部预置反查与命名词典层（97 个 `T_ChordFormulaId`，退居幕后）**：
   - 97 个规范 `chordFormulaId` **不再**暴露为 `new Chord` / `getChord` 的新建参数，仅承担三项内部/只读职责：① `findChord` / `chord-hash-3..7` / `scoreChroma` 的编译期 O(1) 哈希种子；② `Chord` 计算 `cnName` / `scoreSymbol` / `matchedFormulaId` 时的 `(skeletonId, decorations) ↔ formulaId` O(1) 逆向命名词典；③ `getChordFormulaByTags` 只读和弦图鉴元数据；
   - **语法铁律（必须）**：全部 97 个 `chordFormulaId` 满足 `^[a-z][a-z0-9#]*$`——全小写 ASCII 字母开头，**禁止**数字开头，**禁止**括号、斜杠、空格或 Unicode 音乐符号（`°`、`ø`、`Δ`、`♯`、`♭`），并显式携带家族前缀（如 `maj6`、`maj3add2`、`sus2add6`、`dom7add13`、`maj7#5`）。
3. **展示输出与文本解析层（`scoreDisplay` / `formatChordSymbol` / `parseChordSymbol` / `Chord.fromSymbol`）**：
   - **输出层（1:N 风格投影）**：面向人类阅读与乐谱渲染（如 `maj6` → `"6"`、`maj6add9` → `"69"`、`sus2add6` → `"6sus2"`、`maj3b5` → `"(b5)"`、`maj7` 家族按 `qualityStyle` 统一投影为 `Cmaj7` / `CM7` / `CΔ7`）；
   - **解析层（N:1 多对一收敛）**：同时接受流行/爵士记谱、Harte 记谱与内部公式名（`C+`、`C:aug`、`Cmaj3#5`、`C(b5)`、`Cm7b5`），统一收敛到规范 `(rootPianoKeyId, skeletonId, decorations, bassPianoKeyId)`。

### 4.3 音阶三层递进 + 文化档案分离（`ScaleMode` → `Scale` → `ScaleSpelling`，用户裁决 2026-12-30）

与音高（`pianoKeyId` ↔ 拼写）、和弦（18 骨架 ↔ 谱面记号）完全同构，音阶体系**必须**严格按以下三个递进层次解耦（彻底废除旧版 2.1 MB `scale-instances.json` 混合烘焙巨表）：

1. **第一层：无根音调式半音模板层（45 个唯一 `ScaleMode`）+ 旁路文化角色档案表（63 张 `I_ScaleProfile`）**：
   - 一种客观度数音程结构对应**唯一**一个 `scaleModeId`（共 **45** 个，零同形碰撞），编译期将 1–7 度音程定义换算为距主音半音模板 `degreeSemitones`（如自然大调 `[0, 2, 4, 5, 7, 9, 11]`）与 12-bit `baseKeyMask`；
   - 每个 `scaleModeId` 下通过 `scale-profiles` 挂载 `1:N` 跨体系档案卡（共 **63** 张），以 6 种纯客观定性角色枚举（`"tonic" | "characteristic" | "leading" | "pillar" | "normal" | "passing"`）+ 半音倾向 `tendencyTo` + 阶名 `label` 区分同音集的中西乐理差异（如 `NATURAL_MAJOR` vs `IONIAN`、`DORIAN` vs `雅乐羽/清乐商/燕乐徵`）。
2. **第二层：客观琴键合成层（`Scale = rootPianoKeyId + ScaleMode`）**：
   - 直接由 `(rootPianoKeyId + semitone) % 12` 与位旋转合成客观琴键音阶；**永远合法存在、绝不因记谱超界报错、零实例表依赖**，承载全部琴键查询、顺阶和弦与位掩码反查，**禁止**掺入五线谱升降号计数。
3. **第三层：五线谱音名拼写与升降统计层（`ScaleSpelling`）**：
   - 从 `Scale` 按需下探（`getSpellings()` / `getPreferredSpelling()` / `getSpelling(step, alter?)`），针对同键位下的具体根音音名按七进制一音一字母铁律推导各度音名、变化音个数与总变音半音代数和 `alterSum`；若任一度需 `|alter| >= 3`（三重升降超界），则该拼写方案在第三层**判定不存在**。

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
