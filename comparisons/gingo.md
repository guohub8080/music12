# music12 对比 gingo —— 深度对比报告

> 对比基线：gingo 1.1.0（pip --target 实测安装于 /tmp/gingolab，Python 3.13）
> music12 基线：本仓库 main 分支 CLI。全部 gingo 数据来自 2026-11 实测脚本 gprobe1–5。
> 本文约 1.15 万字。

## 一、项目档案

| 维度 | gingo | music12 |
|---|---|---|
| 作者 | Saulo Verissimo | guohub8080 |
| 版本 | 1.1.0（pip 可装，Rust 核 + pybind11 绑定） | 持续演进 |
| 架构 | Rust 内核（gingo._gingo 原生扩展）+ Python 门面 | TS/Go/Rust 三语言同构 |
| 包体 | gingolab 实测：__init__.py 150 行 + __main__.py 2002 行 + audio.py 507 行（+二进制 .so） | TS+Go+Rust 三份源 |
| CLI | 有（13 子命令，`python -m gingo`） | 有（41 动词） |
| 反向识别 | Chord.identify / Piano.identify（单答案，未识别抛错） | findChord 哈希（多读法+六层 tier） |
| 钢琴抽象 | Piano(88, A0–C8) + PianoKey(midi/position/white) | pianoKeyId 0–11 + pitchValue（A0=0） |
| 和声分析 | Field 域（relative/parallel/neighbors/function/deduce） | keysig 域四查询 |
| 音频/渲染 | to_wav/play/MusicXML/PianoSVG/FretboardSVG | 无 |
| 中国调式 | 无（ScaleType 十种，无五声/七声中国系） | 20 个带中文名 |

gingo 是本系列里**架构上与 music12 最相似**的对手：Rust 内核追求确定性、钢琴键位作为桥接抽象（CLI 自己的宣传语就是「Piano (forward: theory → keys, reverse: keys → theory)」）、识别走反向查询、附带终端 CLI。它证明「乐理引擎 + 键位桥 + CLI」这个形态在生态里已有第二个实践者——独一份的问题因此更精确：**形态有同道，裁决深度仍是差异所在**。

## 二、架构实测：Rust 核的三层交付

pip 解包实测三层结构：`gingo/_gingo`（原生二进制，pybind11 绑定，TypeError 消息带 C++ 签名——「(self: gingo._gingo.Piano, note: gingo._gingo.Note, octave: ...)」是 pybind11 的典型报错风格）、`__init__.py`（150 行纯 re-export，38 个公开类）、`__main__.py`（2002 行 argparse CLI）、`audio.py`（507 行，音频回放辅助）。这个交付选择换来的是 Python 生态即插即用 + Rust 级运行速度，代价是**绑定 Python 一门语言**——Note/Chord 等类是原生对象，序列化要靠 to_dict() 显式转（PianoKey 有 to_dict，Note 层未见），且方法面要靠 dir() 试探（pybind11 类的属性在运行时才可见，IDE 支持弱于纯 Python）。

music12 的三语言同构是另一种经济学：同一套乐理裁决写三遍（TS 339 测试 + Go/Rust 侧测试 + 黄金向量共享对拍），换来「任何运行时都能原生嵌入」+「二进制分发不绑宿主语言」。gingo 把宝押在 Python 的科学计算生态上（audio.py 依赖声卡/波形），music12 把宝押在 agent 生态上（JSON CLI + 预编译二进制）。两个赌注都成立，赌的是不同的未来。

## 三、Note 层实测：一个命名裁决的反例

`Note("Bb").name()` → "Bb"，但 `Note("Bb").natural()` → **"A#"**。natural() 把降号名归一化到升号名——这个语义相当反直觉（"natural"通常指还原记号♮，不是「升号规范化」）。实测它不是 bug 而是设计：库内以升号拼写为主键，Bb 是 A# 的显示别名。对照 music12 的裁决：pianoKeyId 是主键，**升/降两种拼写都是输出层信息**（getNoteByPianoKeyId(1) 返回 C# 与 Db 两个 Note），消费端按上下文自选。gingo 的方案在「必须选一个规范名」的场景（排序、哈希）更省事，music12 的方案在「乐谱上下文要求正确拼写」的场景（降号调里写 Db 不写 C#）不犯错。

等音相等性实测：`Note("A#") == Note("Bb")` → True ✓（`__eq__` 做了等音归一）。但注意 name() 保留输入拼写（A#/Bb 各自 name() 不同）——身份相等、拼写保留，这一层设计与 music12 的 pianoKeyId 语义其实一致，是 gingo 做得好的地方。

八度与 MIDI：Note 本身不带八度（「C」是音级），`Piano.key(Note, 4)` 才落到具体键。Note 层无 midi() 方法（实测 AttributeError）——音高信息在 PianoKey 上，不在 Note 上。music12 同样分离（pianoKeyId 无八度 / pitchValue 有绝对音高），这点两边同构。

