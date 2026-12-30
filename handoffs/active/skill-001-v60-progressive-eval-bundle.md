---
id: skill-001-v60-progressive-eval-bundle
status: READY_FOR_REVIEW
owner: antigravity
base_commit: c030df8
platforms_required:
  - any
writable_paths:
  - skills/**
  - ts-dev/**
  - package.json
  - test/**
readonly_specs:
  - AGENTS.md
  - spec/README.md
  - typescript/index.ts
---

## 1. ORDER（仅 Planner / 人类可写，Worker 只读）

### 目标

将 `skills/music12/` 升级为「渐进式披露双擎 Skill」（保留零依赖 Go CLI 横向快查 + 新增免安装单文件 `scripts/music12.bundle.mjs` 与 `scripts/eval.mjs` 纵向代码沙盒执行器，并将详表下沉至 `references/api.d.ts` 与 `references/cli-commands.md`），接入 `ts-dev/buildSkillBundle.ts` 与 `pnpm build` 自动同步与单元测试闭环。

### 施工规格与任务清单

- [x] **1. 构建免安装单文件 Skill 运行包生成器（`ts-dev/skillEntry.ts` + `ts-dev/buildSkillBundle.ts` + `package.json`）**：
  - 使用 Vite 编程式构建将 `typescript/index.ts` 与 `PianoKey`（连同 `es-toolkit`、`chinese-numbering` 及 9 张编译静态表）内联打包为单文件零依赖 ESM `skills/music12/scripts/music12.bundle.mjs`（保留类名/函数名可读，`minifyIdentifiers: false`）；
  - 在 `package.json` 接入 `"build:skill": "npx tsx ts-dev/buildSkillBundle.ts"` 并串联至 `"build"`，确保构建幂等且自动校验全量导出符号完整性。
- [x] **2. 实现 AI 纵向组合沙盒执行器（`skills/music12/scripts/eval.mjs`）**：
  - 预注入全套 `music12` 核心类、查找/格式化/拼写函数及 `m12` 命名空间，无需手写 `import`；
  - 同时支持命令行内联脚本、标准输入 Heredoc（免 Bash 引号转义）、脚本文件路径及 `--input <json-or-file>` 数据注入，支持顶层 `return` 与 `await`，结果自动序列化为两空格 JSON（安全处理惰性 getter）。
- [x] **3. 重构渐进式披露文档体系（`skills/music12/{SKILL.md,README.md}` + `skills/music12/references/{api.d.ts,cli-commands.md}`）**：
  - 新增 `references/api.d.ts`（高密度全库类与函数 TS 签名速查表）与 `references/cli-commands.md`（完整 46 域动词 + 7 顶层命令参考）；
  - 精简主 `SKILL.md` 为 ~130 行核心路由手册（明确单点快查 vs 多步纵向 `eval.mjs` 编排分流与典型整曲分析范式），同步更新 `skills/music12/README.md`。
- [x] **4. 补齐 `eval.mjs` 与 Skill Bundle 自动化单测（`test/unit/skill-eval.test.ts`）**：
  - 覆盖内联表达式、stdin 多行整曲纵向分析脚本、`--input` 参数注入、全量导出与 `api.d.ts` 一致性校验、错误退出码与可读栈信息。

### 明确不做（Non-goals）

- 不修改 `typescript/**`、`rust/**`、`go/**` 核心库源码，不破坏现有 Go CLI 二进制构建与 `install.sh` 流程；
- 不执行 `git push` 或写入持久临时系统目录。

### 验收门禁

- `pnpm build` → rc=0（含 `build:skill` 产出且二次运行零 diff）
- `exdevai verify ts` → rc=0
- `exdevai verify docs` → rc=0
- `exdevai check` → rc=0
- `exdevai scope handoffs/active/skill-001-v60-progressive-eval-bundle.md` → rc=0

### 决策边界

- 若发现 `spec/README.md` 内部矛盾或需改白名单外文件，立即停手置 `status: BLOCKED` 并在下方 `RECEIPT` 写明等裁决。

## 2. RECEIPT（仅 Worker 填报）

- **交付提交**：`fc1efbd`
- **跨平台验收矩阵**：

| 平台 | 运行环境 | 验收 commit | 门禁结果 | 结论 |
|---|---|---|---|---|
| any | linux/amd64 (Node v22.23.5, pnpm 10, Vitest 4.0.18) | `fc1efbd` | `pnpm build` rc=0; `exdevai verify ts` rc=0 (23 files / 573 tests PASS); `exdevai verify docs` rc=0; `exdevai check` 6/6 PASS; `exdevai scope` rc=0 | PASS |

- **写锁自检**：`exdevai scope` → `rc=0`（11/11 变更路径均落在写锁内）
- **待裁决 / 阻塞项**：无
- **建议上游同步的规则或 Spec 变更**：无
