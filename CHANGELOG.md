# Changelog

本文件记录 music12 的所有显著变更。版本号遵循 [语义化版本](https://semver.org/)。

## [6.0.0] - 2026-12-30

`v6.0.0` 是一次**三语言全栈架构换代**（TypeScript `6.0.0` / Rust `6.0.0` / Go `/go/v6` + CLI `6.0.0`）：将和弦与音阶全面重构为 **100% 镜像对称的三层递进架构**，彻底废除三端累计 **~5.4 MB** 的预烘焙实例巨表，落地 18 原子功能骨架与 97 词典双射模型、45 唯一调式结构 × 63 文化角色档案、`findChord` 客观原位/低音真值、对偶包含关系反查（7 档冷热 `T_ScaleScope`）、四阶段和弦符号解析器、全链路零胶水输出格式化与连续 Chroma 打分引擎，并在三端通过 **2,040 + 252 条跨语言黄金向量**全量零偏差对拍。

### BREAKING CHANGES

#### 1. 和弦新建入口隐藏 97 预置词表（仅接收 18 个 `SkeletonId`）
- `new Chord(rootPianoKeyId, skeletonId)` 与 `getChord(step, alter, skeletonId)`（含 Rust `Chord::new` / `factory::get_chord`、Go `chord.New` / `factory.GetChord`）**严格只接收 18 个原子功能骨架 ID**（`maj3 / min3 / dim3 / aug3 / sus2 / sus4 / maj6 / min6 / maj7 / dom7 / min7 / halfdim7 / dim7 / minmaj7 / dom7sus2 / dom7sus4 / maj7sus2 / maj7sus4`）。
- 传入非骨架预置 ID（如 `"dom13"`、`"maj7#11"`、`"maj3b5"`）在编译期与运行期均报错；高叠与变音统一使用 `.ext(9 | 11 | 13)` / `.set(...)` 叠置，或使用 `Chord.fromSymbol(...)` / `parseChordSymbol(...)` 解析乐谱字符串。

#### 2. 内部 97 公式词典 12 个 ID 规范化与 2 处 `scoreDisplay` 修正
全表 97 个 `chordFormulaId` 统一满足小写 ASCII 语法 `^[a-z][a-z0-9#]*$`（不保留旧 ID 兼容）：

| v5.0 旧 ID | v6.0 规范 ID | `skeletonId` | `decorations` | `scoreDisplay` |
|---|---|---|---|---|
| `maj3add6` | **`maj6`** | `maj6` | `{}` | `"6"` |
| `min3add6` | **`min6`** | `min6` | `{}` | `"m6"` |
| `maj3add6add9` | **`maj6add9`** | `maj6` | `{ 9: "maj" }` | `"69"` |
| `min3add6add9` | **`min6add9`** | `min6` | `{ 9: "maj" }` | `"m69"` |
| `add2` | **`maj3add2`** | `maj3` | `{ 2: "maj" }` | `"add2"` |
| `madd2` | **`min3add2`** | `min3` | `{ 2: "maj" }` | `"madd2"` |
| `add#11` | **`maj3add#11`** | `maj3` | `{ 11: "aug" }` | `"add#11"` |
| `madd#11` | **`min3add#11`** | `min3` | `{ 11: "aug" }` | `"madd#11"` |
| `6sus2` | **`sus2add6`** | `sus2` | `{ 6: "maj" }` | `"6sus2"` |
| `6sus4` | **`sus4add6`** | `sus4` | `{ 6: "maj" }` | `"6sus4"` |
| `7add13` | **`dom7add13`** | `dom7` | `{ 13: "maj" }` | `"7add13"` |
| `augmaj7` | **`maj7#5`** | `maj7` | `{ 5: "aug" }` | `"maj7#5"` |

- `maj3b5` 的 `scoreDisplay` 由 `"b5"` 修正为 **`"(b5)"`**（消除 `B(b5)` 与 `B♭5` 强力和弦的记谱歧义）；
- `maj7` 的 `scoreDisplay` 由 `"M7"` 统一为 **`"maj7"`**（`M7` / `Δ7` 交由输出层 `formatChordSymbol` 的 `qualityStyle` 投影）。

#### 3. 全库根音字段统一正名与 `findChord` 原位/低音真值升级
- 退役 `pianoKeyIdRoot` / `pianoKeySymbolRoot` / `rootNoteLocation` / `rootNotePianoKey`，全库统一正名为 **`rootPianoKeyId`** / **`rootPianoKeySymbol`**。
- `findChord` 配置升级为 `{ isStrict?, rootPianoKeyId?, onlyRootPosition?, fallback? }`，结果直接携带客观 `bassPianoKeyId`、`isRootPosition`（`rootPianoKeyId === bassPianoKeyId`）与 `isInversion`（`!isRootPosition`），彻底消除旧版 `isRootPosition` 退化语义。

#### 4. 第二层职责纯化、第三层拼写解耦与旧音阶碎片 API 退役
- **`Chord`**：移除第二层丢弃度数盲猜音名的 `getNotesList()`、`getRootNotes()` 与 `simpleDescription`；严格五线谱拼写迁移至第三层 `getSpellings()` / `getPreferredSpelling()` / `getSpelling(step, alter?)` + `spellingToNotes()`。
- **`Scale`**：移除混在第二层的五线谱变音计数与散装拼写方法（`naturalNotesNum` / `alteredNotesNum` / `sharpOrFlatNotesNum` / `doubleSharpOrFlatNotesNum` / `isTonicReplaced` / `simpleDescription` / `getAlterSum` / `getAlterTimesSum` / `getEqualRootNote` / `getRootNote` / `getNoteByDegree`）；统一收敛至第三层 `getSpellings()` / `getPreferredSpelling()` / `getSpelling(step, alter?)`。
- **调式数据源去重**：`scale-modes` 按客观 `intervalList` 收敛为 **45 个唯一 `T_ScaleModeId`**（18 个同形跨文化调式迁入 63 张 `ScaleProfile` 档案卡；`new Scale` / `getScale` 构造入口仍无缝兼容 45 结构 ID、63 档案 ID 与上下行便利别名）。
- **音阶碎片反查退役**：移除 `findNoteDegreeInAllScales`、`findNoteDegreeInScale`、`areNotesInScale` 及旧返回类型，统一由对偶纯函数 `findNotesInChords` 与 `findNotesInScales` 替代。

#### 5. 彻底废除三端预烘焙实例巨表（累计消除 ~5.4 MB）
- 移除 TS `static-data/{chord-instances,scale-instances,scale-instances-major-minor}.json`（~3.5 MB）及 `ts-dev/{generateChordInstances,generateScaleInstances}.ts`；
- 移除 Rust `rust/src/data/gen_{scale_instances,nearest_chords}.rs`（~1.03 MB）与 Go `go/data/gen_{scale_instances,nearest_chords}.go`（~927 KB）；
- `static-data/scale-hash.json` 精简为纯第二层身份索引（126 键集 / 540 唯一读法，体积由 ~567 KB 降至 ~61 KB）。

#### 6. Rust 与 Go 主版本升级变更
- **Go**：模块路径由 `github.com/guohub8080/music12/go/v5` 升级至 **`github.com/guohub8080/music12/go/v6`**；CLI 升级至 `6.0.0`（`chord create` 由 `--formula` 改为 `--skeleton`，`chord find` 由 `--root-location` 改为 `--root` 并新增 `--only-root-position`，移除旧 `scale notes-in-all / degree-in-all / root-note / alter-sum`）。
- **Rust**：`find` / `scale` / `keysig` / `fifth` 公开函数错误返回值从 `Result<_, String>` 收敛为统一 **`Result<_, Music12Error>`**；`FindConfig.fallback` 从 `String` 改为 `FallbackMode` 枚举。

#### 7. 开源许可切换为 `AGPL-3.0-only AND LicenseRef-MITNC-1.0` 双协议交集授权
- 许可证由 `MIT` 切换为 **GNU AGPL-3.0（[`LICENSE-AGPL-3.0`](./LICENSE-AGPL-3.0)）+ MITNC-1.0 NO CLAUDE（[`LICENSE-MITNC-1.0`](./LICENSE-MITNC-1.0)）双协议同时生效（[`LICENSE`](./LICENSE)）**：未经按 AGPL-3.0 将衍生及整体应用/网络服务完整穿透开源，禁止任何闭源商业使用；同时排除向 Anthropic 及其关联体系授予任何许可。

---

### 核心特性

#### 和弦镜像三层架构（`18 SkeletonId` → `Chord` → `ChordSpelling`）
- **第一层双射与位掩码**：18 个原子功能骨架（6 三音/挂留根基 + 2 六度 + 6 七度 + 4 挂留七度）与幕后 97 公式 97/97 零碰撞双射；`chord-formulas.json` 编译注入 12-bit `baseKeyMask`，修复 `deriveTags` 使 `maj3add2` / `min3add2` 正确携带 `"add"` 标签。
- **第二层客观琴键 `Chord`**：顺序无关变长 `.set(...)`（同度冲突抛 `ChordError`）、`.ext(9 | 11 | 13)` 三度高叠套餐、`.setSus(2 | 4)`、`.setOmit(...)`、`.unset(...)`、`.clearDecorations()`、两级纯剥离 `.toSkeleton()`（18 骨架层）与 `.toTriadSkeleton()`（6 三音根基层）、`keyMask`、`degreeToPianoKeyId`、递增 MIDI 自反查 `.find()`。
- **第三层五线谱拼写 `ChordSpelling`**：按七进制一音一字母铁律与纯整数跨 C 界八度进位 `octaveOffset = floor((rootStepIndex + degree - 1) / 7)` 实时推导（根治 `Fm → F, A♭, C`、`Cdim7 → C, E♭, G♭, B𝄫`，天然支持 97 表外任意组合）；`getSpellings()` 枚举 17 个 `isNormal` 标准根音，`getSpelling(step, alter?)` 支持全部 35 个 `|rootAlter| <= 2` 根音并在 `|alter| >= 3` 时显式抛错附等音建议；新增纯函数 `spellingToNotes(spelling, rootOctave?)`。

#### 音阶镜像三层架构（`45 ScaleMode + 63 ScaleProfile` → `Scale` → `ScaleSpelling`）
- **第一层 45 唯一结构 × 63 文化角色档案**：`scale-modes.json5`（45 唯一 7 槽模板，修正 `PROMETHEUS` Forte 为 `"6-34A"`）+ 新建 `scale-profiles.json5`（63 张 1:N 档案卡），以 6 类纯客观音级角色 **`"tonic" | "characteristic" | "leading" | "pillar" | "normal" | "passing"`** + 首要 1 半音解决目标 `tendencyTo` + 阶名 `label` 精准区分 `NATURAL_MAJOR` vs `IONIAN` vs `QING_YUE_GONG`/`YA_YUE_ZHI` 以及 `DORIAN` vs `YA_YUE_YU`/`QING_YUE_SHANG`/`YAN_YUE_ZHI`；新增 `resolveScaleModeId`、`getScaleProfiles`、`getScaleProfileById`、`getAllScaleProfileList`。
- **第二层无表实时合成 `Scale`**：纯模 12 加法与 `keyMask` 位旋转实时合成，提供 `scaleModeId` / `profileId` / `mode` / `profile` / `profiles` / `tonicQuality` / `keyMask` / 递增 MIDI 顺阶和弦 `getScaleDegreeChord3/7`。
- **第三层五线谱拼写 `ScaleSpelling`**：`getSpellings()` 枚举 21 个 `|rootAlter| <= 1` 根音并以 `isNormal` 作为第 0 排序键（防异名白键根音篡夺首选），`getSpelling(step, alter?)` 接受全部 35 根音并在 `|alter| >= 3` 时显式抛错附等音建议；完整输出 `naturalNotesNum` / `alteredNotesNum` / `singleAlteredNum` / `doubleAlteredNum` / `alterSum` / `alterDirectionSum` / `absAlterSum` / `keySignature` / `accidentals` / `isTheoretical` / `enharmonicRoot`。

#### 查找原位真值、对偶包含反查与 7 档 `T_ScaleScope`
- **非负正模与客观转位**：MIDI 归约统一采用 `((x % 12) + 12) % 12`（跨 `0` 负 MIDI 安全回卷），`findChord` 直接输出 `bassPianoKeyId` / `isRootPosition` / `isInversion` 并支持 `onlyRootPosition`；`findPcset` 改为从 97 公式 `baseKeyMask` 位旋转内存构建轻量池。
- **对偶包含关系反查**：新增 `findNotesInChords`（默认 `scope: "skeletons"` 18 骨架 + `power5` 共 228 项，支持 `"all"` 与 `formulaIds`）并重构 `findNotesInScales`（支持 **7 档冷热 `T_ScaleScope`**：`major | minor | majorMinor | diatonic | western | pentatonic | all` 单值或数组并集，默认 `"majorMinor"`，540 条热度前置位掩码池 + `limit` 短路退出）；统一 1 音自动排除自身根音 vs 多音默认保留 + `excludeRoots` 叠加的对偶语义。
- **`findByScaleHash` 与 `findScaleByDegreePositions`**：接入 7 档 `T_ScaleScope` 与 126 键集精简表，惰性委托 `scale.getSpellings()`。

#### 四阶段和弦符号解析、输出层零胶水直通与 Chroma 连续打分引擎
- **四阶段组合式解析器**：`parseChordSymbol` / `parsedChordToChord` / `Chord.fromSymbol` 零依赖手写四阶段管线，支持 Harte 25 shorthand + 度数低音、Pop/Jazz Unicode 与括号修饰词流（保护 `6/9` 与 `m/maj7` 内部斜杠）、97 规范公式 ID、`C5` 强力和弦（`power`）、`N.C.`（`no_chord`）、`X`（`unknown`），并对模糊 `alt` 显式报错。
- **输出层零胶水直通（`T_ChordDisplayTarget`）**：`formatChordSymbol`（调号感知 + `mixed/sharp/flat/pianoKeySymbol` + `score/ascii` + `standard/short/jazz`）、`simplifyChord`（Level 0–3 严格对齐 18 `skeletonId` 与 6 `triadSkeletonId`，无根哨兵抛错）、`formatChordDegree`（Roman / Nashville，`delta=6` 三全音按性质自动分流 `♯iv` vs `♭V`），无需字段转换即可直接接收 `Chord`、`I_ChordFindResult`、`I_HashResult`、`I_NotesInChordResult`、`I_ChromaChordCandidate`、`I_SimplifiedChord` 与 `I_ParsedChordSymbol`。
- **连续权重 / Chroma 引擎**：`scoreChroma` 与 `findChordWeighted` 支持 5 档词表预设（`triad / pop14 / skeleton18 / standard51`[默认] `/ all97`，默认含 `power5`），采用连续截断线性覆盖度与 5 级确定性并列决胜序，原生覆盖 2 音强力和弦与 8+ 音带噪声 MIDI 窗口。

#### Rust `v6.0.0` 工程底座、Go `/go/v6` + CLI `6.0.0` 与渐进式双擎 Agent Skill
- **Rust（`music12 v6.0.0`）**：新增 `prelude` 与根部高频重导出、`#[non_exhaustive] Music12Error`、`FallbackMode`、`FindConfig` 链式构造器、全公开类型 `Debug/Clone/PartialEq`、默认零第三方依赖 + 纯可选 `serde` feature、非测试代码零 `.unwrap()`、栈上零分配热路径 `score_chroma(&[f32; 12], ...)`。
- **Go（`github.com/guohub8080/music12/go/v6` + CLI `6.0.0`）**：16 个包纯标准库零依赖全量齐平；`go/cmd/music12` 升级为 **46 个域动词 + 7 个顶层快捷/命令**（新增 `chord parse/format/simplify/degree/spellings/notes-in/chroma/find-weighted`、`scale spellings/profiles/notes-in`、`constants` 18/97/45/63 清单）。
- **渐进式双擎 Agent Skill（`skills/music12/`）**：新增免 `npm install` 的单文件 JS 纵向代码组合沙盒 `scripts/eval.mjs` + `scripts/music12.bundle.mjs`（由 `ts-dev/buildSkillBundle.ts` 接入 `pnpm build` 自动打包同步，预注入 98 个类与函数）及按需查阅层 `references/api.d.ts`、`references/cli-commands.md`，与 Go 单二进制 CLI 组成纵横双执行引擎；升级 `scripts/install.sh` 支持六平台 GoReleaser 归档与 `sha256sum`/`shasum` 双兼容校验。
- **TypeScript 工程与文档**：`package.json` 补齐全部 **12 个子路径导出**（含 `pianokey`、`scale-mode`）；全仓导出类型统一 `I_`/`T_` 命名铁律；`AGENTS.md`、`README.md`、`documents/01–10`（含 `documents/README.md` 导读）与 `skills/music12/**` 全量同步至 `v6.0.0`。

### 验证

- **跨语言黄金向量**：`test/vectors/golden-vectors.json`（**2,040/2,040**）与 `test/vectors/api-v60-vectors.json`（**252/252**，覆盖全部 13 类 `fn` + `expectError` + `1e-6` 浮点容差）在 TypeScript / Rust / Go 三端 100% 通过。
- **TypeScript**：`pnpm typecheck` 零错误；`pnpm test` **23 文件 / 574 单测全绿**（含 `eval.mjs` 沙盒与 `references/api.d.ts` 导出一致性测试）；`pnpm build` 通过；独立乐理验算（`verifyChordFormulas` 1,504 / `verifyScaleModes` 2,522 / `verifyScales` 20,818 / `proveNoDataLoss` 1,704）全绿。
- **Rust**：`cargo fmt --check`、`cargo clippy --all-targets -- -D warnings`、`cargo test`（**67/67**）、`cargo test --features serde`（**69/69**）全绿；`cargo tree` 确认默认零第三方依赖；`rust/src/**` 非测试 `.unwrap()` 计数为 0。
- **Go & CLI**：`go vet ./...` 与 `go test -count=1 ./...`（**16/16 包全绿**，含 2,292 条黄金向量）；`skills/music12` CLI 示例与 `README.md` 三语言快速上手代码全部实测零报错。
- **治理门禁**：`exdevai verify ts/rust/go/docs` 与 `exdevai check`（6/6 PASS）全绿。

---

## [5.0.0] - 2026-11-17

v5 是一次**多语言同构发布**：核心乐理计算以 TypeScript 实现为最高裁决基准，完整移植到 Go 与 Rust，并配套 CLI 与技能分发体系。

### BREAKING CHANGES

- `findChord` 返回形状换代：`chordFormulaId` 改为 `formulaId`，新增 `tier`（6 级裁决层级）、`transform`（分组变换对象）、`isChordFormula`、`isRootPosition`、惰性 `chord`/`setEntity` getter
- 目录重命名：`src_ts/` → `typescript/`，短路径别名与四份构建配置同步

### 特性

- **Go 移植**（`go/`）：15 包纯 std 零依赖，乐理计算与 TS 对拍一致
- **Rust 移植**（`rust/`）：cargo test 全绿，同一份 static-data 基准
- **CLI**（`go/cmd/music12`）：40 个动词，覆盖 note/interval/chord/scale/keysig/radix/find 全域，JSON 输出，负数参数三写法支持
- **技能分发**（`skills/music12`）：SKILL.md 路由层 + install.sh 五平台预编译二进制（sha256 校验）
- **公式批次**：88 → 97（P2 批次 +9：add2/madd2/add#11/madd#11/6sus2/6sus4/min7b9/maj7#9/7add13），实例表 1164 条，哈希表重新烘焙
- **调式批次**：60 → 63（对称六声三员：WHOLE_TONE/PROMETHEUS/AUGMENTED；octatonic 经鸽笼论证永久出局 scale 体系）
- **bassUtils**：getBassPianoKeyId/isInversion/slashDisplay——转位与低音标注（身份层与 voicing 层两段式设计）
- **spec/ 规范文档**：12 分册，三语言移植契约（纯计算零依赖/基准=spec+static-data/分歧以 TS 实测为最高裁决）
- **CI/CD**：go-test workflow + goreleaser v2 发布管线（四平台交叉编译）

### 验证

pnpm test 339/339；go test 15 包全绿；cargo test 全绿；gen:static-data 幂等（重跑零差异）。

## [4.0.0] - 2026-09-12

v4 是一次**代际重构**：查询从「运行时计算」翻到「预烘焙裁决直查」，全部乐理裁决经数月人机协作审核后固化进哈希表，运行时零计算、纯 O(1)。

### ⚠️ 破坏性变更（Breaking Changes）

#### 1. `findChord` 返回形态完全重设计（哈希直查）

主路径切换为烘焙哈希表直查（3~7 音五张表，C(12,3)~C(12,7)=3223 键集全量，每次查询 O(1)）：

| v3 字段 | v4 替代 | 说明 |
|---|---|---|
| `chordFormulaId` | `formulaId` | 公式 ID（set 读法为 `spset-` 前缀） |
| `similarity: 1` | `isExact: true` | 完全命中（cost=0 且无变换） |
| `transformString: "omit5"` | `transform: { omit: 5 }` | 变换分组对象（omit/add/sharp/flat，原子化） |
| — | `cost` / `tier` | 加权变换成本 / 1~6 分层语义 |
| — | `isChordFormula` | true=和弦公式 / false=special-set 读法（显式布尔） |
| — | `chord` / `setEntity` | 惰性实例 getter（不用实例零开销） |
| `I_AnalyzedChordResult` | `I_ChordFindResult` | 类型更名 |

旧两层管线（findRoughChord 线性扫描 + analyzeChordTransform）退役删除。

#### 2. pcset 降级语义变更：set 升为一等读法

同度双音键集（半音簇、分叉三和弦 ♭3·♮3 等）从「pcset 降级兜底」升为哈希表一等读法（自带 Forte 编号、中文名、`setEntity` getter）。`fallback: "pcset"` 仅剩 >7 音一个触发面。

#### 3. C++ 双实现移除（暂缓）

`mono-repo/cpp` 摘除，`build:cpp` / `test:cpp` / `verify:equivalence` 脚本移除。git 历史完整保留，恢复即 revert 对应提交。黄金向量（1723 条）保留于 `test/vectors`。

#### 4. 命名迁移（location → pianoKeyId 系,mtkit 时代 API 改名）

| mtkit/旧版名 | v4 名 | 说明 |
|---|---|---|
| `getNoteByLocation` | `getNoteByPianoKeyId` | 键位 → 音符 |
| `getUpwardLocationGap` | `getUpwardPianoKeyGap` | 上行键距 |
| `Note.locationId` | `Note.pianoKeyId` | 键位属性 |
| `Note.stepIndex` | `Note.stepId` | 音级索引属性 |
| `Interval.semitoneLocation` | `Interval.semitoneClockPosition` | 半音钟位属性 |
| `Scale.getScaleDegreeNote` | `Scale.getNoteByDegree` | 度数 → 音符（返回等音数组） |
| `Chord.chordKey` | `Chord.chordFormulaId` | 公式键 |
| `findChord` 返回 `chordFormulaId` | `formulaId` | 见破坏性变更 1 |

#### 5. 模块改名 Stave → KeySignature（名实相符）

`stave` 子路径改为 `key-signature`（模块实际只有调号功能;五线谱定位从未实现）。
三个函数名不变（getStaveAlterByNote / getScaleByStaveAlters / getAlterStepListByNum）。
概念裁决：临时记号概念不存在——音符永远是 (step, alter)，alter 0 即还原。

#### 6. 调式 type 枚举扩展

`"dim7"` 新增（♭♭7 系一级减七，如 Ultra Locrian）。`"major" | "minor" | "halfdim7" | "dim7"`。

### ✨ 新特性

#### 和弦识别：数月审核固化进表

- 三层烘焙保留管线（policy → rules → verdicts）：3223 键集每键集 1~4 条零噪音答案
- 114 个 special-sets 全部 Forte 编号查证（素数形+音程向量双校验）
- 等和弦（C6/Am7）、对称家族（dim7 四重名）、变音属和弦、同度双音——全部表内读法
- `findByHash` K=3~7 五表路由 + 公共出口

#### 调式表 46 → 60（七调式制补全）

- 旋律小调全 7（含爵士关键的 `ALTERED`、`MIXOLYDIAN_FLAT6`）；和声小调全 7；和声大调全 7；双重和声 6/7
- 独立形：`NEAPOLITAN_MAJOR/MINOR`、`HUNGARIAN_MAJOR`
- 新元数据三体系：`tags`（家族+变音/缺度特征，`getScaleModeByTags` 交集查询）、`forte`（Forte 编号）、`sameShapeAs`（同形别名指向）
- dim4/dim7/aug6 音程记法首次入表

#### 音阶哈希 `findByScaleHash`（升降号双闭环）

- 108 键集 504 读法，键集→调式读法 O(1)，别名收编（大调键集 7 条读法非 24）
- 度数语义层（音→级数+变音）+ 等音拼写层（C♯7♯/D♭5♭ 并列、读法级理论调显式标记附等音建议）
- 拼写原子化：step/alter 对（不用组合展示串）

#### mtkit 对照补齐（乐理计算器 Pro 全功能覆盖）

- `SemitoneRadix`（半音位置 [八度,键位] 分解）
- `Scale.getAlterSum(step, alter?)` / `getAlterTimesSum(step, alter?)`：调号升降号代数和与方向计数——**直查烘焙拼写行**（指定 step 选等音读法,alter 可省由 step+键位推导;同键集 C♯ 拼写 7♯/D♭ 拼写 5♭ 各得其所;≥3 重拼写生成期已排除,查表即报错附等音提示）
- `Scale.getEqualRootNote(step, alter?)`：等音区根音替换建议（烘焙 isTonicEnharmonic 标记,全拼写音带变音时给同键另一拼写根音）
- `Scale.chord3OfDegreesList` / `chord7OfDegreesList`：顺阶三/七和弦全列表（缺度跳过）
- 五度圈导航四函数（KeySignature 模块）:getRelativeMinor / getRelativeMajor（关系大小调,共享调号语义）、getEnharmonicKey（等音调对,C♯↔D♭、B↔C♭）、getNeighborKeys（属调/下属调）、getKeySignatureDistance（调号距离,对象签名 {from,to,isAscending},方向语义两距离和恒 12）——纯圈位数学,理论调天然优雅（D♯ 大调 → b♯ 小调共享 9♯）
- 修复 mtkit 已知病：五度圈理论调哨兵（`circleID=-1` 被 Base12Radix 取模成 11 静默返回 F 大调）→ v4 显式抛错附等音建议

#### 数据架构

- json5 单一真相源：手改只改 `ts-dev/raw-static/*.json5`，产物构建时生成（static-data 移出版本控制）
- 大小调常用切片 `scale-instances-major-minor.json`（24 条，76KB，加载面优化 1/30）
- collect.js 全仓退役；es-toolkit + 原生数组方法

#### 防线体系（构建即验证）

- scoreDisplay 度数原子语义防线、拼写语义防线、别名同形校验、覆盖完整性（720/720）、round-trip 终验（2604 chord + 1326 set）
- fifth × 大小调切片七维对齐固化进 verifyScales（16166 项断言，破坏注入自测通过）
- 度数↔音 1:1 铁律编译断言（同度双音不属于 scale 体系）

### 📊 质量

- TypeScript strict 零错误；测试 246 → **313**（全部 59 公共出口覆盖，乐理断言）
- `pnpm test` 全链 7 秒（曾长期 OOM，根因 HOME 层 workspace 污染，已根治）

---

## [3.0.0] - 2026-06-28

v3 是一次**大规模重构**，核心目标是修复 treeshaking 失效、统一路径别名、重写和弦查找算法。公共 API 大部分保持兼容，但部分配置项和内部行为有破坏性变更，**请阅读迁移指南**。

### ⚠️ 破坏性变更（Breaking Changes）

#### 1. `findChord` 配置项变更

`findChord` 的匹配算法完全重写（详见下方「和弦查找重写」），配置项变更如下：

| v2 配置 | v3 替代 | 说明 |
|---|---|---|
| `isShowFuzzyOnFullMatch` | 已移除 | v3 默认有完全匹配时只返回完全匹配 |
| `isShowFuzzyOnEmptyMatch` | 已移除 | v3 无完全匹配时自动返回省略音匹配 |
| `minSimilarity` | 已移除 | v3 用乐理特征音规则替代相似度阈值 |
| — | `isStrict: boolean` | **新增**：`true` 只返回完全匹配 |
| — | `rootNoteLocation: number` | **新增**：指定根音，区分等和弦 |

**迁移**：
```ts
// v2
findChord([60,64,67], { isShowFuzzyOnFullMatch: true, minSimilarity: 0.5 })
// v3（默认行为即完全匹配优先，无需配置）
findChord([60,64,67])
// v3 严格模式（只完全匹配）
findChord([60,64,67], { isStrict: true })
// v3 指定根音
findChord([60,64,67,69], { rootNoteLocation: 0 }) // 只返回 C6，不返回 Am7
```

#### 2. `Scale.getNoteByIntervalNum` 返回类型

五声调式（宫商角徵羽 = 1-2-3-5-6 度）缺 4 度和 7 度，现对这些度数返回 `null`：

```ts
// v2：五声调式传 4/7 度会抛错崩溃
// v3：返回 null
const gong = new Scale(0, "GONG")
gong.getNoteByIntervalNum(4) // null（五声无 4 度）
```

返回类型从 `{ pianoKeyId, octave }` 变为 `{ pianoKeyId, octave } | null`。调用方需处理 null。

#### 3. 五声调式数据修正

v2 中五声调式的 `degreeToPianoKeyId` 数据错位（徵音被跳过、羽音错填到 5 度）。v3 已修正：

```
// v2（错误）         // v3（正确）
GONG: {5: 9(A)}  →   GONG: {5: 7(G=徵), 6: 9(A=羽)}
```

如果你的代码依赖了 v2 的错误数据，需更新。

#### 4. 构建产物结构变更（影响直接引用 dist 内部路径的用户）

- 主入口 `dist/index.mjs`（2.7MB 单文件）→ `dist/esm/index.mjs`（3.5K）+ 234 个模块文件
- `package.json` 的 `exports`/`main`/`module`/`types` 路径全部更新
- `sideEffects: false` 已添加（treeshaking 关键标志）

**迁移**：通过包名 `import { Note } from "music12"` 引用的用户**无需改动**。直接引用 `dist/` 内部路径的用户需更新路径。

#### 5. `getModeNameByModeKey` 等支持全称 key

v2 只接受缩写（`"MAJ"`、`"DOR"`），v3 支持全称（`"NATURAL_MAJOR"`、`"DORIAN"`），缩写仍兼容。

```ts
// v2（只能缩写）        // v3（全称 + 缩写都行）
getModeNameByModeKey("MAJ")  →  getModeNameByModeKey("NATURAL_MAJOR") // "自然大调"
```

---

### ✨ 新增功能

#### 和弦标签系统（tags）

87 个和弦公式新增多维标签，从音程列表自动推导，支持灵活查询：

```ts
import { getChordFormulaByTags } from "music12"

getChordFormulaByTags(["dom", "altered"])  // 所有属功能变音和弦
getChordFormulaByTags(["sus", "ext13"])    // 扩展到13度的挂留和弦
getChordFormulaByTags(["dim"])             // 所有减性质和弦
```

标签分 5 个维度：家族（chord3/chord7/.../sus）、扩展（extN）、性质（maj/min/dom/...）、变音（altered/sharp5/...）、结构（add/add6）。

#### `getNoteByPianoKeyId` 新增 `isComplexIncluded`

```ts
getNoteByPianoKeyId(0)                              // [C4]（最简）
getNoteByPianoKeyId(0, { isComplexIncluded: true }) // [C4, B♯4, ...]（全部等音）
```

---

### 🔄 和弦查找算法重写

`findChord` 从 jaccard 相似度匹配改为**两层匹配策略**：

1. **完全匹配**：音集完全相等（similarity = 1）
2. **省略音匹配**：用户少弹了音，但弹的音必须全是候选和弦的音，且候选和弦的**特征音都被弹到**
   - 七和弦必须有 3 度 + 7 度（省了就不是七和弦）
   - 变化五度（#5/b5）必须有 5 度
   - sus 必须有 2/4 度
   - 纯五度可省，扩展音（9/11/13）可省

**改进效果**：
- 输入 C7 不再错误返回 maj3（省七音）
- 输入 C-E-G 不再返回一堆 jaccard 噪音
- 等和弦（C6 ≡ Am7）正确返回多个解释

---

### 🔧 重构与优化

#### Tree-shaking 修复（核心改进）

v2 用 tsup 打成 2.7MB 单文件，消费者即使只 `import { Note }` 也会下载整个库。v3 改用 Vite + preserveModules：

| | v2 | v3 |
|---|---|---|
| 主入口 | 2.7MB 单文件 | 3.5K + 234 个模块 |
| `import { Note }` 实际下载 | 2.7MB | **~35KB**（降 99%）|

#### 路径别名统一

跨模块引用统一为 kebab-case 短路径：

```ts
// v2（相对路径，.ts 后缀）     // v3（别名，无后缀）
import {Note} from "../../Note"  →  import {Note} from "@note"
import {X} from "./foo.ts"       →  import {X} from "./foo"
```

别名清单：`@note` `@interval` `@scale` `@chord` `@chord-formula` `@scale-mode` `@circle-of-fifths` `@find` `@pianokey` `@stave` `@common` `@factory`

#### 循环依赖解耦

4 个循环依赖（Note↔Interval、Note↔PianoKey、Chord↔Find、Scale↔Find）的类型侧改为 `import type`，运行时闭环打断。

#### 空值判断规范化

新增 `isDefined`/`isNonEmptyArray`/`assertNonEmptyArray` 辅助函数，空值判断统一用 lodash（深路径导入）：

```ts
// v3 规范
import isNil from "lodash/isNil"
import { isDefined } from "@common/utils/isDefined"
if (isNil(x)) { ... }       // 判空
if (isDefined(x)) { ... }   // 判非空（不用 !isNil）
```

---

### 🐛 Bug 修复

- **五声调式度数映射错位**：生成器索引 bug 导致徵/羽错位，已修正并重新生成全部 44 个调式数据
- **3 个数据生成器的遗留 bug**：`isArray` 未 import、变量名遮蔽 lodash import、属性改名未跟进（重构后潜伏）
- **6 个 tsc 类型错误**：TS2590 类型联合爆炸、barrel 引用不存在的导出、死函数
- **`cls_fifthCircleClockMove`**：误用 power-radix API 的死函数，已删除
- 删除废弃生成器 `generateChordMeta.ts`（依赖已删除的 `CHORD_META`）

---

### 📦 依赖变更

- 移除 `tsup`（改用 Vite）
- 移除 `@types/power-radix`（死依赖）
- lodash 改用深路径导入（利于 treeshaking）

---

### 📚 文档

- 新增 `documents/` 分章节文档（9 个文件）：getting-started、note、interval、chord、scale、find、chord-formula、factory、advanced、radix
- README 精简为概览 + 文档导航
- 所有 API 文档经 tsx 实测验证

---

### 升级统计

- **213 个测试**（v2: 84 个）
- **tsc 0 错误**（v2: 8 个）
- 消费者打包体积降 **99%**

---

## [2.0.0] - 2026-06

music12 v2.0 全面重构。
