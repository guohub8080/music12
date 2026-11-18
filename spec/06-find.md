# 06 · 反向查找族规范（Find 模块）

> v4.0 核心架构：**预烘焙哈希直查，运行时零计算**。全部匹配裁决在生成期由
> policy → rules → verdicts 三层保留管线固化进表（spec/08 §4）；运行时只做 O(1) 查表
> 与选项过滤。

## 1. findChord（typescript/Find/findChord/index.ts）

### 1.1 签名

```ts
findChord(midiPitchList: number[], config?: {
  isStrict?: boolean          // true = 只返回完全匹配（isExact）
  rootNoteLocation?: number   // 根音 pianoKeyId（0–11），过滤读法并确定原位
  fallback?: "pcset"          // 无匹配时降级返回集合论身份
}): I_FindResult[]
```

### 1.2 四步管线（必须按序执行）

1. **MIDI → pianoKeyId**（midiListToPianoKeys）：
   - 非数组抛 "Input must be an array."
   - 少于 3 个音抛 "Input must contain at least 3 notes."
   - 去重后少于 3 个独立音抛 "Input must contain at least 3 unique notes."
   - 产出 sortedPianoKeyIdList（排序去重）与 lowestPianoKeyId = min % 12。
2. **哈希直查**（findByHash）：按音数路由五张表。
3. **选项过滤 + 语义化映射**：rootNoteLocation 过滤 pianoKeyIdRoot；isStrict 过滤
   isExact；每条附加 type: "chord" 与 isRootPosition（不传 root 恒 false，
   传了恒 true——pianoKeyId 是音高类，不猜测转位）。
4. **降级兜底**：结果空 且 fallback === "pcset" 且非 isStrict 时返回
   findPcset 结果（prime form + 命名 + 最近和弦）；默认不开启返回空数组。

### 1.3 实测行为（v4.0.0 基线）

| 输入 | 输出 |
|---|---|
| [60, 64, 67] | Cmaj3（isExact: true, tier 1, cost 0） |
| [60, 64, 67, 69] | Cmaj3add6 与 Amin7 双读法并列（等和弦） |
| [60, 64, 67, 69] + rootNoteLocation: 0 | 只留 Cmaj3add6 |
| [60, 64, 71] | B·Phrygian挂留前三音（set 条目，isExact）+ Cmaj7（transform: {omit: 5}） |
| [60, 63, 64] | C·分叉三和弦（set 条目，isChordFormula: false） |
| [60, 64] | 抛 "Input must contain at least 3 notes." |

### 1.5 设计意图：数组读法 + 转位延迟（用户裁决）

findChord 返回**读法数组**、不带 bass/转位判定，是**故意的两段式设计**：

1. 库只负责身份层——pc 集的表内读法列表（含等和弦并列、special-set）；
2. **转位/bass 是消费端按需计算的 voicing 事实**：拿到数组后，用
   「读法根音 pc === 输入最低音 pc」自行判定（mtkit/KeyStrokeFindChord1Result
   即此用法，v3 时代同款）。库**禁止**代替消费端猜测。

因此 `isRootPosition` 的现有语义（不传 root 恒 false = 信息不足不猜测；
传了恒 true = 已指定）是**设计而非缺陷**；消费端需要 slash 显示时自行组合
（或未来按 spec/10 P4 提供便利工具函数，仍不改身份层）。

## 2. 哈希表规格（findByHash）

### 2.1 表域

五张表按音数 K 路由：chord-hash-3 … chord-hash-7；键集全量
C(12,3)+C(12,4)+C(12,5)+C(12,6)+C(12,7) = 220+495+792+924+792 = **3223** 键集。
每键集 1–4 条零噪音答案。K < 3 或 K > 7 **必须**返回空数组（不抛错）。
单表条目实测：3 音表 220 键集 348 条；7 音表 792 键集 888 条。

### 2.2 键构造（必须与烘焙侧一致）

```ts
hashKey(ids) = unique(ids) → 数值升序 → map(SYMBOLS) → 字母序排序 → join("")
```

例：[0,4,7] → symbols C,E,G → "CEG"；输入顺序无关（内部去重排序）。

### 2.3 条目结构（I_HashEntry）

| 字段 | 语义 |
|---|---|
| pianoKeyIdRoot | 根音键位 0–11 |
| pianoKeySymbolRoot | 根音单字母符号（C/P/D/Q/E/F/X/G/Y/A/Z/B） |
| formulaId | 和弦公式 id 或 set id（spset- 前缀） |
| scoreDisplay | chord 条目为公式记谱字符串；set 条目为 {度数: 变化量或数组} |
| transform | 原子化变换分组对象（见 §2.5）；完全命中为 {} |
| cost | 加权代价（越低越合理） |
| tier | 1 完全命中 … 6 极端（见 §4） |
| isChordFormula | true=chord 公式条目 / false=special-set 条目（显式布尔，两态都有） |
| cnName | 仅 set 条目：中文名 |

### 2.4 结果包装（I_HashResult / I_ChordFindResult）

- chordName：chord 条目 = 符号+公式id（如 "Cmaj3"）；set 条目 = 符号·中文名（如 "C·分叉三和弦"）。
- isExact：cost === 0 且 transform 为空对象。
- **惰性 getter**：chord（Chord 实例或 null；set 条目为 null）与 setEntity
  （set 实体或 null；chord 条目为 null）——首次访问才构造并缓存，
  不用实例的消费端零开销。**必须**保持惰性（findByHash 是纯查表）。
- I_ChordFindResult = I_HashResult & { type: "chord"; isRootPosition: boolean }；
  I_FindResult = I_ChordFindResult | I_PcsetResult（判别联合，type 字段分流）。

