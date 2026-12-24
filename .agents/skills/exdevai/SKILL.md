---
name: exdevai
description: 多 AI 工程协作与治理 CLI。接手工单、改动代码、提交前先跑 exdevai：handoff / scope / check / verify 把协作规则变成退出码级硬约束；遇到陌生报错先查个人踩坑库 knowledgebase，踩到通用新坑就投递进去。
---

# exdevai

单二进制、零依赖。仓库根放一份 `exdevai.toml` 与 `handoffs/` 工单区即可接入；完整规则见仓库根 `AGENTS.md`。

## 何时调用

| 时机 | 命令 | 用途 |
|---|---|---|
| 开工 / 升级 | `exdevai upgrade [--proxy <url\|direct\|env>] [--no-proxy]` | 检查最新 GitHub Release 并自动升级预编译二进制、全局 Skill 与共享经验卡（响应头+流式空闲超时不误杀慢速直连，支持 `EXDEVAI_PROXY` 独立代理；日常命令内置 6h 自动无感升级） |
| 刷新脚手架 | `exdevai sync` | 安全刷新 `.githooks/*`、项目级 Skill（`sync --skill`）与工单模板，绝不改动 `exdevai.toml` / `AGENTS.md` / `spec/` |
| 查看工单 | `exdevai handoff status [--json]` | 看清活跃工单状态、`depends_on` 就绪度（`READY`/`WAIT`）、关联 worktree 与僵死告警；`handoff next [--json]` 列出当前可并行派发的最大无冲突工单集 |
| 认领工单 | `exdevai handoff claim <id> [--worktree] [--commit]` | 校验 `OPEN` 与依赖就绪后创建隔离 worktree、置 `IN_PROGRESS`、刷新 `base_commit` 并写入 `git-dir/exdevai_ticket` 硬绑定（免漏传 `EXDEVAI_TICKET`） |
| 巡检 / 回收 | `exdevai handoff doctor [--json]` / `abort` | 体检跑路/僵死（`STALE`）、假交卷、新增 diff 含未实现占位（`STUB_IN_DIFF`）与孤儿 worktree/分支（异常返回 1）；`handoff abort <id\|--orphans>` 安全退回工单并清理残留（脏工作区或未合入分支默认拒删，需 `--force`） |
| 动手前 / 改动后 | `exdevai scope` | 校验改动集合全部落在工单写锁内（优先级：显式参数 > `EXDEVAI_TICKET` > `git-dir/exdevai_ticket` > 唯一 `IN_PROGRESS`，越界返回 1） |
| 提交前 | `exdevai check` | 工单格式、`READY_FOR_REVIEW` 验收矩阵（含 `any` 平台与 ORDER 勾选项）、写锁不相交、`AGENTS.md` 上限、`dev_temp` 守卫与已勾选 `guards.rules` |
| 交付前 | `exdevai verify <target>` | 执行 `exdevai.toml` 中该门禁步骤（自动叠加未入库的 `dev_temp/exdevai.local.toml` 本机 `prepend_path`/`env`），退出码原样透传 |
| 结单解锁 | `exdevai handoff close <id> --unlock-dependents` | 归档工单并自动将前置依赖清零且写锁不冲突的下游 `DRAFT` 工单翻为 `OPEN`（`--refresh-dependents` 刷新 `base_commit`） |
| 换机器 | `exdevai skill install` | 重新安装本 Skill |

退出码：`0` 通过；`1` 违规 / 越界 / 门禁失败 / `doctor` 异常 / `abort` 安全阻断；`2` 用法或配置错误（`hook agent-guard` 的拦截固定为 2，原因看 stderr）。

## 个人踩坑库（按需查阅，不要全量读）

