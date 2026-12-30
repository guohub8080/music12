# 10 · 工业对拍缺口登记规范

> 基线：music12 v4.0.0。对拍证据采集与首轮裁决已完成。
> 规范用语（必须/禁止/应/可以）见 spec/README。

## 0. 缘起：非标准和弦「按哪个算」的历史与现行裁决

### 0.1 历史方法（用户记录，已产品化）

最初未想清楚的问题是：**非标准的和弦到底按哪个读法算**。历史做法是
**全量穷举 + 自行倒推**——把 C(12,3)~C(12,7) 共 **3223 个键集**逐一列出，
对每个键集生成全部候选读法，再自己挑答案。该记录完整保留于：

| 记录 | 内容 |
|---|---|
| `ts-dev/decompose/filtered-3.json` … `filtered-7.json` | 穷举原始记录：SYMBOLS 哈希键 → 候选数组，每条含 `formulaId / transform / cost / tier` |
| `ts-dev/decompose/hash3-report.md` … `hash7-report.md` | 分 tier 审核报告（✋ 人工钦定 / ⚙ 类型化规则来源标注；🗑 列出被过滤条目） |
| `ts-dev/raw-static/bake-rules.json5` | 人工裁决层（verdicts），想捞回某条就改它再重新 bake |
| `ts-dev/decompose/theory.md` | cost 函数乐理依据（Mark Levine / Berklee 体系） |

### 0.1b 单向性与「奇怪的」读法（用户澄清7）

穷举是**单向的**：键集 → 挑最便宜候选，**不承诺存在「正确的和弦分类」**。
一部分键集本来就没有干净的公式对应（或用公式计算过于繁琐），穷举会把它们
归到「奇怪的」读法——这不是缺陷而是常态：

- 高 tier（4–6）的重变换读法，就是「没有正确分类，只能硬套」的诚实表达；
- special-sets 通道（114 形）就是「不用和弦公式解释」的一等公民出口——
  分叉三和弦、对称集合、以及 P3 登记的 octatonic 都住在这里；
- 因此「按哪个算」的完整答案是三岔：**干净匹配（tier 1–2）/ 硬套读法
  （tier 3–6，带 transform 说明）/ 非和弦身份（special-set）**。
  键集先问「是不是和弦」，再问「是哪个和弦」。

### 0.2 现行裁决链（「按哪个算」的正式答案）

**必须**按以下链条裁决，任何环节不得跳过：

1. 候选全生成（12 根实例 × 公式库穷举）；
2. 4 条硬性排除规则先行；
3. 加权 `cost` 排序 + tier 1–6 分区；
4. **人工钦定（✋ bake-rules.verdicts）优先于类型化规则（⚙）**——
   非标准读法的人工裁决就是这么落进表里的；
5. 每键集保留 1–4 条零噪音答案（三层保留 policy/rules/verdicts）。

结论性表述：**身份 = pc 集（哈希键，客观唯一）；读法 = cost 最小的幸存候选
（人工钦定可覆盖）；「非标准程度」= tier**。裁决固化于烘焙表，运行时零计算。

## 1. 对拍对象与证据索引

对拍语料来自 WebStorm 逆向项目 `chord_detect_reverse_report`（reMusic，
下称「逆向仓」）。四款商业 App 的和弦词表作为外部裁判：

| App | 词表规模 | 结构 | 证据文件（逆向仓内） |
|---|---|---|---|
| Capo | 170 | 1(N.C.) + 12×14 性质 + 1(X 哨兵) | `capo/evidence/vocab170_confirmed.md` |
| ChordAI | 744 | 12×62 | `chordai/docs/01-chord-recognition.md` §13 |
| SongMaster | 34 性质 | 含 8 种分数和弦 + Roman/Nashville + SimplifyChords 0–3 | `songmater/reports/REPORT.md` §3/§7.3/§7.6 |
| Suggester | 64 槽 + 31 调式 | 含 It/Fr/Ger aug6、fifth/rest/text 等非和弦槽 | `evidence/v2_chordtype_values.json`、`evidence/scaletypes_raw.json` |

ChordAI 投影规律（逆向实证）：11/13 度 → 7 族展示、add → 三和弦展示、
m7b5 → dim、mM7 → m、sus 独立——**展示层投影，不改身份**，与 music12
双层架构（spec/01 §4）同构。

