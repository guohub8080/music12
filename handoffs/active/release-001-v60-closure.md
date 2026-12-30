---
id: release-001-v60-closure
status: READY_FOR_REVIEW
owner: release-exec
base_commit: f0e804d
depends_on:
  - ts-002-v60-full-ts-pipeline-and-portdata
  - rust-001-ergonomics-error-prelude-serde
  - go-001-v60-data-and-api-parity
platforms_required:
  - any
writable_paths:
  - AGENTS.md
  - CHANGELOG.md
  - README.md
  - Cargo.lock
  - documents/**
  - skills/**
readonly_specs:
  - spec/README.md
  - spec/01-core-concepts.md
  - spec/04-chord.md
  - spec/05-scale.md
  - spec/06-find.md
  - spec/08-data-pipeline.md
  - spec/09-engineering.md
  - spec/10-industrial-gaps.md
  - go/cmd/music12/main.go
  - handoffs/archive/ts-002-v60-full-ts-pipeline-and-portdata.md
  - handoffs/archive/rust-001-ergonomics-error-prelude-serde.md
  - handoffs/archive/go-001-v60-data-and-api-parity.md
---

## 1. ORDER（仅 Planner / 人类可写，Worker 只读）

### 波次与并发说明

- **所属波次**：**Wave 4（`music12 v6.0.0` 三端封板收尾单，待 `ts-002`、`rust-001`、`go-001` 全部完工归档后唯一激活）**。

### 目标

在 TypeScript、Rust（`music12 v6.0.0`）与 Golang（`github.com/guohub8080/music12/go/v6` + `go/cmd/music12` CLI）三端代码与黄金测试向量全部通过后，一次性收口根 `AGENTS.md` AI 使用手册、`CHANGELOG.md` `[6.0.0]` 发布记录、`README.md` 三语言概览、`skills/music12/**` CLI 技能文档及根 `Cargo.lock` 锁文件同步，并完成三端全栈门禁终检。

### 施工规格与任务清单

- [x] **1. 升级根 `AGENTS.md` AI 完整使用手册至 `v6.0.0`**：
  - 全面更新 API 速查与设计理念说明：
    - 和弦三层镜像架构：第一层 18 原子骨架（`new Chord(root, skeletonId)` / `getChord(step, alter, skeletonId)` 对新建入口隐藏 97 预置词表，`.set(...)`、`.ext(9|11|13)`、`.toSkeleton()`、`.toTriadSkeleton()`、`Chord.fromSymbol`）→ 第二层客观琴键 `Chord` → 第三层五线谱拼写 `ChordSpelling`（`getSpellings` / `getPreferredSpelling` / `getSpelling` / `spellingToNotes`）；同步 12 个规范化后的内部 97 公式 ID（如 `maj6`, `min6`, `maj6add9`, `min6add9`, `maj3add2`, `sus2add6`, `dom7add13`, `maj7#5`）；
    - 音阶三层镜像架构：第一层 45 唯一 `ScaleMode` + 63 张 `ScaleProfile`（6 类客观音级角色 `"tonic" | "characteristic" | "leading" | "pillar" | "normal" | "passing"` + `tendencyTo` + `label`）→ 第二层客观琴键 `Scale` → 第三层 `ScaleSpelling`（`getSpellings` / `getPreferredSpelling` / `getSpelling`）；
    - 查找、对偶反查与输出直通体系：`findChord`（`rootPianoKeyId`、`onlyRootPosition`、`bassPianoKeyId`、`isRootPosition`、`isInversion`）、`findNotesInChords` + 7 档 `T_ScaleScope` `findNotesInScales`、`parseChordSymbol`、`formatChordSymbol` / `simplifyChord` / `formatChordDegree` 零胶水直通、`scoreChroma` / `findChordWeighted`；
    - 清理全部已退役 API 与旧字段名（`rootNoteLocation`、`pianoKeyIdRoot`、`getNotesList`、`areNotesInScale`、`findNoteDegreeInAllScales`），补齐 `package.json` 12 个子路径导出清单（含 `pianokey`、`scale-mode`）。

- [x] **2. 同步 `skills/music12/SKILL.md` 与 `skills/music12/README.md` 至 `v6.0.0` Go CLI**：
  - 对照 `go/cmd/music12` 落地后的最新动词与旗标，更新 `skills/music12/SKILL.md` 与 `skills/music12/README.md`（`chord create --skeleton`、`chord parse/format/simplify/degree/spellings/notes-in/chroma/find-weighted`、`chord find --root --only-root-position`、`scale profiles/spellings`、7 档 `--scope` `scale notes-in`、移除已退役子命令示例），并用本地编译的 `go -C go run ./cmd/music12` 实测文档命令示例零报错。

- [x] **3. 编写 `CHANGELOG.md` `[6.0.0]` 发布章节并终检 `README.md` / `documents/**`**：
  - 在 `CHANGELOG.md` 顶部新增 `## [6.0.0] - 2026-12-30`：完整记录 `BREAKING CHANGES`、和弦与音阶镜像三层架构及 ~5.1 MB 实例巨表废除、18 原子骨架双射模型与 12 个公式 ID 规范化、45 唯一调式结构 + 63 文化角色档案、`findChord` 原位/低音真值与对偶包含反查（7 档 `T_ScaleScope`）、四阶段 `parseChordSymbol` / 输出层零胶水直通 / Chroma 连续权重引擎、Rust `v6.0.0`（`Music12Error` / `prelude` / 可选 `serde` / 零 `.unwrap()`）、Go `/go/v6` 与 CLI 升级、以及三端全量测试与 2,040 + 252 黄金向量验证数据；
  - 终检根 `README.md`（及 `documents/**` 若有细节需同步）中 TS / Rust `music12 = "6.0"` / Go `github.com/guohub8080/music12/go/v6` 安装方式与快速开始示例一致性。

- [x] **4. 同步根 `Cargo.lock` 并执行三端全栈门禁终检**：
  - 将根 `Cargo.lock`（`music12` `6.0.0` 及可选 `serde` 锁文件变更）一并纳入提交，确保工作区 `git status` 100% 干净；
  - 依次跑通 `exdevai verify ts`、`exdevai verify rust`、`exdevai verify go`、`exdevai verify docs`、`exdevai check` 与 `exdevai scope`。

### 明确不做（Non-goals）

- **不改** `spec/**`、`typescript/**`、`ts-dev/**`、`rust/**`、`go/**`、`test/**`；
- **严禁执行** `git push`、`git tag` 或 `npm publish`（发布与推送仅限人类手动执行）。

### 验收门禁

- `exdevai verify ts` → rc=0
- `exdevai verify rust` → rc=0
- `exdevai verify go` → rc=0
- `exdevai verify docs` → rc=0
- `exdevai check` → rc=0
- `exdevai scope handoffs/active/release-001-v60-closure.md` → rc=0

### 决策边界

- 若终检发现任何语言端代码或测试与 `spec/` 存在偏差，禁止越界改代码，立即置 `status: BLOCKED` 在 `RECEIPT` 写明具体文件与复现步骤。
- 严禁执行 `git push`；临时文件一律放 `dev_temp/`。

## 2. RECEIPT（仅 Worker 填报）

- **交付提交**：`6ab7979`
- **跨平台验收矩阵**：

| 平台 | 运行环境 | 验收 commit | 门禁结果 | 结论 |
|---|---|---|---|---|
| any | Linux x86_64, Node v22.23.5, Go 1.27.0, rustc 1.100.0 | `6ab7979` | `exdevai verify ts --full` rc=0 (`pnpm typecheck` + `build-all.ts` 9 表零差异 + `vitest run` 22 文件 / 568 单测)；`pnpm build` rc=0；4 套乐理验算 (`verifyChordFormulas` 1,504 / `verifyScaleModes` 2,522 / `verifyScales` 20,818 / `proveNoDataLoss` 1,704) 全绿；`exdevai verify rust --full` rc=0 (`fmt` + `clippy -D warnings` + `cargo test` 67/67) + `clippy --features serde` rc=0 + `cargo test --features serde` 69/69 + `cargo tree` 零三方依赖；`exdevai verify go --full` rc=0 (`go vet` + `go test -count=1 ./...` 16/16 包，含 2,040 + 252 黄金向量)；`skills/music12/SKILL.md` 83/83 CLI 示例与 `README.md` 三语言/CLI 示例全量实跑通过；`exdevai verify docs` rc=0；`exdevai check` 6/6 PASS | PASS |

- **写锁自检**：`exdevai scope handoffs/active/release-001-v60-closure.md` → `rc=0`（6 个交付变更路径 + 工单回执均严格落在 `writable_paths` 白名单内）
- **交付摘要**：
  - **`AGENTS.md`**：完整升级至 `v6.0.0`，覆盖和弦/音阶镜像三层架构、18 原子骨架 + 12 个规范化 97 公式 ID、45 `ScaleMode` × 63 `ScaleProfile`（6 类音级角色含 `"passing"`/`tendencyTo`/`label`）、`findChord` 客观低音/原位真值、`findNotesInChords` + 7 档 `T_ScaleScope` `findNotesInScales` 单/多音对偶规则、`T_ChordDisplayTarget` 零胶水直通、`scoreChroma`/`findChordWeighted`、12 个 npm 子路径导出、Rust `v6.0.0` 与 Go `/go/v6` + CLI `6.0.0`；已退役 v5 API 与旧字段名清零（`rg` 0 命中）。
  - **`skills/music12/{SKILL.md,README.md}`**：全量对齐 Go CLI `6.0.0` 全部 46 域动词 + 7 顶层快捷/命令，移除旧 `scale notes-in-all / degree-in-all / root-note / alter-sum` 及 `--root-location`/`--formula`；修正历史 `interval --type p` 与 `scale modes --tags chinese` 示例，83/83 CLI 命令经 `go -C go run ./cmd/music12` 实测零报错。
  - **`CHANGELOG.md` & `README.md` & `documents/**`**：新增 `## [6.0.0] - 2026-12-30` 完整发布说明（含全部 Breaking Changes、~5.4 MB 烘焙实例巨表消除、三层架构与三端实测验证指标）；更新 `README.md` 至 Go `/go/v6`、Rust `music12 = "6.0"`（`prelude` / `Music12Error` / 可选 `serde`）与 CLI `6.0.0`，三语言与 CLI 快速上手代码全部编译运行通过；核验 `documents/01..10` 与 `v6.0.0` 一致无过期计数。
  - **根 `Cargo.lock` 与工作区收口**：随 `6ab7979` 同步提交根 `Cargo.lock`（`music12 6.0.0` + 可选 `serde`），全栈门禁全绿、工作区干净。
- **待裁决 / 阻塞项**：无。
- **建议上游同步的规则或 Spec 变更**：无。
