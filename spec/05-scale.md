# 05 · Scale / ScaleMode / ScaleProfile 规范

## 1. 双层模型（v6.0 定稿，用户裁决 2026-12-30）

```
输入调式标识（45 唯一 T_ScaleModeId 或 63 T_ScaleProfileId / 便利别名）
      │  resolveScaleModeId(input) → canonicalModeId（45 唯一客观音程结构之一）
      ├─ 计算与拼写层：rootPianoKeyId（0–11）+ canonicalModeId
      │      → scale-instances.json（45 × 12 = 540 实例，零同形重复，不含嵌套 scaleMode 冗余拷贝）
      │      → pianoKeyIds / 双向度数映射 / 五线谱拼写行
      └─ 文化与音级角色层：SCALE_MODE_PROFILES[canonicalModeId]（1:N，全库共 63 张 I_ScaleProfile）
             → 体系分类（功能调性 / 中古调式 / 中国五声·雅·清·燕七声）+ 6 类客观音级 role + 半音倾向 tendencyTo
```

度数（degree）从 1 到 7；**五声与六声调式缺度**（如宫调式无 4、7 度，全音阶无 7 度）以 `null` 表达，不崩溃。

## 2. 构造（`typescript/Scale/cls/ScaleClass.ts`）

```ts
new Scale(rootPianoKeyId: number, modeOrProfileId: T_ScaleModeInput)
```

- `rootPianoKeyId` 越界**必须**抛 `RangeError("rootPianoKeyId must be between 0 and 11")`。
- `modeOrProfileId` 支持传入 **45 个唯一结构 ID（`T_ScaleModeId`）**、**63 个档案 ID（`T_ScaleProfileId`）**（如 `"IONIAN"`、`"AEOLIAN"`、`"YA_YUE_YU"`、`"MIXOLYDIAN_FLAT6"`）或古典上下行便利别名（`"MELODIC_MINOR" → "MELODIC_MINOR_ASCENDING"`、`"MELODIC_MINOR_DESCENDING" → "NATURAL_MINOR"`、`"MELODIC_MAJOR_ASCENDING" → "NATURAL_MAJOR"`）：
  - 内部通过 `resolveScaleModeId` O(1) 归一到 45 个唯一 `scaleModeId` 查烘焙表（540 条全量 + 24 条高频切片 `scale-instances-major-minor.json`）；
  - `scale.scaleModeId` **恒为** 45 个唯一客观结构 ID 之一（故 `new Scale(0, "IONIAN").scaleModeId === new Scale(0, "NATURAL_MAJOR").scaleModeId === "NATURAL_MAJOR"`）；
  - `scale.profileId` 记录当前激活的档案 ID（传 `"IONIAN"` 则为 `"IONIAN"`，传 `"NATURAL_MAJOR"` 则为 `"NATURAL_MAJOR"`；传便利别名如 `"MELODIC_MINOR_DESCENDING"` 则归为目标默认档案 `"NATURAL_MINOR"`）；
  - 未知调式 ID 抛 `ScaleError` / `FactoryError` `"Scale not found: rootPianoKeyId=…, scaleModeId=…"`。

## 3. 属性

| 属性 | 行为 |
|---|---|
| `scaleModeId` | 45 个唯一客观音程结构 ID 之一（`T_ScaleModeId`） |
| `profileId` | 当前激活档案 ID（`T_ScaleProfileId`，63 个之一） |
| `profile` / `profiles` | 当前激活的 `I_ScaleProfile` 档案卡 / 该 `scaleModeId` 名下全部 `1:N` 档案卡只读数组 |
| `pianoKeyIds` | 度数序键集（七声 7 个；六声 6 个；五声 5 个） |
| `pianoKeyIdsSorted` | 音高升序 |
| `degreeToPianoKeyId` | 度数→键位；**缺度为 null** |
| `pianoKeyIdToDegree` | 键位→度数；非调内为 null |
| `degreeAlterationsMap` | 度数→相对自然大调同度半音差 |
| `modeName` / `type` | 当前激活 `profile.cnName` / 主和弦性质类型（来自 ScaleMode 元数据） |
| `naturalNotesNum` / `alteredNotesNum` | alter=0 / ≠0 的音数 |
| `sharpOrFlatNotesNum` / `doubleSharpOrFlatNotesNum` | 绝对值 1 / 2 的音数 |
| `isTonicReplaced` | 全部音都是变化音时 true |
| `simpleDescription` | 首拼写音名逗号连接 |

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