### 2.5 transform schema（I_HashTransform）

```ts
type I_HashTransform = Partial<Record<"add" | "omit" | "sharp" | "flat", number | number[]>>
// omit 省略度数 → setOmit(N)；sharp 升半音 → set("#N")；flat 降半音 → set("bN")；add 新增自然度数 → set(N)
// sharp/flat 不区分 alter/add 来源（Chord 应用层等价）
```

- renderTransform(transform)：显示层记号，omit5 / ♭2 / ♯7 / add2 空格连接（数据层不带括号）。
- restoreChord(entry)：条目 → Chord 实例（构造 + 应用变换，与烘焙分解方案 round-trip 等价）；
  set 条目返回 null。
- restoreSet(entry)：条目 → set 实体（I_SetEntity）。

## 3. special-set 条目

- 同度双音键集（如 [60,63,64] 分叉三和弦 ♭3·♮3）**必须**以 set 条目表达
  （isChordFormula: false），是**一等公民读法而非降级**。
- special-sets 数据源共 **114** 形（全带 forte 编号，ts-dev/raw-static/special-sets.json5）。
- set 条目无 Chord 实例身份（restoreChord 返回 null），消费端用 setEntity getter。

## 4. tier 与 cost（生成期固化，运行时只读）

### 4.1 tier 语义（六级）

| tier | 含义 | 判据（生成期） |
|---|---|---|
| 1 | 完全命中 | cost=0 且零变换 |
| 2 | 预期省略 | cost=0 纯 omit5/omit11 |
| 3 | 自然扩展 | cost≤1（add9/11/13 或属七合法变化） |
| 4 | 组合变换 | cost≤2（多重省略+扩展） |
| 5 | 边缘 | cost≤3（涉及 avoid note） |
| 6 | 极端 | cost>3 |

### 4.2 cost 权重（烘焙裁决，改动需走 bake-rules 重烘焙）

- omit：omit5/omit11 → 0；omit9/omit13 → 0.5；omit3/omit7 → Infinity（guide tones
  不可省）；其他 → 1
- alter：|offset| ≥ 2 → Infinity；属七家族 → 1；非属七 → 3
- add：sus 公式 + add3 → Infinity；|offset| ≥ 2 → Infinity；offset=0 → 0.5；
  属七家族 → 1；其他 → 3
- 命名度数不可省（maj13 omit13 名不副实）；根音必须在输入键集内。

## 5. findByScaleHash（typescript/Find/notes/findByScaleHash.ts）

与 chord 侧对偶：键集 → 全部调式读法。键构造同 §2.2；表为 scale-hash.json
（108 键集）。

### 5.1 签名与选项

```ts
findByScaleHash(ids: number[], options?: {
  scaleModeIds?: string[]   // 限定调式范围（含别名键匹配）
  excludeAsRoot?: number    // 排除某音为根音的读法（"自己的根音当 1 度是废话"）
}): I_ScaleHashResult[]
```

### 5.2 条目结构（I_ScaleHashEntry）

rootPianoKeyId / rootPianoKeySymbol / scaleModeId / cnName / type / forte / tags /
aliasModeIds（同 intervalList 别名调式，**不展开为独立读法**，防同形噪音）/
pianoKeyIds（度数序）/ pianoKeyIdToDegree / degreeAlterationsMap /
spellings: I_ScaleSpelling[]。

I_ScaleSpelling：rootStep + rootAlter + notes（度数序原子拼写对）+ keySignature
（有符号调号）+ accidentals（调号外偏离音）+ isTheoretical（理论调标记：任何音需
重升降即 true）+ enharmonicRoot（等音建议或 null）。

### 5.3 结果包装

scaleName = 符号·中文名（如 "P·自然大调"）；惰性 scale getter（首次构造 Scale 并缓存）。

实测：findByScaleHash([0,1,3,5,6,8,10]) 首读法 "P·自然大调"（C♯ 大调键集），
拼写层 C♯(7♯) 与 D♭(5♭) 双变体并列。

### 5.4 输入输出铁律

**输入永远走 pianoKeyId；拼写只是输出层信息**——消费端从 spellings 按上下文自选，
库**禁止**做输入消歧（用户裁决）。

## 6. notes 查询族（typescript/Find/notes/）

| 函数 | 行为 |
|---|---|
| findNotesInScales(notes, scales?) | 音列表在调式中的归属（输入 pianoKeyId） |
| areNotesInScale(notes, scale) | 全部音是否在调内 |
| findNoteDegreeInScale(note, scale) | 单音度数 |
| findNoteDegreeInAllScales(note) | 单音在全部调式中的度数（可排除根音调式） |
| findScaleByDegreePositions(constraints) | 按度数位置约束搜调式（I_DegreePositionConstraint） |

## 7. keyMask 位掩码工具（typescript/common/keyMask/）

12 位键位掩码：keyMaskFromIds / idsFromKeyMask / rotate / isSubsetOf / popcount /
canonicalForm / maskDistance / invertMask / primeFormMask / transposeFamily。
pcset 降级路径与移调家族判断**应**基于该工具，**禁止**重复造轮子。

## 8. 不变量

1. 查询函数除声明的输入校验外**禁止**运行时乐理计算——一切裁决来自烘焙表。
2. 结果顺序 = 烘焙表内顺序（按 cost/tier 优先级预排序），运行时**禁止**重排。
3. 等和弦并列读法（Cmaj3add6/Amin7）、对称家族（dim7 四重名）**必须**全部保留。
4. transform 与 chord 实例**必须** round-trip 一致（restoreChord(entry).pianoKeyIds
   与该条目键集一致——生成期 verify-hash 全量校验）。
