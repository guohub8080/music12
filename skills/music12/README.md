# music12 skill —— 渐进式披露双擎架构（免安装 JS 纵向沙盒 + Go 零依赖 CLI）

本目录是 `music12 v6.0.0` 面向 AI Coding Agents（Claude Code、Antigravity、Cursor、Codex 等）的自包含技能包，采用**渐进式披露（Progressive Disclosure）+ 纵横双执行引擎**设计：

1. **纵向代码沙盒（`scripts/eval.mjs` + `scripts/music12.bundle.mjs`）**：随目录自带由 TypeScript 源码与 9 张静态数据表内联构建出的零依赖单文件 ESM 包，**无需 `npm install`、不依赖当前工作目录是否有 `package.json`**。AI 可在一次调用内定义变量、写循环、链式调用全套 `Chord` / `Scale` / `Note` / `Interval` 类与 90+ 函数完成整曲和声推演。
2. **横向单文件 CLI（`go/cmd/music12` + `scripts/install.sh`）**：纯 Go 标准库零依赖跨平台静态二进制，供单点一句话速查或无 Node.js 的裸机环境兜底。
3. **上下文零膨胀分层（`SKILL.md` + `references/*`）**：主 `SKILL.md` 仅保留 ~130 行核心心智模型与双擎路由范式；高密度 TS 函数签名表与 46 个 CLI 动词详表下沉至 `references/`，仅在 AI 需要时按需翻阅。

## 目录结构

```text
skills/music12/
├── SKILL.md                    # 入口路由层：核心心智模型、双擎分流准则与纵向编排范式
├── README.md                   # 本说明文档
├── references/                 # 按需渐进查阅层（闲置时不占上下文 Token）
│   ├── api.d.ts                # eval.mjs 顶层预注入全库类与函数 TS 签名速查表
│   └── cli-commands.md         # Go CLI 全部 46 域动词 + 7 顶层命令参考
└── scripts/                    # 免安装执行层
    ├── eval.mjs                # 纵向代码组合执行器（支持内联表达式 / Heredoc / --file / --input）
    ├── music12.bundle.mjs      # pnpm build 自动同步的单文件零依赖 ESM 运行包
    └── install.sh              # 跨平台 Go CLI 二进制下载脚本（GitHub Releases + sha256 校验）
```

## 安装与分发渠道

| 渠道 | 命令 | 说明 |
|---|---|---|
| `npx skills add` | `npx skills add guohub8080/music12` | Vercel Skills 协议，拷入即带 `eval.mjs` + `music12.bundle.mjs` 直接可用 |
| Claude Code / `.agents` | `cp -R skills/music12 ~/.claude/skills/`（或 `.agents/skills/`） | 文件夹位置无关，零构建即插即用 |
| Go CLI 预编译二进制（可选） | `bash skills/music12/scripts/install.sh` | 无 Node 环境安装 `~/.local/bin/music12` |

## 与源码自动同步机制

- 每次执行 `pnpm build`、`pnpm build:skill` 或 `npx tsx ts-dev/build-all.ts` 时，[`ts-dev/buildSkillBundle.ts`](../../ts-dev/buildSkillBundle.ts) 会自动从 `typescript/` 与 `static-data/` 重新打包 `scripts/music12.bundle.mjs` 并校验核心导出完整性，确保 Skill 运行包永远与源码 100% 同步幂等。
