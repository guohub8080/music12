---
name: music12
description: 确定性乐理计算与和声分析双擎（v6.0.0）——内置免安装 JS 代码沙盒（scripts/eval.mjs，支持全库类与函数纵向编排）+ 零依赖 Go JSON CLI。覆盖 18 骨架和弦构建/三层五线谱拼写/符号解析/格式化/简化/Roman&Nashville 级数/Chroma 打分/反向识别、45 结构×63 中西调式档案与音级角色（含中国五声/七声偏音 passing 与倾向）、音程/调号/五度圈。Trigger on any mention of chord construction, chord progression analysis, chord parsing/identification/simplification, roman numerals, chroma scoring, interval or semitone calculation, scale modes/profiles, enharmonic spelling, key signatures, circle of fifths, music theory, transposition, 或中文「和弦/和声进行/音阶/调式/音程/半音/调号/五度圈/乐理/转调/级数/等音拼写/扒谱」, whenever exact deterministic music-theory computation is needed instead of LLM guessing.
---

# music12 渐进式双擎乐理引擎 (v6.0.0)

> **零幻觉铁律**：凡涉及半音计数、和弦构成与转位识别、重升重降等音拼写（如 `Cdim7`、`Fm`、`G♯ Lydian`）、中西调式特征音/偏音判定或整曲级数转换，**严禁靠记忆心算**——一律通过本技能的确定性代码沙盒或 CLI 计算。

## 核心心智模型

1. **`pianoKeyId (0–11)` 一等公民**：`0=C, 1=P(C♯/D♭), 2=D, 3=Q(D♯/E♭), 4=E, 5=F, 6=X(F♯/G♭), 7=G, 8=Y(G♯/A♭), 9=A, 10=Z(A♯/B♭), 11=B`；逻辑八度 MIDI `pitchValue = octave * 12 + semitoneWithinOctave`（`C4 = 48`, `C5 = 60`, `C♭0 = -1`）。
2. **和弦与音阶 100% 镜像三层架构**：
   - **第一层（抽象模板）**：和弦 **18 个原子功能骨架 `T_SkeletonId`** + 装饰面板（内部 97 命名词典）；音阶 **45 个唯一 `ScaleMode`** × **63 张 `ScaleProfile` 文化角色档案**（6 类音级角色 `tonic | characteristic | leading | pillar | normal | passing` + `tendencyTo`）。
   - **第二层（12-TET 琴键层）**：`Chord` / `Scale` 实例，纯模 12 运算与 12-bit `keyMask` 位掩码，永不因五线谱三重升降超界崩溃。
   - **第三层（五线谱音名拼写层）**：`getSpellings()` / `getPreferredSpelling(prefer)` / `getSpelling(step, alter?)`，按七进制一音一字母严格推导升降号统计（`|alter| >= 3` 在第三层显式抛错并附同键合法等音建议）。

---

## 双执行引擎分流准则（必读）

本技能提供**纵向代码沙盒**与**横向单命令 CLI**两套执行器（设 `SKILL_DIR` 为本 `SKILL.md` 所在目录）：

| 场景 | 选用引擎 | 原因与参考文档 |
|---|---|---|
| **多步推导 / 整曲和弦进行批处理 / 循环过滤 / 跨类链式组合**（推荐首选） | **`node "$SKILL_DIR/scripts/eval.mjs"`** | 随目录自带单文件 `music12.bundle.mjs`，**免 `npm install`、不依赖当前工作目录**，98 个核心类与函数已预注入顶层作用域，1 次调用完成全套纵向推演。写复杂脚本前先读 [`references/api.d.ts`](./references/api.d.ts)。 |
| **极简环境无 `node` / 单点一句话速查** | **`music12 <domain> <verb>`** | 纯标准库 Go 静态二进制（首次运行 `bash "$SKILL_DIR/scripts/install.sh"` 安装至 `~/.local/bin`）。完整 46 域动词与参数详表见 [`references/cli-commands.md`](./references/cli-commands.md)。 |

---

## 引擎一：纵向代码组合沙盒（`scripts/eval.mjs`，主力推荐）

### 1. 调用规范（优先用 Heredoc 免除 Bash 引号与 `#`/`!` 转义故障）

- 顶层已预注入：`Note`, `PianoKey`, `Interval`, `Chord`, `Scale`, `findChord`, `findByHash`, `findByScaleHash`, `findNotesInChords`, `findNotesInScales`, `parseChordSymbol`, `parsedChordToChord`, `formatChordSymbol`, `simplifyChord`, `formatChordDegree`, `scoreChroma`, `findChordWeighted`, `spellingToNotes`, `resolveScaleModeId`, `getScaleProfiles`, `getScaleProfileById` 等全部导出及 `m12` 命名空间（**无需写 `import`**）。
- 单行表达式无需写 `return`；多行脚本用 `return <结果>`，自动将 `Chord` / `Scale` / `Note` / `Interval` 实例及任意对象序列化为两空格 JSON。
- 支持 `--input '<json-or-filepath>'` 将大体量曲谱/MIDI 数据注入全局变量 `INPUT`。

