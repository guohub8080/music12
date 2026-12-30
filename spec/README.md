# music12 规范（spec）

> 本目录是 music12 库的**行为规范**（specification）：以当前代码为准绳，规定库的公共契约、
> 数据不变量、错误行为与乐理裁决。规范是 normative 的——每一条都用规范用语陈述约束。

## 定位与长期目标

- 本 spec 的第一职责是**钉死当前 TS 实现的行为契约**；第二职责是**移植契约**。
- 长期目标（用户裁决）：TS 版打磨至乐理无误后，移植 **Golang 版与
  Rust 版**——纯计算、零第三方依赖（不引用其他库）。
- 移植基准（必须）：Go/Rust 实现以本 spec + 烘焙数据（`static-data/`）为准；
  行为分歧时以 **TS 版实测**为最高裁决，其次才是 spec 文本（维护规则 5 同理）。
- 因此 spec 的每条实测结论**应**附复现方式（探针/测试/验证脚本可重跑），
  数值结论**必须**可由验证脚本复现（维护规则 7）。

## 规范用语

| 用语 | 含义（RFC 2119 对应） |
|---|---|
| **必须**（MUST） | 绝对要求，违反即为 bug |
| **禁止**（MUST NOT） | 绝对禁止，违反即为 bug |
| **应**（SHOULD） | 强烈建议；偏离需有充分理由并记录 |
| **不应**（SHOULD NOT） | 强烈不建议；偏离需有充分理由并记录 |
| **可以**（MAY） | 纯可选行为 |

## 文档地图

| 分册 | 内容 |
|---|---|
| [01-core-concepts.md](./01-core-concepts.md) | 核心概念：pianoKeyId、符号体系、双层架构、乐理裁决、错误体系 |
| [02-note-pianokey.md](./02-note-pianokey.md) | Note / PianoKey 规范 |
| [03-interval.md](./03-interval.md) | Interval 规范 |
| [04-chord.md](./04-chord.md) | Chord 运行时规范 + 和弦公式数据规范（含基座 DSL） |
| [05-scale.md](./05-scale.md) | Scale / ScaleMode 规范 |
| [06-find.md](./06-find.md) | 反向查找族：findChord / findByHash / findByScaleHash / notes 查询 |
| [07-key-signature.md](./07-key-signature.md) | 调号模块与五度圈规范 |
| [08-data-pipeline.md](./08-data-pipeline.md) | 数据管线与烘焙规范（json5 源 → 编译 → 哈希表） |
| [09-engineering.md](./09-engineering.md) | 工程规范（目录、别名、代码纪律、验证、提交） |
| [10-industrial-gaps.md](./10-industrial-gaps.md) | 工业对拍缺口登记（穷举裁决链、四款 App 词表、P1–P5 缺口台账、实施流程） |
| [11-theory-reference.md](./11-theory-reference.md) | 乐理对账基准（根音基准硬规范、音程半音总表、和弦组成表、增六专节） |

## 基线

- 版本：music12 v4.0.0（package.json）
- 分支/提交：main @ 49dab92
- 本规范描述的是**当前代码的实际行为**；与代码注释、其他文档冲突时，以本规范为准，
  并在下面「已知文档偏差」中登记。

## 维护规则（normative）

spec 是活文档，与代码**同寿命**。以下规则即时生效：

1. **同提交原则（必须）**：任何改变公共行为/数据/错误语义的提交，**必须在同一提交内**
   更新对应 spec 分册——先改 spec 再改代码、或同 commit 双改均可；只改代码不改 spec
   视为未完成，**禁止**提交。
2. **纯文档改动例外**：不触碰行为的注释/教程/README 修正，无需动 spec；但若发现
   spec 与代码不一致，**必须**当场修正并把偏差登记进「文档偏差记录」。
3. **基线推进（必须）**：基线只在发布时推进（`git merge --squash` → tag `vX.Y.Z`
   之时），把「分支/提交」更新为 tag 对应提交并附日期；开发期间的 docs(spec)
   提交**不**推进基线，只在分册内以「（裁决日期）」标注增量。
4. **裁决标注（必须）**：涉及乐理/命名的行为裁决写入分册时，**必须**带
   「（用户裁决 YYYY-MM-DD）」标注（先例：spec/01 §6、§3.1，spec/05 §10，
   spec/10 §0.1b）——没有日期的裁决不可追溯，等于没裁决。
5. **偏差登记责任制（必须）**：谁发现文档（源注释/AGENTS/documents/其他文档）
   与实测行为不符，谁负责当天登记进「文档偏差记录」并附实测证据；登记后
   **应**在一个提交周期内修正源文档。spec 自身与代码不符时同理，以实测为准。
