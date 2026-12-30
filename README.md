# music12

乐理计算库 —— TypeScript / Go / Rust 三语言同构实现。音符、音程、和弦、调式、调号、反向识别。

> **核心理念：以钢琴键（pianoKeyId，0-11）为一等公民，查询走预烘焙哈希表。**
>
> 传统的乐理库以音名（C/D/E...）为核心，但音名带了记谱歧义（C# 还是 Db？）。music12 把**钢琴键**（半音位置）作为基础抽象——每个键是客观唯一的物理存在。音名只是键的「记谱身份」，和弦/调式都建立在键的集合之上。等音、等和弦、转位等问题自然消解为同一个键集合的不同解释。和弦/音阶识别的全部裁决经烘焙管线固化进表——运行时纯查表 O(1)，3~7 音键集全量覆盖。
>
> **典型例子——减七和弦的重降号**：Cdim7 的七度音，按记谱法严格推算是重降 B，但它在钢琴上与 A 是同一个键（pianoKeyId 都是 9）。传统记谱要纠结写哪个名字，music12 直接用 pianoKeyId 9 表示这个音——重降号的记谱包袱在键的层面自然消解，需要严格记谱时再取等音身份。

## 特性

- **Note** — 音符 = (step, alter, octave) + pianoKeyId；pitchValue 正反双向（逻辑八度正向、floor/mod 反向双射）
- **Interval** — 度数（7 进制语义）+ 半音（12 进制精确）双重表达
- **Chord** — 三层镜像架构：第一层 18 个原子功能骨架 + 内部 97 词典双射认亲 → 第二层实时琴键合成（`keyMask`、`degreeToPianoKeyId`）→ 第三层 `ChordSpelling` + `spellingToNotes` 严格五线谱拼写，并支持 `Chord.fromSymbol` / `parseChordSymbol` 四阶段符号解析
- **Scale** — 三层镜像架构：第一层 **45 个唯一客观音程结构**（`ScaleMode`）× **63 张 1:N 文化与音级角色档案卡**（`ScaleProfile`：6 种音级角色 + 1 半音解决倾向）→ 第二层无表实时琴键合成 → 第三层 `ScaleSpelling` 五线谱拼写与调号推导
- **Find** — 3~7 音 3,223 键集 O(1) 哈希识别（含客观 `bassPianoKeyId` / `isRootPosition` / `isInversion` 真值）+ `findNotesInChords` / `findNotesInScales` 对偶包含关系反查（7 档冷热 `T_ScaleScope`）+ `scoreChroma` / `findChordWeighted` 连续权重打分 + 全链路零胶水直通的 `formatChordSymbol` / `simplifyChord` / `formatChordDegree`
- **KeySignature** — 调号代数、五度圈、关系调/等音调/相邻调（理论调显式标记并附等音建议）
- **三语言同构** — typescript/（npm 包本体）、go/、rust/ 移植，行为对齐同一套 spec + static-data
- **CLI** — go/cmd/music12 单二进制 40 个动词，JSON 输出，五平台预编译分发
- **Tree-shakable** — 子路径导入（music12/note），按需打包

## 安装

```bash
npm install music12
# or
pnpm add music12
```

### Go 引入

Go 的 `go.mod` 位于仓库 `go/` 子目录（三语言 monorepo，各语言独立管辖），module 路径为 `github.com/guohub8080/music12/go/v5`——仓库地址 + `/go` + major 版本后缀 `/v5`（Go 惯例：major ≥ 2 必须编进路径，版本升级即换路径）；再往后的段是**包目录**：

```bash
go get github.com/guohub8080/music12/go/v5/chord
```

```go
import "github.com/guohub8080/music12/go/v5/chord"

c := chord.New(0, "dom7")  // C7（根音 pianoKeyId=0）
```

- `go get` 拉取的是整个 Go module（`go/` 目录），`/chord` 只是声明要导入的入口包
- import 永远写全路径：module 路径 + 包目录；包名 = 目录名
- 与 TS 子路径一一对应：`music12/chord` ↔ `.../music12/go/chord`
- 可用包：note / interval / chord / chordformula / scale / scalemode / find / fifth / keysig / radix / factory / pianokey / keymask / data

### Rust 引入

crate 位于仓库 `rust/` 目录（包名 `music12`，纯计算零第三方依赖），monorepo 内部以 path 依赖消费：

```toml
[dependencies]
music12 = { path = "../rust" }
```

也可以走 git 依赖直接消费（仓库根已挂 workspace 清单，不经过 crates.io、不占 name、随时可撤）：

```toml
[dependencies]
music12 = { git = "https://github.com/guohub8080/music12", tag = "v5.0.0" }
```

`tag` 可换 `rev`（锁 commit）或 `branch`（浮动跟随）。crates.io 发布通道保留待议——该渠道版本一经发布不可删除，与「仓库即版本源」的策略冲突。

