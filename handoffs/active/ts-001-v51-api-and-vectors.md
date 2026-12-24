---
id: ts-001-v51-api-and-vectors
status: DRAFT
owner: worker-ts001
base_commit: c0d32e6
depends_on:
  - spec-001-v51-api-and-rust-contract
platforms_required:
  - any
writable_paths:
  - typescript/**
  - test/**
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

- **所属波次**：**Wave 2（当前 `status: DRAFT`，待 `spec-001-v51-api-and-rust-contract` 结单后自动解锁）**。
- **并行约束**：解锁后与同波次 `rust-001-ergonomics-error-prelude-serde`（写锁 `rust/**`）写锁 100% 不相交，可并行认领。

### 目标

严格依据 `spec-001` 定稿的规范，在 TypeScript 权威实现层落地 `parseChordSymbol`、`formatChordSymbol`、`simplifyChord`、`formatChordDegree`、`scoreChroma` / `findChordWeighted`，补齐单元测试与跨语言黄金向量 `test/vectors/api-v51-vectors.json`，并清零 `typescript/` 历史 3 处 lint 遗留。

### 施工规格与任务清单

- [ ] **1. 实现标准和弦符号解析器（`parseChordSymbol`）**：按 `spec/04-chord.md` 契约支持 MIREX/Harte 与流行/爵士双语法、`C5` 强力和弦、`N.C.` 及严格错误语义。
- [ ] **2. 实现输出层格式化、简化档与级数记谱**：按 `spec/06-find.md` 与 `spec/10-industrial-gaps.md` 契约实现 `formatChordSymbol`、`simplifyChord`（0–3 档）与 `formatChordDegree`（Roman / Nashville），不改动既有 `slashDisplay` 兼容行为。
- [ ] **3. 实现连续权重 / Chroma 模板打分**：按 `spec/06-find.md` 契约实现 `scoreChroma` 与 `findChordWeighted`，天然覆盖 2 音强力和弦与 8+ 音带噪声纵切窗口。
- [ ] **4. 补齐导出与清零 3 处历史 TS lint 遗留**：按 `AGENTS.md` 规范使用 `es-toolkit/predicate` 与 `es-toolkit/compat`；修复 `typescript/Find/findChord/methods/findPcset.ts:106`（`??` → `defaultTo`）与 `typescript/Find/findChord/methods/findByHash.ts:100,104`（`=== undefined` / `!== undefined` → `isNil` / `isNotNil`）。
- [ ] **5. 单元测试与跨语言黄金向量**：在 `test/unit/` 补齐单测，按 `spec/09-engineering.md` 定稿 Schema 生成 `test/vectors/api-v51-vectors.json` 供 Wave 3（`port-001`）Rust / Go 1:1 对拍。

### 明确不做（Non-goals）

- **不改** `spec/**`、`rust/**`、`go/**`、`ts-dev/**`、`static-data/**`、`package.json`、`exdevai.toml`。
- 不修改现有 97 个和弦公式表、special-sets 或 5 张烘焙哈希表。

### 验收门禁

- `exdevai verify ts` → rc=0
- `exdevai check` → rc=0
- `exdevai scope handoffs/active/ts-001-v51-api-and-vectors.md` → rc=0

### 决策边界

- 若实现中发现 `spec-001` 定稿的规范存在歧义或内部矛盾，禁止擅自改 `spec/`，立即置 `status: BLOCKED` 在下方 `RECEIPT` 写明等裁决。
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