6. **新增分册（应）**：新主题分册命名 `NN-slug.md`（两位序号 + 短横线），
   落地时同步在「文档地图」加行；分册内规范用语与本 README 表格一致。
7. **不可手改产物（禁止）**：spec 引用 `static-data/*.json`、`filtered-*.json`、
   `hash*-report.md` 等生成物时只引用不转录——生成物以重新生成结果为准，
   spec 中的数值结论**必须**可由验证脚本复现。

## 与其他文档的关系

- `AGENTS.md`：开发者操作指南（怎么改、怎么验证、提交纪律）——spec/09 摘录其 normative 部分
- `documents/`：面向使用者的教程式文档（怎么用）
- `spec/`（本目录）：面向实现与消费端的**规范**（行为是什么、约束是什么）
- `ts-dev/decompose/README.md`：烘焙管线操作手册——spec/08 摘录其 normative 不变量

## 文档偏差记录（三处均已修正6）

以下源注释/文档曾与实际行为不符，规范以代码实测为准；三处源文件已于同日修正（fix(docs) 提交）：

1. `typescript/Note/cls/NoteClass.ts` 的 `pitchValue` 注释曾声称「C4=60」，实际行为是
   `pitchValue = octave × 12 + semitoneWithinOctave`，即 **C5 = 60**（见 spec/01）。已修正。
2. `typescript/PianoKey/cls/PianoKeyClass.ts` 的 `getNotes` 注释曾声称默认 `isNormal: true`，
   实际默认 `isNormal: false`（返回全部拼写，含重升降；见 spec/02）。已修正（含 @example）。
3. `AGENTS.md` 中 findChord 示例「C6 vs Am7」的实际条目命名为 `Cmaj3add6` / `Amin7`
   （公式 id 体系；见 spec/06）。已修正。
4. `spec/04-chord.md` 与 `spec/06-find.md` 在 v5.0.0 P2 合入后仍保留旧计数「88 公式 / 114 special-sets」，
   经 `ts-dev/raw-static/chord-formulas.json5` 与 `rust/src/data/types.rs` 实测现为 **97 公式 / 117 special-sets**。
   已于 `spec-001`（2026-12-24）修正（基线仍留待正式发布时按规则 3 推进）。
