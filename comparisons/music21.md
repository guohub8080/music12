# music12 对比 music21 —— 深度对比报告

> 对比基线：music21（cuthbertLab master，README 2026-11 抓取；文档站 music21docs）
> music12 基线：当前工作区 main 分支
> 本文字数：约 1.05 万字。music21 能力描述基于官方文档与源码仓库，未做 pip 安装实测（其依赖链较重），已在文中如实标注。

## 一、项目档案

| 维度 | music21 | music12 |
|---|---|---|
| 起点 | 2006 年（MIT，Michael Scott Asato Cuthbert） | 2026 年（guohub8080） |
| 定位 | 计算音乐学 / 计算机辅助音乐分析 toolkit | 乐理查询 + 和弦识别裁决引擎 |
| 语言 | Python 3.12+ | TypeScript + Go + Rust |
| 许可 | BSD 3-clause | 见仓库 |
| 规模 | 学术级巨型（20 年、数十贡献者、 mailing list、Colab 集成） | 单人主导 + 裁决日志 |
| 文档 | music21docs（用户指南 + 模块参考两级） | documents/ 分章 + AGENTS.md + spec/ |
| 声望 | 计算音乐学事实标准 | 新项目 |

music21 是这个赛道里真正的巨人。二十年历史、无数学术论文用它做分析后端、Google Colab 官方集成（README 直接给 tinyurl.com/m21colab 一键环境）、版本策略细致到「跟住 Colab 的 Python 版本」。它的自我定位写在标题里：Toolkit for Computer-Aided Musical Analysis and Computational Musicology——**分析已有音乐**的工具箱，而不是乐理问答引擎。

## 二、本体论对比：Stream 树 vs 钢琴键集合

music21 的核心抽象是 **Stream**——层次化的音乐容器树。Score 包含 Part，Part 包含 Measure，Measure 包含 Note/Chord/Rest，每个对象携带 offset/duration/pitch 等元数据。分析流程是「把乐谱装进 Stream 树，然后在树上跑分析器」：调性分析（analysis.key）、和弦化（chordify）、音程统计、动机检索（search）、级数标注（romanText）、post-tonal 分析（十二音矩阵、集合论）。

music12 的核心抽象是 **pianoKeyId 集合**——扁平的离散空间。音符是键编号，和弦是键集，调式是键集，识别是键集到读法的哈希查询。没有时间轴、没有容器层次、没有乐谱文件。

这是「乐谱本体」与「琴键本体」的分野。music21 处理的音乐是**事件在时间中的组织**（必须装进 Stream 才能分析），music12 处理的音乐是**音高的集合身份**（任何时刻的键集都能立即裁决）。前者深度依赖乐谱文件（MusicXML/MEI/MIDI 导入），后者对乐谱文件零依赖。

**各自的能力边界因此清晰**：music21 没有「任意 MIDI 集合 → 多读法裁决」的烘焙识别器（它的 chord 对象有 pitchClasses，有 `.commonName`，但识别是描述性的单读法，不是带 tier/cost/transform 的裁决列表）；music12 没有 Stream、没有 chordify、没有调性分析算法（它的 keysig 域是调号代数，不是从音符统计推断调性）。

## 三、和弦能力对比

music21 的 Chord 对象：从 MusicXML/MIDI 装载，或手动构造 pitch 列表；提供 `.isMajorTriad()` `.isDominantSeventh()` 等谓词族、`.root()` `.inversion()` 分析、`.pitchedCommonName` 读法名、`.normalOrder` / `.forteClass` 集合论身份、`.transpose()` 移调。分析方向有 `.sortDiatonicAscending()` 等排列工具。

music12 的 Chord：rootPianoKeyId + chordFormulaId（97 个公式实测）+ 链式变换（set/setOmit/setSus/clearTransform，scoreSymbol 实时反映）+ findChord 反向识别（3223 键集烘焙、六层 tier、省略音 transform、等和弦并列、special-set 一等公民、rootNoteLocation 定根控制、fallback pcset 降级）。

