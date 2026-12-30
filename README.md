# music12

**确定性乐理计算与和声分析引擎** —— TypeScript / Rust / Go 三语言同构实现，配套 AI Agent 渐进式双擎 Skill 与跨平台 JSON CLI。

> **核心哲学：以钢琴键（`pianoKeyId`，`0–11`）为一等公民，和弦与音阶采用 100% 镜像对称的三层递进架构。**
>
> 传统乐理库以音名字符串（`"C#"` / `"Db"`）为底座，导致记谱歧义贯穿全链路。`music12` 将十二平均律的客观物理琴键 **`pianoKeyId (0–11)`** 与五线谱七进制拼写彻底分层：
> - **第一层（抽象结构模板）**：和弦 **18 个原子功能骨架**（幕后双射 97 条标准词典）；音阶 **45 个唯一客观音程结构** × **63 张中西文化与音级角色档案卡**。
> - **第二层（客观琴键与位掩码层）**：`Chord` 与 `Scale` 纯模 12 实时合成 + 12-bit `keyMask` 位运算，3~7 音 3,223 种键集 O(1) 预烘焙哈希直查，零实例巨表、永不因多重升降号越界崩溃。
> - **第三层（五线谱严格记谱层）**：按需下探 `ChordSpelling` / `ScaleSpelling`，依七进制一音一字母铁律实时推导升降号（如 `Fm → F, A♭, C`、`Cdim7 → C, E♭, G♭, B𝄫`；遇三重升降超界显式报错并给出同键最简等音建议）。

---

## 核心特性（`v6.0.0`）

- **Note & Interval** — `(step, alter, octave)` 七进制记谱语义 × `pianoKeyId` 十二进制物理位置双体系；逻辑八度与实际八度严格双射，全链路支持跨零界负音高正模回卷（`C♭0 = -1 → pianoKeyId 11`）。
- **Chord（三层镜像 + 四阶段解析）** — 新建入口仅需面向 **18 个原子功能骨架**（`.ext(9|11|13)`、`.set(...)`、`.toSkeleton()`、`.toTriadSkeleton()`），内部 97 公式 O(1) 自动认亲；内置零依赖四阶段解析器 `parseChordSymbol` / `Chord.fromSymbol`（支持 Pop/Jazz Unicode、Harte 25 shorthand、斜杠转位、`C5`、`N.C.`、`X`）；第三层 `getSpellings()` + `spellingToNotes()` 精准落谱。
- **Scale（45 结构 × 63 角色档案 + 三层拼写）** — 消除同形音阶冗余，通过 6 类客观音级角色（`tonic | characteristic | leading | pillar | normal | passing` + `tendencyTo` 半音解决指向）精确区分西乐自然大调 vs Ionian、Dorian vs 中国雅乐/清乐/燕乐七声调式（五正音 `pillar` 与二变偏音 `passing`）。
- **Find & Chroma（O(1) 反查 · 7 档冷热池 · 零胶水输出）** — `findChord` 直接输出客观 `bassPianoKeyId` / `isRootPosition` / `isInversion`；`findNotesInChords` 与支持 **7 档 `T_ScaleScope`** 的 `findNotesInScales` 统一单音/多音对偶包含反查；`scoreChroma` / `findChordWeighted` 提供抗经过音连续权重打分；所有结果无需转换即可直传 `formatChordSymbol` / `simplifyChord`（0–3 档）/ `formatChordDegree`（Roman & Nashville）。
- **三语言零依赖同构** — TypeScript（12 个 tree-shakable 子路径）、Rust（默认零第三方依赖 + 纯可选 `serde` + 栈上零分配 Chroma + 零 `.unwrap()`）、Go（`/go/v6` 16 包纯标准库零依赖），共同通过 **2,040 + 252 = 2,292 条跨语言黄金测试向量** 100% 零偏差对拍。
- **AI Agent 渐进式双擎 Skill** — `skills/music12/` 内置免 `npm install` 的单文件 JS 纵向组合沙盒（`eval.mjs`）+ 跨平台单二进制 Go CLI，赋予 AI 零幻觉的整曲和声推演能力。

