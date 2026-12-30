# 05 · ScaleMode / Scale / ScaleSpelling 三层规范

## 1. 三层递进架构（v6.0 定稿，用户裁决 2026-12-30）

```
┌──────────────────────────────────────────────────────────────────────────────┐
│ 第一层：ScaleMode（45 个唯一客观音程↔半音模板，无根音、无音名，~25KB）        │
│   - degreeIntervals: 1–7 度音程槽（[p1, maj2, maj3, p4, p5, maj6, maj7]）    │
│   - degreeSemitones: 1–7 度半音偏移槽（[0, 2, 4, 5, 7, 9, 11]，缺度为 null） │
│   - baseKeyMask: 以 0 为根的 12-bit 位掩码（u16）                            │
│   - 旁路 1:N 关联：SCALE_MODE_PROFILES[scaleModeId]（共 63 张文化/角色档案） │
└──────────────────────────────────────┬───────────────────────────────────────┘
                                       │ + rootPianoKeyId (0–11)
                                       ▼   (root + semi) % 12 —— 100% 永不失败！
┌──────────────────────────────────────────────────────────────────────────────┐
│ 第二层：Scale（客观琴键音阶实例，纯 pianoKeyId 域，零实例表加载）            │
│   - pianoKeyIds / pianoKeyIdsSorted / keyMask                                │
│   - degreeToPianoKeyId (1..7) / pianoKeyIdToDegree (0..11)                   │
│   - 顺阶和弦 getScaleDegreeChord3(d) / getScaleDegreeChord7(d)               │
│   ★ 纯琴键层：不含任何五线谱升降号统计，彻底废除 3.8MB scale-instances 巨表！│
└──────────────────────────────────────┬───────────────────────────────────────┘
                                       │ .getSpellings() / .getPreferredSpelling()
                                       │ .getSpelling(step, alter?)
                                       ▼   七进制字母推进 + 目标键位差值推导
┌──────────────────────────────────────────────────────────────────────────────┐
│ 第三层：ScaleSpelling（具体某套五线谱音名拼写与变音统计，超界则不存在！）    │
│   - rootStep / rootAlter / degreeNotes (1..7 具体音名)                       │
│   - naturalNotesNum / alteredNotesNum / singleAlteredNum / doubleAlteredNum  │
│   - alterSum（有符号变音总半音和）/ absAlterSum（谱面绝对复杂度）            │
│   - keySignature / accidentals / isTheoretical / enharmonicRoot              │
│   ★ 若任一度出现 |alter| ≥ 3（三重升降超界），该拼写在第三层判定不存在！     │
└──────────────────────────────────────────────────────────────────────────────┘
```

度数（degree）从 1 到 7；**五声与六声调式缺度**（如宫调式无 4、7 度，全音阶无 7 度）统一以 `null` 表达，不崩溃。

## 2. 第二层构造（`typescript/Scale/cls/ScaleClass.ts`）

```ts
new Scale(rootPianoKeyId: number, modeOrProfileId: T_ScaleModeInput)
```

- `rootPianoKeyId` 越界（非 `0..11` 整数）**必须**抛 `RangeError("rootPianoKeyId must be between 0 and 11")`。
- `modeOrProfileId` 支持传入 **45 个唯一结构 ID（`T_ScaleModeId`）**、**63 个档案 ID（`T_ScaleProfileId`）**（如 `"IONIAN"`、`"AEOLIAN"`、`"YA_YUE_YU"`、`"MIXOLYDIAN_FLAT6"`）或古典上下行便利别名（`"MELODIC_MINOR" → "MELODIC_MINOR_ASCENDING"`、`"MELODIC_MINOR_DESCENDING" → "NATURAL_MINOR"`、`"MELODIC_MAJOR_ASCENDING" → "NATURAL_MAJOR"`）：
  - 通过 `resolveScaleModeId` O(1) 归一到 45 个唯一 `scaleModeId`，读取第一层 `I_ScaleModeMeta`，直接以 `(rootPianoKeyId + semi) % 12` 实时合成第二层全部琴键与度数映射（7 次整数加法，无需任何预烘焙实例 JSON 表）；
  - `scale.scaleModeId` **恒为** 45 个唯一客观结构 ID 之一（故 `new Scale(0, "IONIAN").scaleModeId === new Scale(0, "NATURAL_MAJOR").scaleModeId === "NATURAL_MAJOR"`）；
  - `scale.profileId` 记录当前激活的档案 ID（63 个之一）；
  - 未知调式 ID 抛 `ScaleError` `"ScaleMode not found: …"`。