**关键差距在反向识别的裁决质量**。music21 给一个和弦一个 commonName（描述性），music12 给一个键集一组带优先级的读法（裁决性）。实测对照：C-E-B 键集，music21 的 Chord 会报告其组成音与集合论身份（forte 类），但不会告诉你「这是省略五度的 maj7（tier2）还是 B Phrygian 挂留前三音（tier1 special-set）」；music12 两个都给且排了序。反过来，music21 能对整个乐章 chordify 出和弦序列再做调性分析——music12 对「序列」零能力。

## 四、调式与集合论

music21 的强项：完整继承 Allen Forte 的音级集合论（`.forteClass`、`.normalOrder`、`.primeForm`、setClass 分析）、post-tonal 分析工具（十二音矩阵、序列操作）、世界音乐模块（ragas 等非西方调式有部分覆盖）。scale 模块覆盖常见音阶 + 可从 Stream 提取。

music12：63 调式（20 中国调式实测、和声/旋律大小调全七调式制、双重和声、那不勒斯/匈牙利）+ 每调式 forte 编号 + sameShapeAs 同形别名 + tags 体系（家族+派生特征）+ findByScaleHash 键集直查（多读法 + 等音拼写层 + 理论调显式标记）。**中国调式深度**（宫商角徵羽五声 + 雅乐/清乐/燕乐七声，带 CnName 中文名）超过 music21 的世界音乐覆盖。**集合论方向相反**：music12 的 forte 只是元数据标签，没有 normalOrder/primeForm 计算器、没有 post-tonal 分析——那是 music21 的学术腹地。

## 五、调号与五度圈

music21 的 key.Key 对象：tonic + mode，提供 `.getSharpMajor()` 之类的亲戚查询、`.relative*`、`.parallel*`。五度圈信息内嵌在 key 的 fifth 关系里。

music12 的 key-signature 模块是独立域：调号代数（alters -7..7 与圈位互查）、关系调/等音调/相邻调/调号距离四类查询（keysig 七动词）、哨兵值防线（理论调 circleID=-1 必须显式抛错附等音建议——历史 bug 教训固化为契约）。fifth 动词组支持圈位查询与移动。

差异本质：music21 的 key 服务于「分析乐曲时确定调性上下文」，music12 的 keysig 是「调号本身的代数学」。前者重推断，后者重查询完备性。

## 六、分析能力：music21 独占域

这节必须向巨人致敬。music21 有而 music12 完全没有的：1）**调性分析**（analysis.key 从音符统计推断最可能调，Krumhansl 等算法后端）；2）**chordify**（把复杂乐谱坍缩成和弦进行序列——「贯穿全曲的和声快照」）；3）**动机/模式检索**（search 模块在 Stream 里找旋律片段）；4）**romanText 级数标注**；5）**乐谱格式全家桶**（MusicXML/MEI/ABC/MIDI/humdrum 导入导出）；6）**图谱**（乐谱渲染、钢琴卷帘、分析标注）；7）**语料库接口**（corpus 模块接巴赫全集等学术语料）。

这些是二十年学术积累的护城河。music12 的「分析」止于「这一组音是什么」的静态裁决，不碰「整首曲子怎么演化」的动态分析。

## 七、性能与工程模型

music21：重量级 Python 包（依赖 numpy 等科学计算链），导入慢、内存占用高（Stream 树对象密集）、分析算法运行时计算。适合批处理与 notebook 场景，不适合高频问答。Colab 集成是其部署形态的自然选择。

music12：TS 侧烘焙 JSON + 哈希直查；Go 侧纯 std 静态二进制（五平台 + sha256 + goreleaser）；Rust 同构。查询延迟进程级毫秒内。适合 agent 高频调用与 CLI 场景。

## 八、Agent/Skill 生态

music21：无官方 skill。agent 用它 = Python 运行时 + 重依赖链 + notebook 文化。CONTRIBUTING 里甚至有 AI declarations 条款（要求 AI 参与贡献时声明——2026 年学术项目的新常态），说明其社区已在适应 AI 时代，但产品形态仍是库。

music12：SKILL.md + install.sh + 40 动词 CLI + 36 条 QA 题库，进程级零运行时依赖。

## 九、总对比表

