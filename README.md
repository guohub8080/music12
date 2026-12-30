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
- **CLI** — `go/cmd/music12` 单二进制（`v6.0.0`，46 个域动词 + 7 个顶层快捷/命令，JSON 输出，五平台预编译分发）
- **Tree-shakable** — 12 个子路径导出（`music12/note`、`music12/chord`、`music12/scale-mode`、`music12/pianokey` 等），按需打包

## 安装

```bash
npm install music12
# or
pnpm add music12
```

### Go 引入（`/go/v6`）

Go 的 `go.mod` 位于仓库 `go/` 子目录（三语言 monorepo，各语言独立管辖），module 路径为 `github.com/guohub8080/music12/go/v6`——仓库地址 + `/go` + major 版本后缀 `/v6`（Go 惯例：major ≥ 2 必须编进路径，纯标准库零第三方依赖）；再往后的段是**包目录**：

```bash
go get github.com/guohub8080/music12/go/v6/chord
```

```go
import (
	"github.com/guohub8080/music12/go/v6/chord"
	"github.com/guohub8080/music12/go/v6/find"
)

c, err := chord.New(0, chord.SkeletonDom7) // C7（18 原子骨架之一，根音 pianoKeyId=0）
if err == nil {
	_, _ = c.Ext(13)
	_, _ = c.Set("#11")                       // C13#11
	symbol, _ := find.FormatChordSymbol(c, nil) // "C13#11"
	_ = symbol
}
```

- `go get` 拉取的是整个 Go module（`go/` 目录），`/chord` 只是声明要导入的入口包
- import 永远写全路径：module 路径 + 包目录；包名 = 目录名
- 与 TS 子路径一一对应：`music12/chord` ↔ `github.com/guohub8080/music12/go/v6/chord`
- 可用包（连同根包与 CLI 共 16 个包）：`note` / `interval` / `chord` / `chordformula` / `scale` / `scalemode` / `find` / `fifth` / `keysig` / `radix` / `factory` / `pianokey` / `keymask` / `data` / `cmd/music12`

### Rust 引入（`music12 = "6.0"`）

crate 位于仓库 `rust/` 目录（包名 `music12`，`v6.0.0`，默认纯计算零第三方依赖，支持纯可选 `serde` feature，提供 `prelude` 与统一 `Music12Error`），monorepo 内部以 path 依赖消费：

```toml
[dependencies]
music12 = { path = "../rust" }
# 如需 serde 序列化/反序列化（例如 Tauri IPC）：
# music12 = { path = "../rust", features = ["serde"] }
```

也可以走 git 依赖直接消费（仓库根已挂 workspace 清单，不经过 crates.io、不占 name、随时可撤）：

```toml
[dependencies]
music12 = { git = "https://github.com/guohub8080/music12", tag = "v6.0.0" }
```

```rust
use music12::prelude::*;

let mut c = Chord::new(0, SkeletonId::Dom7)?; // C7（18 原子骨架之一）
c.ext(13)?.set("#11")?;                       // C13#11
let symbol = format_chord_symbol(&c, None)?;  // "C13#11"
let hits = find_chord(&[60, 64, 67, 70], &FindConfig::new().only_root_position(true))?;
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
if (results[0].type === "chord") {
  slashDisplay(results[0], [64, 67, 70, 72])        // "C7/E"
}
```

> 完整入门见 [快速上手文档](./documents/01-getting-started.md)。

## CLI（music12 v6.0.0）

单二进制、纯标准库、JSON 输出。安装预编译版本：

```bash
bash skills/music12/scripts/install.sh
```

```bash
music12 note create C4                                              # 音符：pianoKeyId/pitchValue
music12 chord create --root 0 --skeleton dom7 --ext 13 --set '#11'  # 18 骨架叠置 → C13#11
music12 chord parse "Cmaj7#11/E"                                    # 四阶段乐谱符号解析
music12 chord find 60,64,67,69                                      # 识别：maj6 原位与 min7 转位并列
music12 scale create --root 0 --mode DORIAN                         # 第二层客观琴键调式
music12 scale notes-in C,E --scope majorMinor                       # 对偶包含关系反查（7 档冷热 scope）
music12 keysig alters 1                                             # 一个升号：G 大调/E 小调
music12 find-scale 0,2,4,5,7,9,11                                   # 键集反查调式
```

14 个顶层入口：`note` / `interval` / `chord` / `scale` / `keysig` / `radix`（共 46 个域动词）+ `find` / `find-scale` / `formulas` / `modes` / `fifth` / `constants` / `version` / `help`。完整命令参考见 [skills/music12/SKILL.md](./skills/music12/SKILL.md)。

## 目录结构

```
typescript/    TS 库本体（npm 发布的就是它，music12@6.0.0）
go/            Go 移植（github.com/guohub8080/music12/go/v6，data 烘焙表 + 运行时包 + cmd/music12 CLI）
rust/          Rust 移植（music12 v6.0.0，默认零依赖 + 可选 serde + data 模块）
static-data/   编译产物 JSON（构建时生成，只读不手改，零实例巨表）
ts-dev/        开发工具：生成器 + raw-static/ 9 张 JSON5 数据源头（手改）
spec/          严格规范分册——三语言移植的最高裁决基准
test/          单元测试 + 跨语言黄金向量（golden-vectors 2,040 条 + api-v60-vectors 252 条）
documents/     人类可读分章文档（01–10）
skills/        agent skill 分发层（SKILL.md + README.md + scripts/install.sh）
.github/       CI（go-test）+ Release（goreleaser 五平台）
comparisons/   与八个同类库的深度对比（tonal/teoria/music21/gingo 等）
```

数据流：`ts-dev/raw-static/*.json5`（9 张手改源头，含 `scale-modes.json5` 45 结构与 `scale-profiles.json5` 63 档案）经 `npx tsx ts-dev/build-all.ts` 编译烘焙到 `static-data/*.json`（只读产物，彻底废除三端预烘焙实例巨表）。三语言共享同一份烘焙表——`go/data` 与 `rust/src/data` 的 `gen_*` 表由 `ts-dev/port/generatePortData.ts` 幂等发射。

## 多语言移植契约

- 纯计算、默认零第三方依赖（标准库可用；Rust 提供纯可选 `serde` feature）
- 基准 = spec + static-data：行为以规范分册与烘焙表为准
- 行为分歧以 TS 实测与跨语言黄金向量为最高裁决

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

规范分册（`spec/`）按模块拆分，含核心概念、数据流、移植契约与乐理对账（`spec/11`）。

## 验证

```bash
pnpm typecheck && pnpm test                              # TS：全量单测 + 跨语言黄金向量回放
go -C go vet ./... && go -C go test -count=1 ./...       # Go：16 个包 + 2,292 条黄金向量
cargo test --manifest-path rust/Cargo.toml               # Rust：默认零依赖 + 2,292 条黄金向量
cargo test --manifest-path rust/Cargo.toml --features serde # Rust：可选 serde 往返验证
```

## License

MIT
