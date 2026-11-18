# 09 · 工程规范

> 本章摘录 AGENTS.md 的 normative 部分；操作细节以 AGENTS.md 为准。

## 1. 目录结构

```
typescript/           TS 库本体（发布 npm 的就是它）
static-data/   编译产物 JSON（只读这份，永不手改；gitignore，构建时生成）
ts-dev/        TS 开发工具：数据生成器脚本 + raw-static/ 数据源头（手改、带注释）
test/          单元测试（test/unit）+ 黄金向量（test/vectors）
documents/     人类可读的分章文档
spec/          行为规范（本目录）
```

- 顶层目录**必须**装实际内容；只有一个模块时**禁止**再套空架子（xxx/typescript/）。

## 2. 短路径别名（四处同步）

tsconfig.json paths、vite.lib.config.ts、vitest.config.ts、vite.config.ts 四处 alias
**必须**保持一致。现有：@note @interval @scale @chord @chord-formula @scale-mode
@circle-of-fifths @find @pianokey @key-signature @common/* @factory @static-data/*
@music12/*。新增目录时四处一起加。

npm 子路径导出（package.json exports）与之对齐：note interval scale chord
chord-formula find radix circle-of-fifths factory pianokey scale-mode key-signature。

## 3. 依赖与代码纪律

1. 工具库**只用 es-toolkit**（运行时依赖另含 chinese-numbering）；**禁止** lodash
   （代码与注释都不出现该词）。
2. predicate / compat 划分：isXxx 谓词从 es-toolkit/predicate 导（isString isNumber
   isBoolean isFunction isNil isNotNil isUndefined 等）；仅 predicate 没有的才用
   es-toolkit/compat（isArray isObject defaultTo values keys toPairs range uniq clamp
   sum isEmpty 等）。一个文件两类都用时分两行。
3. **类型判断绝对禁止 typeof**——一律 predicate 的 isXxx。
4. **空值比较禁止 === undefined / !== undefined / === null / !== null**——一律
   isNil / isNotNil（类型守卫；**禁止** !isNil(x)，用 isNotNil(x)；可直传 filter(isNotNil)）。
5. **空值默认禁止 ?? 和 ||**——用 compat 的 defaultTo(x, 默认值)。
6. **主动赋空值用 void 0**——禁止直接写 undefined（类型标注里的 | undefined 不受限）。
7. 新代码一律子路径导入 es-toolkit；触碰旧文件时顺手迁移根导入。

## 4. 验证（结构/数据改动后必跑）

```
pnpm test        # TS 单元测试全量
```

任何一个红了就**禁止**提交。改动涉及数据或目录时，额外确认生成器重跑零差异
（幂等，见 spec/08 §1）。改动数据消费逻辑后，跑 ts-dev/verify/verifyScales.ts 兜底。

## 5. 分支、提交与推送纪律

1. 开发在 refactor/vX.Y 分支；提交遵循 Conventional Commits（中文，正文写清动机与验证结果）。
2. 发布：切 main → git merge --squash 压缩成一个提交（正文按「特性/修复/文档/结构/验证」
   分组）→ 打注解 tag vX.Y.Z（与 npm 版本一致）→ 开发分支不删，改名存档。
3. **默认每次对话/任务完成后 commit 当前未提交的所有改动**：git add -A，
   提交信息遵循 Conventional Commits（中文，正文写清动机与验证结果）。
4. **完成后绝对禁止执行 git push 或任何推送远程的命令**——只允许在用户明确说
   「push」时执行；任何情况下不得自动推送、不得顺带推送、不得推完 main 顺手推别的分支。
