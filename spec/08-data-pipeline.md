# 08 · 数据管线与烘焙规范

## 1. 数据流总纲（normative）

```
ts-dev/raw-static/*.json5     ← 手改的数据源头（JSON5，带 // 注释，共 9 个文件）
        │  pnpm gen:static-data（ts-dev/index.ts：编译 + 生成）
        ▼
static-data/*.json            ← 编译/生成产物（gitignore，构建时生成；只读，永不手改）
        │  typescript/ 各 data.ts 以 @static-data/xxx.json 导入
        ▼
typescript/ 运行时（哈希直查，零计算）
```

- 手改数据**必须**且**只能**改 ts-dev/raw-static/*.json5，然后跑 pnpm gen:static-data。
- static-data/*.json 是产物：**禁止**手改（改了也会被下次编译覆盖）；**必须**保持 gitignore。
- 产出**必须**幂等：重跑 pnpm gen:static-data 与 gen:golden 后 git diff 必须为零。
- chord-instances / scale-instances 无 json5 源：生成器用乐理类实时计算产出。

json5 源清单：bake-rules / chord-formulas / fifth / interval / pcset-formulas /
pianokey / scale-modes / special-sets（8 个定义表）。

## 2. 烘焙管线五步（和弦识别管线，ts-dev/decompose/）

### 第 1 步：公式源

chord-formulas.json5（88 公式，基座 DSL 见 spec/04 §6）+ special-sets.json5
（114 形人工命名 set）+ bake-rules.json5（保留管线规则）。

### 第 2 步：编译为标准 JSON

compileStaticData.ts：DSL 递归展开 + 派生字段回填 → chord-formulas.json。
json5 的注释**禁止**进产物。

### 第 3 步：生成 12 根音实例

gen-base.ts 读 chord-formulas.json（**不依赖 src**，自给自足）：
88 公式 × 12 根 = **1056** 基座实例（base-instances.json，含音集字段）。

### 第 4 步：穷举倒推 + 三层保留

engine.ts（倒推引擎：根音必须在输入键集；omit/add 配对 alter；构建 transform 方案）
+ bake.ts（穷举 C(12,K) 键集 × 1056 基座，硬性排除 + 加权 cost + tier 分组，
经三层保留管线固化 → chord-hash-{3..7}.json）。

三层保留管线（定义在 bake-rules.json5，bake.ts 逐层执行）：

| 层 | 谁决定 | 管什么 |
|---|---|---|
| policy | 通用参数 | 每键集条数上限 maxEntries / tier 上限 tierCeiling（最后执行） |
| rules | 类型化规则 | when/then 声明式过滤（exact-exclusive：完全命中即唯一解释，等和弦多名全保留；set-exclusive：set 命中时 chord 只留 cost=0 平行解释） |
| verdicts | 人工裁决 | prime form 为键逐键集钦定（优先级最高）；anchor + rootShift 表达相对偏移，12 移调自动生效；filterRest 控制未列条目 |

- verdicts 的键**必须**是 prime form（键集内每个音轮流当起点 0，取数值字典序最小形态；
  不做倒影等价，大小三和弦必须区分）。
- keep 条目全部匹配不到时 bake **必须** exit(1) 拒绝烘焙（禁止静默产出空键集）。
- 被过滤条目写 filtered-{K}.json sidecar（审核依据，报告灰显）。

### 第 5 步：报告

hash{K}-report.ts → hash{K}-report.md：按 tier 分区、来源标注
（✋ 人工裁决 / ⚙ 类型化规则 / 🗑 被过滤）、顶部统计。

## 3. 终检与验证（必须全绿才许提交）

| 工具 | 职责 |
|---|---|
| ts-dev/decompose/verify-hash.ts | 烘焙后置校验：全量 round-trip（哈希条目 restoreChord 后 pianoKeyIds 与键集一致）；独立于 bake（防自举死锁） |
| ts-dev/verify/verifyScales.ts | 12354 项乐理对拍（npx tsx 直跑，不依赖 vitest） |
| pnpm test（vitest） | 单元测试全量；pretest 先跑 build-all.ts |
| test/vectors/golden-vectors.json | 黄金向量回归 |

## 4. 工程铁律（历史教训固化）

1. **生成器不得依赖消费端**：bake 链**禁止** import src 出口（曾因 import restoreChord →
   @chord → findByHash → 哈希产物形成 fresh clone 鸡生蛋死锁）；终检独立后置。
2. **单入口构建**：build-all.ts 纯函数式串全链（gen → bake 3/4/5(/6/7) → verify），
   **禁止**用 pnpm 多命令 && 长链（OOM 事故：4GB 管道缓冲耗尽）。
3. **构建链即自举链**：fresh clone 场景（rm 全部产物 → 全链重建）**应**定期模拟验证
   （pretest 曾靠工作区残留假绿，发生过 nan 空表事故）。
4. **每个错误必须有致命信号**：警告不处理就进化为 exit(1)；错误一定会发生
   （verdict 键手写非规范形 / json5 双层闭合 / 同度双音进主表等全部真实发生过）。
5. **乐理判例法**（部分判据）：等音标签跟着结构位置走（五度在场记 ♭13/♯11，
   缺席记 ♯5/♭5）；transform 出现 sharp:3 / flat:3 / sharp:7 即 guide tone 变形，
   优先考虑 set；三音语境记 add2 不记 add9；公式本体 + 唯一外挂钉 chord 不升 set；
   升 set 三判据（无 cost0 + chord 全凑数 + 身份）；同根去冗、异根保留。
   完整判例与工作流见 ts-dev/decompose/README.md「经验教训」。

## 5. 调式判据（音层数据改动时）

改动任何 json5 源后**必须**：pnpm gen:static-data → 重跑 bake（经 build-all.ts）→
重出报告 → 三移调抽验 → 终检全绿 → git diff 确认幂等 → 提交。
