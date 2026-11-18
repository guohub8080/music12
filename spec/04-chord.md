# 04 · Chord 与和弦公式规范

## 1. 模型

```
Chord = rootPianoKeyId（根音键位 0–11）
      + initChordFormulaMeta（公式定义：度数→音程映射，与根音无关）
      + transformPanel（用户变换：set/setSus/setOmit）

最终音程面板 intervalPanel = initChordFormulaMeta.degreeToIntervalMap + transformPanel
```

- 公式元数据与变换面板为私有状态（#字段）；变换方法返回 this 支持**链式**调用。
- 变换不修改公式本体；clearTransform() 可整体复位。

## 2. 构造（typescript/Chord/cls/ChordClass.ts）

```ts
new Chord(rootPianoKeyId: number, chordFormulaId: string)
```

- rootPianoKeyId 越界**必须**抛 RangeError("rootPianoKeyId must be between 0 and 11")。
- chordFormulaId **必须**存在于 88 公式表；未知 id 由 cls_initChord 抛错。

## 3. 变换 API

### 3.1 set（统一度数面板写入）

```ts
set(input: 2|3|4|5|6|7|9|11|13 | degree字符串): this
// 字符串形态："2" "#2" "b2"（# 与 b 不区分大小写和位置，"2B"/"B2" 同 "b2"）
```

**必须**遵守的语义：

1. 公式**没有**该度数 → **新增**（add）：maj3.set(9) 得 add9，自动参与记谱。
2. 公式**已有**该度数 → **替换**性质：maj3.set("b3") 得 min3。
3. **同度双音并存禁止**（如 ♭3·♮3 同时存在）——tertian 定义每度一音；该音响属
   special-sets 体系（spec/01 §6.3），运行时以哈希表 set 条目表达。

### 3.2 其余变换

| 方法 | 行为 |
|---|---|
| setSus(susNum: 2或4，默认 2) | 挂留 |
| setOmit(omitInterval) | 省略指定度数 |
| clearTransform() | 清空全部变换（返回 void） |

## 4. 计算属性

| 属性 | 行为 |
|---|---|
| chordFormulaId / baseSymbol / cnName / baseIntervalList | 公式层只读信息（不受变换影响） |
| transformPanel | 当前变换面板 |
| isTransformed | 面板有任一非空项即 true |
| intervalPanel | 应用变换后的 度数→音程类型 映射 |
| intervalList | [type, degree] 对列表，按度数升序（2–13） |
| pianoKeyIds | 度数顺序（非音高排序），根音开头，**去重**：(root + semitones) % 12 |
| pianoKeyIdsSorted | 音高升序 |
| notesNum | pianoKeyIds.length |
| scoreSymbol | 变换后记谱符号。实测：new Chord(0,"dom7").set("#5").set("b9").scoreSymbol === "7(add9;#5)"，pianoKeyIds === [0,4,8,10,1] |
| getRootNotes(octave = 4) | 根音全部拼写 Note |
| getNotesList(octave = 4) | 各音 Note（pianoKeyId 去重后逐个） |
| simpleDescription | 音名逗号连接 |
| find(config?) | 以当前 pianoKeyIds 反查（{isStrict?}；详见 spec/06） |

## 5. 和弦公式数据（typescript/ChordFormula/）

### 5.1 数量与结构

- **必须**维持 **88** 个公式（static-data/chord-formulas.json）。
- I_ChordFormulaMeta 字段：chordFormulaId / cnName / scoreDisplay / intervalList /
  degreeToIntervalMap / notesNum / semitonesList / name / description / tags。
- tags 由 deriveTags(intervalList) 从 intervalList 推导（五维：家族/性质/变音/扩展/结构），
  **禁止**手写进数据源（生成器注入）。

### 5.2 查询函数

| 函数 | 行为 |
|---|---|
| getChordFormulaByTags(tags: string[]) | 标签查询；空数组返回全部 88 个 |
| getChordFormulaMetaById(id) | 按 id 取元数据 |
| deriveTags(intervalList) | 导出推导逻辑（亦为公共 API） |

常用 id：maj3 min3 dim3 aug3 sus2 sus4 maj7 dom7 min7 dim7 halfdim7 minmaj7
dom9 maj9 min9 dom11 maj11 min11 dom13 maj13 min13；
变音族：dom7#5 dom7b5 dom7b9 dom7#9 dom7#11 maj7b5 maj7#11 min7b5 等。

## 6. 基座 DSL（数据源层，ts-dev/raw-static/chord-formulas.json5）

### 6.1 三键语义

```json5
"dom7":  { "$base": "maj3", "$add": [["min", 7]] }      // 继承 + 追加
"dom7#5":{ "$base": "dom7",  "$set": { "5": "aug" } }    // 继承 + 替换度数性质
"maj3":  { "intervalList": [["maj",3],["p",5]] }          // 完整定义（仅 6 个根）
```

完整定义根仅 6 个：maj3/min3/dim3/aug3/sus2/sus4。展开算法：递归 expand($base) →
应用 $set → 追加 $add → 按度数升序。

### 6.2 无环保证（必须）

基座引用满足**性质秩严格偏序**：p=0, maj=0 < min=1 < aug=2, dim=2 < aug+=3, dim-=3。
引用图**必须**为 DAG；出现环即编译失败。

### 6.3 基座选择规则

1. $set 仅限同名前缀（dom7#5 基于 dom7）；跨 id **禁止**用 set。
2. 跨 id 只许 $add 堆叠（dom7 = maj3 + min7）。
3. 操作数最少者优先；平手同名前缀优先；再平手按键序。

### 6.4 派生字段回填（编译器职责）

chordFormulaId（键回填）、semitonesList（按 spec/03 §4.1 复合公式）、
notesNum = intervalList.length + 1、degreeToIntervalMap、tags（deriveTags）、
scoreDisplay（手编原样保留）。

## 7. 工厂（`typescript/factory/getChord.ts`）

```ts
getChord(step: string, alter: number, chordFormulaId: string): Chord
```

- 音名快捷创建：内部换算 pianoKeyId 后 `new Chord(rootPianoKeyId, chordFormulaId)`。
  step 自动 `trim().toUpperCase()`（实测 `"c"` 与 `" c "` 均可）。
- 实测：`getChord("C", 0, "maj7")` → scoreSymbol `"M7"`、
  pianoKeyIds `[0,4,7,11]`；`getChord("F", 1, "min7")` → `"m7"`（F♯m7）。
- 校验（均抛 FactoryError）：
  - 非法 step → `"Invalid step."`；|alter| > 2 → `"Invalid alter."`
  - 未知公式 → `"Chord formula metadata not found: \"{id}\""`（附原 id）

## 8. 不变量

1. pianoKeyIds[0] **必须**是根音键位。
2. 同一公式同一根音的 pianoKeyIds **必须**与烘焙实例表一致（哈希表 round-trip 校验）。
3. 变换后 scoreSymbol **必须**能反映全部变换（省略/升降/新增）。
4. 公式 id 全库（数据源、实例表、哈希表、代码引用）**必须**一致；新增/改名走
   数据源重编译（spec/08），**禁止**手改 static-data。
