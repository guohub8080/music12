# 05 · Scale / ScaleMode 规范

## 1. 模型

```
Scale = rootPianoKeyId（0–11） + scaleModeId（63 调式之一）
      → 烘焙实例（scale-instances.json，I_ScaleInstance 根音字段统一为 rootPianoKeyId）直查：pianoKeyIds / 双向度数映射 / 拼写行
```

度数（degree）从 1 到 7；**五声与六声调式缺度**（如宫调式无 4、7 度，全音阶无 7 度）以 `null` 表达，不崩溃。

## 2. 构造（`typescript/Scale/cls/ScaleClass.ts`）

```ts
new Scale(rootPianoKeyId: number, scaleModeId: T_ScaleModeId)
```

- `rootPianoKeyId` 越界**必须**抛 `RangeError("rootPianoKeyId must be between 0 and 11")`。
- 实例缺失抛 `"Scale not found: rootPianoKeyId=…, scaleModeId=…"`（烘焙表覆盖 63 调式 × 12 根 = **756** 实例全量；另有 24 条自然大小调常用切片 `scale-instances-major-minor.json`）。

## 3. 属性

| 属性 | 行为 |
|---|---|
| pianoKeyIds | 度数序键集（七声 7 个；五声 5 个） |
| pianoKeyIdsSorted | 音高升序 |
| degreeToPianoKeyId | 度数→键位；**缺度为 null** |
| pianoKeyIdToDegree | 键位→度数；非调内为 null |
| degreeAlterationsMap | 度数→相对自然大调同度半音差 |
| modeName / type | 中文名 / 类型（来自 ScaleMode 元数据） |
| naturalNotesNum / alteredNotesNum | alter=0 / ≠0 的音数 |
| sharpOrFlatNotesNum / doubleSharpOrFlatNotesNum | 绝对值 1 / 2 的音数 |
| isTonicReplaced | 全部音都是变化音时 true |
| simpleDescription | 首拼写音名逗号连接 |

## 4. 拼写行 API（mtkit 对照2 定稿）

直查烘焙实例表拼写行（生成期已按 ≥3 重升降排除规则删过，查不到即报错）——
**禁止**任何运行时拼写计算。

| 方法 | 行为 |
|---|---|
| getAlterSum(step, alter?) | 调号升降号代数和（升号根音加重升可自然超 ±7）；同一键集不同拼写代数和不同（键 1 大调：C♯ 拼写 7 / D♭ 拼写 -5） |
| getAlterTimesSum(step, alter?) | 升号音 +1、降号音 -1 计数（不计重数；与 alterSum 是两个不同字段） |
| getEqualRootNote(step, alter?) | 等音替换建议：拼写行全音带变音（isTonicEnharmonic）时返回同键另一拼写行根音；实用区返回自身根音 |

- alter 省略时由 step + 键位推导（差值归 -2..+2）。
- 拼写行缺失**必须**抛错并附等音建议文案（理论调上限见 spec/01 §6.4）。

## 5. 度数查询

| 方法 | 行为 |
|---|---|
| hasPianoKeyId(id) | 调内含该键 → boolean |
| getDegreeByPianoKeyId(id) | 调外返回 **null**（不抛错） |
| getDegreeAndAlter(id) | {degree, alter} 或 null |
| getPianoKeyIdByDegree(d) | **缺度抛错** "Degree d not found in scale"（与键向查询的 null 语义相反，消费端必须区分） |
| getAlterByDegree(d) | 缺度返回 0（defaultTo） |
| getRootNote() / getNoteByDegree(d) | Note 实例 |

## 6. 顺阶和弦

| 方法 | 行为 |
|---|---|
| `getScaleDegreeChord3(d)` / `getScaleDegreeChord7(d)` | 以该级音 `rootKey` 为最低音向上单调递增合成 MIDI 列表（`rootKey + 48 + ((pk - rootKey + 12) % 12)`）后调用 `findChord`，返回 `I_ChordFindResult[]`（`isRootPosition === true` 的该级根音读法优先排前，其余等和弦如 C 大调 7 级的 `Dmin6/B` 带 `isRootPosition: false` 保留在后） |
| `chord3OfDegreesList` / `chord7OfDegreesList` | 1–7 级全列表（每级取 `rootPianoKeyId === 该级键位` 的首读法内部标识 `chordName` = `rootPianoKeySymbol + formulaId`；缺度级自动跳过） |