```bash
# 单行速算（自动返回 JSON）
node "$SKILL_DIR/scripts/eval.mjs" 'Chord.fromSymbol("Cmaj9#11").getPreferredSpelling()'
```

### 2. 典型纵向组合范式

#### 范式 A：整曲和弦进行一键诊断（骨架剥离 + 调内/离调位掩码判定 + 新手简化 + 级数 + 最简五线谱音名）
```bash
node "$SKILL_DIR/scripts/eval.mjs" --input '["Cmaj9","A7b9","Dm9","G13b9","Fm6","Db7#11"]' << 'EOF'
const scale = new Scale(0, "NATURAL_MAJOR")
const keyCtx = { tonicPianoKeyId: 0, mode: "major" }

return INPUT.map(sym => {
  const c = Chord.fromSymbol(sym)
  const sk = c.toSkeleton()
  const sp = c.getPreferredSpelling("flat")
  return {
    symbol: sym,
    skeleton: sk.skeletonId,
    allInScale: (c.keyMask & ~scale.keyMask) === 0,
    skeletonInScale: (sk.keyMask & ~scale.keyMask) === 0,
    outOfScaleKeys: c.pianoKeyIds.filter(k => !scale.hasPianoKeyId(k)),
    roman: formatChordDegree(c, keyCtx, { system: "roman", qualityStyle: "jazz" }),
    nashville: formatChordDegree(c, keyCtx, { system: "nashville" }),
    beginnerLevel2: formatChordSymbol(simplifyChord(c, 2), { keyContext: keyCtx }),
    staffNotes: sp.notes.map(n => `${n.degree}:${n.step}${n.alter === 0 ? "" : n.alter > 0 ? "#".repeat(n.alter) : "b".repeat(-n.alter)}`),
  }
})
EOF
```

#### 范式 B：中西同音集调式角色与偏音（`passing`）碰撞核查
```bash
node "$SKILL_DIR/scripts/eval.mjs" << 'EOF'
const modes = ["DORIAN", "YA_YUE_YU", "QING_YUE_SHANG", "YAN_YUE_ZHI"]
return modes.map(id => {
  const s = new Scale(2, id) // D 为主音
  return {
    profileId: s.profileId,
    canonicalModeId: s.scaleModeId,
    cnName: s.profile.cnName,
    system: s.profile.system,
    degrees: s.profile.degrees,
    preferredNotes: s.getPreferredSpelling().notes.map(n => `${n.step}${n.alter}`),
  }
})
EOF
```

#### 范式 C：MIDI 窗口识别 + 原位过滤 / 带噪加权 Chroma 抓和弦
```bash
node "$SKILL_DIR/scripts/eval.mjs" << 'EOF'
const exact = findChord([60, 64, 67, 69]).map(r => ({
  name: r.chordName,
  formatted: r.type === "chord" && r.isChordFormula ? formatChordSymbol(r) : null,
  isRootPosition: r.isRootPosition,
}))
const noisy = findChordWeighted([
  { midi: 60, weight: 1.0 }, { midi: 64, weight: 0.9 },
  { midi: 67, weight: 1.0 }, { midi: 62, weight: 0.12 }, // 弱经过音 D
], { preset: "standard51", topK: 3 }).map(r => ({
  symbol: formatChordSymbol(r),
  score: Number(r.score.toFixed(4)),
}))
return { exact, noisy }
EOF
```

> 编写更深入的调用（如 7 档 `T_ScaleScope` 的 `findNotesInScales`、`findNotesInChords`、`spellingToNotes`、五度圈与调号距离等）时，请先阅读 [`references/api.d.ts`](./references/api.d.ts) 获取精确签名。

---

## 引擎二：零依赖 Go JSON CLI（单点快查 / 无 Node 环境）

若环境中无 `node`，或仅需单条属性查询，直接运行 `music12` 二进制（未安装时先执行 `bash "$SKILL_DIR/scripts/install.sh"`）：

```bash
music12 chord find --midi 60,64,67,69 --only-root-position
music12 chord simplify --symbol "Cmaj13#11/E" --level 2
music12 scale notes-in --keys C,E --scope majorMinor,pentatonic --limit 5
music12 scale profiles --mode DORIAN
```

全部 46 个域动词与 7 个顶层快捷命令的完整参数列表，按需查阅 [`references/cli-commands.md`](./references/cli-commands.md)。