## 快速上手

```ts
import { Chord } from "music12/chord"
import { getNote, getChord, getScale } from "music12/factory"
import { findChord, formatChordSymbol, getBassPianoKeyId, slashDisplay } from "music12/find"

const note = getNote("C", 0, 4)                          // C4
const chord = getChord("C", 0, "dom7").ext(13).set("#11") // C13#11（从 18 骨架叠置）
const parsed = Chord.fromSymbol("Cmaj7#11")              // 直接解析乐谱符号
const scale = getScale("C", 0, "NATURAL_MAJOR")          // C 大调

// 反向识别：弹了 C-E-G-Bb（MIDI 60-64-67-70），只留原位即直接锁定 C7
const results = findChord([60, 64, 67, 70], { onlyRootPosition: true })
// [{ formulaId: "dom7", isExact: true, isRootPosition: true, transform: {}, cost: 0, tier: 1, ... }]

// 等和弦并列：C6 与 Am7 是同一键集 [0,4,7,9]，两个读法都返回并自动标注原位/转位
findChord([60, 64, 67, 69])
// [{ formulaId: "maj6", isRootPosition: true, ... }, { formulaId: "min7", isInversion: true, ... }]

// 调号感知记谱输出与转位工具
formatChordSymbol(parsed, { qualityStyle: "jazz" }) // "CΔ7#11"
getBassPianoKeyId([64, 67, 72])                     // 4（E）
slashDisplay(results[0], [64, 67, 70, 72])          // "C7/E"
```

> 完整入门见 [快速上手文档](./documents/01-getting-started.md)。

## CLI（music12）

单二进制、纯标准库、JSON 输出。安装预编译版本：

```bash
bash skills/music12/scripts/install.sh
```

```bash
music12 note create C4                # 音符：pianoKeyId/pitchValue
music12 chord find 60,64,67,69        # 识别：maj6 与 min7 并列
music12 scale create --root 0 --mode DORIAN
music12 keysig alters 1               # 一个升号：G 大调/E 小调
music12 find-scale 0,2,4,5,7,9,11     # 键集反查调式
```

14 个顶层命令：note / interval / chord / scale / keysig / radix / find / find-scale / formulas / modes / fifth / constants / version / help。

## 目录结构

```
typescript/    TS 库本体（npm 发布的就是它）
go/            Go 移植（data 烘焙表 + 运行时包 + cmd/music12 CLI）
rust/          Rust 移植（零依赖 + data 模块）
static-data/   编译产物 JSON（构建时生成，只读不手改）
ts-dev/        开发工具：生成器 + raw-static/ 数据源头（json5，手改）
spec/          严格规范分册——三语言移植的最高裁决基准
test/          单元测试 + 黄金向量
documents/     人类可读分章文档
skills/        agent skill 分发层（SKILL.md + install.sh）
.github/       CI（go-test）+ Release（goreleaser 五平台）
comparisons/   与八个同类库的深度对比（tonal/teoria/music21/gingo 等）
```

数据流：ts-dev/raw-static/*.json5（手改源头）经 pnpm gen:static-data 编译到 static-data/*.json（产物，只读）。三语言共享同一份烘焙表——go/data 与 rust/src/data 的 gen_* 表由生成器产出，幂等。

## 多语言移植契约

- 纯计算零第三方依赖（标准库可用）
- 基准 = spec + static-data：行为以规范分册与烘焙表为准
- 行为分歧以 TS 实测为最高裁决

详见 [spec/README](./spec/README.md)。

## 文档

| 文档 | 内容 |
|---|---|
| [快速上手](./documents/01-getting-started.md) | 核心概念、安装、第一个例子 |
| [Radix](./documents/02-radix.md) | 7 进制（音名）/ 12 进制（半音）双体系 |
| [Note](./documents/03-note.md) | 音符、pianoKeyId、pitchValue |
| [Interval](./documents/04-interval.md) | 音程双重表达 |
| [Chord](./documents/05-chord.md) | 18 骨架和弦模型、第三层拼写与符号解析 |
| [ChordFormula](./documents/06-chord-formula.md) | 97 条和弦图鉴与多维 tags 标签系统 |
| [Scale](./documents/07-scale.md) | 45 唯一结构 × 63 档案、第三层拼写与顺阶和弦 |
| [Find](./documents/08-find.md) | 反向识别、对偶包含反查、Chroma 打分、格式化与简化 |
| [Factory](./documents/09-factory.md) | 工厂函数 |
| [Advanced](./documents/10-advanced.md) | 五度圈与调号导航 |

规范分册（spec/）按模块拆分，含核心概念、数据流、移植契约与乐理对账（spec/11）。

## 验证

```bash
pnpm test                 # TS：全量单测 + 跨语言黄金向量回放
cd go && go test ./...    # Go：15 个包
cd rust && cargo test
```

## License

MIT
