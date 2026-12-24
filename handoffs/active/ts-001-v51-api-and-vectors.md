---
id: ts-001-v51-api-and-vectors
status: DRAFT
owner: worker-ts001
base_commit: 5f0ac34
depends_on:
  - spec-001-v51-api-and-rust-contract
platforms_required:
  - any
writable_paths:
  - ts-dev/**
  - typescript/**
  - test/**
  - package.json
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
- **施工顺序契约**：严格执行 **先改 `spec/` → 再动 TypeScript 与数据烘焙 → 最后动 Rust 和 Golang**；本单只动 `ts-dev/**`、`typescript/**`、`test/**`、`package.json`，**绝不触碰** `rust/**` 与 `go/**`。

### 目标

严格按 `spec/01 §4.2`、`spec/04 §5.3 & §9`、`spec/06 §9–§10` 与 `spec/09 §6.4` 定稿规范，完成 `music12 v6.0.0` 的数据源规范化重烘焙（8 个公式 ID 统一改名 + `maj3b5 → "(b5)"` + `maj7 → "maj7"` + `deriveTags` `add` 修复）、TypeScript 权威实现（`parseChordSymbol`、`formatChordSymbol`、`simplifyChord`、`formatChordDegree`、`scoreChroma`、`findChordWeighted`）、清零 3 处历史 TS lint，并刷新 `test/vectors/golden-vectors.json` 与生成 `test/vectors/api-v60-vectors.json` 黄金向量，为 Stage 3 Rust / Go 移植钉死实测基准。

### 施工规格与任务清单

- [ ] **1. `v6.0` 数据源规范化与全量重烘焙（`ts-dev/**` + `typescript/ChordFormula/static/deriveTags.ts` + `package.json`）**：
  - 将 `package.json` 版本推进为 `"6.0.0"`；
  - 按 `spec/04 §5.3` 修改 `ts-dev/raw-static/chord-formulas.json5`：统一改名 8 个 ID（`add2→maj3add2`, `madd2→min3add2`, `add#11→maj3add#11`, `madd#11→min3add#11`, `6sus2→sus2add6`, `6sus4→sus4add6`, `7add13→dom7add13`, `augmaj7→maj7#5`），并将 `maj3b5.scoreDisplay` 改为 `"(b5)"`、`maj7.scoreDisplay` 改为 `"maj7"`；
  - 同步更新 `ts-dev/raw-static/bake-rules.json5` 中对上述旧公式 ID 的引用（`augmaj7`、`add#11`、`madd#11` 等）；
  - 修复 `typescript/ChordFormula/static/deriveTags.ts` 中 `deriveStructureTags` 使 `maj3add2` / `min3add2` 正确携带 `"add"` 标签；
  - 重跑 `npx tsx ts-dev/build-all.ts` 与 `ts-dev/verify/verifyScales.ts`（并同步重跑穷举过滤报告生成脚本使 `ts-dev/decompose/filtered-*.json` / `hash*-report.md` 幂等零残差，禁止手改生成物）；**本阶段不跑** `ts-dev/port/generatePortData.ts`（留给 Stage 3 Rust / Go 工单刷新各自语言目录）。
- [ ] **2. 实现和弦符号四阶段组合式解析器（`parseChordSymbol` + `parsedChordToChord`）**：
  - 按 `spec/04 §9` 支持 Harte/MIREX 方言、流行/爵士记谱与全部 97 个 `v6.0` `chordFormulaId`（兼容 `C6sus2`、`C7add13`、`Cadd2`、`Cm7b5`、`C+M7`、`Cmaj3#5`、`6/9`、括号动词继承、`C5`、`N.C.`、`X` 未知哨兵）；
  - 严格执行模糊 `alt`/`7alt` 显式报错、同度双变音冲突报错、零残余字符断言与精确命中规范公式折叠。
- [ ] **3. 实现输出层格式化、简化档与级数记谱（`formatChordSymbol` / `simplifyChord` / `formatChordDegree`）**：
  - 按 `spec/06 §9` 实现调号/拼写偏好驱动格式化（默认 `prefer: "mixed"`，支持 `qualityStyle: "standard" | "short" | "jazz"` 与 `style: "score" | "ascii"`）、Simplify Level 0–3 确定性投影、以及 Roman / Nashville 级数记谱（`delta=6` 按性质分流 `♯iv` vs `♭V`）。
- [ ] **4. 实现连续权重 / Chroma 模板打分（`scoreChroma` / `findChordWeighted`）**：
  - 按 `spec/06 §10` 实现 12 维能量打分、四档精确预设（默认 `"standard51"`）、确定性并列决胜序与带权 MIDI 折叠（覆盖 2 音强力和弦与 8+ 音纵切窗口）。
- [ ] **5. 导出对齐、清零 3 处历史 TS lint 与生成跨语言黄金向量（`typescript/**` + `test/**`）**：
  - 严格遵守 `es-toolkit/predicate` 与 `es-toolkit/compat` 纪律，顺手修复 `findPcset.ts:106` 与 `findByHash.ts:100,104`；
  - 更新受 8 个公式 ID 与 `scoreDisplay` 规范化影响的既有单测，新增覆盖全面的 `v6.0` 单测（借鉴 `chord-symbol` 基准×别名变体与 `parse → format → parse` 往返测试）；
  - 刷新 `test/vectors/golden-vectors.json` 并生成 `test/vectors/api-v60-vectors.json`（≥ 120 条）。

### 明确不做（Non-goals）

- **不改** `spec/**`、`rust/**`、`go/**`、`AGENTS.md`、`exdevai.toml`。

### 验收门禁

- `exdevai verify ts` → rc=0（`pnpm typecheck` + `pnpm test` 全绿）
- `npx tsx ts-dev/verify/verifyScales.ts` → rc=0
- `exdevai check` → rc=0
- `exdevai scope handoffs/active/ts-001-v51-api-and-vectors.md` → rc=0

### 决策边界

- 若实现中发现 `spec/` 存在歧义或内部矛盾，禁止擅自改 `spec/`，立即置 `status: BLOCKED` 在 `RECEIPT` 写明等裁决。
- 严禁修改 `AGENTS.md` 或执行 `git push`；临时文件一律放 `dev_temp/`。

## 2. RECEIPT（仅 Worker 填报）

- **交付提交**：`<sha>`
- **跨平台验收矩阵**：

| 平台 | 运行环境 | 验收 commit | 门禁结果 | 结论 |
|---|---|---|---|---|
| any |  |  |  | PENDING |

- **写锁自检**：`exdevai scope` → `rc=?`
- **待裁决 / 阻塞项**：
- **建议上游同步的规则或 Spec 变更**：