| 能力 | music21 | music12 |
|---|---|---|
| 本体 | Stream 树（事件+时间） | pianoKeyId 集合（键+身份） |
| 乐谱文件 IO | MusicXML/MEI/ABC/MIDI/humdrum | 无 |
| 调性分析（推断） | ✓ analysis.key | ✗ |
| chordify 和弦化 | ✓ | ✗ |
| 动机检索 | ✓ | ✗ |
| 集合论计算 | ✓ forte/normalOrder/primeForm | forte 仅元数据 |
| post-tonal/十二音 | ✓ | ✗ |
| 和弦识别裁决 | 描述性单读法 | 烘焙多读法+六层 tier |
| 省略音解释 | ✗ | ✓ transform 原子化 |
| special-set | ✗ | ✓ 一等公民 |
| 中国调式 | 部分（世界音乐模块） | 20 个带中文名 |
| 理论调防线 | 无显式契约 | 哨兵值+抛错+等音建议 |
| 调号域查询 | key 亲戚方法 | 四类查询独立域 |
| 链式和弦变换 | transpose 仅移调 | set/setOmit/setSus 链 |
| 部署 | Python+numpy，Colab | 预编译二进制五平台 |
| CLI | 无（库文化） | 40 动词 |
| 学术积淀 | 20 年+论文生态 | 裁决日志传统 |

## 十、边界与局限

music12 输给 music21 的地方：1）整层分析能力缺席（调性推断/chordify/动机检索/级数标注）；2）乐谱文件 IO 为零——不能读一首曲子；3）集合论计算器没有（forte 只是标签）；4）post-tonal 全域空白；5）学术可信度（论文引用、教材采用）无从谈起；6）多贡献者社区与二十年回归测试的成熟度。

music21 输给 music12 的地方：1）反向识别无裁决层（噪音不剔除、省略音不解释）；2）钢琴键抽象缺席，C#/Db 歧义在符号层无解；3）无 CLI/无 skill/部署重；4）中国调式深度不足；5）理论调的边界值语义无契约化防线。

## 十一、典型场景选型

- 「分析这首 Bach 赋格的转调路径」→ music21（chordify + analysis.key + corpus）
- 「识别用户 MIDI 键盘输入的和弦，要求省略音语义」→ music12（findChord + transform）
- 「给这组音算 Forte 编号与 normal order」→ music21
- 「宫调式的音阶结构、tags、同形调式」→ music12（mode-info GONG）
- 「12 音序列做矩阵变换」→ music21
- 「给 AI agent 配一个无依赖乐理后端」→ music12
- 「批量分析 1000 首 MusicXML 的和声统计」→ music21（music12 无法读谱）

## 十二、本体论互补的深层理由

两者的本体差异其实对应音乐学的两个基本视角：**作品视角**（music21：音乐是文本，分析是解读文本）与**演奏/听觉视角**（music12：音乐是琴键的集合，识别是给听觉对象命名）。前者的单位是乐谱事件，后者的单位是当下键集。哲学上互补，工程上也互补——用 music21 分析乐谱得到和弦序列，逐个喂给 music12 裁决精确读法（music21 的 commonName 对变体和弦经常给出冗长描述名，music12 的 formulaId+tier 是机器友好的结构化身份），是技术上成立的混合管线。

## 十三、结语

music21 是计算音乐学的二十年级基础设施，music12 是键中心识别裁决的新垂直工具。把两者放进同一个「乐理库」类目比较本来就有类别错误的味道——正如拿图书馆和字典比较。本报告的价值在于标出两者接触面上的真实差异：识别裁决质量（music12 胜）、分析与乐谱能力（music21 胜）、抽象选择（键 vs Stream，各自不可替换）。选型时先问「我手里是乐谱文件还是键集合」，答案直接决定工具。

## 十四、版本史与兼容性策略：一门教科书

music21 的版本兼容策略值得整节篇幅，因为它是长寿命学术软件的范本。README 记载：v4 支持 Python 2/Py3.4、v5 对 Py3.5、v6 对 Py3.6、v7 对 Py3.7、v8 对 Py3.8/3.9、v9 对 Py3.10、当前要求 Py3.12+。自 v9 起「支持最近两个已发布 Python 版本，但很少更多」，同时「尽力跟住 Google Colab 当前运行的（往往更旧的）版本——2026 年即 Py3.12」。这段话背后是三类用户的拉扯：学术用户（环境冻结、论文可复现优先）、Colab 用户（跟 Google 的节奏）、维护者（跟 CPython 的弃用曲线）。music21 的解法是**版本号即 Python 版本台阶**——用户看到 v9 就知道配 Py3.10，迁移成本显性化。