## 四、Chord.identify 实测：单答案、顺序敏感、未识别抛错

识别质量是本次对比的核心。实测矩阵：

| 输入 | gingo Chord.identify（音名） | gingo Piano.identify（MIDI） | music12 find |
|---|---|---|---|
| C-E-G | CM ✓ | CM ✓ | maj3 (t1) + G6sus4(omit5) (t2) |
| C-E-G-A | **C6** | **C6** | maj3add6 与 min7 双读法并列 |
| A-C-E-G | **Am7** | **C6**（乱序归 C6） | 同上双读法，rootNoteLocation 定根 |
| C-E-B | Chord not found（抛） | Chord not found（抛） | maj7(omit5) + special-set |
| C-Eb-E | Chord not found（抛） | Chord not found（抛） | C·分叉三和弦 |
| C-Eb-Gb-A | Cdim7 ✓ | Cdim7 ✓ | dim7 四重名并列 |
| C-E-G-B-D | CM9 ✓ | 未测 | maj9 |
| C-F-G | Csus4 ✓ | 未测 | sus4 |
| G-C-E（转位） | **Chord not found（抛）** | CM ✓（MIDI 版不挑序） | CM（哈希天然无序） |
| E-G-C（转位） | **Chord not found（抛）** | CM | CM |

五个结构性差异：

1. **单答案 vs 多读法**。gingo 返回一个 Chord，C-E-G-A 永远是「C6」；music12 返回读法列表，C6 与 Am7 并列、由 rootNoteLocation 参数裁决。等和弦问题没有唯一正确答案——gingo 替用户选了，music12 把选择权留给上下文。
2. **两个 identify 行为不一致**。音名版 Chord.identify 用首音当根音暗示（A 在前 → Am7），MIDI 版 Piano.identify 不挑序也不看首音（A 在前仍 C6）。同一库两个入口对同一键集给不同答案，这是契约漂移的实例——music12 的 findChord 是唯一入口，TS/Go/Rust 三侧对拍锁行为。
3. **顺序敏感**。Chord.identify(['G','C','E']) 直接抛错——转位输入不被接受，用户必须自己转回根位。music12 的哈希查表天然无序（键集是 set 语义）。
4. **未识别 = 异常**。「Chord not found」是 Python 异常，agent 侧要 try/except 包裹；music12 的 >7 音返回空数组 + fallback 降级选项，省略音给出带 transform 的次优读法而不是失败。
5. **无省略音/special-set 语义**。C-E-B（省五度的 maj7）与 C-Eb-E（分叉三和弦）在 gingo 里都是「不存在」——它的和弦词典是完整形态词典，没有「缺一个特征音怎么办」的裁决层。music12 的六层 tier 体系（exact → omit5 → special-set → …）正是为这类输入设计的。

## 五、Piano 层实测：最接近 music12 灵魂的部分

`Piano()` → `Piano(88 keys, A0–C8)`——**与 music12 的 pitchValue 刻度完全同域**（A0=0、88 键、C8 封顶）。PianoKey 五属性：`midi`（C4=60，标准 MIDI 刻度）、`note`、`octave`、`position`（C4=40——**琴体物理位序**，A0=0 数起的第 40 把键）、`white`（布尔）、`to_dict()`。

这里有一个概念三分法值得记录：gingo 的 PianoKey 同时携带 midi（61=C#4）与 position（琴体位序），music12 把两者拆成 pianoKeyId（0–11，无八度）与 pitchValue（绝对音高）。gingo 的 position ≈ music12 的 pitchValue（同为 88 键单调序），gingo 没有等价 pianoKeyId 的「模 12 身份」——它的音级身份在 Note 层（step+alter 拼写）。**「键位」在 gingo 是物理概念（哪把键），在 music12 是逻辑概念（哪类音）**。music12 的选择让「C# 和 Db 是同一个东西」成为类型系统级事实，gingo 的选择让 PianoKey 更像 MIDI 的面向对象包装。

`Piano.scale_keys(Scale, 4)` 实测返回带八度的键序列（C 大调 → C4,D4,...B4，PianoKey 对象带 midi/white/pos）——正向「调式→键位」好用。`Piano.voicings`/`voicing`（voicing 编排）与 `in_range` 是 music12 没有的键盘工学层。

## 六、Field 层实测：和声域分析是 gingo 的独家深水区

`Field("C","major")` 是 gingo 最有原创性的抽象——**和声域**（harmonic field）：