1. 开工或遇到陌生报错时先 `exdevai knowledgebase index`（需要拉取远端最新共享卡时先 `exdevai knowledgebase pull`，按 SHA 增量同步纯文本无需重编二进制）：默认按「本机 `~/.exdevai/knowledgebase` > `pull` 共享缓存 > 二进制离线快照」合并（加 `--local-only` 只看本机），输出 `id | title | tags` 目录；
2. 用 1~3 个关键词 `exdevai knowledgebase search <keyword...>`，只对命中的卡 `exdevai knowledgebase show <id>` 读全文；
3. `tags` 只是语义线索：由你结合当前上下文判断是否适用，并与已安装的语言类 Skill（如 `golang-*`、`rust-best-practices`）互相印证；
4. 踩到**换一个项目仍然成立**的通用新坑，用 `exdevai knowledgebase add --title "…" --tags "a,b" --body "现象 / 根因 / 避坑做法"` 投递到本机 `inbox/` 待人工审阅（不要用 `--direct` 直写）；确需全端共享时，由人类手动执行 `exdevai knowledgebase publish [--inbox] <id>` 一键过安检上传共享库（AI 严禁擅自执行 `publish`）；
5. 项目局部坑不要入库，写进该项目的 `AGENTS.md`。

## 铁律

- 不执行 `git push`；临时文件统一放仓库内已忽略的 `dev_temp/`，严禁向系统临时目录（`/tmp`、`/private/tmp`、`$TMPDIR`）写入——`hook agent-guard` 会对命令与原生文件写入工具双路硬拦截（exit 2）。
- 只改工单 `writable_paths` 内的文件；`AGENTS.md`、`spec/` 只读；多 worktree 施工统一用 `exdevai handoff claim <id> --worktree --commit` 绑定工单（`handoff close` 自动解绑）。
- 禁止假交卷或留烂尾占位（`todo!()`、`unimplemented!()`、`panic("TODO")`、`raise NotImplementedError`、`throw new Error("TODO")`）：`READY_FOR_REVIEW` 必须勾完 ORDER 清单并填妥真实 Git commit 与 `PASS` 矩阵；对应可选规则 `no-unfinished-stub`（确属有意占位行内标注 `exdevai:allow-stub`）。
- 跨平台宿主文件路径一律用标准库拼装（`filepath.Join` / `pathlib.Path` / `PathBuf` / `path.join`），对应内置规则 `go/py/rust/ts-path-stdlib` 与聚合规则 `no-manual-path-concat`（确属例外行内标注 `exdevai:allow-path`）。
- 重型编译 / 单测调试优先走 `exdevai verify <target>`（临时单条命令用 `exdevai verify <target> -- <cmd...>` 复用资源保护），按需在 `exdevai.toml` 配置 `lock`、`lock_timeout`、`low_priority = true`、`timeout`（超时强杀退出码 124）与 `env`（限并发线程）。
- 资源边界：`exdevai` 无法硬切驱动层 GPU 算力、控制内存 OOM，也管不到绕过 `verify` 的裸 `cargo` 与 IDE 后台 `rust-analyzer`；遇编译卡死、OOM 或多 worktree 冷编译慢时，先 `exdevai knowledgebase search rust` 再提示用户在 `~/.cargo/config.toml` 限制 `[build] jobs`、配 `sccache`、隔离 `rust-analyzer` 的 `target-dir`，并用 `lock = "gpu"` + `RUST_TEST_THREADS = "1"` 串行化 GPU 测试。
- 约束按项目自选：每个仓库在 `exdevai.toml` 显式勾选自身要受的规则（`[project].conventions`、`[guards].rules`、`[rules.<name>]` 目录范围、`[agents].check_size`），未勾选的不强加；Rust 用 `--preset rust`（默认含 `rust-sccache-probe` 强制推荐 `sccache` 缓存，CI 自动跳过），TS npm 包用 `--preset ts-pkg`（含 `ts-pkg-verdaccio` 与三条原子规则，按需勾选 `ts-pkg-verdaccio-probe`），WebView / Web 应用用 `--preset ts`。
- 子命令用法见 `exdevai --help`，内置规则见 `exdevai rules list`。