---

## 安装与多语言引入

### 1. TypeScript / JavaScript（npm）

```bash
pnpm add music12
# or
npm install music12
```

支持主入口具名导入与 **12 个独立子路径**按需导入（`note`、`pianokey`、`interval`、`chord`、`chord-formula`、`scale`、`scale-mode`、`find`、`key-signature`、`circle-of-fifths`、`radix`、`factory`）。

### 2. Rust（`music12 = "6.0"`）

位于 `rust/` 目录，默认**零第三方依赖**，提供 `prelude`、统一 `Music12Error` 及纯可选 `serde` feature（适配 Tauri IPC / JSON 持久化）：

```toml
[dependencies]
music12 = { git = "https://github.com/guohub8080/music12", tag = "v6.0.0" }
# 开启可选 serde 序列化支持：
# music12 = { git = "https://github.com/guohub8080/music12", tag = "v6.0.0", features = ["serde"] }
```

```rust
use music12::prelude::*;

let mut c = Chord::new(0, SkeletonId::Dom7)?;
c.ext(13)?.set("#11")?;                                                    // C13#11
let symbol = format_chord_symbol(&c, None)?;                               // "C13#11"
let sp = Chord::new(5, SkeletonId::Min3)?.get_preferred_spelling(None);    // Fm -> F, Ab, C
let hits = find_chord(&[60, 64, 67, 70], &FindConfig::new().only_root_position(true))?;
```

### 3. Go（`github.com/guohub8080/music12/go/v6`）

位于 `go/` 目录，**纯标准库零第三方依赖**，共 16 个子包与 TS 子路径一一对应：

```bash
go get github.com/guohub8080/music12/go/v6@v6.0.0
```

```go
import (
	"github.com/guohub8080/music12/go/v6/chord"
	"github.com/guohub8080/music12/go/v6/find"
)

c, err := chord.New(0, chord.SkeletonDom7) // C7（18 原子骨架之一）
if err == nil {
	_, _ = c.Ext(13)
	_, _ = c.Set("#11")
	symbol, _ := find.FormatChordSymbol(c, nil) // "C13#11"
	_ = symbol
}
```

---

## TypeScript 快速上手

```ts
import { Chord, parseChordSymbol, spellingToNotes } from "music12/chord"
import { Scale } from "music12/scale"
import { getChord } from "music12/factory"
import {
  findChord,
  findChordWeighted,
  findNotesInScales,
  formatChordDegree,
  formatChordSymbol,
  simplifyChord,
} from "music12/find"

// 1. 18 原子骨架构建 + 装饰剥离 + 第三层严格五线谱等音拼写
const c13 = getChord("C", 0, "dom7").ext(13).set("#11") // matchedFormulaId: "dom13#11"
const skel = c13.toSkeleton()                           // 一键退回四音功能骨架 C7 ("dom7")

const fmSpelling = new Chord(5, "min3").getPreferredSpelling()
const fmNotes = spellingToNotes(fmSpelling, 4).map(n => n.simpleDescription)
// ["F4", "A♭4", "C5"]（严格三度叠置一音一字母，绝不误拼为 G♯）

// 2. 45 调式结构 × 63 文化角色档案（同音集区分西乐特征音与中国七声二变偏音）
const dDorian = new Scale(2, "DORIAN")      // 6 级 B: { role: "characteristic" }
const dYayue  = new Scale(2, "YA_YUE_YU")   // 6 级 B: { role: "passing", label: "变徵", tendencyTo: 7 }

// 3. O(1) 哈希识别（客观原位/转位真值）+ 零胶水直通格式化/简化/级数
const inv = findChord([64, 67, 72])[0]                  // E4-G4-C5 -> C 大三第一转位
formatChordSymbol(inv)                                  // "C/E"（isRootPosition: false, bassPianoKeyId: 4）

const cMajorCtx = { tonicPianoKeyId: 0, mode: "major" as const }
const parsed = parseChordSymbol("Dm11/A")
formatChordDegree(parsed, cMajorCtx)                    // "ii11/6"
formatChordSymbol(simplifyChord(parsed, 2))             // "Dm7"（Level 2 退回功能骨架）

// 4. 对偶包含关系反查（7 档冷热 scope）与带噪 MIDI / Chroma 抓和弦
findNotesInScales(["C", "E"], { scope: ["majorMinor", "pentatonic"], limit: 5 })
findChordWeighted([{ midi: 60, weight: 1 }, { midi: 64, weight: 1 }, { midi: 67, weight: 1 }, { midi: 62, weight: 0.1 }])
```

