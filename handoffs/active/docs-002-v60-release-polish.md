---
id: docs-002-v60-release-polish
status: READY_FOR_REVIEW
owner: antigravity
base_commit: 5dfcb0c
platforms_required:
  - any
writable_paths:
  - README.md
  - AGENTS.md
  - CHANGELOG.md
  - documents/**
  - skills/**
  - test/**
readonly_specs:
  - spec/README.md
  - spec/01-core-concepts.md
  - spec/04-chord.md
  - spec/05-scale.md
  - spec/06-find.md
  - spec/08-data-pipeline.md
  - spec/09-engineering.md
  - .goreleaser.yml
---

## 1. ORDER（仅 Planner / 人类可写，Worker 只读）

### 目标

在 `music12 v6.0.0` 封版上传 GitHub 前，全量校准并打磨根 `README.md`、`documents/01–10`（含新增目录索引 `documents/README.md`）、`AGENTS.md`、`CHANGELOG.md` 以及 `skills/music12/**`（修正 `references/api.d.ts` 精确签名与 `scripts/install.sh` 跨平台 GoReleaser 归档大小写/校验和兼容），实跑验证全部文档代码示例。

### 施工规格与任务清单

- [x] **1. 校准并打磨 `skills/music12/**`（`references/api.d.ts` + `scripts/install.sh` + `SKILL.md` + `README.md`）**：
  - 严格对齐 `dist/types/**/*.d.ts` 修正 `references/api.d.ts` 中的 6 处类型细节（`T_IntervalType` `"aug+" | "dim-"`、`getNoteByPianoKeyId` 返回 `Note[]`、`T_ChordQualityStyle` `"standard" | "short" | "jazz"`、`T_AccidentalPreference` 含 `"mixed" | "pianoKeySymbol"`、`T_ChromaPreset` `"triad" | "pop14" | "skeleton18" | "standard51" | "all97"`、`findChordWeighted` 输入 `I_WeightedMidiNote[]`、以及 `KeySignature` / `circleOfFifths` / `Radix` 精确返回结构）；
  - 升级 `scripts/install.sh` 对齐 `.goreleaser.yml` 的 `{{ title .Os }}_{{ .Arch }}` 命名模板（`Darwin`/`Linux`/`Windows` × `amd64`/`arm64`）、Windows `music12.exe` 解压路径及 Linux `sha256sum` / macOS `shasum -a 256` 双兼容校验。
- [x] **2. 升级根 `README.md` 门面文档**：
  - 突出 `v6.0.0` 三语言同构定位、和弦与音阶镜像三层架构、18 骨架与 45×63 中西调式角色档案；
  - 新增 **AI Agent Skill（渐进式双擎：免安装 `eval.mjs` 纵向代码沙盒 + Go 零依赖 CLI）** 专节与一键安装/整曲分析示例；
  - 完善快速上手中的第三层五线谱拼写（`ChordSpelling` / `ScaleSpelling`）、对偶反查与级数/简化直通示例，补齐 `comparisons/` 与 `documents/README.md` 导航链接。
- [x] **3. 精修 `documents/01–10` 并新增 `documents/README.md` 章节导读**：
  - `documents/02-radix.md`：修正 `Interval` 度数字段名 `degree` → `num`；
  - `documents/03-note.md`：修正反向 `pianoKeyId` 取模公式为非负正模 `((pitchValue % 12) + 12) % 12`（兼容 `C♭0 = -1`），并修正 `isNormal` 精确定义（17 个常规标准音名：7 自然白键 + 10 单升降黑键）；
  - `documents/08-find.md`：补全四档简化 `Level 0–3`、`scoreChroma` 5 档预设与 `qualityStyle` 3 档取值速查；
  - 新增 `documents/README.md` 分章导读索引（GitHub 浏览 `documents/` 目录自动渲染）。
- [x] **4. 同步 `AGENTS.md`、`CHANGELOG.md` 与单测**：
  - 在 `AGENTS.md` 与 `CHANGELOG.md` `[6.0.0]` 中补入渐进式双擎 Agent Skill（`eval.mjs` + `music12.bundle.mjs` + `references/api.d.ts`）与最新测试计数；
  - 扩展 `test/unit/skill-eval.test.ts` 校验 `KeySignature`/`circleOfFifths`/`Radix` 沙盒调用，并用 `npx tsx` 实跑文档全部核心 TS 代码片段。

### 明确不做（Non-goals）

- 不修改 `typescript/**`、`rust/**`、`go/**`、`spec/**` 源码与规范基准；
- 不执行 `git push`、`git tag` 或 `npm publish`。

### 验收门禁

- `pnpm build` → rc=0
- `exdevai verify ts` → rc=0
- `exdevai verify rust` → rc=0
- `exdevai verify go` → rc=0
- `exdevai verify docs` → rc=0
- `exdevai check` → rc=0
- `exdevai scope handoffs/active/docs-002-v60-release-polish.md` → rc=0

### 决策边界

- 若发现需改白名单外文件，立即停手置 `status: BLOCKED` 并在下方 `RECEIPT` 写明等裁决。

## 2. RECEIPT（仅 Worker 填报）

- **交付提交**：`65cb8df`
- **跨平台验收矩阵**：

| 平台 | 运行环境 | 验收 commit | 门禁结果 | 结论 |
|---|---|---|---|---|
| any | linux/amd64 (Node v22, Rust 1.85+, Go 1.24+) | `65cb8df` | `pnpm build` rc=0; `exdevai verify ts --full` rc=0 (23 files / 574 tests PASS); `exdevai verify rust --full` + `serde` rc=0 (67/67 + 69/69 PASS); `exdevai verify go --full` rc=0 (16 pkgs PASS); `exdevai verify docs` rc=0; `exdevai check` 6/6 PASS; `exdevai scope` rc=0 | PASS |

- **写锁自检**：`exdevai scope` → `rc=0`（12/12 变更路径均落在写锁内）
- **待裁决 / 阻塞项**：无
- **建议上游同步的规则或 Spec 变更**：无