## 3. 第二层属性（严格限定客观琴键与度数域）

| 属性 | 类型 | 行为 |
|---|---|---|
| `rootPianoKeyId` | `number` | 根音琴键 `0–11` |
| `scaleModeId` | `T_ScaleModeId` | 45 个唯一客观音程结构 ID 之一 |
| `profileId` | `T_ScaleProfileId` | 当前激活档案 ID（63 个之一） |
| `mode` | `I_ScaleModeMeta` | 第一层调式半音模板元数据 |
| `profile` / `profiles` | `I_ScaleProfile` / `readonly I_ScaleProfile[]` | 当前激活档案卡 / 该结构名下全部 `1:N` 档案卡 |
| `modeName` / `tonicQuality` | `string` / `T_ScaleTonicQuality` | 当前激活 `profile.cnName` / 一级主和弦性质（`major` \| `minor` \| `halfdim7` \| `dim7`） |
| `pianoKeyIds` | `readonly number[]` | 度数序紧凑键集（七声 7 个；六声 6 个；五声 5 个） |
| `pianoKeyIdsSorted` | `readonly number[]` | 音高类数值升序键集 |
| `keyMask` | `number` | 12-bit 键位掩码 `rotate(mode.baseKeyMask, rootPianoKeyId)` |
| `degreeToPianoKeyId` | `Record<T_ScaleDegreeNum, number \| null>` | 1–7 度 → 琴键 `0–11`；**缺度为 `null`** |
| `pianoKeyIdToDegree` | `Record<number, T_ScaleDegreeNum \| null>` | 琴键 `0–11` → 1–7 度；**非调内键为 `null`** |
| `degreeAlterations` | `readonly (number \| null)[]` | 1–7 度相对自然大调同度的音程半音差（来自第一层 `mode.degreeAlterations`） |

> **职责边界禁令**：旧版混在第二层 `Scale` 上的五线谱变音计数（`naturalNotesNum` / `alteredNotesNum` / `sharpOrFlatNotesNum` / `doubleSharpOrFlatNotesNum` / `isTonicReplaced`）及零散拼写方法（`getAlterSum` / `getAlterTimesSum` / `getEqualRootNote` / `simpleDescription`）**一律移出第二层**，归位至 §4 第三层 `I_ScaleSpelling`。

## 4. 第三层：五线谱音名拼写与变音统计（`ScaleSpelling`，用户裁决 2026-12-30）

### 4.1 确定性推导算法（零大表烘焙，与旧表 8,811/8,811 零误差等价）

给定第二层 `Scale` 与候选根音拼写 `(rootStep, rootAlter)`（满足 `((SEMI[rootStep] + rootAlter) % 12 + 12) % 12 === rootPianoKeyId` 且 `|rootAlter| <= 2`）：

1. 对每个 `d = 1..7`：
   - 若 `degreeToPianoKeyId[d] === null`（缺度），则 `degreeNotes[d] = null`；
   - 否则由 §10 七进制一音一字母铁律，第 `d` 度音名字母**唯一确定**为 `step = STEPS[(rootStepIndex + d - 1) % 7]`；
   - 由第二层目标键位 `keyId = degreeToPianoKeyId[d]`（或等价由 `rootAlter + degreeSemitones[d] - naturalDist`）求得有符号变音值 `alter = signedMod12(keyId - SEMI[step])`（归于 `[-5, +6]`）；
   - **超界淘汰判据**：一旦任一非空度出现 **`Math.abs(alter) >= 3`**（三重升/三重降，超出五线谱极限），该根音拼写方案在第三层**判定不存在**！