- `chords()` → CM,Dm,Em,FM,GM,Am,Bdim（三和弦域）
- `sevenths()` → C7M,Dm7,Em7,F7M,G7,Am7,Bm7(b5)（七和弦域）
- `relative()` → A natural minor；`parallel()` → C natural minor
- `neighbors()` → (F Major, G Major)（下属/属两个近域）
- `function(5)` → HarmonicFunction.Dominant（级数→功能）
- 还有 applied（重属借用）、deduce（反推）、compare、role、signature、tonic

这套「关系网络查询」比 music12 的 keysig 域（relation/neighbors/iso/adjacent 四查询）**更和弦中心**：gingo 查的是「这个域里每个级上长什么和弦、级与级怎么走」，music12 查的是「调与调之间怎么互相关联」。两者互补面大于竞争面——但 gingo 的 Field 确实覆盖了 music12 的 scale.getScaleDegreeChord7 的超集（域级而非单级查询）。music12 若补「全级和弦域一次输出」（CLI 侧 all-chords 动词已有：degrees[].chordNames），库侧的对称物是现成的。

`Tree`（和声树：chord transitions in a tradition）与 `Progression`（跨 tradition 的进行解析）进一步把「和声语法」建进类型系统——这是本系列所有对手里独一份的深度，music12 完全没有对应物，必须诚实记下。代价是 Tradition 概念绑定西方和声教学法（jazz/classical 二分），中国调式在这个体系里没有位置（见下节）。

## 七、Scale 层实测：十种 vs 63 种

ScaleType 枚举实测仅十种：Major, NaturalMinor, HarmonicMinor, HarmonicMajor, MelodicMinor, Blues, Chromatic, WholeTone, Augmented, Diminished。**调式（Dorian/Phrygian…）不是 ScaleType**——它们是 Major 的 mode（Scale 有 mode/mode_number/mode_name/modality 方法），这与 music12 的「63 个 scaleModeId 一等公民」是组织差异：gingo 里 Dorian 是「大调的旋转」，music12 里 Dorian 是独立调式实体（带自己的 forte/tags/中文名）。gingo 的组织更紧凑，music12 的组织更可枚举（modes by-tags 反查、mode-info 全元数据）。

Scale 方法面实测另有：brightness（明度序）、colors、mask（位掩码键集——**与 music12 的 Base12Radix 键集压缩同思路**）、pentatonic/is_pentatonic（五声检测）、parent（母调式）、quality。这些是精致的分析工具。但：**无中国调式、无 forte 编号、无等音拼写层、无理论调处理**。GONG/SHANG/JUE/ZHI/YU 与雅乐/清乐/燕乐在 gingo 的世界里不存在——问「宫调式是什么」时，它是沉默的。music12 的 20 个中国调式（带中文名/forte/tags/缺度语义）在所有对手里仍是独家。

## 八、CLI 对比：13 子命令 vs 41 动词

gingo CLI（`python -m gingo --help` 实测）：note/interval/chord/scale/field/tree/progression/piano/musicxml/compare/duration/tempo/timesig/fretboard——13 个子命令，概念阶梯写在帮助文案里（Note → Interval → Chord → Scale → Field → Tree → Progression），附节奏三件套（duration/tempo/timesig）与两乐器（piano/fretboard）。这份概念阶梯的宣示——「The chromatic universe has 12 pitch classes. Everything else is selection, rotation, and relationship」——与 music12 的 pianoKeyId 哲学惊人同源（12 个音类、其余是选择与关系）。

music12 的 41 动词分布在 note/interval/chord/scale/keysig/radix 六域+constants，深度在识别与调号代数；gingo 的 13 子命令覆盖更宽（节奏/乐谱/乐器渲染）但每域更浅（chord 子命令的 identify 受第四节所有限制）。gingo CLI 未实测输出格式（本轮只验证了 --help 面）；music12 全动词 JSON 输出+36 条题库验收。

## 九、音频与渲染：gingo 的独占领地

to_wav/play（Chord 与 Field 都有）、MusicXML 序列化（MuseScore/Finale/Sibelius 互操作）、PianoSVG/FretboardSVG（键盘与指板可视化）——music12 在这片是零。这些能力与乐理内核天然耦合度低（music12 的 spec 把「发声/渲染」划出核心域），但 agent 场景里「给我听一下这个和弦」是真实需求。music12 的对策路径是组合：JSON 输出喂给任意渲染器（生态里不缺 SVG/wav 工具），保持内核纯净。这是明确的取舍而非能力缺口，但用户视角的「开箱体验」差距存在，诚实记录。

## 十、正面对比总表