覆盖面对拍：music12 88 公式 ⊇ Capo 14/14（除 fifth）、⊇ SongMaster 34/34
（除 fifth 与 slash）、⊇ ChordAI 56/62、⊇ Suggester ~50/58，广度六者最大。

## 2. 缺口登记（P1–P5）

> 本节是**裁决台账**：登记现状、工业惯例、证据与建议动作。登记 ≠ 实施。

### P1 显示别名（✅ 已实施）

- **落地映射**（源头 `ts-dev/raw-static/chord-formulas.json5` 四处 scoreDisplay）：
  `maj3add6: add6→6`、`min3add6: madd6→m6`、
  `maj3add6add9: add6add9→69`、`min3add6add9: madd6add9→m69`。
  同步产物：五张哈希表（bake `sd` 字段）+ `filtered-{3..7}.json` 穷举记录 +
  `test/vectors/golden-vectors.json`（四 token × 12 根音）。公式 ID、tags、
  cnName、哈希键集全部未动——纯显示层。
- **工业证据**（确名）：ChordAI 62 性质表含 `A6/Am6/A69/Am69`（docs/01 §13 表
  行 175–179）；Capo 词表用 `maj6/min6`（vocab170）；Suggester 槽位
  `sixth/sixth9/minorsixth9`（v2_chordtype_values.json 57/58/43）。
  add 前缀惯例只用于 9/11，「Cadd6」非标准记法。
- **`dom7add6` 维持 `7add6` 不动**：四款 App 词表均无七和弦+六度的对应槽位
  （无工业先例），乐谱界 `C7/6` 与 `C13(no9)` 写法并存，无裁决依据，留待
  后续证据再定。

### P2 公式缺口（8 个 + aug6 家族）✅ 已实施 

- 九个公式全部入册 `ts-dev/raw-static/chord-formulas.json5`（88 → 97）：
  `min7b9` `maj7#9` `6sus2` `6sus4`
  `add2` `madd2` `add#11` `madd#11` `7add13`（无 9 的 13）。
  显示 token 即 id（m7b9 除外）；与 `maj3add9`/`dom7add6` 等同键集读法按
  「身份=pc 集，拼写=输出层」并行保留（C6/Am7 先例）。
- It/Fr/Ger 增六和声（拼写与音集 实测修正，定义详见 **spec/11 §4**）：
  It+6 = A♭–C–F♯（{0,6,8}）、Fr+6 = A♭–C–D–F♯（{0,2,6,8}）、
  Ger+6 = A♭–C–E♭–F♯（**{0,3,6,8} ≡ A♭dom7**，根音语义丢失）。
  **已**走 special-sets 功能读法通道（spset-italian_sixth/french_sixth/german_sixth
  入 `special-sets.json5`，forte 3-8A/4-25/4-27A）。