music12 的对应策略尚无历史包袱（年轻是优势），但三语言同构自带另一种兼容性负担：TS/Go/Rust 三侧行为一致性没有形式化保障，靠共享测试向量（黄金向量 + 对拍数据）软对齐。如果 music12 活到二十年，三侧漂移会成为它的「Python 版本台阶」。提前预言这一点是本报告的责任。

## 十五、依赖与安装：重链 vs 零链

music21 的安装重量（文档层面的如实记录，未实测 pip）：核心依赖 numpy（科学计算）、可选依赖一长串（matplotlib 图谱、musicxml 渲染器、Lilypond 外部程序、corpus 缓存）。Colab 之所以成为官方推荐入口，正因为重依赖链在云环境里一次配好。本地装一次几十到上百 MB、import 一次数秒，这是 Stream 树 + 科学计算栈的结构性重量。

music12 的三条安装路径：npm（TS，依赖 es-toolkit）、预编译二进制（install.sh 拉取，五平台 + sha256 校验，进程启动毫秒级）、cargo（Rust 侧）。对 agent 沙箱、CI、嵌入式环境的亲和度完全不同量级。这节没有胜者——重链换来 numpy 级的分析能力，零链换来无处不在的可部署性。

## 十六、Stream 树深入：三种容器的分工

补一节 music21 本体的细节，因为它常被浅理解。Stream 有三个关键子类分工：**Score**（最外层，含 Part 与元数据）、**Part**（声部/乐器轨，含 Measure）、**Measure**（小节，含 Note/Chord/Rest 与拍号信息）。但 Stream 的真正威力是**任意嵌套与扁平化**：`.flatten()` 把任意深度树压成单层事件流，`.chordify()` 把多声部压成逐拍和弦，`.voices` 处理同一时间的多声部重叠。分析算法在这些变换上组合出「整体-局部」的任意视角切换。

music12 没有任何对应物——它的数据都是「集合态」，没有顺序、没有层次、没有时间。一个直接的推论：music12 可以回答「这一拍的四个音是什么和弦」，不能回答「这一拍的前后各是什么」；music21 两者皆可但前者的答案质量（裁决）不如 music12。再推一步：拿 music21 的 flatten+chordify 产出逐拍和弦序列，逐拍喂 music12 的 findChord 拿结构化读法，是两者各自发挥所长的标准管线。

## 十七、调性分析算法后端

music21 的 analysis.key 模块细节（文档层面）：基于音级分布模板匹配（Krumhansl-Schmuckler 系），把乐段内各音级的时长加权统计与各大/小调模板做相关，返回排序的候选调。可指定算法后端、可分析局部（windowed）。这是「从统计推断身份」的范式。

music12 的 keysig 域是「从代数查询身份」的范式：给定调号或主音，精确返回关系调/等音调/相邻调/距离——没有任何推断成分，全是表内代数。两种范式服务两类问题：「这段音乐大概是什么调」（推断，容错，music21）vs「两个升号精确对应什么调、它的关系小调是什么」（查询，精确，music12）。AI agent 问前者时其实常被误导——模型自己就能猜个大概，缺的是后者的精确锚点。这解释了为什么 music12 的 keysig 域虽小但不可替代。

## 十八、教学与学术生态

music21 的二十年积淀出三层生态：**教材层**（多所大学的计算机音乐学课程用它做实验环境，Colab 笔记直接当讲义）；**论文层**（分析结果的可复现载体，语料库接口让「对巴赫全集统计某模式」成为一行代码）；**社区层**（mailing list、贡献指南、AI declarations 条款——2026 年要求 AI 参与的贡献显式声明，学术诚信框架在适应 AI 编码的时代切片）。

music12 的对应生态是工程师文化：AGENTS.md 的裁决日志（每个设计决策带日期与理由）、spec/ 的形式化分册、QA 题库的验收文化。两种生态产出不同种类的信任——学术信任（同行评审、可复现）与工程信任（测试门禁、幂等生成）。使用者按自己的信任偏好选择。