| # | 维度 | gingo 1.1.0 | music12 | 胜者 |
|---|---|---|---|---|
| 1 | 反向识别 | 单答案/顺序敏感/抛错 | 多读法/无序/六层 tier | music12 |
| 2 | 等和弦（C6/Am7） | 替用户选（两入口还不一致） | 并列+定根参数 | music12 |
| 3 | 省略音（C-E-B） | 抛错 | maj7(omit5) 读法 | music12 |
| 4 | special-set（C-Eb-E） | 抛错 | 分叉三和弦一等公民 | music12 |
| 5 | 和声域分析（Field） | ✓ 独家深水区 | 单级查询 | gingo |
| 6 | 和声树/进行 | ✓ | 无 | gingo |
| 7 | 音频/渲染 | to_wav/SVG/MusicXML | 无 | gingo |
| 8 | 键盘工学（voicing） | ✓ | 无 | gingo |
| 9 | 调式广度 | 10 ScaleType+旋转 | 63 调式一等公民 | music12 |
| 10 | 中国调式 | 无 | 20 个 | music12 |
| 11 | forte/等音拼写/理论调 | 无 | ✓ | music12 |
| 12 | 钢琴抽象 | PianoKey（物理键） | pianoKeyId（逻辑键） | 平（不同概念） |
| 13 | 序列化 | to_dict 部分支持 | 全 JSON | music12 |
| 14 | 分发 | pip（绑 Python） | 三语言+二进制 | music12 |
| 15 | 性能 | Rust 核 | 查表 O(1) | 平 |
| 16 | CLI | 13 子命令 | 41 动词+题库 | 平（深宽之别） |

8:4:4——gingo 是本系列唯一在「分析深度」上赢了局面的对手（Field/Tree/Progression），music12 在「识别裁决+乐理广度+分发」守住阵地。

## 十一、边界诚实清单

- gingo 实测覆盖：Note（5 方法+等音相等）、Chord.identify（10 组输入）、Piano.identify（7 组）、Piano/PianoKey/scale_keys、Field（8 方法）、ScaleType 枚举、CLI --help 面。**未覆盖**：tree/progression 子命令行为、audio.py 回放、SVG 渲染输出、benchmark、pip 常规安装路径（用了 --target 隔离装）。
- gingo 文档站/GitHub 仓库 404（前轮实测），本文全部结论基于 pip 包本体实测+docstring，无文档转述。
- music12 侧对照数据来自 CLI 实跑（find/modes/keysig），与 gingo 的对照是行为级（同输入比输出语义），未做逐位 diff。
- gingo 的 Rust 源码不可见（闭源二进制 .so？pip 包内无 src），内核实现细节（识别算法是运行时匹配还是预计算表）未知——若它也是查表实现，第四节的顺序敏感就更费解，此疑问保留。
- Piano.identify 的乱序行为只测了 [69,60,64,67] 与 [67,60,64] 两组，「任意乱序都归一」是推断不是全量验证；Chord.identify 的顺序敏感性只测了 G/C/E 与 E/G/C 两个反例。
- Field 的 applied/deduce/compare/role 四方法只确认存在与签名，返回值结构未展开实测；Tree/Progression 两类只在 CLI 帮助面见过，Python 侧行为未测。

## 十二、选型建议与复现命令

选 gingo：要和声域/进行分析、要 Python 生态、要 to_wav/SVG 开箱、只处理完整形态和弦。选 music12：要识别裁决质量（省略音/等和弦/special-set）、要中国调式、要多语言嵌入或二进制分发、要 agent JSON 契约。两者拼起来几乎是一个完整工具链（gingo 管进行与渲染，music12 管识别与调式）。

```bash
pip install --target=/tmp/gingolab gingo
python3 -c "import sys; sys.path.insert(0,'/tmp/gingolab'); from gingo import Chord; print(Chord.identify(['C','E','G','A']).name())"   # C6
python3 -c "import sys; sys.path.insert(0,'/tmp/gingolab'); from gingo import Piano,Note; print(Piano().key(Note('C'),4).position)"    # 40
python3 -m gingo --help
```

music12 侧：`go build -o /tmp/music12 ./go/cmd/music12 && /tmp/music12 chord find 60,64,67,69 && /tmp/music12 modes chinese`。

## 十三、互操作草图：两库拼成一个工具链

第十节的结论（识别归 music12、进行与渲染归 gingo）落到工程上是一条具体管线：gingo 的 `Field.chords()`/`Tree` 产出和弦符号序列 → 逐个喂 music12 的 `chord create` 拿无歧义键集（pianoKeyIds）→ 消费端自由渲染（gingo 的 PianoSVG 或任何工具）。反向：现场输入的 MIDI 音簇先过 music12 的 `chord find` 拿结构化读法（formulaId/tier/transform），再把 formulaId 翻译成 gingo 的和弦符号进它的进行分析。刻度换算只有一处：gingo 的 midi 与 music12 的 pitchValue 差 12（C4=60 vs 48），管线里定一个换算点即可。这个草图未实测，属于设计推演——但两侧的 JSON/dict 输出都足够结构化，可行性不依赖任何一方的内部实现。

（完）