2. 对合法存在的拼写方案，一次性算出完整第三层记谱统计与最佳吻合调号（在 `-7..+7` 实用调号中按字母吻合度最大匹配 `keySignature` 与偏离临时记号 `accidentals`）。

### 4.2 数据结构（`I_ScaleSpelling`，与 `findByScaleHash` 统一）

```ts
export interface I_ScaleDegreeNote {
  degree: T_ScaleDegreeNum
  step: T_NoteStep
  alter: T_AlterValue
  pianoKeyId: number
}

export interface I_ScaleSpelling {
  rootStep: T_NoteStep
  rootAlter: T_AlterValue
  /** 1–7 度具体五线谱音名（缺度为 null） */
  degreeNotes: Record<T_ScaleDegreeNum, I_ScaleDegreeNote | null>
  /** 非空度按度数升序的音名列表 */
  notes: readonly I_ScaleDegreeNote[]
  /** 自然音个数（alter === 0） */
  naturalNotesNum: number
  /** 变化音个数（alter !== 0） */
  alteredNotesNum: number
  /** 单升/单降音个数（|alter| === 1） */
  singleAlteredNum: number
  /** 重升/重降音个数（|alter| === 2） */
  doubleAlteredNum: number
  /** 全调变音半音有符号代数和（∑ alter；如键 1 自然大调：C♯ 拼写为 +7，D♭ 拼写为 -5；G♯ 大调为 +8） */
  alterSum: number
  /** 全调变音方向计数（升号音记 +1、降号音记 -1 累加，不计重数） */
  alterDirectionSum: number
  /** 全调变音半音绝对值总和（∑ |alter|，衡量真实谱面负担：D♭ 大调 = 5 < C♯ 大调 = 7） */
  absAlterSum: number
  /** 最佳吻合实用调号（-7..+7）及相对该调号的偏离音列表 */
  keySignature: number
  accidentals: ReadonlyArray<readonly [T_NoteStep, T_AlterValue]>
  /** 理论调标记：含重升降（doubleAlteredNum > 0）或全部音均带变音（naturalNotesNum === 0）时为 true */
  isTheoretical: boolean
  /** 等音替换根音建议：当 isTheoretical 为 true 且同键存在更简合法拼写时指向该首选等音根音，否则为 null */
  enharmonicRoot: readonly [T_NoteStep, T_AlterValue] | null
}
```

### 4.3 `Scale` 下探第三层的公开方法

| 方法 | 行为 |
|---|---|
| `getSpellings(): readonly I_ScaleSpelling[]` | 枚举当前 `rootPianoKeyId` 下全部 **21 个 `\|rootAlter\| <= 1` 候选根音拼写**（保留 `C♭` 大调 `-7♭` 等调号拼写），剔除 `\|alter\| >= 3` 的不存在方案，按**谱面最简确定性顺序**排列（**⓪ `isNormal` 标准根音优先**：`!(whiteKey && rootAlter !== 0)` 排在白键异名根音 `B♯/C♭/E♯/F♭` 之前，杜绝异名根音篡夺白键 `getPreferredSpelling()`；① `doubleAlteredNum` 更少优先；② `absAlterSum` 更小优先；③ `alteredNotesNum` 更少优先；④ 平手时降号系 `alterSum < 0` 排前）并缓存 |
| `getPreferredSpelling(prefer?: "flat" \| "sharp"): I_ScaleSpelling` | 返回最实用的首选拼写（默认取 `getSpellings()[0]`；当同键两套同级 `isNormal` 拼写 `doubleAlteredNum` 与 `absAlterSum` 完全打平，如 `F♯ 大调 [6♯]` vs `G♭ 大调 [6♭]` 时，按 `prefer` 决胜，默认 `"flat"`） |
| `getSpelling(step: T_NoteStep, alter?: T_AlterValue): I_ScaleSpelling` | 指定根音音名获取第三层拼写（接受全部 **35 个 `\|rootAlter\| <= 2` 根音**，`alter` 省略时由 `step` 与 `rootPianoKeyId` 推导至 `-2..+2`；若与 `rootPianoKeyId` 键位不符或触发 `\|alter\| >= 3` 在第三层不存在，**必须**显式抛 `ScaleError` 并附带 `getPreferredSpelling()` 的同键合法等音建议，如 `A♯ WHOLE_TONE` 抛错建议改用 `B♭`、`G𝄪 LYDIAN` 抛错建议改用 `A`） |