## 8. ScaleMode（45 唯一结构）与 ScaleProfile（63 档案映射表）规范（`typescript/ScaleMode/`）

### 8.1 底层 45 唯一音程结构（`static-data/scale-modes.json`）

- **唯一性铁律（必须）**：`ts-dev/raw-static/scale-modes.json5` 严守 **1 种 `intervalList` = 1 个 `scaleModeId`**，全库共 **45** 个唯一结构 ID（编译期强断言 45/45 `intervalList` 零重复碰撞）：
  - 自然七调式 **7**：`NATURAL_MAJOR`, `DORIAN`, `PHRYGIAN`, `LYDIAN`, `MIXOLYDIAN`, `NATURAL_MINOR`, `LOCRIAN`；
  - 和声大调族 **7**、和声小调族 **7**；
  - 旋律小调上行族 **6**（`MELODIC_MINOR_ASCENDING`, `DORIAN_FLAT2`, `LYDIAN_AUGMENTED`, `LYDIAN_DOMINANT`, `LOCRIAN_SHARP2`, `ALTERED`；原 V 级 `MIXOLYDIAN_FLAT6` 与 `MELODIC_MAJOR_DESCENDING` 同为 `1 2 3 4 5 ♭6 ♭7`，统一归入唯一结构 `MELODIC_MAJOR_DESCENDING` 的档案表）；
  - 旋律大调下行 **1**（`MELODIC_MAJOR_DESCENDING`）；
  - 双重和声族 **6**、其他西乐常用 **3**（`NEAPOLITAN_MAJOR`, `NEAPOLITAN_MINOR`, `HUNGARIAN_MAJOR`）、对称六声 **3**（`WHOLE_TONE`, `PROMETHEUS`, `AUGMENTED`）；
  - 中国传统五声 **5**（`GONG`, `SHANG`, `JUE`, `ZHI`, `YU`）。
  - *（合计：`7 + 7 + 7 + 6 + 1 + 6 + 3 + 3 + 5 = 45` 个 100% 互异的客观音阶结构！）*
- 元数据携带 `tags`、`forte`、`profileIds: T_ScaleProfileId[]`（指向名下全部档案 ID，首个为默认主档案）。

### 8.2 上层 63 张 1:N 调式档案表（`static-data/scale-profiles.json`，用户裁决 2026-12-30）

原先存在同形碰撞的 8 组共 18 个跨体系/同音集调式（`IONIAN`, `AEOLIAN`, 雅乐七声 `YA_YUE_GONG..YU` 5 调、清乐七声 `QING_YUE_GONG..YU` 5 调、燕乐七声 `YAN_YUE_GONG..YU` 5 调、`MIXOLYDIAN_FLAT6`）不再重复生成底层实例，而是连同 45 个主档案一起构成 **63 张结构化 `I_ScaleProfile` 档案卡**，分挂于 45 个 `canonicalModeId` 之下：

```ts
export type T_ScaleDegreeNum = 1 | 2 | 3 | 4 | 5 | 6 | 7

/**
 * 六种纯客观定性音级角色（严禁手填魔法小数；经过音统一命名为 "passing"）：
 * - "tonic": 第 1 级主音
 * - "characteristic": 调式特征强调音（西乐相对同主音自然大/小调的集合差集特征音，如 Dorian ♮6、Lydian ♯4、Phrygian ♭2；以及 Ionian 纯 4 度、Aeolian ♭6 度）
 * - "leading": 距主音仅差 1 半音（11 半音处）的上行功能导音 ♮7（自然大调、和声大小调、旋律小调上行）
 * - "pillar": 稳定骨干音（西乐主三和弦 3、5 度且未命中 characteristic 时；中国五声/七声中除主音外的其余 4 个宫商角徵羽正音）
 * - "normal": 其余常规调内音
 * - "passing": 受限经过/点缀音（中国雅/清/燕七声减去五正音母体剩下的 2 个二变偏音：清角/变徵/变宫/闰，弱拍经过、不宜多用）
 */
export type T_ScaleDegreeRole =
  | "tonic"
  | "characteristic"
  | "leading"
  | "pillar"
  | "normal"
  | "passing"

export type T_ScaleSystem =
  | "western_tonal"
  | "western_modal"
  | "western_symmetric"
  | "chinese_pentatonic"
  | "chinese_yayue"
  | "chinese_qingyue"
  | "chinese_yanyue"
  | "world_other"

export interface I_ScaleDegreeProfile {
  role: T_ScaleDegreeRole
  /** 可选民族/理论专属阶名（如 "宫" | "商" | "角" | "徵" | "羽" | "清角" | "变徵" | "变宫" | "闰"） */
  label?: string
  /** 可选首要半音吸附解决目标级数（1–7：当不稳定音/偏音距相邻稳定骨干音严格差 1 半音时标注，如变徵→徵、变宫→宫、清角→角、闰→羽、导音 7→1、大调 4→3、♭6→5、♭2→1） */
  tendencyTo?: T_ScaleDegreeNum
}

export interface I_ScaleProfile {
  profileId: T_ScaleProfileId
  canonicalModeId: T_ScaleModeId
  cnName: string
  system: T_ScaleSystem
  description?: string
  /** 古典上下行异形调式指向（如旋律小调古典下行 → "NATURAL_MINOR"；旋律大调上行 → "NATURAL_MAJOR"） */
  ascendingModeId?: T_ScaleModeId
  descendingModeId?: T_ScaleModeId
  /** 调内实际存在的各度数（五声/六声缺度不含在内）角色与半音倾向映射 */
  degrees: Partial<Record<T_ScaleDegreeNum, I_ScaleDegreeProfile>>
}
```

