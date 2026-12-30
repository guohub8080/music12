# music12 skill —— Go 二进制执行层 + SKILL.md 声明层

这是「agent skill 的 payload 用 Go 二进制」模式的参考实现（当前 `v6.0.0`）：**SKILL.md 管发现与用法，Go 二进制管执行**。两层各自独立演进——改文案不动二进制，发新版不用改 skill 路由结构。

## 结构

    skills/music12/
    ├── SKILL.md            # 声明层：frontmatter 路由触发面 + v6.0.0 全部 46 域动词与 7 顶层命令参考
    ├── README.md           # 本说明文档
    └── scripts/
        └── install.sh      # 跨平台安装：GitHub Releases 下载 + sha256 校验

    go/cmd/music12/         # 执行层：CLI 源码（属于 github.com/guohub8080/music12/go/v6 模块，同仓发布）
                            # domain+verb 两级派发：note / interval / chord / scale / keysig / radix
                            # + 顶层快捷与独立命令：find / find-scale / formulas / modes / fifth / constants / version
    .github/workflows/
    ├── go-test.yml         # push/PR 跑 gofmt/vet/test
    └── release.yml         # tag v* 触发 goreleaser 五平台构建 + checksums
    .goreleaser.yml         # goreleaser 配置（darwin/linux × amd64/arm64 + windows/amd64）

## 分发渠道

分发一律预编译二进制（GitHub Releases），不提供任何需要消费端自行构建的渠道：

| 渠道 | 命令 | 适用 |
|---|---|---|
| GitHub Releases | `bash skills/music12/scripts/install.sh` | 任何机器，sha256 校验，零工具链 |
| npx skills add | `npx skills add guohub8080/music12` | vercel-labs skills 协议 |
| 手动 cp | `cp -R skills/music12 ~/.claude/skills/` | Claude Code 用户级 |

## 发布流程

1. 提交并打 tag：`git tag v6.0.0` 后由人类显式 push 该 tag（push 仅限用户明确指令）
2. Actions 自动：五平台交叉编译、`checksums.txt`、GitHub Release 发布
3. 验证产物：检查 GitHub Releases `releases/latest` 的 `tag_name` 并运行 `music12 version`（输出 `6.0.0`）

## 设计要点

1. **位置无关**：`SKILL.md` 内引用全部相对（以 `SKILL.md` 所在目录为 base）；`install.sh` 脚本可脱离仓库独立 curl 执行。
2. **零注册**：没有任何安装服务，消费端定义安装位置（`~/.claude/skills/` 或 `~/.agents/skills/` 或项目 `.claude/skills/`）。
3. **零依赖**：CLI 仅 Go std（移植契约），单静态二进制 `CGO_ENABLED=0`，交叉编译天然覆盖五平台。
4. **版本注入**：`cliVersion` 是变量（非常量，默认 `"6.0.0"`），goreleaser 在链接期以 `-X main.cliVersion=...` 注入 tag 版本。
5. **数据即代码（零实例巨表）**：18 骨架/97 公式、45 调式结构/63 文化档案与 3–7 音和弦/调式哈希表直接编译进二进制，三层拼写按需实时推导，无运行时拉取。