> 循序渐进的完整示例请阅读 [分章文档导读](./documents/README.md)（从 [01 · 快速上手](./documents/01-getting-started.md) 开始）。

---

## AI Agent Skill 与跨平台 CLI（[`skills/music12`](./skills/music12/README.md)）

仓库内置面向各类 AI Coding Agent 的通用**渐进式披露双擎技能包**，解决大模型心算乐理易产生幻觉及传统 CLI 只能单步横向调用的痛点：

```bash
# 方式 1：通过 Skills 协议一键安装（自带免 npm install 的单文件 JS 沙盒）
npx skills add guohub8080/music12

# 方式 2：直接复制到本地或项目级通用 Agent 技能目录
cp -R skills/music12 ~/.agents/skills/
```

### 引擎一：纵向代码组合沙盒（`scripts/eval.mjs`，免安装跨目录即用）

无需当前目录存在 `package.json` 或 `node_modules`，98 个类与函数已预注入顶层作用域，1 次调用即可完成整曲和弦进行纵向推演：

```bash
node skills/music12/scripts/eval.mjs --input '["Fmaj9","E7b9","Am9","Gm7","C7#11"]' << 'EOF'
const key = new Scale(5, "NATURAL_MAJOR")
const ctx = { tonicPianoKeyId: 5, mode: "major" }
return INPUT.map(sym => {
  const c = Chord.fromSymbol(sym)
  return {
    sym,
    roman: formatChordDegree(c, ctx, { system: "roman", qualityStyle: "jazz" }),
    skeletonInKey: (c.toSkeleton().keyMask & ~key.keyMask) === 0,
    beginner: formatChordSymbol(simplifyChord(c, 2), { keyContext: ctx }),
    staff: c.getPreferredSpelling("flat").notes.map(n => `${n.step}${n.alter}`).join(" "),
  }
})
EOF
```

### 引擎二：零依赖单文件 Go JSON CLI（`music12 v6.0.0`）

支持六平台预编译二进制一键安装（SHA-256 校验，共 **46 个域动词 + 7 个顶层命令**）：

```bash
bash skills/music12/scripts/install.sh

music12 chord create --root 0 --skeleton dom7 --ext 13 --set '#11'
music12 chord find --midi 60,64,67,69 --only-root-position
music12 chord simplify --symbol "Cmaj13#11/E" --level 2
music12 scale profiles --mode DORIAN
music12 scale notes-in --keys C,E --scope majorMinor,pentatonic --limit 5
```

详细用法见 [skills/music12/SKILL.md](./skills/music12/SKILL.md)、[API 签名速查表](./skills/music12/references/api.d.ts) 与 [CLI 全量命令字典](./skills/music12/references/cli-commands.md)。

---

## 仓库目录与数据流架构

```text
typescript/    TypeScript 权威实现（npm 包 music12@6.0.0，12 个子路径导出）
rust/          Rust 同构实现（crate music12 v6.0.0，默认零依赖 + 可选 serde）
go/            Go 同构实现（github.com/guohub8080/music12/go/v6，16 包纯标准库 + cmd/music12 CLI）
ts-dev/        数据编译、哈希烘焙、独立乐理验算、跨语言端口发射器 + raw-static/ 9 张 JSON5 源表
static-data/   构建期生成的标准 JSON 产物（gitignore，只读不手改，零实例巨表）
test/          单元测试（23 文件 / 574 用例）+ 跨语言黄金向量（2,040 + 252 条）
documents/     人类可读分章教程（01–10，含目录导读）
spec/          三语言严格工程与乐理规范分册（01–11，移植最高裁决基准）
skills/        AI Agent 渐进式双擎技能包（SKILL.md + references/ + scripts/eval.mjs & install.sh）
comparisons/   与 Tonal / Music21 / Teoria / Gingo 等八款主流开源乐理库的深度架构对比
```