## 5. 第二层度数查询

| 方法 | 行为 |
|---|---|
| `hasPianoKeyId(id)` | 调内含该键 → `boolean` |
| `getDegreeByPianoKeyId(id)` | 调外返回 **`null`**（不抛错） |
| `getDegreeAndAlter(id)` | `{ degree, alter }`（相对自然大调同度半音差）或 `null` |
| `getPianoKeyIdByDegree(d)` | **缺度抛 `ScaleError`** `"Degree d not found in scale"`（与键向查询的 `null` 语义相反，消费端必须区分） |
| `getAlterByDegree(d)` | 相对自然大调同度半音差，缺度返回 `0` |

## 6. 顺阶和弦

| 方法 | 行为 |
|---|---|
| `getScaleDegreeChord3(d)` / `getScaleDegreeChord7(d)` | 以该级音 `rootKey` 为最低音向上单调递增合成 MIDI 列表（`rootKey + 48 + ((pk - rootKey + 12) % 12)`）后调用 `findChord`，返回 `I_ChordFindResult[]`（`isRootPosition === true` 的该级根音读法优先排前，其余等和弦如 C 大调 7 级的 `Dmin6/B` 带 `isRootPosition: false` 保留在后） |
| `chord3OfDegreesList` / `chord7OfDegreesList` | 1–7 级全列表（每级取 `rootPianoKeyId === 该级键位` 的首读法内部标识 `chordName` = `rootPianoKeySymbol + formulaId`；缺度级自动跳过） |

实测：C 大调 `getScaleDegreeChord7(5)` 首读法 `Gdom7`（`isRootPosition: true`）；`getScaleDegreeChord7(7)` 首读法 `Bhalfdim7`（`isRootPosition: true`），次读法 `Dmin6`（`isRootPosition: false`）。

## 7. 跨八度键位查询

`getNoteByIntervalNum(num)`：按度数（支持跨八度复音程，如 `9 = 九度`）在第二层取音，返回
`{ pianoKeyId, octave }` 或 `null`；**缺度返回 `null`**（如宫调式 `num=4 → null`、`num=11 → null`）。

## 8. 第一层：ScaleMode（45 唯一半音模板）与 ScaleProfile（63 档案映射表）（`typescript/ScaleMode/`）

### 8.1 底层 45 唯一音程↔半音结构（`static-data/scale-modes.json`）

- **唯一性铁律（必须）**：`ts-dev/raw-static/scale-modes.json5` 严守 **1 种 `intervalList` = 1 个 `scaleModeId`**，全库共 **45** 个唯一结构 ID（编译期强断言 45/45 `intervalList` 零重复碰撞）：
  - 自然七调式 **7**：`NATURAL_MAJOR`, `DORIAN`, `PHRYGIAN`, `LYDIAN`, `MIXOLYDIAN`, `NATURAL_MINOR`, `LOCRIAN`；
  - 和声大调族 **7**、和声小调族 **7**；
  - 旋律小调上行族 **6**（`MELODIC_MINOR_ASCENDING`, `DORIAN_FLAT2`, `LYDIAN_AUGMENTED`, `LYDIAN_DOMINANT`, `LOCRIAN_SHARP2`, `ALTERED`；原 V 级 `MIXOLYDIAN_FLAT6` 与 `MELODIC_MAJOR_DESCENDING` 同为 `1 2 3 4 5 ♭6 ♭7`，统一归入唯一结构 `MELODIC_MAJOR_DESCENDING` 的档案表）；
  - 旋律大调下行 **1**（`MELODIC_MAJOR_DESCENDING`）；
  - 双重和声族 **6**、其他西乐常用 **3**（`NEAPOLITAN_MAJOR`, `NEAPOLITAN_MINOR`, `HUNGARIAN_MAJOR`）、对称六声 **3**（`WHOLE_TONE`, `PROMETHEUS`, `AUGMENTED`）；
  - 中国传统五声 **5**（`GONG`, `SHANG`, `JUE`, `ZHI`, `YU`）。
