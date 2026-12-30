# 08 · 数据管线与烘焙规范

## 1. 数据流总纲（normative）

```
ts-dev/raw-static/*.json5     ← 手改的数据源头（JSON5，带 // 注释，共 9 个定义表）
        │  npx tsx ts-dev/build-all.ts（编译 + 基座表 + 哈希烘焙 + 终检）
        ▼
static-data/*.json            ← 编译/生成产物（gitignore，构建时生成；只读，永不手改）
        │  typescript/ 各 data.ts 以 @static-data/xxx.json 导入
        │  ts-dev/port/generatePortData.ts 同步发射 go/data/gen_*.go 与 rust/src/data/gen_*.rs
        ▼
typescript/ · rust/ · go/ 运行时（哈希直查 + 三层按需推导，零实例巨表）
```

- 手改数据**必须**且**只能**改 `ts-dev/raw-static/*.json5`，然后跑 `npx tsx ts-dev/build-all.ts`。
- `static-data/*.json` 是产物：**禁止**手改（改了也会被下次编译覆盖）；**必须**保持 gitignore。
- 产出**必须**幂等：重跑 `build-all.ts`、`gen-vectors.ts` 与 `generatePortData.ts` 后 `git diff` 必须为零。
- **三端零实例巨表铁律（v6.0 定稿，用户裁决 2026-12-30）**：随音阶（`ScaleMode → Scale → ScaleSpelling`，`spec/05 §1`）与和弦（`18 骨架/97 公式 → Chord → ChordSpelling`，`spec/04 §1–§4`）镜像三层递进架构全面落地，**正式废除**全部预烘焙实例巨表与移植冗余表：
  - **音阶侧**：废除 `static-data/scale-instances.json`、`static-data/scale-instances-major-minor.json`、`ts-dev/generateScaleInstances.ts`、Rust `gen_scale_instances.rs` 与 Go `gen_scale_instances.go`；`scale-hash.json` 同步精简为纯第二层身份索引（108 键集 → `{ rootPianoKeyId, rootPianoKeySymbol, scaleModeId }`，拼写统一委托第三层 `Scale.getSpellings()`）；
  - **和弦侧**：废除 `static-data/chord-instances.json`（1.3 MB）、`ts-dev/generateChordInstances.ts`、Rust `gen_nearest_chords.rs` 与 Go `gen_nearest_chords.go`；`chord-formulas.json` 编译注入 `baseKeyMask`（以 `0` 为根的 12-bit 位掩码），`findNotesInChords` 与 `findPcset` 在内存初始化期直接将 97 条 `baseKeyMask` 位旋转 12 根音构建轻量位掩码池，五线谱音名拼写统一委托第三层 `Chord.getSpellings()`。

json5 源清单：`bake-rules` / `chord-formulas` / `fifth` / `interval` / `pcset-formulas` /
`pianokey` / `scale-modes`（45 唯一半音模板）/ `scale-profiles`（63 张文化/音级角色档案）/ `special-sets`（共 9 个定义表）。

## 2. 烘焙管线五步（和弦识别管线，`ts-dev/decompose/`）

### 第 1 步：公式源

`chord-formulas.json5`（97 公式，基座 DSL 见 `spec/04 §6`）+ `special-sets.json5`
（117 形人工命名 set）+ `bake-rules.json5`（保留管线规则）+ `scale-modes.json5`（45 唯一结构）+ `scale-profiles.json5`（63 档案卡）。

### 第 2 步：编译为标准 JSON