- **verdict 升格四条**(7，bake-rules.json5）：新公式的 cost-0 精确读法
  撞上 旧裁决的 filterRest，按「完全匹配优先 + 同桶并行」（hijaz 先例）
  升级——(0,2,6) 三保留（tone_tritone+dom7 壳+italian_sixth）、(0,1,6,9) 双保留
  （split_sixth+madd#11）、(0,1,6,10) 双保留（add#11 t1 置顶+maj13sus4）、
  (0,1,4,5,8) 双保留（maj7#9 t1 置顶+aug3(add6 add4)）。bake.ts 新增
  `{type:"set"}` keep 类型（非锚 set 钦定通道）。
- **G7 副产物**：Ger+6 ≡ 属七的键集等价进入哈希表——{2,5,7,11} 桶
  german_sixth@11（B 调性根功能读法）与 dom7@7 并列 t1。
- 证据：Capo/ChordAI/Suggester 三家均有 aug6 或等价槽位。

### P3 调式缺口（4 个，3 可入 + 1 出局）✅ 已实施 

- **已入 scale-modes**（源键 46 → 49，编译导出 63 调式，新组
  SYMMETRIC_HEXATONIC 入 `typescript/Scale/static/scaleModeTypes.ts`）：
  WHOLE_TONE（forte 6-35，intervalList [maj2,maj3,aug4,aug5,aug6,null]）、
  PROMETHEUS（6-34，[maj2,maj3,aug4,null,maj6,min7]）、
  AUGMENTED（6-20，[aug2,maj3,null,p5,min6,maj7]）——均 ≤7 音，
  鸽笼论证（spec/05 §10）放行；pcset 实测
  {0,2,4,6,8,10}/{0,2,4,6,9,10}/{0,3,4,7,8,11}。
- octatonic（八音）：结构性出局，**永久**属 special-sets（度数↔音 1:1 铁律）。
- 已覆盖勿重复立项：persian≡ORIENTAL、neutral pentatonic≡SHANG 音集、
  aeolian dominant≡MIXOLYDIAN_FLAT6、jazz minor≡MELODIC_MINOR_ASCENDING。

### P4 输出层缺口（含仓内先例 mtkit7 勘定）

- **现状**：findChord 结果无 bass 概念；且 `isRootPosition` 是**退化语义**——
  不传 `config.rootNoteLocation` 时恒 false（「信息不足，不猜测转位」，源码
  注释明示），传了则过滤后恒 true——它不检测转位，只是「已指定根音」的回声。
- **仓内先例（用户指出7 实勘）**：mtkit（music-theory-calc-pro）内置
  v3 版 music12，`find.findComplexChordByMidi(midiPitchList)` 结果带
  `rootNoteLocation`（根音**绝对 MIDI 位置**）与 `notesLocationList /
  orderedNotesLocationList`；应用层（KeyStrokeFindChord1Result.tsx）拿
  「读法根音 %12 === 实际最低音 %12」比较得转位/slash 显示。**v3→v4 把
  location 信息从查找结果里删掉了**（pc 集纯化），P4 实质是把它以输出层字段找回。
- **设计意图勘定（用户裁决）**：返回数组、转位由消费端按需计算，
  是**故意设计**（spec/06 §1.5）——P4 从「缺口」降级为「可选便利层」：库可以
  补一个纯函数工具（如 `getBassPianoKeyId(midiList)` +
  `isInversion(reading, midiList)` + slashDisplay 组合器）方便消费端，
  但**禁止**把 bass 判定揉进身份层。优先级降至 P4 尾部（低于 bass 工具：
  简化档、Roman/Nashville、N.C.——SongMaster 8 种分数和弦、ChordAI basic-all
  投影 tags 平移同归此层）。
- **✅已实施(7，bass 三件套落地）**：
  `typescript/Find/findChord/methods/bassUtils.ts` 三个纯函数——`getBassPianoKeyId`
  （实际最低音 %12，单音也合法，不设 3 音门槛）、`isInversion`（bass ≠ 读法根音，
  与 isRootPosition 正交）、`slashDisplay`（转位拼 `/低音字母` 尾巴；基底默认
  根音符号+scoreDisplay，set 条目用 chordName，可传 base 覆盖；黑键走单字母
  体系 C P D Q E F X G Y A Z B，传统双拼写归 Note 层）。读法入参用结构最小面
  `I_BassReadingInput`（避免与 index 循环引用）。导出链：bassUtils → findChord
  index → Find index → 根 index。测试 `test/unit/bass-utils.test.ts` 14 例
  （含 A 低音 Am7 原位/C6 转位同键集对照、Bb 低音 C7/Z 黑键、set 条目、
  自定义 base）。身份层零改动——findChord 结果结构未动。

- **✅ v6.0 规范与收口已定稿（用户裁决 2026-12-24 / 2026-12-30）**：
  1. 确立「18 原子功能骨架（`T_SkeletonId`）+ 装饰面板双射模型」，对新建入口隐藏 97 预置词表，一次性规范化内部 97 词典 12 个 ID 并修复 `maj3b5 → "(b5)"`、`maj7 → "maj7"` 与 `deriveTags` `"add"`（**spec/01 §4.2**、**spec/04 §1–§8**）；
  2. 彻底修复 `findChord` 的 `isRootPosition` 退化语义：全库根音字段统一为 `rootPianoKeyId` / `rootPianoKeySymbol`，`findChord` 在保留全部等和弦读法的同时直接输出客观 `bassPianoKeyId`、`isRootPosition`、`isInversion` 并支持 `onlyRootPosition` / `rootPianoKeyId` 过滤（**spec/06 §1–§2**）；
  3. 确立音阶双层模型（「45 个唯一客观结构 ID + 63 张 1:N `I_ScaleProfile` 档案映射表」，含 `"tonic" | "characteristic" | "leading" | "pillar" | "normal" | "passing"` 6 类纯客观音级角色与 `tendencyTo` 半音解决指向）及单音/多音统一的对偶反查 `findNotesInChords` / `findNotesInScales`（含 7 档 `T_ScaleScope` 冷热分层与脱钩拼写巨表的轻量位掩码池，**spec/01 §4.3**、**spec/05 §1/§8**、**spec/06 §5–§6**）；
  4. 定稿文本解析层（`parseChordSymbol`）、输出层（`formatChordSymbol` / `simplifyChord` / `formatChordDegree`，支持 `Chord` / `findChord` / `findNotesInChords` / `scoreChroma` / `parseChordSymbol` 零胶水直通）、连续权重打分层（`scoreChroma` / `findChordWeighted`）与 Rust/Go 移植契约（**spec/04 §9**、**spec/06 §9–§10**、**spec/09 §6**）。

### 📅 v6.1 已规划立项备忘（用户裁决 2026-12-30：留待 `v6.0` 三端封板后增量实施）

- **单和弦 × 调式的 4 层确定性和声功能诊断（归入 `music12 v6.1` 核心库，纯增量零破坏）**：
  基于 `v6.0` 的 18 骨架（`toSkeleton()`）、12-bit `keyMask` 与 `formatChordDegree`，对任意带根音和弦相对目标调（或遍历候选调式池）给出 100% 纯确定性、零调参的级数与和声功能分类：
  1. `diatonic`（完全调内：和弦全部音均在目标调式内，如 C 大调的 `Dm9 → ii9`）；
  2. `skeleton_diatonic`（骨架调内 + 装饰张力离调：`toSkeleton()` 全在调内，仅延伸/变化装饰音离调，如 C 大调的 `G7b9 → V7(♭9)`，精确分离调内功能骨架与调外色彩张力音）；
  3. `secondary_dominant` / `secondary_leading` / `tritone_sub`（离调副功能：属骨架下行纯五度解决至调内自然级 `X` 判为 `V7/X`；减/半减骨架上行半音至 `X` 判为 `vii°/X`；属骨架位于 `X` 上方半音判为三全音替代 `subV7/X`）；
  4. `borrowed`（同主音平行调式借用：如 C 大调中的 `Fm6 → iv6`、`B♭maj7 → ♭VIImaj7`，指明借自同主音自然小调/和声小调/Mixolydian 等平行调式）。

### P5 边界外（裁决：不并入 `music12` 内核，归属上层应用）

- Suggester 式泛化顺阶生成（五声大量 sus/add、减音阶 8 减三、全音阶 6 增三）
  与 music12 七度体系冲突——**禁止**并入 scale 体系（铁律 spec/05 §10）。
- **和弦长序列（Progression）的调性猜测排行、Viterbi 转调分段与 Krumhansl-Schmuckler 调性检测**：强依赖小节线、节拍强弱、和弦持续时长与曲风先验权重，**不并入**无时间轴的 `music12` 确定性内核，留归上层扒谱与和弦分析 App（Rust/Tauri 分析引擎）调用 `music12` 单和弦接口实现（用户裁决 2026-12-30）。

## 3. 实施流程与优先级

**应**按以下顺序实施（每项独立立项）：

`text
P1 显示别名 → P2 补公式 → P3 调式 + aug6 special-sets 立项 → bass 字段
→ slash / 简化档 / Roman-Nashville 按产品排期
`


每项落地**必须**走数据流纪律（spec/08）：改 `ts-dev/raw-static/` 源
（bake-rules / chord-formulas / special-sets / scale-modes）→ 重跑
`pnpm gen:static-data` + bake → 幂等零差异（git diff 为零）→
`pnpm test` → verifyScales 兜底。

**节奏（用户裁决）**：P1–P5 是**长期研究议程**——慢慢做、慢慢研究，
不设时间表；上面的顺序是依赖建议（别名 → 公式 → 调式），不是排期。
每项立项时单独提交，并按 spec/README 维护规则 1 同步更新对应分册。

## 4. 不变量

1. **登记 ≠ 实施**：本分册是裁决台账；任何实施必须走 §3 流程并单独提交。
2. **身份与拼写两层分离**（spec/01 §4）：工业词表差异一律落输出层，
   **禁止**为对拍改动身份模型（哈希键 / pc 集）。
3. **工业词表是参照不是规范源**：冲突时乐理依据（theory.md）+ 用户裁决优先。
4. 穷举记录（filtered-*.json / hash*-report.md）是裁决证据链，
   **禁止**手改产物、**必须**保留可追溯。