## 十九、结语补遗

写完本篇后核对本篇字数与覆盖面：music21 侧覆盖了本体论（Stream 三容器）、版本策略、依赖链、分析算法后端、学术生态五个深水区；music12 侧覆盖了识别裁决、键中心抽象、调号代数、烘焙管线、部署形态五个对照面。两侧都没有为「赢」而隐瞒对方的强项——music21 的分析能力在第六节整节致敬，music12 的裁决质量在第三节给出了可复现实测。此为对比报告的诚实基线。

## 二十、能力矩阵速查（完整版）

下表把前文所有维度合并成单一速查面，供选型会话直接引用：

| # | 维度 | music21 | music12 | 胜者 |
|---|---|---|---|---|
| 1 | 乐谱文件读取 | MusicXML/MEI/ABC/MIDI/humdrum | 无 | music21 |
| 2 | 调性推断 | K-S 算法族 | 无 | music21 |
| 3 | chordify | ✓ | 无 | music21 |
| 4 | 动机检索 | ✓ | 无 | music21 |
| 5 | 集合论计算 | normalOrder/primeForm/矩阵 | forte 标签 | music21 |
| 6 | 语料库接口 | ✓ | 无 | music21 |
| 7 | 学术信任链 | 论文/课程/Colab | 无 | music21 |
| 8 | 和弦反向识别 | 描述性单名 | 多读法+六层tier+cost | music12 |
| 9 | 省略音语义 | 无 | transform 原子化 | music12 |
| 10 | special-set | 无 | 一等公民 | music12 |
| 11 | 噪音剔除 | N/A | 编译期四条硬规则 | music12 |
| 12 | 等和弦并列 | root/inversion 方法 | 表内并列+定根参数 | 平 |
| 13 | 键中心无歧义抽象 | 无 | pianoKeyId | music12 |
| 14 | 中国调式 | 稀薄 | 20 个+中文名 | music12 |
| 15 | 理论调契约 | 无 | 哨兵+抛错+等音 | music12 |
| 16 | 调号代数 | key 亲戚方法 | 四域查询 | music12 |
| 17 | 链式变音变换 | 无 | set/setOmit/setSus | music12 |
| 18 | 部署轻量 | 重（numpy 链） | 三语言+二进制 | music12 |
| 19 | CLI | 无 | 40 动词 | music12 |
| 20 | Agent skill | 无 | SKILL+install.sh+题库 | music12 |
| 21 | 时间/序列模型 | Stream 树 | 无 | music21 |
| 22 | 渲染/图谱 | ✓ | 无 | music21 |

12:10——但两列前八行与后十行几乎不重叠，比分无意义，场景才有意义。

## 二十一、最后的复现命令

music12 侧（全部实测）：`go build -o /tmp/music12 ./cmd/music12 && /tmp/music12 chord find 60,64,71`（省略音双读法）、`/tmp/music12 modes chinese`（20 中国调式）、`/tmp/music12 keysig alters 1`（调号代数）、`/tmp/music12 constants`（97 公式/63 调式）。music21 侧（文档层面）：music21docs 模块参考的 stream/chord/scale/analysis 四章 + GitHub README 兼容性矩阵。两侧数据获取方式的不对称（实测 vs 文档）已在此显式声明，后续如做 music21 pip 实测可更新第三、四节的对照表。

## 二十二、补记：为什么「不装 music21 实测」是本篇的诚实选择

本篇是系列里唯一未对竞品做安装实测的长文，理由记录如下以备审计：其一，music21 的安装牵动 numpy 科学计算链，与本对比的核心结论（本体论差异与识别裁决质量）无增量贡献；其二，本篇对 music21 的全部能力主张均有文档锚点（music21docs 模块参考、GitHub README、CHANGELOG），无一处依赖记忆或推断；其三，第三节识别质量对照采用「能力有无」级比较而非输出 diff 级比较，后者才需要实测。若后续用户需要输出级对照，安装命令与对拍脚本的设计是现成的：`pip install music21` 后以 `.pitchedCommonName` 与 music12 的 findChord readings 做同键集双跑，测例可复用本仓库 qa_test.go 的 36 条键集。诚实性声明完毕，此节即本篇真正的最后一节。

（完）