实测：C 大调 `getScaleDegreeChord7(5)` 首读法 `Gdom7`（`isRootPosition: true`）；`getScaleDegreeChord7(7)` 首读法 `Bhalfdim7`（`isRootPosition: true`），次读法 `Dmin6`（`isRootPosition: false`）。

## 7. 跨八度查询

`getNoteByIntervalNum(num)`：按音级数取音（9 = 九音），返回
`{pianoKeyId, octave}` 或 `null`；**缺度返回 `null`**（实测宫调式 `num=4 → null`）。

## 8. ScaleMode 数据（`typescript/ScaleMode/`）

- **必须**维持 **63** 个调式（`static-data/scale-modes.json`，含 `IONIAN` / `AEOLIAN` 别名键）。
- 家族：自然七调式；和声小/大调式各 7（含 `ULTRA_LOCRIAN`、`DORIAN_FLAT5` 等）；
  旋律小调上行 7（含 `ALTERED`、`MIXOLYDIAN_FLAT6`）；旋律大调下行 I 级；
  双重和声 6（含 `LYDIAN_SHARP2_SHARP6`、`ULTRAPHRYGIAN`）；
  `NEAPOLITAN_MAJOR` / `NEAPOLITAN_MINOR` / `HUNGARIAN_MAJOR`；
  中国五声（`GONG/SHANG/JUE/ZHI/YU`）与七声（`YA_YUE_*` / `QING_YUE_*` / `YAN_YUE_*`）；
  对称六声 3（`SYMMETRIC_HEXATONIC`：`WHOLE_TONE`、`PROMETHEUS`、`AUGMENTED`）。
- 元数据带 `tags`（家族 + 编译派生变音/缺度特征）、`forte`（Forte 音级集合编号）、
  `sameShapeAs`（同形别名键指向）。查询：`getScaleModeByTags(tags)`、`getScaleModeMetaById(id)`。
- `dim4`/`dim7`/`aug6` 音程记法（♭4/♭♭7/♯6 系调式）已入表。

## 9. 工厂（typescript/factory/getScale.ts）

```
getScale(step: string, alter: number, mode: string): Scale
```

- 音名快捷创建（getNote 换算键位后 new Scale）；step 同样 trim/大小写宽容。
- 实测：`getScale("C", 0, "NATURAL_MAJOR")` → pianoKeyIds `[0,2,4,5,7,9,11]`。
- 未知调式抛 FactoryError `"Scale not found: rootPianoKeyId={n}, scaleModeId={id}"`（附键位与原 id）。
  step/alter 校验复用 getNote（spec/02 §4）。

## 10. 铁律（必须）

1. **度数↔音 1:1**（spec/01 §6.2）：普通 scale 一个度数只有一个音；同度双音不属于
   scale 体系，编译器防线断言**必须**拒绝数组槽。
   **鸽笼论证(7，进制表述）**：音程度数是七进制（radix，spec/03 §2.2
   进制语义）——度数 8 进位为 [1,1]，即回到根音字母（8 ≡ 1 mod 7）。scale 从
   根音起二度叠置，每格度数 +1；根音占度数 1 后余量恰为度数 2–7 共 6 槽。
   第 8 音只有两条出路：与已有音同键（键集去重出局）、或同度异键（如 ♭5 与 ♮5
   并存，破坏 1:1）。故**度数↔音 1:1 ⟺ 音阶 ≤ 7 音**——octatonic（八音）
   结构性出局、永久属 special-sets；whole tone（6 音）/ Prometheus（7 音）/
   augmented（♯2 拼法 7 音）槽位足够，可入。
2. 五声缺度以 null 表达；查询缺度的两个方向语义不同（键向 null / 度向抛错），**禁止**统一。
3. 拼写永远只读烘焙行；理论调（≥3 重升降）**必须**显式抛错附等音建议。