- **核心同构区分示例（编译期强校验）**：
  1. **`"NATURAL_MAJOR"` 结构下的 `NATURAL_MAJOR` vs `IONIAN` vs 中国七声**：
     - `NATURAL_MAJOR`（`western_tonal` 功能大小调）：`7: { role: "leading", tendencyTo: 1 }`，`4: { role: "normal", tendencyTo: 3 }`，`3/5: { role: "pillar" }`；
     - `IONIAN`（`western_modal` 调式体系）：`7: { role: "pillar" }`（`Imaj7` 静态色彩音），`4: { role: "characteristic", tendencyTo: 3 }`；
     - `QING_YUE_GONG`（`chinese_qingyue` 清乐宫）：`1(宫): tonic`，`2(商)/3(角)/5(徵)/6(羽): pillar`，`4(清角): { role: "passing", tendencyTo: 3 }`，`7(变宫): { role: "passing", tendencyTo: 1 }`；
     - `YA_YUE_ZHI`（`chinese_yayue` 雅乐徵）：`3(变宫): { role: "passing", tendencyTo: 4 }`，`7(变徵): { role: "passing", tendencyTo: 1 }`。
  2. **`"DORIAN"` 结构下的西乐强调 vs 东方经过对立**：
     - `DORIAN`（`western_modal`）：第 `6` 级为 `{ role: "characteristic" }`（标志性强调音）；
     - `YA_YUE_YU`（`chinese_yayue` 雅乐羽）：第 `6` 级（变徵 → `tendencyTo: 7`）与第 `2` 级（变宫 → `tendencyTo: 3`）均为 `{ role: "passing" }`；
     - `QING_YUE_SHANG`（`chinese_qingyue` 清乐商）：第 `3` 级（清角 → `tendencyTo: 2`）与第 `6` 级（变宫 → `tendencyTo: 7`）均为 `{ role: "passing" }`；
     - `YAN_YUE_ZHI`（`chinese_yanyue` 燕乐徵）：第 `3` 级（闰 → `tendencyTo: 2`）与第 `7` 级（清角 → `tendencyTo: 6`）均为 `{ role: "passing" }`。
- **公开查询辅助（`typescript/ScaleMode/`）**：
  - `resolveScaleModeId(input: string): T_ScaleModeId`
  - `getScaleProfiles(modeOrProfileId: string): readonly I_ScaleProfile[]`
  - `getScaleProfileById(profileId: string): I_ScaleProfile`
  - `getScaleModeByTags(tags)`、`getScaleModeMetaById(modeOrProfileId)`

## 9. 工厂（`typescript/factory/getScale.ts`）

```ts
getScale(step: string, alter: number, modeOrProfileId: T_ScaleModeInput): Scale
```

- 音名快捷创建（`getNote` 换算键位后 `new Scale`）；`modeOrProfileId` 同样兼容 45 结构 ID、63 档案 ID 与上下行便利别名。
- 实测：`getScale("C", 0, "NATURAL_MAJOR")` 与 `getScale("C", 0, "IONIAN")` 均产出 `pianoKeyIds: [0,2,4,5,7,9,11]`、`scaleModeId: "NATURAL_MAJOR"`，且分别激活各自 `profileId`。
- 未知调式抛 `FactoryError` `"Scale not found: rootPianoKeyId={n}, scaleModeId={id}"`。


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
