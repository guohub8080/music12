---
id: ts-002-v60-full-ts-pipeline-and-portdata
status: READY_FOR_REVIEW
owner: ts-exec
base_commit: a4ee6ef
platforms_required:
  - any
writable_paths:
  - ts-dev/**
  - typescript/**
  - test/**
  - documents/**
  - README.md
  - rust/src/data/**
  - go/data/**
readonly_specs:
  - AGENTS.md
  - spec/README.md
  - spec/01-core-concepts.md
  - spec/02-note-pianokey.md
  - spec/03-interval.md
  - spec/04-chord.md
  - spec/05-scale.md
  - spec/06-find.md
  - spec/07-key-signature.md
  - spec/08-data-pipeline.md
  - spec/09-engineering.md
  - spec/10-industrial-gaps.md
---

## 1. ORDER（仅 Planner / 人类可写，Worker 只读）

### 波次与并发说明

- **所属波次**：**Wave 2（TypeScript 全量数据管线、三层镜像架构、黄金向量与跨语言移植表先行实施单）**。
- **上游权威输入**：开工前**必须**先完整阅读 `spec/01..10` 以及 Wave 1 乐理审计报告 `dev_temp/authoritative-theory-audit.md`（由 `@theory-auditor` 核验产出的 45 唯一调式结构、`PROMETHEUS: "6-34A"` 修正、63 张可直接解析的 `scale-profiles.json5` 档案卡、第三层根音域防夺权规则与拼写测试向量）。
- **跨波次边界**：本单拥有 `rust/src/data/**` 与 `go/data/**` 写锁，负责把 `ts-dev/port/generatePortData.ts` 发射的 Rust/Go 原生静态表及配套 `rust/src/data/{types.rs,mod.rs}`、`go/data/{types.go,data_test.go}` 一次性同步到位，使 Wave 3 的 `rust-001` 与 `go-001` 无需再跑跨目录生成器即可独立编译施工（本单**绝不触碰** `rust/src/data/**` 之外的 `rust/**` 与 `go/data/**` 之外的 `go/**`）。

### 目标

一次性落地 `spec-002..006` 全部 TypeScript 权威实现与数据烘焙升级：建立 45 唯一 `ScaleMode` + 63 张 `ScaleProfile` 数据源，彻底废除三端 `scale-instances*`、`chord-instances` 与 `gen_nearest_chords.*` 冗余巨表，实现音阶（`ScaleMode → Scale → ScaleSpelling`）与和弦（`18 Skeleton/97 Formula → Chord → ChordSpelling`）100% 镜像对称的三层递进架构，收口 `findChord` 原位/低音真值与负音高正模、`T_ChordDisplayTarget` 零胶水直通、`findNotesInChords` + 7 档冷热 `findNotesInScales` 对偶反查，刷新两套跨语言黄金测试向量并发射最新 `rust/src/data/gen_*.rs` 与 `go/data/gen_*.go`，同步更新 `test/**`、`documents/**` 与 `README.md`。

### 施工规格与任务清单

- [x] **1. 重构调式数据源：45 唯一 `scale-modes.json5` + 新建 63 档案 `scale-profiles.json5`（`ts-dev/raw-static/**`）**：
  - 对照 `spec/05 §8` 与 `dev_temp/authoritative-theory-audit.md` Part A/B：
    - 修改 `ts-dev/raw-static/scale-modes.json5`：按客观 `intervalList` 去重收敛为 **45 个唯一结构 ID**（移除 8 组共 18 个同形条目：`IONIAN`, `AEOLIAN`, `YA_YUE_GONG..YU` 5 调、`QING_YUE_GONG..YU` 5 调、`YAN_YUE_GONG..YU` 5 调、`MIXOLYDIAN_FLAT6`）；主和弦性质字段正名为 `tonicQuality`（`"major" | "minor" | "halfdim7" | "dim7"`）；**将 `PROMETHEUS` 的 `forte` 由 `"6-34"` 修正为 `"6-34A"` 并修正其「自倒影」错误注释**（遵循本仓 `special-sets.json5` L28–29 手性类统一标代表素数形 `A` 的约定，其余 44 个结构与 `special-sets.json5` 117/117 条保持不变）；顺手修正 5 处源头部复制粘贴注释笔误（`ULTRAPHRYGIAN` 一级为小三和弦+减七而非减七和弦；五声 `SHANG` 缺 3、6 度，`JUE` 缺 2、5 度，`ZHI` 缺 3、7 度，`YU` 缺 2、6 度）；
    - 新建 `ts-dev/raw-static/scale-profiles.json5`：直接采用 `dev_temp/authoritative-theory-audit.md` Part B 已核验的 **63 张 `I_ScaleProfile` 档案卡**，每项含 `profileId`、`canonicalModeId`（归属 45 结构之一）、`cnName`、`system`（`western_tonal | western_modal | western_symmetric | chinese_pentatonic | chinese_yayue | chinese_qingyue | chinese_yanyue | world_other`）、古典上下行 `ascendingModeId` / `descendingModeId`（旋律小调/旋律大调）、以及有效度数的 `{ role, label?, tendencyTo? }`（6 种纯客观角色枚举 `"tonic" | "characteristic" | "leading" | "pillar" | "normal" | "passing"`，中国七声二变偏音统一为 `"passing"` 并配齐 `宫/商/角/徵/羽/清角/变徵/变宫/闰` `label` 与 1 半音解决目标 `tendencyTo`）。

- [x] **2. 彻底删除三端废弃实例生成器与静态实例包装文件（12 个必删文件 + 本地残留清理）**：
  - `git rm` / 删除以下 12 个文件：
    1. `ts-dev/generateScaleInstances.ts`
    2. `ts-dev/generateChordInstances.ts`
    3. `typescript/Scale/static/allScaleInstances.ts`
    4. `typescript/Scale/static/scale-instance-data.ts`
    5. `typescript/Scale/static/majorMinorScaleInstances.ts`
    6. `typescript/Chord/static/ALL_CHORD_INSTANCE_META.ts`
    7. `typescript/Chord/static/CHORD_INSTANCE_META_MAP.ts`
    8. `typescript/Chord/static/chord-instance-data.ts`
    9. `rust/src/data/gen_scale_instances.rs`
    10. `rust/src/data/gen_nearest_chords.rs`
    11. `go/data/gen_scale_instances.go`
    12. `go/data/gen_nearest_chords.go`
  - 同步删除废弃内部碎片文件：`typescript/Scale/static/scaleMetaUtils/getScaleMetaById.ts`、`typescript/Chord/cls/classFn/cls_getNotesList.ts`、`typescript/Find/notes/findNoteDegreeInScales.ts`，并清理 gitignore 目录 `static-data/` 下的旧 `chord-instances.json`、`scale-instances.json`、`scale-instances-major-minor.json` 防止脏文件假绿。

- [x] **3. 升级编译、哈希烘焙与独立校验管线（`ts-dev/**`，对齐 `spec/08`）**：
  - **`ts-dev/compileStaticData.ts`**：
    - `compileChordFormulas`：新增编译派生 `baseKeyMask`（以 `0` 为根的 12-bit 位掩码 `1 | ∑ (1 << (gap % 12))`）写入 `static-data/chord-formulas.json`；
    - `compileScaleModes` & 新增 `compileScaleProfiles`：编译产出 `static-data/scale-profiles.json`（63 张）与 `static-data/scale-modes.json`（45 条 1–7 度 7 槽对齐结构：`scaleModeId`, `name`, `tonicQuality`, `degreeIntervals` [槽 0 恒 `["p", 1]`], `degreeSemitones` [槽 0 恒 `0`], `semitones`, `notesNum`, `baseKeyMask`, `degreeAlterations` [槽 0 恒 `0`], `forte`, `tags`, `profileIds` [主档案排首]）；实现 `spec/08 §2 第 2 步` 规定的全部编译期强断言（45/45 结构唯一零碰撞、63 `profileId` 唯一且第 1 级恒 `"tonic"`、6 类角色枚举合法、中国七声 15 调式正音 `"pillar"` / 二变偏音 `"passing"` / `tendencyTo` 数学一致性校验）；
  - **`ts-dev/index.ts` & `ts-dev/build-all.ts`**：移除 `generateChordInstances` 与 `generateScaleInstances` 调用，统一走 9 张定义表编译 → `gen-base.ts` → `generateScaleHash.ts` → `bake.ts` (`K=3..7`) → `verify-hash.ts` 单进程纯函数构建链；
  - **`ts-dev/generateScaleHash.ts`**：按 `spec/06 §5.2` 精简 `static-data/scale-hash.json` 为纯第二层身份索引（**`126` 唯一键集** → `Array<{ rootPianoKeyId, rootPianoKeySymbol, scaleModeId }>`，精确覆盖 `45 × 12 = 540` 唯一读法，移除表内 `spellings` / `aliasModeIds`）；
  - **`ts-dev/decompose/{gen-base.ts,engine.ts,bake.ts,hash3-report.ts}`**：全链根音字段统一从 `pianoKeyIdRoot` / `pianoKeySymbolRoot` 迁移为 **`rootPianoKeyId` / `rootPianoKeySymbol`**，重新生成 `base-instances.json`、`static-data/chord-hash-{3..7}.json`、`filtered-{3..7}.json` 与 `hash{3..7}-report.md`；
  - **`ts-dev/decompose/verify-hash.ts` & `ts-dev/verify/{verifyScales.ts,verifyScaleModes.ts,proveNoDataLoss.ts,...}`**：适配 `rootPianoKeyId`、45 `ScaleMode` + 63 `ScaleProfile`、126 键集精简 `scale-hash.json` 以及三层 `ScaleSpelling` / `ChordSpelling` 对拍校验。

- [x] **4. 落地音阶与和弦镜像三层架构、查找原位真值、零胶水直通与对偶反查（`typescript/**`，严守 `spec/09 §3` `es-toolkit` 与 `I_/T_` 命名铁律）**：
  - **音阶三层架构（`typescript/ScaleMode/**` + `typescript/Scale/**` + `typescript/factory/getScale.ts`，对齐 `spec/05 §1–§10`）**：
    - 第一层 `ScaleMode`：导出 `T_ScaleModeId`（45）、`T_ScaleProfileId`（63）、`T_ScaleModeInput`（兼容 45 结构 ID、63 档案 ID 与 `"MELODIC_MINOR"` / `"MELODIC_MINOR_DESCENDING"` / `"MELODIC_MAJOR_ASCENDING"` 别名）、`T_ScaleTonicQuality`、`T_ScaleDegreeNum`、`T_ScaleDegreeRole`（6 值含 `"passing"`）、`T_ScaleSystem`、`I_ScaleModeMeta`、`I_ScaleDegreeProfile`、`I_ScaleProfile`，及 `resolveScaleModeId`、`getScaleProfiles`、`getScaleProfileById`、`getScaleModeByTags`、`getScaleModeMetaById`；
    - 第二层 `Scale`：`new Scale(rootPianoKeyId, modeOrProfileId)` 纯由 `(rootPianoKeyId + semi) % 12` 与 `rotate(mode.baseKeyMask, rootPianoKeyId)` 实时合成（越界抛 `RangeError`，未知调式抛 `ScaleError`；`getScale` 工厂未知调式抛 `FactoryError`）；公开 `rootPianoKeyId`, `scaleModeId`（恒为 45 唯一 ID）, `profileId`（激活的 63 档案 ID）, `mode`, `profile`, `profiles`, `modeName`, `tonicQuality`, `pianoKeyIds`, `pianoKeyIdsSorted`, `keyMask`, `degreeToPianoKeyId`, `pianoKeyIdToDegree`, `degreeAlterations`；升级 `getScaleDegreeChord3/7`（从该级 `rootKey` 起向上单调递增合成 MIDI `rootKey + 48 + ((pk - rootKey + 12) % 12)` 调用 `findChord`）与 `chord3OfDegreesList` / `chord7OfDegreesList`（按 `r.rootPianoKeyId === rootKey` 取首读法 `chordName`）；保留 `hasPianoKeyId`、`getDegreeByPianoKeyId`、`getDegreeAndAlter`、`getPianoKeyIdByDegree`（缺度抛 `ScaleError`）、`getAlterByDegree`、`getNoteByIntervalNum`；**彻底移除**旧第二层变音统计属性与方法（`naturalNotesNum`, `alteredNotesNum`, `sharpOrFlatNotesNum`, `doubleSharpOrFlatNotesNum`, `isTonicReplaced`, `simpleDescription`, `getAlterSum`, `getAlterTimesSum`, `getEqualRootNote`, 旧 `scale` 实例字段及旧 `getRootNote`/`getNoteByDegree`）；
    - 第三层 `ScaleSpelling`：导出 `I_ScaleDegreeNote`、`I_ScaleSpelling` 并在 `Scale` 上实现：
      - `getSpellings()`：枚举当前 `rootPianoKeyId` 下 **21 个 `|rootAlter| <= 1` 候选根音**（保留 `C♭` 大调 `-7♭`），剔除 `|alter| >= 3` 方案，**必须以 `isNormal` 标准根音（`!(whiteKey && rootAlter !== 0)`，即 17 个常规根音排在 `B♯/C♭/E♯/F♭` 之前）作为第 `0` 排序键**，再按 `① doubleAlteredNum → ② absAlterSum → ③ alteredNotesNum → ④ alterSum < 0` 排序，防止 `C♭ Lydian` 等异名白键根音篡夺 `getPreferredSpelling()`；
      - `getPreferredSpelling(prefer?: "flat" | "sharp")`；
      - `getSpelling(step: T_NoteStep, alter?: T_AlterValue)`：接受全部 **35 个 `|rootAlter| <= 2` 根音**，任一度 `|alter| >= 3`（如 `A♯ WHOLE_TONE`、`A♯ LYDIAN_SHARP2_SHARP6`、`G𝄪 LYDIAN`、`F♭ ALTERED`；注意 `G♯ LYDIAN` `max |alter|=2` 属合法理论调不报错！）或键位不符显式抛 `ScaleError` 并附同键合法等音建议；
  - **和弦三层架构（`typescript/ChordFormula/**` + `typescript/Chord/**`，对齐 `spec/04 §1–§8`）**：
    - 第一层 `I_ChordFormulaMeta` 补入 `baseKeyMask: number`；
    - 第二层 `Chord` 新增 `keyMask: number` 与 `degreeToPianoKeyId: Partial<Record<1 | T_ChordIntervalNum, number>>`；**彻底移除** `getRootNotes`、`getNotesList`、`simpleDescription`；升级 `chord.find(config?: I_FindChordConfig)` 为从 `rootPianoKeyId` 起向上单调递增合成 MIDI（`root + 48 + ((pk - root + 12) % 12)`）后调用 `findChord`；
    - 第三层 `ChordSpelling`：导出 `I_ChordDegreeNote`（**必须使用纯整数七进制八度进位 `octaveOffset = Math.floor((rootStepIndex + degree - 1) / 7)`**，严禁 `Math.round(-1/12)` 产出 `-0`！）、`I_ChordSpelling` 与纯函数 `spellingToNotes(spelling: I_ChordSpelling, rootOctave = 4): Note[]`，并在 `Chord` 上实现：
      - `getSpellings()`：**仅枚举当前 `rootPianoKeyId` 下的 17 个标准 `isNormal === true` 候选根音**（白键唯一自然根音，黑键一升一降，`97 × 17 = 1,649` 变体，彻底杜绝 `B♯dim7` / `F♭aug3` 篡夺 `Cdim7` / `Eaug3` 首选拼写），剔除 `|alter| >= 3` 方案后按 `① doubleAlteredNum → ② absAlterSum → ③ alteredNotesNum → ④ alterSum < 0` 排序；
      - `getPreferredSpelling(prefer?: "flat" | "sharp")`；
      - `getSpelling(step: T_NoteStep, alter?: T_AlterValue)`：接受全部 **35 个 `|rootAlter| <= 2` 根音**（`|alter| >= 3` 如 `F♭dim7` 或键位不符显式抛 `ChordError` 并附同键合法等音建议）；
  - **查找层、输出零胶水直通与对偶包含反查（`typescript/Find/**` + `typescript/index.ts`，对齐 `spec/06 §1–§10`）**：
    - `midiListToPianoKeys`、`getBassPianoKeyId`、`findChordWeighted` 统一使用非负正模 `((x % 12) + 12) % 12`；
    - `I_HashEntry` / `I_HashResult` / `I_BassReadingInput` / `restoreChord` / `restoreSet` 根音字段统一为 `rootPianoKeyId` / `rootPianoKeySymbol`；
    - `findChord(midiPitchList, config?: I_FindChordConfig)`：配置升级为 `{ isStrict?, rootPianoKeyId?, onlyRootPosition?, fallback? }`（`rootPianoKeyId` 非 `0..11` 整数抛 `RangeError`，退役 `rootNoteLocation`）；每条 `I_ChordFindResult` 直接输出 `bassPianoKeyId`、`isRootPosition`（`rootPianoKeyId === bassPianoKeyId`）、`isInversion`（`!isRootPosition`）；
    - `findPcset`：改为模块初始化期从 97 条 `chord-formulas` 的 `baseKeyMask` 位旋转 12 根音构建轻量内存池；
    - `T_ChordDisplayTarget` 零胶水直通：`I_FormatChordInput.skeletonId` 放宽为 `T_SkeletonId | null`，`formatChordSymbol` / `simplifyChord` / `formatChordDegree` 原生兼容 `Chord`、`I_FormatChordInput`（含 `I_ChordFindResult` / `I_HashResult` / `I_NotesInChordResult` / `I_ChromaChordCandidate` / `I_SimplifiedChord` 子类型）及 `I_ParsedChordSymbol`（`no_chord → "N.C."`, `unknown → "X"`, `power → power5`, `chord` 保留表外 `decorations` 与 `bassPianoKeyId`；`simplifyChord` 对无根哨兵抛 `ChordError("Cannot simplify non-chord sentinel symbol.")`）；
    - 新建 `typescript/Find/notes/findNotesInChords.ts`（`findNotesInChords`，支持 `scope: "skeletons" | "all"`、`formulaIds`、单音去自身根音、`includeOwnRoot`、`excludeRoots`、惰性 `chord` getter）与重写 `typescript/Find/notes/findNotesInScales.ts`（7 档 `T_ScaleScope` 单值或数组并集，默认 `"majorMinor"`，热度前置 540 条紧凑位掩码池、`scaleModeIds`、`excludeRoots`、`includeOwnRoot`、`limit` 短路退出、惰性 `scale` getter）；
    - 升级 `findByScaleHash`（读 126 键集精简 `scale-hash.json`，支持 7 档 `scope` / `scaleModeIds` / `excludeAsRoot`，惰性委托 `scale.getSpellings()`）与 `findScaleByDegreePositions`（支持 `scope` / `scaleModeIds`，`I_ScaleData.rootPianoKeyId` + `profileIds`）；**退役移除** `findNoteDegreeInAllScales`、`findNoteDegreeInScale`、`areNotesInScale` 及旧类型，同步全部 `index.ts` 导出。

- [x] **5. 刷新两套黄金向量、发射 Rust/Go 移植静态数据表并同步单测与文档（`ts-dev/gen-vectors.ts` + `ts-dev/port/generatePortData.ts` + `rust/src/data/**` + `go/data/**` + `test/**` + `documents/**` + `README.md`）**：
  - **`ts-dev/gen-vectors.ts`**：刷新 `test/vectors/golden-vectors.json`，并按 `spec/09 §6.4` 扩展生成 `test/vectors/api-v60-vectors.json`（覆盖全部 13 类 `fn`：`chordSkeleton`, `chordSpelling`, `parseChordSymbol`, `scaleProfile`, `scaleSpelling`, `findChord`, `findNotesInChords`, `findNotesInScales`, `formatChordSymbol`, `simplifyChord`, `formatChordDegree`, `scoreChroma`, `findChordWeighted`，完整纳入 `dev_temp/authoritative-theory-audit.md` Part C 权威用例：`Fm`, `Cdim7`, `F♯dim7`/`G♭dim7`, `A♭aug3`/`G♯aug3`, `C7♯9`, `F♭dim7` `|alter|>=3` 抛错，`G♯ LYDIAN` 合法理论调 `isTheoretical: true` vs `A♯ WHOLE_TONE` / `A♯ LYDIAN_SHARP2_SHARP6` / `G𝄪 LYDIAN` / `F♭ LOCRIAN_DOUBLE_FLAT7` `|alter|>=3` 抛错，以及 `B♯`/`C♭` 负 MIDI 正模回卷）；
  - **`ts-dev/port/generatePortData.ts` + `rust/src/data/**` + `go/data/**`**：
    - 移除 `genNearestChords` 与 `genScaleInstances`；
    - 升级 `genFormulas`（新增 `base_key_mask: u16` / `BaseKeyMask uint16` 及 `skeleton_id` / `triad_skeleton_id` / `is_skeleton` / `decorations`）、`genModes`（45 唯一 `ScaleModeData`：7 槽 `degree_intervals` / `degree_semitones`、`semitones`、`notes_num`、`base_key_mask`、`degree_alterations`、`tonic_quality`、`profile_ids`）、新增 **`genScaleProfiles`**（生成 `rust/src/data/gen_scale_profiles.rs` `SCALE_PROFILES` 与 `go/data/gen_scale_profiles.go` `ScaleProfiles`，承载 63 张档案卡与各度 `role`/`label`/`tendency_to`）、升级 `genChordHash`（`root_piano_key_id` / `root_piano_key_symbol` 与 `RootPianoKeyId` / `RootPianoKeySymbol`）、升级 `genScaleHash`（精简纯身份条目）；
    - **跨波次类型同步铁律**：同步更新 `rust/src/data/types.rs`（全部结构体与枚举补齐 `#[derive(Debug, Clone, Copy, PartialEq)]`，移除废弃 `NearestChordData` / `ScaleInstance` / `ScaleSpellingRow` / `ScaleDegreeSpelling`）、`rust/src/data/mod.rs`（移除 `gen_nearest_chords` / `gen_scale_instances`，导出 `SCALE_PROFILES`）以及 `go/data/types.go`（与 `go/data/data_test.go`），确保生成的数据模块内部自洽，并在下方 `RECEIPT` 中明确记录 `rust/src/data/types.rs` 与 `go/data/types.go` 的精确结构体变更说明供 Wave 3 `rust-001` / `go-001` 直接衔接；
    - 验证幂等：重跑 `build-all.ts`、`gen-vectors.ts`、`generatePortData.ts` 后 `git diff` 必须为零；
  - **`test/**` + `documents/**` + `README.md`**：更新全部单测与 `test/playground/**` 至 `v6.0` 新契约并补齐三层拼写、63 角色档案、7 档 `scope`、对偶反查、零胶水直通全覆盖测试；同步更新 `documents/01..10` 与 `README.md` 并用 `npx tsx` 实跑校验文档 TS 代码示例零报错。

### 明确不做（Non-goals）

- **不改** `spec/**`、`AGENTS.md`、`CHANGELOG.md`、`skills/**`；
- **不改** `rust/src/data/**` 以外的 `rust/**` 业务代码，也**不改** `go/data/**` 以外的 `go/**` 业务代码（由 Wave 3 `rust-001` 与 `go-001` 实施）。

### 验收门禁

- `exdevai verify ts` → rc=0（`pnpm typecheck` + `pnpm test` 全绿）
- `pnpm build` → rc=0
- `npx tsx ts-dev/verify/verifyChordFormulas.ts && npx tsx ts-dev/verify/verifyScales.ts` → rc=0
- 生成器幂等校验（重跑 `build-all.ts` + `gen-vectors.ts` + `generatePortData.ts` 后 `git status` 零新增差异）
- `exdevai check` → rc=0（6/6 全过，零 `es-toolkit` 违规、零 stub）
- `exdevai scope handoffs/active/ts-002-v60-full-ts-pipeline-and-portdata.md` → rc=0

### 决策边界

- 若发现 `spec/` 存在歧义或内部矛盾，禁止擅自修改 `spec/`，立即置 `status: BLOCKED` 并在 `RECEIPT` 写明等裁决。
- 严禁修改 `AGENTS.md` 或执行 `git push`；临时脚本一律放 `dev_temp/`（严禁写 `/tmp`）。

## 2. RECEIPT（仅 Worker 填报）

- **交付提交**：`0b3891b`
- **跨平台验收矩阵**：

| 平台 | 运行环境 | 验收 commit | 门禁结果 | 结论 |
|---|---|---|---|---|
| any | Linux x86_64, Node v22.23.5, Go 1.24.3, rustc 1.100.0 | `0b3891b` | `build-all.ts` rc=0 (9 表+126 键集/540 读法+3,223 键集 2,964 chord + 1,362 set 全量 round-trip)；`verifyChordFormulas` 1,504/1,504；`verifyScaleModes` 2,522/2,522；`verifyScales` 20,818/20,818；`proveNoDataLoss` 1,704/1,704；生成器字节级幂等 diff=0；`exdevai verify ts --full` 22 files / 568 tests PASS；`pnpm build` rc=0；`go -C go test ./data/...` 4/4 PASS；`rustc -D warnings` + `rustfmt --check` on `rust/src/data/` PASS；文档 TS 代码块 `npx tsx` 实跑 PASS；`exdevai check` 6/6 PASS | PASS |

- **写锁自检**：`exdevai scope handoffs/active/ts-002-v60-full-ts-pipeline-and-portdata.md` → `rc=0`（126 个实现变更路径全部落在写锁内）
- **产物与向量规模**：
  - `static-data/`：9 张定义表 + 6 张哈希表（已彻底清理旧 `chord-instances.json` / `scale-instances.json` / `scale-instances-major-minor.json`；`scale-modes.json` 45 唯一结构、`scale-profiles.json` 63 档案、`scale-hash.json` 126 键集 / 540 唯一读法、`chord-formulas.json` 97 条含 `baseKeyMask`）
  - `test/vectors/golden-vectors.json`：**2,040 条**
  - `test/vectors/api-v60-vectors.json`：**252 条**（完整覆盖全部 13 类 `fn`：`chordSkeleton`, `chordSpelling`, `parseChordSymbol`, `scaleProfile`, `scaleSpelling`, `findChord`, `findNotesInChords`, `findNotesInScales`, `formatChordSymbol`, `simplifyChord`, `formatChordDegree`, `scoreChroma`, `findChordWeighted`）
- **Wave 3 (`rust-001` / `go-001`) 静态数据层 Schema 变更交接说明**：
  - **已删除**：`rust/src/data/{gen_scale_instances.rs,gen_nearest_chords.rs}`、`go/data/{gen_scale_instances.go,gen_nearest_chords.go}`；同步移除 `NearestChordData`、`ScaleInstance`、`ScaleSpellingRow`、`ScaleDegreeSpelling`、`Spelling`、`SpellingNote`（及 Go `AlterCount`）。
  - **Rust (`rust/src/data/types.rs` + `rust/src/data/mod.rs`)**：全部类型补齐 `#[derive(Debug, Clone, Copy, PartialEq)]`（整数/枚举补 `Eq`/`Hash`），`mod.rs` 为 10 个 `gen_*` 模块加 `#[rustfmt::skip]` 并导出 `SCALE_PROFILES`：
    - `ChordFormulaData`：新增 `skeleton_id: &'static str`, `triad_skeleton_id: &'static str`, `is_skeleton: bool`, `decorations: &'static [(u8, &'static str)]`, `base_key_mask: u16`。
    - `ScaleModeData`（45 条）：`tonic_quality: &'static str`, `degree_intervals: [Option<IntervalRef>; 7]`（槽 0 恒 `Some(p,1)`）, `degree_semitones: [Option<u8>; 7]`（槽 0 恒 `Some(0)`）, `semitones: &'static [u8]`, `notes_num: u8`, `base_key_mask: u16`, `degree_alterations: [Option<i8>; 7]`（槽 0 恒 `Some(0)`）, `forte: &'static str`（`PROMETHEUS` 已修正为 `"6-34A"`）, `tags: &'static [&'static str]`, `profile_ids: &'static [&'static str]`（主档案排首）。
    - 新增 `ScaleDegreeRole { Tonic, Characteristic, Leading, Pillar, Normal, Passing }`、`ScaleDegreeProfileData { degree: u8, role: ScaleDegreeRole, label: Option<&'static str>, tendency_to: Option<u8> }`、`ScaleProfileData { profile_id, canonical_mode_id, cn_name, system, description: Option<&'static str>, ascending_mode_id: Option<&'static str>, descending_mode_id: Option<&'static str>, degrees: &'static [ScaleDegreeProfileData] }` 与 `SCALE_PROFILES: &[ScaleProfileData]`（63 条）。
    - `HashEntry`：根音字段正名为 `root_piano_key_id: u8`, `root_piano_key_symbol: &'static str`。
    - `ScaleHashEntry`（126 键集 / 540 读法）：精简为 `{ root_piano_key_id: u8, root_piano_key_symbol: &'static str, scale_mode_id: &'static str }`。
  - **Go (`go/data/types.go` + `go/data/data_test.go`)**：与 Rust 完全镜像对齐（`go test ./data/...` 已 4/4 通过）：
    - `ChordFormulaData`：新增 `SkeletonId`, `TriadSkeletonId`, `IsSkeleton`, `Decorations map[int]string`, `BaseKeyMask uint16`。
    - `ScaleModeData`（45 条）：`TonicQuality string`, `DegreeIntervals [7]IntervalRef`, `DegreeSemitones [7]int`（`-1` 表示缺度）, `Semitones []int`, `NotesNum int`, `BaseKeyMask uint16`, `DegreeAlterations [7]int`（缺度槽置 `0`，以 `DegreeSemitones[i] < 0` 判缺度）, `Forte string`, `Tags []string`, `ProfileIds []string`。
    - 新增 `ScaleDegreeRole` 常量（`RoleTonic`/`RoleCharacteristic`/`RoleLeading`/`RolePillar`/`RoleNormal`/`RolePassing`）、`ScaleDegreeProfileData { Degree int, Role ScaleDegreeRole, Label string, TendencyTo int }`（`TendencyTo == 0` 表示无倾向目标）、`ScaleProfileData` 与 `ScaleProfiles`（63 条）。
    - `HashEntry`：根音字段正名为 `RootPianoKeyId int`, `RootPianoKeySymbol string`。
    - `ScaleHashEntry`（126 键集 / 540 读法）：精简为 `{ RootPianoKeyId int, RootPianoKeySymbol string, ScaleModeId string }`。
- **待裁决 / 阻塞项**：无。
- **建议上游同步的规则或 Spec 变更**：无（全部实现与 `spec/01..10` 及 `dev_temp/authoritative-theory-audit.md` 100% 一致）。