- **精简无冗余编译结构（`I_ScaleModeMeta`，1–7 度 7 槽统一对齐，移除旧 `List`+`Map` 双份冗余）**：
  ```ts
  export type T_ScaleTonicQuality = "major" | "minor" | "halfdim7" | "dim7"

  export interface I_ScaleModeMeta {
    scaleModeId: T_ScaleModeId
    name: string
    tonicQuality: T_ScaleTonicQuality
    /** 1–7 度音程槽（长度恒为 7，索引 0 恒为 ["p", 1]，缺度为 null） */
    degreeIntervals: readonly (readonly [T_IntervalType, number] | null)[]
    /** 1–7 度距主音半音数（长度恒为 7，索引 0 恒为 0，缺度为 null；如大调 [0,2,4,5,7,9,11]） */
    degreeSemitones: readonly (number | null)[]
    /** 紧凑非空半音偏移序列（如宫调式 [0, 2, 4, 7, 9]） */
    semitones: readonly number[]
    /** 音阶包含音数（5 / 6 / 7） */
    notesNum: number
    /** 以 0 为根的 12-bit 位掩码（u16） */
    baseKeyMask: number
    /** 1–7 度相对自然大调同度的半音差（长度恒为 7，索引 0 恒为 0，缺度为 null） */
    degreeAlterations: readonly (number | null)[]
    forte: string
    tags: readonly string[]
    /** 关联名下全部 1:N 文化与音级角色档案 ID 列表（首个为主档案） */
    profileIds: readonly T_ScaleProfileId[]
  }
  ```

### 8.2 上层 63 张 1:N 调式档案表（`static-data/scale-profiles.json`，用户裁决 2026-12-30）

原先存在同形碰撞的 8 组共 18 个跨体系/同音集调式（`IONIAN`, `AEOLIAN`, 雅乐七声 `YA_YUE_GONG..YU` 5 调、清乐七声 `QING_YUE_GONG..YU` 5 调、燕乐七声 `YAN_YUE_GONG..YU` 5 调、`MIXOLYDIAN_FLAT6`）连同 45 个主档案一起构成 **63 张结构化 `I_ScaleProfile` 档案卡**，分挂于 45 个 `canonicalModeId` 之下：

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
- 未知调式抛 `FactoryError`。

## 10. 铁律（必须）

1. **度数↔音 1:1**（spec/01 §6.2）：普通 scale 一个度数只有一个音；同度双音不属于
   scale 体系，编译器防线断言**必须**拒绝数组槽。
   **鸽笼论证（进制表述）**：音程度数是七进制（radix，spec/03 §2.2
   进制语义）——度数 8 进位为 `[1,1]`，即回到根音字母（`8 ≡ 1 mod 7`）。scale 从
   根音起二度叠置，每格度数 +1；根音占度数 1 后余量恰为度数 2–7 共 6 槽。
   第 8 音只有两条出路：与已有音同键（键集去重出局）、或同度异键（如 ♭5 与 ♮5
   并存，破坏 1:1）。故**度数↔音 1:1 ⟺ 音阶 ≤ 7 音**——octatonic（八音）
   结构性出局、永久属 special-sets；whole tone（6 音）/ Prometheus（6 音）/
   augmented（♯2 拼法 6 音）槽位足够，可入。
2. 五声/六声缺度以 `null` 表达；查询缺度的两个方向语义不同（键向 `null` / 度向抛错），**禁止**统一。
3. **三层边界不可逆**：第二层 `Scale` 只做 `pianoKeyId` 模 12 运算，**永不**承载五线谱升降号计数；第三层 `ScaleSpelling` 按七进制字母推进实时确定性推导（废除旧 `scale-instances` 烘焙大表），任一度需 `|alter| >= 3` 时**必须**在第三层判定不存在（`getSpellings()` 剔除，`getSpelling(step, alter?)` 显式抛 `ScaleError` 并附等音建议）。