`compileStaticData.ts`：
- 和弦：DSL 递归展开 + 18 骨架双射字段（`skeletonId` / `triadSkeletonId` / `isSkeleton` / `decorations`）、`baseKeyMask`（以 `0` 为根的 12-bit 键位掩码）与 `tags` 派生回填 → `chord-formulas.json`（编译期强断言 97/97 双射零碰撞）；
- 音阶：`scale-modes.json5` 换算 1–7 度 7 槽对齐的 `degreeIntervals` / `degreeSemitones` / `semitones` / `baseKeyMask` / `degreeAlterations` → `scale-modes.json`（**编译期强断言 45/45 音程结构 100% 唯一零碰撞**）；`scale-profiles.json5` 校验展开 → `scale-profiles.json`（**编译期强断言**：① 63 个 `profileId` 全局唯一且 `canonicalModeId` 均属于 45 结构；② `degrees` 仅覆盖有效非空度且第 `1` 级恒为 `"tonic"`；③ 角色枚举严格限于 `"tonic" | "characteristic" | "leading" | "pillar" | "normal" | "passing"`，中国七声 15 调式的 `"pillar"` 正音、`"passing"` 二变偏音及 `tendencyTo` 半音邻接目标与宫音位置 100% 数学一致）。
json5 的注释**禁止**进产物。

### 第 3 步：生成 12 根音实例

`gen-base.ts`（已内联并入 `build-all.ts`）读 `chord-formulas.json`（**不依赖 src**，自给自足）：
97 公式 × 12 根 = **1164** 基座实例（`base-instances.json`，含音集字段，根音字段统一为 `rootPianoKeyId`）。

### 第 4 步：穷举倒推 + 三层保留

`engine.ts`（倒推引擎：根音必须在输入键集；`omit`/`add` 配对 `alter`；构建 `transform` 方案）
+ `bake.ts`（穷举 `C(12,K)` 键集 × 1164 基座，硬性排除 + 加权 `cost` + `tier` 分组，
经三层保留管线固化 → `chord-hash-{3..7}.json`，每条记录携带 `rootPianoKeyId` / `rootPianoKeySymbol`）。

三层保留管线（定义在 `bake-rules.json5`，`bake.ts` 逐层执行）：

| 层 | 谁决定 | 管什么 |
|---|---|---|
| policy | 通用参数 | 每键集条数上限 `maxEntries` / `tier` 上限 `tierCeiling`（最后执行） |
| rules | 类型化规则 | `when/then` 声明式过滤（`exact-exclusive`：完全命中即唯一解释，等和弦多名全保留；`set-exclusive`：set 命中时 chord 只留 `cost=0` 平行解释） |
| verdicts | 人工裁决 | prime form 为键逐键集钦定（优先级最高）；`anchor + rootShift` 表达相对偏移，12 移调自动生效；`filterRest` 控制未列条目 |

- verdicts 的键**必须**是 prime form（键集内每个音轮流当起点 0，取数值字典序最小形态；
  不做倒影等价，大小三和弦必须区分）。
- keep 条目全部匹配不到时 bake **必须** `exit(1)` 拒绝烘焙（禁止静默产出空键集）。
- 被过滤条目写 `filtered-{K}.json` sidecar（审核依据，报告灰显）。

### 第 5 步：报告

`hash{K}-report.ts` → `hash{K}-report.md`：按 tier 分区、来源标注
（✋ 人工裁决 / ⚙ 类型化规则 / 🗑 被过滤）、顶部统计。

## 3. 终检与验证（必须全绿才许提交）

| 工具 | 职责 |
|---|---|
| `ts-dev/verify/verifyChordFormulas.ts` | 97 公式展开与 18 骨架双射零碰撞校验（1407 项断言） |
| `ts-dev/decompose/verify-hash.ts` | 烘焙后置校验：全量 round-trip（哈希条目 `restoreChord` 后 `pianoKeyIds` 与键集一致，及 `scale-hash.json` 45 结构 + 63 `profileIds` 覆盖校验）；独立于 bake（防自举死锁） |
| `ts-dev/verify/verifyScales.ts` | 45 唯一结构 × 12 根音 + 63 调式档案与五度圈交叉乐理对拍（`npx tsx` 直跑，不依赖 vitest） |
| `pnpm test`（vitest） | 单元测试全量；`pretest` 先跑 `build-all.ts` |
| `ts-dev/gen-vectors.ts` | 生成 `test/vectors/golden-vectors.json` 与 `test/vectors/api-v60-vectors.json` 跨语言黄金测试向量 |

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
