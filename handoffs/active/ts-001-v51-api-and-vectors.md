---
id: ts-001-v51-api-and-vectors
status: READY_FOR_REVIEW
owner: worker-ts001
base_commit: a351a9b
depends_on:
  - spec-001-v51-api-and-rust-contract
platforms_required:
  - any
writable_paths:
  - ts-dev/**
  - static-data/**
  - typescript/**
  - test/**
  - package.json
  - exdevai.toml
readonly_specs:
  - AGENTS.md
  - spec/README.md
  - spec/01-core-concepts.md
  - spec/04-chord.md
  - spec/06-find.md
  - spec/07-key-signature.md
  - spec/09-engineering.md
  - spec/10-industrial-gaps.md
---

## 1. ORDER（仅 Planner / 人类可写，Worker 只读）

### 波次与并发说明

- **所属波次**：**Stage 2（TypeScript 先行实施单，当前 `status: DRAFT`，待 `spec-001` 结单后唯一自动解锁）**。
- **施工顺序契约**：严格执行 **先改 `spec/` → 再动 TypeScript 与数据烘焙 → 最后动 Rust 和 Golang**；本单只动 `ts-dev/**`、`static-data/**`、`typescript/**`、`test/**`、`package.json`、`exdevai.toml`，**绝不触碰** `rust/**` 与 `go/**`。

### 目标

严格按 `spec/01 §4.2`、`spec/04 §1–§9`、`spec/06 §9–§10` 与 `spec/09 §6.4` 定稿规范，完成 `music12 v6.0.0` 的 **18 骨架 + 装饰双射模型**（对新建入口隐藏 97 预置词表）、数据源 12 个 ID 规范化与双射元数据重烘焙、TypeScript 权威实现（重构 `Chord`、`Chord.fromSymbol`、`parseChordSymbol`、`formatChordSymbol`、`simplifyChord`、`formatChordDegree`、`scoreChroma`、`findChordWeighted`）、清零 3 处历史 TS lint 并移除 `exdevai.toml` 临时豁免，最后刷新 `test/vectors/golden-vectors.json` 与生成 `test/vectors/api-v60-vectors.json` 黄金向量。

### 施工规格与任务清单

- [x] **1. `v6.0` 数据源 12 处规范化、骨架双射编译与全量重烘焙（`ts-dev/**` + `static-data/**` + `deriveTags.ts` + `package.json`）**：
  - 将 `package.json` 版本推进为 `"6.0.0"`；
  - 按 `spec/04 §5.3` 修改 `ts-dev/raw-static/chord-formulas.json5`：统一改名 12 个 ID（六和弦家族 4 个：`maj3add6→maj6`, `min3add6→min6`, `maj3add6add9→maj6add9`, `min3add6add9→min6add9`，并将 `dom7add6.$base` 修正为 `"dom7"`；其余 8 个：`add2→maj3add2`, `madd2→min3add2`, `add#11→maj3add#11`, `madd#11→min3add#11`, `6sus2→sus2add6`, `6sus4→sus4add6`, `7add13→dom7add13`, `augmaj7→maj7#5`），并将 `maj3b5.scoreDisplay` 改为 `"(b5)"`、`maj7.scoreDisplay` 改为 `"maj7"`；
  - 在编译器中注入 `skeletonId`、`triadSkeletonId`、`isSkeleton`、`decorations` 派生字段并断言 97/97 双射零碰撞；
  - 同步更新 `ts-dev/raw-static/bake-rules.json5` 旧 ID 引用，修复 `deriveTags.ts` 使 `maj3add2` / `min3add2` 携带 `"add"` 标签；
  - 重跑 `npx tsx ts-dev/build-all.ts` 与 `ts-dev/verify/verifyScales.ts`（含穷举过滤报告幂等刷新）；**本阶段不跑** `ts-dev/port/generatePortData.ts`。
- [x] **2. 重构 `Chord` 类与 `getChord` 工厂为 18 骨架模型（隐藏 97 预置词表）**：
  - `new Chord(root, skeletonId: T_SkeletonId)` 与 `getChord(step, alter, skeletonId: T_SkeletonId)` **只接受 18 个 `T_SkeletonId`**；
  - 实现变长 `.set(...inputs)`、三度叠置 `.ext(9 | 11 | 13)`、`.setOmit(...degrees)`、`.unset(...degrees)`、`.clearDecorations()`、`.toSkeleton()`（18 功能骨架）、`.toTriadSkeleton()`（6 根基骨架）与 `Chord.fromSymbol(symbol)`；
  - 通过内部 O(1) 双射表实现 `matchedFormulaId`、`cnName`、`scoreSymbol` 自动认亲，并修复 `min9`/`min13` 动态括号记谱 Bug；`restoreChord` 走包内私有解包函数。
- [x] **3. 实现和弦符号四阶段组合式解析器（`parseChordSymbol` + `parsedChordToChord`）**：
  - 按 `spec/04 §9` 收敛至 `(skeletonId, decorations, formulaId)`，支持 Harte 方言、流行/爵士记谱、内部公式名、`C5`、`N.C.`、`X` 未知哨兵、模糊 `alt` 报错。
- [x] **4. 实现输出层与 Chroma 连续权重打分（`formatChordSymbol` / `simplifyChord` / `formatChordDegree` / `scoreChroma` / `findChordWeighted`）**：
  - 按 `spec/06 §9–§10` 完整落地（`simplifyChord` Level 2 对齐 18 `skeletonId`、Level 3 对齐 6 `triadSkeletonId`）。
- [x] **5. 全库 TS 类型命名规范化（`I_PascalCase` / `T_PascalCase`）、清零历史 TS lint、更新单测并生成黄金向量（`typescript/**` + `test/**` + `exdevai.toml`）**：
  - 按 `spec/09 §3.8` 一步到位统一历史导出类型名：`INoteDegree→I_NoteDegree`、`ChordTag→T_ChordTag`、`T_ChordFormulaID→T_ChordFormulaId`、`t_scaleMode→T_ScaleMode`、`t_scaleModeObj→I_ScaleModeObj`、`t_scaleIntervalPanel→I_ScaleIntervalPanel`、`t_scaleNotesPanel→I_ScaleNotesPanel`、`t_modeMetaObj→I_ModeMetaObj`、`t_NotesListItem→I_NotesListItem`、`t_fifthCircle→I_FifthCircle`、`I_ChordIntervalNum→T_ChordIntervalNum`；
  - 修复 `findPcset.ts:106` 与 `findByHash.ts:100,104` 并移除 `exdevai.toml` 中的临时 `exclude`；
  - 刷新 `test/vectors/golden-vectors.json` 并生成 `test/vectors/api-v60-vectors.json`（≥ 120 条，覆盖骨架双射与剥离）。

### 明确不做（Non-goals）

- **不改** `spec/**`、`rust/**`、`go/**`、`AGENTS.md`。

### 验收门禁

- `exdevai verify ts` → rc=0（`pnpm typecheck` + `pnpm test` 全绿）
- `npx tsx ts-dev/verify/verifyScales.ts` → rc=0
- `exdevai check` → rc=0
- `exdevai scope handoffs/active/ts-001-v51-api-and-vectors.md` → rc=0

### 决策边界

- 若实现中发现 `spec/` 存在歧义或内部矛盾，禁止擅自改 `spec/`，立即置 `status: BLOCKED` 在 `RECEIPT` 写明等裁决。
- 严禁修改 `AGENTS.md` 或执行 `git push`；临时文件一律放 `dev_temp/`。

## 2. RECEIPT（仅 Worker 填报）

- **交付提交**：`0b04fd9`
- **跨平台验收矩阵**：

| 平台 | 运行环境 | 验收 commit | 门禁结果 | 结论 |
|---|---|---|---|---|
| any | `linux/amd64` | `0b04fd9` | `exdevai verify ts` (22 files / 533 tests) / `verifyChordFormulas` (1407/1407) / `verifyScales` (16862/16862) / `pnpm build` / `exdevai check` / `exdevai scope` → `rc=0` | PASS |

- **写锁自检**：`exdevai scope handoffs/active/ts-001-v51-api-and-vectors.md` → `rc=0`（68 个变更文件全部位于 `writable_paths` 内）
- **待裁决 / 阻塞项**：无（Stage 2 TypeScript 权威实现、18 骨架双射重烘焙、全库 `I_PascalCase`/`T_PascalCase` 导出类型规范化及 175 条 `api-v60-vectors.json` + 2252 条 `golden-vectors.json` 已全部验证通过；经人类确认后可执行 `exdevai handoff close ts-001-v51-api-and-vectors --unlock-dependents --refresh-dependents` 进入 Stage 3 Rust 与 Golang 移植）。
- **建议上游同步的规则或 Spec 变更**：
  - 待 Stage 3（`rust-001`、`go-001`）收官时，可单独签发文档收尾单更新根 `AGENTS.md` / `README.md` 中的旧 `v5` 公式 ID 示例。