5. `v6.0` 架构升级规范（用户裁决 2026-12-24，不保留旧 ID 兼容）：确立 **18 原子骨架 + 装饰面板双射模型**（含 `maj6`/`min6` 四音骨架与双层剥离 `toSkeleton()` / `toTriadSkeleton()`，在 `new Chord` / `getChord` 新建入口对使用端彻底隐藏 97 预置词表，内部 97 词典 12 个 ID 规范化；见 `spec/01 §4.2`、`spec/04 §1–§8`），并定稿 `parseChordSymbol` / `Chord.fromSymbol` / `formatChordSymbol` / `simplifyChord` / `formatChordDegree` / `scoreChroma` / `findChordWeighted` 及 Rust·Go 移植契约（`spec/04 §9`、`spec/06 §9–§10`、`spec/09 §6`），按 `Spec → TypeScript → Rust & Go` 顺序在 `dev` 分支实施。
6. `v6.0` 查找层与规范全量收口（用户裁决 2026-12-30，`spec-002`）：① 消除 `findChord` 的 `isRootPosition` 退化语义，在保留全部等和弦与 special-set 读法的同时，基于 MIDI 输入客观最低音（非负正模）直接注入 `bassPianoKeyId`、`isRootPosition`（`rootPianoKeyId === bassPianoKeyId`）与 `isInversion`，配置项统一为 `{ isStrict?, rootPianoKeyId?, onlyRootPosition?, fallback? }`；② 全库根音字段名统一为 `rootPianoKeyId` / `rootPianoKeySymbol`（退役 `pianoKeyIdRoot` / `pianoKeySymbolRoot` / `rootNoteLocation`）；③ 打通 `findChord`、`scoreChroma`、`parseChordSymbol` 结果零转换直通 `formatChordSymbol` / `simplifyChord` / `formatChordDegree`；④ 同步修正 `spec/08` 过期计数（音阶结构计数随后于 `spec-004` 进一步收敛为 45 唯一结构 + 63 档案）。
7. `v6.0` 音集包含关系对偶反查统一（用户裁决 2026-12-30，`spec-003`）：统一单音与多音反查语义，以 `pianoKeyId` / `pianoKeySymbol` 为第一公民，拆分为按需独立调用的 `findNotesInChords`（默认搜 18 骨架 + `power5`，支持 `scope: "all"` 与 `formulaIds`）与升级版 `findNotesInScales`（12-bit `keyMask` 位与过滤 + 惰性实例 getter）；单音默认自动排除自身根音，多音默认不排除并支持 `excludeRoots` 数组叠加排除，逐音同时输出度数角色与距根音半音距离 `semitones`；同步退役 `findNoteDegreeInAllScales` / `findNoteDegreeInScale` / `areNotesInScale` 旧碎片函数，并将 `findScaleByDegreePositions` 返回字段正名为 `rootPianoKeyId`（见 `spec/06 §6`、`spec/09 §6`）。
8. `v6.0` 音阶双层架构、音级客观角色与 7 档冷热 `scope` 定稿（用户裁决 2026-12-30，`spec-004`）：① 确立「45 个唯一客观音程结构 ID（`T_ScaleModeId`）+ 63 张 1:N 文化/理论档案表（`I_ScaleProfile`）」分离（见 `spec/01 §4.3`、`spec/05 §1/§8`）；② 音级采用 6 种纯客观定性角色枚举 `"tonic" | "characteristic" | "leading" | "pillar" | "normal" | "passing"`（经过音统一用 `"passing"`，零主观魔法小数）+ 首要半音解决倾向 `tendencyTo` + 阶名 `label`，精准区分 `NATURAL_MAJOR`（功能导音体系）与 `IONIAN`（调式色彩体系）、`DORIAN`（`6: characteristic`）与 `雅乐羽/清乐商/燕乐徵`（二变偏音 `passing`）；③ 定稿 7 档 `T_ScaleScope`（`"major" | "minor" | "majorMinor" | "diatonic" | "western" | "pentatonic" | "all"`，支持数组并集，`findNotesInScales` 默认 `"majorMinor"`）；④ 将「单和弦 × 调式 4 层确定性和声功能诊断」记入 `spec/10` 作为 `v6.1` 增量立项备忘（长序列调性推断归属外部扒谱 App 层）。
9. `v6.0` 音阶 `ScaleMode → Scale → ScaleSpelling` 三层递进彻底解耦与实例巨表废除（用户裁决 2026-12-30，`spec-005`）：① 第一层 `ScaleMode` 统一为 1–7 度 7 槽半音模板（`degreeIntervals` / `degreeSemitones` / `baseKeyMask`）；② 第二层 `Scale` 纯由 `(rootPianoKeyId + semi) % 12` 实时合成（永不因记谱超界报错），移出旧 `Scale` 上错位的五线谱变音计数；③ 第三层 `ScaleSpelling`（`getSpellings` / `getPreferredSpelling` / `getSpelling`）按七进制字母推进确定性推导五线谱音名、变音个数与 `alterSum`（与旧表 8,811/8,811 零误差等价），任一度 `|alter| >= 3` 在第三层判定不存在；④ 彻底废除 TS `scale-instances*.json`、Rust `gen_scale_instances.rs`、Go `gen_scale_instances.go`（三端消除 ~3.8 MB 冗余生成文件）并将 `scale-hash.json` 精简为纯身份索引（见 `spec/05`、`spec/06 §5`、`spec/08`、`spec/09 §6`）。
10. `v6.0` 和弦 `18 骨架/97 公式 → Chord → ChordSpelling` 三层镜像架构与 `chord-instances` 巨表废除（用户裁决 2026-12-30，`spec-006`）：① 第一层 `chord-formulas.json` 编译注入 12-bit `baseKeyMask`；② 第二层 `Chord` 纯由 `(rootPianoKeyId + semitoneGap) % 12` 合成客观琴键，补充 `keyMask` 与 `degreeToPianoKeyId`，移出旧版丢弃度数盲猜音名的 `getNotesList`（根治 `Fm → F, G♯, C` 与 `Cdim7 → C, D♯, F♯, A` 等音错拼）及 `getRootNotes` / `simpleDescription`；③ 第三层 `ChordSpelling`（`getSpellings` / `getPreferredSpelling` / `getSpelling` / `spellingToNotes`）与 `ScaleSpelling` 100% 镜像同构，按七进制字母推进与跨八度 `semitoneGap` 确定性推导 `{ degree, step, alter, octaveOffset }` 及变音统计（与旧烘焙表 1,164 实例 × 1,649 变体零误差等价，且天然支持 97 表外任意装饰和弦），任一度 `|alter| >= 3` 在第三层判定不存在（显式抛 `ChordError` 并附等音建议）；④ 彻底废除 `static-data/chord-instances.json`（1.3 MB）、`ts-dev/generateChordInstances.ts`、Rust `gen_nearest_chords.rs` 与 Go `gen_nearest_chords.go`（`findNotesInChords` 与 `findPcset` 直接从 97 公式 `baseKeyMask` 位旋转 12 根音内存构建轻量索引，见 `spec/01 §4.2`、`spec/04`、`spec/08`、`spec/09 §6`）。