## 文档导航

| 章节 | 主题 |
|---|---|
| [01 · 快速上手](./documents/01-getting-started.md) | 安装、子路径导入、`pianoKeyId` 核心心智与入门示例 |
| [02 · Radix](./documents/02-radix.md) | 7 进制（记谱度数）× 12 进制（物理半音）双计数系统数学根基 |
| [03 · Note](./documents/03-note.md) | 音符、逻辑/实际八度双射、等音异名、泛音列与半音移动 |
| [04 · Interval](./documents/04-interval.md) | 音程性质链（纯链/大小链）、度数与半音双重表达 |
| [05 · Chord](./documents/05-chord.md) | 18 原子功能骨架、自由装饰叠置、第三层 `ChordSpelling` 与四阶段符号解析 |
| [06 · ChordFormula](./documents/06-chord-formula.md) | 97 条标准和弦词典、双射认亲规则与五维 `tags` 标签检索 |
| [07 · Scale](./documents/07-scale.md) | 45 唯一调式结构 × 63 中西文化角色档案、第三层 `ScaleSpelling` 与顺阶和弦 |
| [08 · Find](./documents/08-find.md) | O(1) 哈希反查、对偶包含反查（7 档 `T_ScaleScope`）、Chroma 打分与零胶水格式化/简化/级数 |
| [09 · Factory](./documents/09-factory.md) | `getNote` / `getInterval` / `getChord` / `getScale` 音名工厂函数 |
| [10 · Advanced](./documents/10-advanced.md) | 五度圈几何代数与调号/关系调/等音调导航 |
| [AI 手册 (AGENTS.md)](./AGENTS.md) | 全栈三语言 API 速查表、常见误区与工程纪律 |
| [架构规范 (spec/)](./spec/README.md) | 11 册严格形式化规范与三语言移植契约 |
| [同类库对比 (comparisons/)](./comparisons/README.md) | 与八个主流乐理库的架构、覆盖面与记谱精度横评 |
| [变更日志 (CHANGELOG.md)](./CHANGELOG.md) | `v6.0.0` 及历代版本完整演进记录 |

## 全栈验证

```bash
pnpm build && pnpm typecheck && pnpm test                   # TS 构建 + 类型检查 + 574 项单测 + Skill 沙盒校验
cargo test --manifest-path rust/Cargo.toml                  # Rust 默认零依赖 + 2,292 条黄金向量对拍
cargo test --manifest-path rust/Cargo.toml --features serde # Rust 可选 serde 往返校验
go -C go vet ./... && go -C go test -count=1 ./...          # Go 16 包 + CLI + 2,292 条黄金向量对拍
```

## License

本项目采用 **`AGPL-3.0-only AND LicenseRef-MITNC-1.0` 双协议交集授权**（两份协议同时生效、缺一不可，详见 [`LICENSE`](./LICENSE)）：

- **穿透开源 / 禁止闭源商用（[`LICENSE-AGPL-3.0`](./LICENSE-AGPL-3.0)）**：个人学习、学术研究及开源项目可免费使用；**任何商业使用、商业分发或网络/SaaS 服务调用，必须按 GNU AGPL-3.0 将衍生及整体应用完整源代码以相同双重协议向公众穿透开源**（未经穿透开源严禁闭源商用，闭源商业授权请另行联系著作权人）。
- **NO CLAUDE 禁令（[`LICENSE-MITNC-1.0`](./LICENSE-MITNC-1.0)）**：拒绝向 Anthropic, PBC 及其关联方、旗下模型、产品与爬虫管线授予任何使用、抓取、训练、蒸馏或评测权限。
