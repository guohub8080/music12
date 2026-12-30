---
id: go-001-v60-data-and-api-parity
status: READY_FOR_REVIEW
owner: go-exec
base_commit: "61afa5c"
depends_on:
  - ts-002-v60-full-ts-pipeline-and-portdata
platforms_required:
  - any
writable_paths:
  - go/**
readonly_specs:
  - AGENTS.md
  - spec/README.md
  - spec/01-core-concepts.md
  - spec/04-chord.md
  - spec/05-scale.md
  - spec/06-find.md
  - spec/07-key-signature.md
  - spec/08-data-pipeline.md
  - spec/09-engineering.md
  - spec/10-industrial-gaps.md
  - test/vectors/golden-vectors.json
  - test/vectors/api-v60-vectors.json
  - handoffs/archive/ts-002-v60-full-ts-pipeline-and-portdata.md
---

## 1. ORDER（仅 Planner / 人类可写，Worker 只读）

### 波次与并发说明

- **所属波次**：**Wave 3（Golang `/go/v6` 全量移植、CLI 升级与黄金向量对拍单，在 Wave 2 `ts-002` 刷新 `go/data/**` 与两套黄金测试向量落盘后认领施工）**。
- **并行约束**：与同波次 `rust-001-ergonomics-error-prelude-serde`（写锁 `rust/**`）写锁 100% 不相交，可完全并行施工；`go/data/gen_*.go`（已删 `gen_scale_instances.go` 与 `gen_nearest_chords.go`，新增 `gen_scale_profiles.go`）已由 `ts-002` 生成就绪，**禁止**重跑跨目录 `generatePortData.ts` 以免触碰 `rust/src/data/**`。

### 目标

严格遵循 `spec/04`、`spec/05`、`spec/06` 与 `spec/09 §6.1, §6.3–§6.4` 定稿契约，将 Go 模块升级为 `github.com/guohub8080/music12/go/v6`（维持纯标准库零第三方依赖），1:1 移植和弦三层镜像架构（18 `SkeletonId` → `Chord` → `ChordSpelling` + 四阶段 `ParseChordSymbol`）、音阶三层架构（45 `ScaleMode` + 63 `ScaleProfile` → `Scale` → `ScaleSpelling`）、查找原位/低音真值、对偶包含关系反查（`FindNotesInChords` + 7 档 `ScaleScope` `FindNotesInScales`）、输出零胶水直通格式化与 `ScoreChroma` / `FindChordWeighted`，同步升级 `go/cmd/music12` JSON CLI，并通过 `golden-vectors.json` 与 `api-v60-vectors.json` 全量 13 类黄金向量零偏差对拍。

### 施工规格与任务清单

- [x] **1. Go 模块路径升级至 `/go/v6` 与静态数据层衔接（`go/go.mod` + `go/**` + `go/data/`，对齐 `spec/09 §6.1, §6.3`）**：
  - 将 `go/go.mod` 模块路径由 `github.com/guohub8080/music12/go/v5` 更新为 `github.com/guohub8080/music12/go/v6`（零第三方依赖），全量替换 `go/**` 各子包与测试中的内部 import 为 `github.com/guohub8080/music12/go/v6/...`；
  - 核验 `go/data/types.go`、`go/data/data_test.go` 与 `ts-002` 生成的 `go/data/gen_*.go`（确认 `gen_scale_instances.go` 与 `gen_nearest_chords.go` 已移除，新增 `gen_scale_profiles.go`）。

- [x] **2. 和弦三层镜像架构（18 `SkeletonId` → `Chord` → `ChordSpelling`）与四阶段符号解析器（`go/chord` + `go/chordformula` + `go/factory`，对齐 `spec/04 §1–§9` + `spec/09 §6.3`）**：
  - 公开 18 个 `SkeletonId` 与 6 个 `TriadSkeletonId` 类型常量、`IsSkeletonId`、`DecomposeIntervalPanel`、`DeriveSkeleton`、`DeriveTags`（含 `maj3add2`/`min3add2` 的 `"add"` 标签）；
  - **第二层 `Chord`**：`chord.New(root int, skeleton SkeletonId) (*Chord, error)` 与 `factory.GetChord(step string, alter int, skeleton chord.SkeletonId) (*chord.Chord, error)` **严格只接收 18 个 `SkeletonId`**（对新建入口隐藏 97 预置词表）；实现 `Set(...any)`（顺序无关，同度冲突返回 `error`）、`Ext(extension int)`（`9|11|13`，纯三音/挂留骨架调用返回 `error`）、`SetSus(susNum int)`、`SetOmit(...int)`、`Unset(...int)`、`ClearDecorations()`、`ToSkeleton()`、`ToTriadSkeleton()`、`MatchedFormulaId()`、`ScoreSymbol()`、`CnName()`、`KeyMask()`、`DegreeToPianoKeyId()`、以及从 `RootPianoKeyId` 起向上单调递增合成 MIDI 的 `Find(...)`；**彻底移除**旧第二层盲拼方法（`GetNotesList` / `GetRootNotes` / `SimpleDescription`）；
  - **第三层 `ChordSpelling`**：定义 `ChordDegreeNote`（含整数七进制进位 `OctaveOffset = (rootStepIdx + degree - 1) / 7`）与 `ChordSpelling`（`RootStep`, `RootAlter`, `Notes`, `DegreeNotes`, `NaturalNotesNum`, `AlteredNotesNum`, `SingleAlteredNum`, `DoubleAlteredNum`, `AlterSum`, `AbsAlterSum`, `IsTheoretical`, `EnharmonicRoot`）；在 `Chord` 上实现 `GetSpellings() []ChordSpelling`（**枚举 17 个 `IsNormal` 标准根音**）、`GetPreferredSpelling(prefer string) ChordSpelling`（默认 `"flat"`）、`GetSpelling(step string, alter *int) (ChordSpelling, error)`（**接受全部 35 个 `|rootAlter| <= 2` 根音**，键位不符或任一度触发 `|alter| >= 3` 返回 `error` 并附同键合法等音建议）及 `SpellingToNotes(spelling ChordSpelling, rootOctave int) ([]*note.Note, error)`；
  - **四阶段组合式解析器**：实现 `ParseChordSymbol(symbol string) (ParsedChordSymbol, error)`、`ParsedChordToChord(parsed ParsedChordSymbol) (*Chord, error)`、`FromSymbol(symbol string) (*Chord, error)`（完整支持 Harte 25 shorthand + 度数低音、Pop/Jazz Unicode 与括号修饰词流、97 规范公式 ID、`C5` `power`、`N.C.` `no_chord`、`X` `unknown`、模糊 `alt` 报错）。

- [x] **3. 音阶三层架构（45 `ScaleMode` + 63 `ScaleProfile` → `Scale` → `ScaleSpelling`）（`go/scalemode` + `go/scale` + `go/factory`，对齐 `spec/05 §1–§10` + `spec/09 §6.3`）**：
  - **第一层 `go/scalemode`**：消费 `data.ScaleModes`（45 唯一结构，7 槽 `DegreeIntervals` / `DegreeSemitones` / `BaseKeyMask`）与 `data.ScaleProfiles`（63 张档案卡），公开 `ScaleDegreeRole` 常量（`RoleTonic, RoleCharacteristic, RoleLeading, RolePillar, RoleNormal, RolePassing`）、`ScaleSystem`、`ScaleModeMeta`、`ScaleProfile`、`ScaleDegreeProfile`、`ResolveScaleModeId`、`GetScaleProfiles`、`GetScaleProfileById`、`MetaById`、`ByTags`（兼容 45 结构 ID、63 档案 ID 与 `"MELODIC_MINOR"` / `"MELODIC_MINOR_DESCENDING"` / `"MELODIC_MAJOR_ASCENDING"` 便利别名）；
  - **第二层 `go/scale`**：`scale.New(root int, modeOrProfileId string) (*Scale, error)`（及 `NewScale`、`factory.GetScale`）纯模 12 加法与 `keymask.Rotate` 实时合成（零 `gen_scale_instances` 依赖）；公开 `RootPianoKeyId`、`ScaleModeId`（恒为 45 唯一 ID）、`ProfileId`（63 档案 ID）、`Mode`、`Profile`、`Profiles`、`ModeName`、`TonicQuality`、`PianoKeyIds`、`PianoKeyIdsSorted`、`KeyMask`、`DegreeToPianoKeyId`、`PianoKeyIdToDegree`、`DegreeAlterations`、度数查询、跨八度 `GetNoteByIntervalNum`、递增 MIDI 顺阶和弦 `GetScaleDegreeChord3/7` 及 `Chord3OfDegreesList` / `Chord7OfDegreesList`；移除旧第二层变音统计属性与方法（`NaturalNotesNum`, `AlteredNotesNum`, `SimpleDescription`, `GetAlterSum` 等）；
  - **第三层 `ScaleSpelling`**：定义 `ScaleDegreeNote` 与 `ScaleSpelling`，实现 `GetSpellings() []ScaleSpelling`（**枚举 21 个 `|rootAlter| <= 1` 根音并以 `IsNormal` 标准根音优先作为第 0 排序键**）、`GetPreferredSpelling(prefer string) ScaleSpelling`、`GetSpelling(step string, alter *int) (ScaleSpelling, error)`（接受全部 35 个 `|rootAlter| <= 2` 根音，任一度 `|alter| >= 3` 返回 `error` 并附同键合法等音建议）。

- [x] **4. 查找原位真值、对偶包含关系反查、输出层零胶水直通与 Chroma 打分引擎（`go/find`，对齐 `spec/06 §1–§10` + `spec/09 §6.3`）**：
  - 非负正模 `((x % 12) + 12) % 12`；`FindConfig` 升级为 `{ IsStrict bool; RootPianoKeyId *int; OnlyRootPosition bool; Fallback string }`（退役 `RootNoteLocation`）；`ChordFindResult` 统一 `RootPianoKeyId` / `RootPianoKeySymbol` 并直接注入 `BassPianoKeyId int`、`IsRootPosition bool`、`IsInversion bool`；`pcset.go` 移除对 `data.NearestChords` 的依赖，直接从 `data.ChordFormulas` 位旋转 `BaseKeyMask` 12 根音构建内存池；
  - 实现对偶包含关系反查 `FindNotesInChords`（支持单音或切片输入、`Scope: "skeletons" | "all"` 默认 `"skeletons"` 18 骨架 + `power5`、`FormulaIds`、单音去自身根音、`IncludeOwnRoot`、`ExcludeRoots`）与支持 7 档 `ScaleScope` 常量（`ScopeMajor, ScopeMinor, ScopeMajorMinor, ScopeDiatonic, ScopeWestern, ScopePentatonic, ScopeAll` 及切片并集，默认 `ScopeMajorMinor`，540 条热度前置位掩码池 + `Limit` 短路退出）的 `FindNotesInScales`；升级 `FindByScaleHash`（消费精简 `data.ScaleHash`，支持 `ScaleScope` 并委托 `Scale.GetSpellings()`）与 `FindScaleByDegreePositions`（`RootPianoKeyId` + `ScaleScope`）；**退役删除** `FindNoteDegreeInAllScales`、`FindNoteDegreeInScale`、`AreNotesInScale`；
  - 实现输出层 `FormatChordSymbol`、`SimplifyChord`（Level 0–3 对齐 18 `SkeletonId` / 6 `TriadSkeletonId`，无根哨兵返回 `error`）、`FormatChordDegree`（Roman/Nashville，`delta=6` 三全音性质分流），通过统一接口或适配方法支持 `*chord.Chord`、`FormatChordInput`、`ChordFindResult`、`HashResult`、`NotesInChordResult`、`ChromaChordCandidate`、`SimplifiedChord`、`chord.ParsedChordSymbol` 零胶水直传；
  - 实现 `ScoreChroma` 与 `FindChordWeighted`（5 档预设默认 `"standard51"`，5 级并列决胜序与 TS 100% 一致）。

- [x] **5. 升级 `go/cmd/music12` JSON CLI 与全量黄金向量对拍测试（`go/cmd/music12/**` + `go/**/*_test.go`）**：
  - 将 `go/cmd/music12/main.go` 中 `cliVersion` 升级为 `"6.0.0"`，全面升级 CLI 子命令与输出结构：
    - `chord` 域：`chord create` 升级为 `--skeleton`（18 骨架，支持 `--set`、`--ext`、`--omit`、`--sus`、`--spellings`）；`chord find` 将 `--root-location` 升级为 `--root` 并新增 `--only-root-position`（输出 `bassPianoKeyId`, `isRootPosition`, `isInversion`）；新增 `chord parse`、`chord format`、`chord simplify`、`chord degree`、`chord spellings`、`chord notes-in`（`FindNotesInChords`）、`chord chroma` / `chord find-weighted`；
    - `scale` 域：`scale create` 适配第二层客观琴键 + `profileId`/`tonicQuality`/`keyMask`（可选 `--spellings`）；新增 `scale profiles`（查询 63 档案卡与音级角色 `role`/`label`/`tendencyTo`）与 `scale spellings`（第三层 `GetSpellings` / `GetSpelling`）；将 `scale notes-in` 统一至 7 档 `--scope` 的 `FindNotesInScales`（移除已退役 `AreNotesInScale` / `FindNoteDegreeInAllScales` / `GetAlterSum` 调用），同步 `scale by-degrees` 字段名 `rootPianoKeyId` 与顶层 `constants` 命令（18 骨架 + 97 公式 + 45 调式结构 + 63 调式档案）；
    - 更新 `go/cmd/music12/{main_test.go,qa_test.go}`；
  - 新增/更新黄金向量对拍测试：加载 `../test/vectors/golden-vectors.json` 与 `../test/vectors/api-v60-vectors.json` 覆盖全部 13 类 `fn`（含 `expectError` 与 `1e-6` 浮点容差 + 候选顺序 100% 一致），确保 `exdevai verify go` 全绿。

### 明确不做（Non-goals）

- **不改** `typescript/**`、`ts-dev/**`、`rust/**`、`spec/**`、`test/**`、`documents/**`、`AGENTS.md`、`skills/**`（`skills/music12/SKILL.md` 留归 Wave 4 `release-001` 统一收口）。

### 验收门禁

- `exdevai verify go` → rc=0（`go vet ./...` + `go test -count=1 ./...` 全绿）
- `exdevai check` → rc=0
- `exdevai scope handoffs/active/go-001-v60-data-and-api-parity.md` → rc=0

### 决策边界

- 行为分歧严格以 **TS 实测与两套黄金向量** 为最高裁决；若发现黄金向量或 `go/data/gen_*.go` 数据异常需改上游 TS，禁止越界，立即置 `status: BLOCKED` 并在 `RECEIPT` 写明等上游修复。
- 严禁修改 `AGENTS.md` 或执行 `git push`；临时文件一律放 `dev_temp/`（严禁写 `/tmp`）。

## 2. RECEIPT（仅 Worker 填报）

- **交付提交**：`142d3a2`
- **跨平台验收矩阵**：

| 平台 | 运行环境 | 验收 commit | 门禁结果 | 结论 |
|---|---|---|---|---|
| any | Linux x86_64, Go 1.27.0 (`go/go.mod` `github.com/guohub8080/music12/go/v6`, 零第三方依赖) | `142d3a2` | `exdevai verify go` rc=0 (`go vet ./...` 87ms OK + `go test -count=1 ./...` 16/16 包全绿 599ms)；`gofmt -l go/ \| grep -v gen_` 零未格式化文件；`golden-vectors.json` 2,040/2,040 PASS + `api-v60-vectors.json` 252/252 PASS（全部 13 类 `fn` + `expectError` + `1e-6` 容差）；`go build ./cmd/music12` + `music12 version` → `6.0.0`；`exdevai check` 6/6 PASS | PASS |

- **写锁自检**：交付提交 `142d3a2` 仅改动 57 个路径且 100% 落在 `go/**` 写锁内（预提交钩子 `暂存区写锁自检通过: 57 个已暂存路径`；`base_commit=61afa5c..HEAD` 范围另含同波次并行工单 `rust-001` 的已验证提交 `a2ebdee` 的 37 个 `rust/**` 路径及工作区未暂存的仓库根 `Cargo.lock`）。
- **交付摘要**：
  - **模块与基础层**：`go/go.mod` 升级至 `github.com/guohub8080/music12/go/v6`（零第三方依赖），全仓库 `/go/v5` 导入清零；修复 `pianokey.FromPitchInt` 负音高正模整除；补齐 `note.SemitoneMove` 与 `interval.GetNoteByInterval`。
  - **和弦三层镜像与四阶段解析**：`go/chordformula/{skeleton.go,chordformula.go,derive_tags.go}` 与 `go/chord/{skeleton.go,chord.go,spelling.go,parse.go,hashfind.go}` 落地 18 `SkeletonId` / 6 `TriadSkeletonId`、`DecomposeIntervalPanel` / `DeriveSkeleton` / `MatchFormulaBySkeleton`（97/97 双射零冲突）、`DeriveTags`（含 `maj3add2`/`min3add2` `"add"` 标签）、严格 18 骨架构造 `chord.New` & `factory.GetChord`、`Set(...any)`/`Ext(9|11|13)`/`SetSus(2|4)`/`SetOmit`/`Unset`/`ClearDecorations`/`ToSkeleton`/`ToTriadSkeleton`/`KeyMask`/`DegreeToPianoKeyId`/递增 MIDI `Find`；第三层 `ChordSpelling`（17 常规根 + 35 全根 + 整数 `OctaveOffset` + `|alter|>=3` 报错附等音建议 + `SpellingToNotes`）；四阶段 `ParseChordSymbol` / `ParsedChordToChord` / `FromSymbol`。
  - **音阶三层架构**：`go/scalemode/{scalemode.go,groups.go}` 与 `go/scale/{scale.go,spelling.go}` 消费 45 `ScaleModes` + 63 `ScaleProfiles`，落地 `ScaleDegreeRole` / `ScaleSystem` / `ResolveScaleModeId` / `GetScaleProfiles` / `GetScaleProfileById`；零巨表模 12 实时合成 `scale.New`（递增 MIDI 顺阶和弦，移除旧第二层变音统计）；第三层 `ScaleSpelling`（21 候选 `isNormal` 首位排序 + 35 全根 + `|alter|>=3` 报错附等音建议）。
  - **查找、对偶反查、输出直通与 Chroma 打分**：`go/find/{find.go,pcset.go,restore.go,bass.go,piano_key_input.go,scale_scope.go,scalehash.go,notes_chords.go,notes.go,format.go,chroma.go}` 落地正模 `((x%12)+12)%12`、`FindConfig` + 客观 `BassPianoKeyId`/`IsRootPosition`/`IsInversion`、零 `NearestChords` 的 `FindPcset`、`FindNotesInChords` + 7 档 `ScaleScope` 540 条热点前置池 `FindNotesInScales` + 精简 `FindByScaleHash`（惰性 `Scale()`/`Spellings()`）与 `FindScaleByDegreePositions`（退役旧碎片查询函数）；`ChordDisplayTarget` 零胶水直通 `FormatChordSymbol` / `SimplifyChord` / `FormatChordDegree`；`ScoreChroma` / `FindChordWeighted`（5 档预设默认 `standard51` + 5 级并列决胜序）。
  - **CLI v6.0.0 与 2,292 条黄金向量对拍**：`go/cmd/music12/` 升级 `cliVersion = "6.0.0"`，新增 `chord parse/format/simplify/degree/spellings/notes-in/chroma/find-weighted` 与 `scale spellings/profiles/notes-in` 等全部 v6 子命令并同步 `constants`（18/97/45/63）及测试题库；新增 `go/vectors_test.go` 完整对拍 `golden-vectors.json`（2,040/2,040）与 `api-v60-vectors.json`（252/252，全部 13 类 `fn`）。
- **待裁决 / 阻塞项**：无。
- **建议上游同步的规则或 Spec 变更**：无（同 `rust-001` 所注，仓库根 `Cargo.lock` 待 Wave 4 `release-001` 统一收口）。
